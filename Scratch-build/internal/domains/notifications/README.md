# Notifications domain

One notification record with a lifecycle; the inbox row is the
source of truth and push delivery is never guaranteed
(DOMAIN_MAP §3.12, spec §3 H, ADR-007). Clients reconcile the
inbox with the backend.

## HTTP surface (contract: `api/openapi/openapi.json`, 11 operations)

| Method | Path | Permission |
|---|---|---|
| GET | `/api/v1/notifications/inbox` | `notifications.inbox.read` |
| GET | `/api/v1/notifications/inbox/{id}` | `notifications.inbox.read` |
| POST | `/api/v1/notifications/inbox/{id}/read` | `notifications.inbox.read` |
| POST | `/api/v1/notifications/inbox/mark-all-read` | `notifications.inbox.read` |
| GET/PATCH | `/api/v1/notifications/preferences` | `notifications.preferences.manage` |
| GET | `/api/v1/notifications/templates` | `notifications.template.read` |
| GET | `/api/v1/notifications/templates/{id}` | `notifications.template.read` |
| GET | `/api/v1/notifications/devices` | `notifications.device.manage` |
| POST | `/api/v1/notifications/devices` | `notifications.device.manage` |
| POST | `/api/v1/notifications/devices/{id}/revoke` | `notifications.device.manage` |

The tenant always comes from the authenticated session
(ADR-011). Cross-tenant or cross-user access returns 404, never
a leak.

## Service-level API (no HTTP surface in the contract yet)

Other domains send notifications through
`Service.CreateNotification(ctx, tenant, req, correlationID)`.
There is deliberately no HTTP create endpoint: notifications are
created by domain events (assessment publication, attendance
escalation, and so on), never by a client POST.

- `CreateNotification` — persists the row and the
  `notifications.notification.created` event atomically
  (`TenantTxWithSetting`), then fans out delivery
  (persist-then-deliver). A duplicate `dedup_key` returns the
  stored row with no second delivery and no second event.
  Template rendering: pass `TemplateKey` + `Locale` +
  `Variables`; a missing variable fails the create.
- `RetryDeliveries(ctx, tenant, correlationID)` — the worker
  entry point. Retries due push deliveries (queued/failed under
  the attempt budget, backoff elapsed, user not in quiet hours).
  Call it on a schedule from the relay worker; there is no HTTP
  endpoint for it.
- `ListDeadLetters(ctx, auth, page, pageSize)` — the requesting
  user's failed notifications (delivery exhausted). Read-only
  visibility; nothing is ever silently dropped.
- `UnreadCounts(ctx, auth)` — total + per-category unread counts
  for the requesting user.
- `CreateTemplate` / `UpdateTemplate` — service-level template
  management (see below).
- `MarkDeviceInvalid(ctx, tenant, deviceID, correlationID)` —
  invalid-token cleanup entry point.

## Delivery model

1. The notification row is created with `delivery_status =
   queued`, plus the created event, in one transaction.
2. Fan-out (in-process, after commit):
   - A per-category opt-out (`preferences.categories[cat] ==
     false`) suppresses push for that category only; the inbox
     row stays.
   - Push disabled or no active devices: nothing attempted, the
     row stays queued.
   - Quiet hours: delivery rows are created `queued` and left
     alone — deferred, never suppressed. `RetryDeliveries`
     re-checks quiet hours before each attempt.
   - Lock-screen privacy `minimal`: the push payload carries the
     title only; `full` carries title + body. The inbox always
     holds the full content.
   - Each device gets a `push_deliveries` row. A confirmed send
     publishes `notifications.notification.delivered`
     (channel `push`, `device_id` set).
3. Retries are bounded: `MaxDeliveryAttempts = 3`, backoff
   `2^attempts * 30s` capped at 10 minutes (overridable with
   `SetRetryBackoff` for tests). A transient failure stays
   retryable; an invalid token is terminal immediately (attempts
   jump to the budget) and revokes the device.
4. Exhaustion marks the notification `failed` — the dead-letter
   surface — and publishes `notifications.delivery.failed`
   exactly once (on the transition).

## Devices

- One row per `(tenant, user, installation_id)`. Registering
  the same installation again rotates the token (upsert, no
  duplicate row, no second `device.registered` event).
  Registering the same installation under a different active
  user is `409 notifications.device_exists`.
- The `device_token` is write-only: only its SHA-256 hex digest
  is stored (`token_hash`); no endpoint returns a token and no
  token is ever logged. The raw token lives only in the
  server-side credential store (see "Real push" below) — this
  database cannot send a real push by itself.
- Revoking a device stops all further push to it
  (`notifications.device.revoked`, actor = the revoking user).
  Revoking twice is idempotent (one event).
- Invalid-token adapter feedback revokes the device and
  publishes `notifications.device.invalidated` (actor null:
  cleanup, not a user action). Revoked devices are never
  retried; their pending deliveries fail terminally so the
  notification reaches the dead-letter list instead of sitting
  in `queued` forever.

### Idempotency-Key

`POST /devices` accepts `Idempotency-Key`. Replay is safe
without a key store: the upsert key is the installation, so
replaying the same registration returns the same row instead of
performing the write twice. Keys are scoped per tenant and per
endpoint by that same natural key.

### Refresh blocking (known limitation)

Revoking a device does **not** block its identity refresh token
in this slice: identity sessions carry only a free-text
`device_label`, with no link to a device registration, so there
is nothing to block against. Blocking refresh on device revoke
needs an identity migration linking `sessions` to
`devices.id` plus a check in identity's refresh path. That
change is intentionally not made here (identity-owned tables,
cross-unit). Until it lands, revoke the session through
identity's own logout/session-revoke endpoints as well.

## Templates

Versioned, localized, placeholder-only: a template definition
carries `{{placeholders}}` and no user data. `CreateTemplate`
stamps version 1 (migration 0011 adds the `version` column —
0010 shipped without one); `UpdateTemplate` bumps the version.
`RenderTemplate` picks the locale variant when present, else
the default, and fails when a placeholder has no variable — a
notification never goes out with a raw `{{placeholder}}` in it.

Templates are read-only in the HTTP contract: list/get only.
`CreateTemplate`/`UpdateTemplate` are service-level (permission
`notifications.template.manage`, service-level only) for seeds
and other domains. The `version` field is internal
(`json:"-"`): the contract `NotificationTemplate` schema has no
version field, so no response carries one.

## Adapters

- `PushAdapter` — one interface, `Send(ctx, device, msg)`.
  `DeviceTarget` carries the device id, platform, and the
  stored token **hash** (the credential-store lookup key).
  `FakePushAdapter` records sends in memory and can arm
  transient failures or invalid tokens; it is the test/dev
  adapter. No real FCM/APNs credentials exist in this repo.
- `EmailAdapter` / `SMSAdapter` — interfaces only. The noop
  implementations return "not configured" instead of
  placeholder success (ADR-013). Email/SMS are attempted only
  when explicitly requested in `CreateNotification.Channels`
  and enabled in the recipient's preferences; their outcome is
  reported in the `DeliveryReport`, not persisted (there is no
  email/SMS attempt table in migration 0010).

### Real push (not wired — read before implementing)

The fake adapter proves the delivery state machine, retries,
and invalid-token cleanup. Real delivery needs two things that
do not exist yet:

1. **A server-side credential store** holding raw FCM/APNs
   tokens keyed by token hash (the database stores hashes
   only, by design). The real adapter resolves
   `DeviceTarget.TokenHash` → raw token there, never from the
   database.
2. **A real `PushAdapter` implementation** using the Firebase
   Admin Go SDK (`firebase.google.com/go/v4/messaging`) or the
   FCM HTTP v1 API directly, constructed with a service-account
   credential loaded from the platform secret store — never from
   a file in this repo, never committed. APNs goes through the
   same adapter via FCM's APNs support or a separate APNs
   provider behind the same interface.

Physical push delivery is UNVERIFIED until run on real hardware
(flutter `firebase_messaging` foreground/background/terminated
flows, token refresh, deep links). Do not claim it works from
these tests.

## Events published (via the transactional outbox)

- `notifications.notification.created` — `{notification_id,
  user_id, category}`
- `notifications.notification.delivered` — `{notification_id,
  user_id, channel, device_id?}`
- `notifications.delivery.failed` — `{notification_id, user_id,
  channel, reason, attempts}` (DOMAIN_MAP §3.12
  reconciliation; schema added by U6)
- `notifications.device.registered` — `{device_id, user_id,
  platform}` (new registrations only; rotation publishes nothing)
- `notifications.device.revoked` — `{device_id, user_id,
  platform, actor_user_id?}`
- `notifications.device.invalidated` — `{device_id, user_id,
  platform, reason}` (DOMAIN_MAP §3.12 reconciliation; schema
  added by U6)

Reconciliation note: DOMAIN_MAP §3.12 names
`notification.created`, `delivery.failed`, and
`device.invalidated`; the U2 contract brief named `created`,
`delivered`, `device.registered`, and `device.revoked` instead.
U6 adds the two missing DOMAIN_MAP events (schemas +
publication) and publishes all six. The remaining DOMAIN_MAP-only
event, `communication.message.moderated`, belongs to the
communication domain (U4), not here.

## Gaps the contract leaves open (service-level only)

- **Dead-letter listing** and **unread counts** have no HTTP
  path in the contract (`UnreadCountsResponse` is served by
  `/api/v1/communication/unread`). They exist as service
  methods (`ListDeadLetters`, `UnreadCounts`) for a future
  contract revision to expose.
- **Template create/update** likewise have no HTTP path yet.
- **No `POST /notifications`** in the contract: creation is
  internal-only by design (see above).

## Tests

`notifications_test.go` — unit: rendering, quiet-hours math,
token hashing, adapter behavior, 503 without a database.
`notifications_db_test.go` — integration against real
PostgreSQL (own `notifications_test` schema): inbox flows,
dedup, preferences incl. quiet-hours null-clear, templates
incl. version bumps and rendering, device register/rotate/
revoke, revoked-device-no-delivery, retry-then-dead-letter,
retry recovery, invalid-token cleanup, quiet-hours deferral,
category opt-out, cross-tenant isolation on every path, 401/403
enforcement. Run with `TEST_DATABASE_URL` set; without it the
DB tests skip with `BLOCKED`, never counted as passing.
