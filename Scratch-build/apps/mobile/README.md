# School Platform — Flutter app (Phase 3 flows)

Flutter client for the School-Everything education platform
(`Scratch-build`). Foundation (U7: app shell, auth state machine,
secure refresh storage, biometric re-entry, FCM/local
notifications, deep links, offline outbox) plus the Phase 3
feature flows (U8): student/parent home, attendance, timetable,
results, fees (NOT WIRED), notices, full chat over REST + the
WebSocket gateway, notification inbox + preferences + device
registration, and staff attendance marking and approvals.

## Install Flutter

The sandbox already has a Flutter SDK at `~/flutter-sdk`:

```sh
~/flutter-sdk/bin/flutter --version
# Flutter 3.47.6, Dart 3.13.5 (verified 2026-12-06)
```

If it is gone (a VM replacement wipes only paths outside the home
directory, so it should survive), install the official stable SDK:

```sh
# Linux x64, from https://docs.flutter.dev/get-started/install/linux
curl -O https://storage.googleapis.com/flutter_infra_release/releases/stable/linux/flutter_linux_3.47.6-stable.tar.xz
tar xf flutter_linux_3.47.6-stable.tar.xz -C ~/
export PATH="$HOME/flutter/bin:$PATH"
flutter doctor
```

No other install step is needed. Android Studio is required only
for Android builds; Xcode only for iOS builds.

## Run

```sh
cd Scratch-build/apps/mobile
flutter pub get

# Against the local Go backend (default http://localhost:8080):
flutter run --dart-define=API_BASE_URL=http://localhost:8080

# Against a deployed backend (release builds require https):
flutter run --dart-define=API_BASE_URL=https://api.example.school
```

The base URL is configurable and never hard-coded to a production
host. Release builds refuse cleartext HTTP (`AppConfig.validate`).

## Test

```sh
flutter analyze   # must report "No issues found!"
flutter test      # 106 tests pass, 2 skipped (live checks, see below)
```

Verified 2026-12-06 in this sandbox: `flutter analyze` clean,
`flutter test` **106/106 pass, 2 skipped**. U7 baseline was 55;
U8 adds 51 passing tests plus the two skipped live checks
(`test/live_server_check_test.dart`). `flutter build apk` was
attempted and is BLOCKED in this sandbox: no Android SDK
(`flutter doctor`: "Unable to locate Android SDK", "No Android SDK
found. Try setting the ANDROID_HOME environment variable"). No
Chrome either, so no web build. See UNVERIFIED below.

### Live check (against a locally built server)

```sh
# Build and run the Go server from the Scratch-build module root:
#   go build -o /tmp/scratch-server ./cmd/server
#   DATABASE_URL=<test DSN from docs/database/POSTGRES_SETUP.md> \
#     ADDR=':18092' /tmp/scratch-server
# The live-check user must be provisioned in the test database
# first (tenant + user with explicit permissions + conversation;
# see the test file header). Role presets alone do not grant the
# chat/inbox read permissions.
LIVE_CHECK=1 LIVE_BASE_URL=http://localhost:18092 \
  LIVE_EMAIL=<redacted> LIVE_PASSWORD=<redacted> \
  flutter test test/live_server_check_test.dart
```

The live test logs in, lists conversations + inbox, sends a chat
message from the repository layer, reads it back over REST, marks
it read, and replays a queued send with the same idempotency key
to prove no duplicate is created.

The second live test runs the real WebSocket gateway end to end:
the second conversation member connects as the recipient,
subscribes, the first member's REST send arrives live as a
`message.created` event naming that message, the recipient's ack
flips it `sent` → `delivered`, and a reconnect with
`last_event_id` succeeds. (A fresh gateway connection can also
replay recent missed events — the test waits for the event naming
its own send, and the app's controller dedupes the same way.)
Verified 2026-12-06 against a server built from this worktree on
`:18092`: both live tests pass, 6 consecutive runs green after
the stale-event wait was fixed. The recipient ack matters: the
gateway ignores an ack from the sender, so a sender acking its own
echo can never flip a message to delivered — the controller only
acks messages sent by someone else.

## What is here

```text
lib/
  main.dart                  wiring: config, client, auth, connectivity,
                             outbox/reconciler, notifications, app lock,
                             deep-link routing into the home shell
  core/
    config/app_config.dart       base URL from --dart-define, https gate
    errors/api_error.dart        stable error envelope + transport errors
    models/models.dart           typed contract models (openapi
                                 v0.3.0-phase3): auth, conversations,
                                 messages, notifications, preferences,
                                 devices, attendance, timetable,
                                 report cards, transcripts, approvals
    network/api_client.dart      X-Correlation-ID, X-CSRF-Token, cookie jar,
                                 envelope parsing, bounded retry, 401 hook,
                                 cookie header + ws:// URI for the gateway
    network/connectivity_monitor.dart   online/offline stream
    storage/secure_credential_store.dart  refresh token in Keychain/Keystore
    storage/outbox.dart          idempotent pending writes + reconciler
    auth/auth_repository.dart    login/refresh/me/memberships/tenant/select/
                                 sessions/revoke/logout
    auth/auth_state.dart         session state machine + home audience
    auth/biometric_unlock.dart   local_auth wrapper + step-up auth hook
    notifications/notification_service.dart  FCM + local notifications
    notifications/deep_links.dart            deep-link parsing
    realtime/chat_socket.dart    WebSocket gateway client: subscribe/
                                 unsubscribe/typing/ack, reconnect with
                                 last_event_id resume, after_message_id
                                 replay, typing rate limit, error frames
  features/
    auth/                        login, tenant picker, lock screen,
                                 sessions/devices + revoke, biometric setting
    home/                        shell + bottom nav (family vs staff),
                                 family + staff dashboards, shared
                                 loading/empty/error/offline states
    academics/                   attendance summary, timetable, results
                                 (report card + transcript), fees
                                 (NOT WIRED), student picker, repository
    chat/                        conversation list (type filter, search,
                                 unread, mute/archive), thread
                                 (send/read/reply/react/pin/edit/delete/
                                 report, typing, offline outbox),
                                 controller, repository
    notifications/               inbox (mark read, mark all read,
                                 deep-link targets), preferences
                                 (quiet hours, categories, channels,
                                 lock-screen privacy), device registration
                                 + revoke
    staff/                       attendance marking, approvals
                                 (corrections, substitutions, assessments,
                                 admissions), staff dashboard
    settings/                    profile + security settings
test/                            fake HTTP client + behaviour tests,
                                 widget tests, live server check
```

## Contracts used

- `api/openapi/openapi.json` **v0.3.0-phase3**. Identity
  endpoints as in U7, plus:
  - Communication: `GET/POST /communication/conversations`,
    `GET/PATCH /communication/conversations/{id}`,
    `GET /communication/conversations/{id}/members`,
    `GET/POST /communication/conversations/{id}/messages`,
    `GET/PATCH/DELETE .../messages/{messageId}`,
    `POST .../messages/{messageId}/reactions` (+ `DELETE ?emoji=`),
    `POST .../messages/{messageId}/pin|unpin`,
    `GET/POST .../messages/{messageId}/replies|report`,
    `POST .../conversations/{id}/read`,
    `GET /communication/unread`, `GET /communication/search`.
  - Notifications: `GET /notifications/inbox`,
    `GET/POST /notifications/inbox/{id}|read|mark-all-read`,
    `GET/PATCH /notifications/preferences`,
    `GET/POST /notifications/devices`,
    `POST /notifications/devices/{id}/revoke`.
  - Academics: `GET /students`, `GET /attendance/summary`,
    `GET /timetable`, `GET /assessment/report-cards`,
    `GET /assessment/transcripts/{studentId}`,
    `GET /institution/academic-years/{id}/terms`,
    `GET /academics/structures`, `GET .../structures/{id}/roster`,
    `GET/POST /attendance/sessions`, `GET .../sessions/{id}/records`,
    `POST .../sessions/{id}/mark`, `GET /attendance/corrections`,
    `POST .../corrections/{id}/approve`,
    `GET /timetable/substitutions`,
    `POST .../substitutions/{id}/approve`,
    `GET /assessment/assessments`,
    `POST .../assessments/{id}/approve`,
    `GET /admissions/applications`,
    `POST .../applications/{id}/decide`.
  - WebSocket: `GET /api/v1/ws` with `last_event_id` resume,
    `WebSocketEvent` frames, `subscribe` / `unsubscribe` /
    `typing` / `ack` client messages, plus the gateway extensions
    `send` / `error` frames and `after_message_id` replay
    (`internal/platform/websocket/README.md` — real, implemented
    server-side, pending a contract revision).
  - Events: `api/events/` (12 Phase 3 schemas). Event payloads
    carry identifiers only; the app always fetches details over
    REST (ADR-006).
- Roles and tenant resolve server-side (ADR-011); the app never
  sends a tenant header, field, or query parameter.
- ADR-015 gap: `LoginResponse` carries no `refresh_token`. Login
  sets an HttpOnly `refresh_token` cookie; refresh accepts the
  bearer <redacted> first with the cookie as fallback. The rotated token
  from `RefreshResponse` is what the app stores in secure storage.
- Sends are idempotent: every message send carries a
  `client_idempotency_key` in the body and as the
  `Idempotency-Key` header, generated once and reused on retry
  and outbox replay.

## NOT WIRED — screens that state what is missing

- **Fees** (`features/academics/fees_page.dart`):
  `GET /api/v1/finance/invoices` exists in openapi v0.3.0-phase3
  only as a planned stub returning 501
  `platform.not_implemented`. The finance domain (invoices and
  payments on the single fee ledger) has not landed server-side.
  No balance is shown; the screen names the missing endpoint.
- **Timetable for most roles**: `GET /api/v1/timetable`
  requires `academics.timetable.manage`, which the teacher,
  parent, and student presets do not carry (only
  `institution_administrator` and `academic_coordinator` do).
  The page is fully built and works for an admin/coordinator
  account; other roles get a permission-denied state naming the
  missing permission. Widening read access is a server-side role
  decision.
- **Chat / inbox / preferences / device reads for preset-only
  roles**: the identity role presets do not grant
  `communication.conversation.read`,
  `notifications.inbox.read`, `notifications.preferences.manage`,
  or `notifications.device.manage` — only memberships with those
  permissions explicitly listed can use these endpoints (the Go
  communication/notification tests seed explicit permissions the
  same way). A preset-only user gets an honest 403 in the app.
  The app surfaces it; granting the permissions is a server-side
  role decision for the coordinator.
- **Assessment publishing** is not in the approvals page: the
  page approves `moderated` assessments; publishing an approved
  assessment (`POST .../assessments/{id}/publish`) is a separate
  step left for the next unit.

## Security notes

- No FCM/APNs credentials, service-account JSON, API keys, or
  hard-coded secrets anywhere in this tree. `google-services.json`
  and `GoogleService-Info.plist` are gitignored and must be added at
  build time from the deployment secret store; without them the app
  runs with `FakeNotificationService` (push off, inbox over REST).
  The server-side push adapter is fake; device registration still
  records the device so delivery can be traced.
- The push token is write-only: sent once in the registration
  body, never returned, never logged, never put in a URL, never
  stored by the app.
- The refresh token lives only in `flutter_secure_storage`
  (Keychain / Keystore). It is never logged, never put in a URL, and
  never stored in ordinary preferences.
- Biometrics are device-local unlock only (addendum §3, ADR-008):
  the OS matches, the app receives a boolean, no biometric data is
  stored or sent. Biometric unlock is opt-in, with password fallback
  and a step-up hook for high-risk actions (attendance submit,
  approval decisions, device revoke). A biometric success never
  proves the server session: unlock re-validates with `/me`, and a
  revoked session signs the user out.
- Deep links never carry credentials, tokens, or a tenant.

## UNVERIFIED on real hardware

- Physical iOS/Android: Face ID / fingerprint re-entry, push
  delivery (foreground, background, terminated), permission flows,
  token refresh, and deep-link taps have **not** been run on a
  device. They are wired and unit-tested with fakes only.
- `flutter build apk` / `flutter build ios`: no Android SDK or Xcode
  in this sandbox. Run on a machine with the platform toolchains.
- The home-shell audience split (family vs staff) is a navigation
  hint from role preset names. Server-side authorization is the
  authority; the final role mapping belongs to the Phase 6 design
  system.
- The WebSocket gateway client (`RealChatSocket`) is tested with
  the fake socket in unit tests (subscribe frames, typing,
  reconnect resume with `last_event_id`, re-subscription) and live
  against the local server (see Live check above).

## Next safe step

1. Run the whole app on physical iOS/Android hardware: biometric
   re-entry, push delivery, deep-link taps, offline queue + flush.
2. Wire fees once the finance endpoints land; add assessment
   publishing to the approvals page; revisit the timetable and
   chat/inbox role presets with the coordinator (server-side).
