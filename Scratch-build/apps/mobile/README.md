# School Platform — Flutter app (foundation)

Flutter client for the School-Everything education platform
(`Scratch-build`). This unit is the **foundation only**: structure,
navigation, state, networking, offline/error patterns, auth plus
biometric re-entry, and notification/deep-link wiring. The
student/parent and staff feature flows build on it in the next unit.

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
flutter test      # 55 tests, all behaviour tests against fake HTTP
```

Verified 2026-12-06 in this sandbox: `flutter analyze` clean,
`flutter test` **55/55 pass**. `flutter build apk` was attempted and
is BLOCKED in this sandbox: no Android SDK
(`flutter doctor`: "Unable to locate Android SDK", "No Android SDK
found. Try setting the ANDROID_HOME environment variable"). No
Chrome either, so no web build. See UNVERIFIED below.

## What is here

```text
lib/
  main.dart                  wiring: config, client, auth, connectivity,
                             outbox/reconciler, notifications, app lock
  core/
    config/app_config.dart       base URL from --dart-define, https gate
    errors/api_error.dart        stable error envelope + transport errors
    models/models.dart           typed contract models (login/me/session/
                                 membership); Phase 3 models marked ASSUMED
    network/api_client.dart      X-Correlation-ID, X-CSRF-Token, cookie jar,
                                 envelope parsing, bounded retry, 401 hook
    network/connectivity_monitor.dart   online/offline stream
    storage/secure_credential_store.dart  refresh token in Keychain/Keystore
    storage/outbox.dart          idempotent pending writes + reconciler
    auth/auth_repository.dart    login/refresh/me/memberships/tenant/select/
                                 sessions/revoke/logout (openapi v0.2.0-phase2)
    auth/auth_state.dart         session state machine + home audience
    auth/biometric_unlock.dart   local_auth wrapper + step-up auth hook
    notifications/notification_service.dart  FCM + local notifications
    notifications/deep_links.dart            deep-link parsing
  features/
    auth/                        login, tenant picker, lock screen,
                                 sessions/devices + revoke, biometric setting
    home/                        shell + bottom nav (family vs staff),
                                 shared loading/empty/error/offline states
    notifications/               inbox page + repository (501-aware)
    chat/                        conversation list + repository (501-aware)
    settings/                    profile + security settings
test/                            fake HTTP client + behaviour tests
```

## Contracts used

- `api/openapi/openapi.json` **v0.2.0-phase2**, identity endpoints
  only: `POST /api/v1/identity/auth/login`, `refresh`, `me`,
  `memberships`, `tenant/select`, `sessions`, `sessions/{id}/revoke`,
  `logout`. Roles and tenant resolve server-side (ADR-011); the app
  never sends a tenant header, field, or query parameter.
- ADR-015 gap: `LoginResponse` carries no `refresh_token`. Login
  sets an HttpOnly `refresh_token` cookie; refresh accepts the
  bearer token first with the cookie as fallback. The rotated token
  from `RefreshResponse` is what the app stores in secure storage.
- Phase 3 paths are **planned-only stubs** returning 501
  `platform.not_implemented` (ADR-013): `GET
  /api/v1/communication/conversations`, `GET
  /api/v1/notifications/inbox`. The app surfaces that state honestly
  instead of fabricating items. No send endpoint, WebSocket event
  schema, message schema, or device-registration endpoint exists
  yet, so chat send and device registration are **not implemented**,
  and the outbox refuses to queue a send with no replay target.
  `NotificationItem` and `ConversationSummary` in
  `lib/core/models/models.dart` are ASSUMED shapes for the Phase 3
  contract unit to confirm or replace.

## Security notes

- No FCM/APNs credentials, service-account JSON, API keys, or
  hard-coded secrets anywhere in this tree. `google-services.json`
  and `GoogleService-Info.plist` are gitignored and must be added at
  build time from the deployment secret store; without them the app
  runs with `FakeNotificationService` (push off, inbox over REST).
- The refresh token lives only in `flutter_secure_storage`
  (Keychain / Keystore). It is never logged, never put in a URL, and
  never stored in ordinary preferences.
- Biometrics are device-local unlock only (addendum §3, ADR-008):
  the OS matches, the app receives a boolean, no biometric data is
  stored or sent. Biometric unlock is opt-in, with password fallback
  and a step-up hook for high-risk actions. A biometric success never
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
- Backend integration: no live Go backend was running during this
  unit. The client is tested against scripted contract responses;
  run it against the real backend before trusting any flow.
- The home-shell audience split (family vs staff) is a navigation
  hint from role preset names. Server-side authorization is the
  authority; the final role mapping belongs to the Phase 6 design
  system.

## Next safe step

Build the first feature flows on this foundation (student/parent
home: timetable, attendance, results, fee status; staff home:
attendance marking), then wire chat send and device registration
once the Phase 3 contract lands, then run the whole app against
the live backend and on physical iOS/Android hardware.
