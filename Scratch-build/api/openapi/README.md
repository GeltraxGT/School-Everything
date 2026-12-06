# OpenAPI contract

`openapi.json` is the contract-first REST API for the Scratch-build
education platform. It is the published contract the identity domain
owner builds against in Phase 1. It is not generated from code, and
code must be written to match it.

## Status

Version `0.3.0-phase3`. OpenAPI 3.1. Validated against the official
OpenAPI 3.1 schema with zero errors (see `api/contract_test.go` for
the structural checks that run in CI; the full schema validation was
run once during authoring with `jsonschema` against
`spec.openapis.org/oas/3.1/schema/2022-10-07`).

## What is Phase 1

Identity, tenancy, and institution configuration only.

- Identity: login, logout, refresh, current user, tenant
  memberships, tenant selection, session list and revoke,
  invitations (create, list, cancel, accept).
- Institution: tenant onboarding and administration (platform
  roles), session-tenant read and update, campuses, configuration
  and its audit history.
- Health: `/health/live`, `/health/ready`, `/health/startup`, and
  the foundation `/api/v1/modules` endpoint.

## What is Phase 2

The academic core. Every Phase 2 operation is fully specified:
path, method, request and response schemas, the error envelope,
pagination on every list, tenant from the session (ADR-011), and
one `x-required-permission` per operation. Phase 1 operations are
unchanged; the only Phase 1 change is the contract version and
this section.

- Institution academic calendar: academic years, terms, holidays
  (`/api/v1/institution/academic-years`, `.../terms`,
  `/api/v1/institution/holidays`). 12 operations.
- Admissions: enquiries and applications, review, decide, enroll
  (`/api/v1/admissions/...`). 9 operations.
- Students: records, transfer, promote, withdraw, consent
  (`/api/v1/students/...`). 9 operations.
- Guardians: profiles and parent-child relationships
  (`/api/v1/guardians/...`, `/api/v1/students/{studentId}/guardians`).
  7 operations.
- Academics: structures (grades/sections for schools; faculties,
  departments, programmes, courses, semesters, batches for higher
  education), subjects, faculty assignments, rosters
  (`/api/v1/academics/...`). 11 operations. A duplicate active
  faculty assignment (same staff member, structure, subject, and
  academic year) returns 409 `academics.assignment_exists`.
- Timetable: slots, conflict checks, substitutions
  (`/api/v1/timetable/...`). 9 operations.
- Attendance: sessions, marking, corrections, summaries
  (`/api/v1/attendance/...`). 9 operations.
- Assessment: assessments, grading schemes, marks, moderation,
  approval, publication, corrections, transcripts, report cards
  (`/api/v1/assessment/...`). 15 operations.

81 Phase 2 operations across 54 paths (90 paths total). The 7
Phase 2 planned stubs from Phase 1 kept their path and method;
only the `501` stub was replaced by the real operation:
`/api/v1/academics/structures`,
`/api/v1/admissions/applications`, `/api/v1/assessment/assessments`,
`/api/v1/attendance/sessions`, `/api/v1/guardians`,
`/api/v1/students`, `/api/v1/timetable`.

### New permissions (Phase 2)

PRODUCT_SCOPE section 4.3 says Phase 2-5 domains gain their
permissions when their contracts are written. Phase 2 adds two:

- `admissions.application.create` — submit applications and record
  enquiries (review and decisions keep
  `admissions.application.review`).
- `academics.structure.read` — read academic structures, subjects,
  and faculty assignments (writes keep
  `academics.structure.manage`).

Every other Phase 2 permission already exists in the Phase 0/1
matrix: `institution.profile.read`,
`institution.config.manage`, `students.record.read`,
`students.record.manage`, `academics.structure.manage`,
`academics.timetable.manage`, `attendance.mark`,
`attendance.correct`, `assessment.marks.enter`,
`assessment.marks.moderate`, `assessment.results.publish`.

### Deliberately not Phase 2

- HR staff (`/api/v1/hr/staff`) stays a Phase 4 planned stub
  returning 501. DOMAIN_MAP section 3.17 puts staff profiles,
  leave, and document expiry in Phase 4; Phase 2 covers staff
  only as faculty assignments inside academics.
- No new institution-domain events: DOMAIN_MAP section 3.1 names
  only `institution.tenant.created`,
  `institution.config.changed`, and `institution.campus.created`,
  so academic-year and term changes are covered by
  `institution.config.changed`. No event name was invented.
- No `admissions.application.reviewed` or `assessment.created`
  event: DOMAIN_MAP names `admissions.application.decided` and
  the marks lifecycle events only.

### Stubs remaining (Phase 4-5)

9 paths, each still `x-planned: true` returning 501:
`/api/v1/analytics/reports`, `/api/v1/audit/events`,
`/api/v1/facilities`, `/api/v1/finance/invoices`,
`/api/v1/hostel/buildings`, `/api/v1/hr/staff`,
`/api/v1/library/catalogue`, `/api/v1/support/tickets`,
`/api/v1/transport/routes`.

## What is Phase 3

Communication and notifications. Every Phase 3 operation is fully
specified: path, method, request and response schemas, the error
envelope, pagination on every list, tenant from the session
(ADR-011), idempotency on retried writes, and one
`x-required-permission` per operation. Phase 1 and Phase 2
operations are byte-identical except the contract version; the only
other Phase 1/2 change is this section and the stubs list above.

- Communication: conversations, membership, messages, replies,
  reactions, pins, search (`/api/v1/communication/...`). 29
  operations. Messages are persisted in PostgreSQL before any live
  delivery (ADR-006); sends take a client idempotency key in the
  `Idempotency-Key` header or `client_idempotency_key` and replay
  returns the original message. Mute and archive change only the
  requesting user's own view. Non-members receive 404, not 403,
  so membership cannot be probed.
- WebSocket: the realtime gateway (`GET /api/v1/ws`, 101) delivers
  `WebSocketEvent` frames only; REST provides history, membership,
  search, and recovery. A reconnect passes `last_event_id` to
  replay missed events from the persisted outbox. Typing and
  presence events are ephemeral and are never persisted as
  messages.
- Attachments: metadata only (object key, type, size). Bytes live
  in private object storage behind short-lived signed URLs and
  never in PostgreSQL. Creating an attachment returns a signed
  upload URL; reading one returns a fresh signed download URL.
- Notifications: inbox, preferences, templates, device
  registrations (`/api/v1/notifications/...`). 11 operations. The
  inbox is the source of truth; push delivery is never
  guaranteed. Preferences are per-user only and include quiet
  hours, per-category choices, and lock-screen privacy. Device
  tokens are write-only: accepted on registration, never returned,
  never logged, never emitted in events.
- The 3 Phase 3 planned stubs from Phase 1 kept their path and
  method; only the `501` stub was replaced by the real operation:
  `/api/v1/communication/conversations`,
  `/api/v1/notifications/inbox`, `/api/v1/ws`.

41 Phase 3 operations across 29 paths (116 paths total, 160
operations). The finance stub `/api/v1/finance/invoices` keeps
`x-phase: 3` and stays planned; it belongs to a later phase, not
to this communication and notifications unit.

### New permissions (Phase 3)

PRODUCT_SCOPE section 4.3 says Phase 2-5 domains gain their
permissions when their contracts are written. Phase 3 adds four:

- `communication.conversation.read` — list and read conversations,
  messages, members, read states, unread counts, search results,
  and attachments, and report messages, block users, and mute or
  archive for oneself (all membership-gated).
- `notifications.inbox.read` — list, read, and mark-read one's own
  notification inbox.
- `notifications.device.manage` — register, list, and revoke one's
  own device registrations.
- `notifications.template.read` — read notification templates.

The other Phase 3 permissions already exist in the matrix:
`communication.message.send` (send, edit and delete one's own
messages, react, pin), `communication.conversation.manage`
(create conversations, manage membership),
`communication.moderate` (restrict members; reports are reviewed
under this permission), and
`notifications.preferences.manage` (own preferences only).

### Deliberately not Phase 3

- Notification template management (create, update, delete) is
  read-only in this contract; templates are listed and read only.
  Template management is a later Phase 3 unit.
- Tenant-level notification defaults are not in this contract;
  user preferences cover the per-user surface and tenant defaults
  live in institution configuration.
- No `communication.message.moderated`,
  `notifications.delivery.failed`, or
  `notifications.device.invalidated` event: DOMAIN_MAP sections
  3.11-3.12 name those three, but the Phase 3 contract brief
  names a different nine (see `api/events/README.md`). The
  coordinator reconciles the two lists; no event name was
  invented here beyond the brief.

## Planned stubs

Every not-yet-built domain has one representative path marked
`x-planned: true` with `x-phase` and `x-domain`. Each stub returns
`501` with the standard error envelope (`platform.not_implemented`)
until its phase lands. That is ADR-013: an endpoint either performs
its effect or returns an error, never placeholder success. Do not
build a client against a stub as if it worked.

## Rules the contract encodes

- Tenant from the session. For every tenant-scoped path the tenant
  comes from the authenticated session (server-side memberships),
  never from a client-supplied tenant field, header, or query
  parameter (ADR-011). The only exception is the platform-operator
  tenant administration paths under
  `/api/v1/institution/tenants/{tenantId}`, where the path parameter
  names the tenant being administered, not the caller's session
  tenant. Multi-tenant users switch the session's active tenant
  only through `POST /api/v1/identity/auth/tenant/select`, with a
  membership that belongs to them.
- Authentication. A session cookie (`session_id`, HttpOnly, Secure,
  SameSite=Lax) authenticates every call except login, invitation
  accept, refresh, and the health probes. Unsafe requests under the
  cookie must also send `X-CSRF-Token` with the `csrf_token` from
  login or refresh. The refresh token is a Bearer token accepted
  only by `POST /api/v1/identity/auth/refresh`, and it rotates on
  every use. No secret value appears in this contract except the
  login password in the request body and the rotated refresh token
  in the refresh response; neither is ever logged.
- Error envelope. Every error is
  `{"error": {"code": "<module>.<reason>", "module": "<module>",
  "message": "..."}}`, matching `internal/shared/errors` and the
  foundation tenant handler. `details` carries machine-readable
  context only, never secrets. Validation failures use
  `<module>.validation_failed` with `details.field_errors`, an
  array of `{field, code, message}`.
- Correlation IDs. Every request carries `X-Correlation-ID`,
  assigned by the server when the client sends none and echoed on
  every response. The foundation trace ID equals the correlation
  ID until distributed tracing lands.
- Pagination. Every list is paginated (`page`, `page_size`, default
  20, maximum 100) and returns `PaginationMeta` with
  `total_items` and `total_pages`. There is no unpaged list
  endpoint. The pagination shape in this contract is the definition
  the shared pagination helper must implement; no such helper
  exists in the foundation yet.
- Idempotency. Retried writes accept an `Idempotency-Key` header.
  Replaying the same key with the same request returns the original
  result instead of performing the write twice.
- Permissions. Each operation carries `x-required-permission`
  naming the `domain.action` permission checked server-side
  (PRODUCT_SCOPE section 4.3). Frontend route hiding is not
  authorization.
- Identifiers are UUID or ULID opaque strings. Timestamps are
  RFC 3339 UTC. Allowlisted updates only: update bodies list the
  fields that may change, and `id` and `tenant_id` are never
  updatable through them.

## Changing this contract

The contract is versioned deliberately. A breaking change needs a
new contract version and a migration note in `api/README.md`.
Adding a path or a response field is backwards compatible; removing
or renaming one is not. Mobile clients may not update immediately,
so do not break them silently.
