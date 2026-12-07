# CHANGELOG

## Unreleased

- Phase 6 STARTED 2026-12-07 ~14:40 IST (UI selection +
  hardening, approved by the user after the Phase 5
  timezone fix). Part 1: all 15 scratch design directions
  from the spec addendum, each with web + Flutter
  representations, scored on the common rubric, with
  screenshots, under `docs/ui-explorations/`. HARD STOP
  after the comparison pack: no production design system
  is locked before the user selects a direction. Part 2
  (selected design system + hardening) starts only after
  that selection.
- Phase 5 timezone fix: all API timestamps now return in
  UTC regardless of server timezone (`ParseConfig` session
  timezone UTC + `AfterConnect` sets
  `TimestamptzCodec.ScanLocation` to UTC), with 2
  regression tests. Full suite **364/364 under BOTH
  TZ=Asia/Kolkata and TZ=UTC**. Phase 5 gate genuinely
  MET; remote main `a5d6861a` (561 files).
- Phase 5 U8: QA gate COMPLETE, verdict MET — 7/7 gate
  tests (fee-to-payment E2E with idempotency, ledger/audit
  exports, analytics reconciliation, log ingestion/search,
  tenant isolation, contract spot-check 88/88 ops + 10
  event schemas, role-preset permissions). Full suite
  **362/362** on a real test database (355 + 7 gate);
  Flutter 149 pass / 4 skipped; live smoke 29/29 checks
  with an authenticated fee-to-payment probe over HTTP.
  Evidence in `docs/qa/PHASE5_GATE.md`. Finding 1
  (double-decide error codes) resolved as a contract doc
  revision: live `finance.refund/waiver_not_requested`
  replaces the promised `already_decided` codes.
- Phase 5 U4: finance domain — all 51 contract operations
  (fee heads/plans/schedules, invoices, concessions/
  scholarships, payments/receipts, refunds/waivers,
  ledger, balances, overdue, reconciliation). Money is
  int64 minor units in the service; idempotency via
  stored-row replay with a SHA-256 fingerprint (200 replay,
  409 on a different request, 400 on a missing key).
  Library fine linkage and hostel charge as an invoice
  line. Fake payment adapter only; no gateway credentials.
  Finance package 16/16 on a fresh test database. Known
  limits: no parent/student own-scope narrowing beyond
  tenant + permission; several writes have no outbox event
  (no schema exists); unmatched gateway payments have no
  external feed.
- Phase 5 wave-2 integration: finance, analytics, and
  loganalyzer wired into `cmd/server/main.go`; all 19
  Phase 5 permissions added to the identity role presets
  per PRODUCT_SCOPE §4.3. Full suite **355/355** on a
  fresh test database (141 pass / 214 skip without DSN).
  Live smoke: `/health/ready` 200, 18 modules, and
  `GET /api/v1/finance/invoices` now answers 401
  unauthenticated instead of 404 — the finance stub drift
  is resolved.
- Phase 5 U5: analytics domain — all 22 contract operations
  (5 dashboard summaries, report definitions/runs, scheduled
  reports, CSV exports, infra metrics). Dashboards aggregate
  source tables tenant-scoped at read time and reconcile
  exactly with seeded records in tests (enrollment,
  attendance, academic, finance, hostel). Runs/exports are
  synchronous in-request; export CSV bytes live in service
  memory (restart makes a download 404, the contract
  stale-link outcome). No PDF path. Analytics package 15/15
  on a fresh test database. Known limits: no reporting views
  yet; role presets do not grant the new analytics
  permissions (coordinator integration); metrics CPU reads
  /proc and returns 0 where it is unavailable.
- Phase 3 U1: POST faculty assignments documents 409
  `academics.assignment_exists` in OpenAPI (was the Phase 2 open
  item); new contract test. Baseline re-verified 127/127 on a
  fresh test database (126 + 1 new test).
- Phase 3 U2: OpenAPI 0.3.0-phase3 — 41 communication and
  notification operations, 9 new event schemas, 4 new
  permissions. Full suite 132/132 on a fresh test database.
- Phase 3 U3: migrations 0009 communication + 0010
  notifications — 14 tables, 14 RLS policies, idempotency and
  dedup enforced in the database, token_hash only on devices.
  Full suite 141/141 on a fresh test database.
- Phase 3 U9: QA gate COMPLETE, verdict MET — 7/7 gate tests
  (offline/idempotent E2E, revocation, tenant isolation,
  typing/presence never persisted, preset-role pinning,
  contract spot-check 41/41 ops + 12/12 event schemas).
  Full suite 209/209 on the real test database (202 + 7 gate);
  Flutter 106/106 + 2 live checks passing. Evidence in
  `docs/qa/PHASE3_GATE.md`. Findings: WS resume can deliver
  the newest message twice with the identical event_id within
  one relay poll interval (client dedup covers it; gateway-side
  fix is a future unit); finance route answers 404, not the
  contracted 501 (Phase 5).
- Phase 3 U8: Flutter flows — chat (REST + live WS gateway,
  offline outbox with idempotent flush), notifications inbox
  + preferences + devices, family dashboard/attendance/
  timetable/results, staff attendance marking + approvals,
  deep links. `flutter analyze` clean, `flutter test`
  106/106 + 2 skipped (live checks, pass ×6 vs a local
  server). Known limits: fees NOT WIRED (Phase 5 stub);
  timetable/chat/inbox 403 for preset-only roles; APK/web
  builds BLOCKED; real-device verification UNVERIFIED.
- Phase 3 U5: WebSocket gateway — auth + per-action
  authorization, WS send through the communication service
  (persist-then-deliver + idempotency), reconnect replay
  from the DB with no duplicates, `delivered` transition,
  ephemeral typing/presence, bounded queues and rate limits.
  gorilla/websocket v1.5.1. Full suite 202/202 on the real
  test database; race clean. Known limits: poll-based relay
  (≤250 ms latency); one unreproduced `TestWSReadEventBroadcast`
  timeout flake (diagnostics added); `send`/`error` frames
  pending a contract revision.
- Phase 3 U6: notifications domain — inbox, unread counts,
  preferences (quiet hours, category opt-outs), templates
  (migration 0011 adds version), devices (register/rotate/
  revoke, token_hash only), delivery fan-out with bounded
  retries and dead-letter listing, FCM adapter interface +
  fake only. Added the `notifications.delivery.failed` and
  `notifications.device.invalidated` event schemas
  (DOMAIN_MAP reconciliation complete for Phase 3). Full
  suite 183/183 on the real test database. Known limits:
  device revoke does not block identity refresh tokens yet
  (needs an identity migration); dead-letter/unread-counts/
  template-management have no HTTP path yet; real-device
  push UNVERIFIED.
- Phase 3 U4: communication domain — conversations (7 types),
  membership, messages (replies/reactions/pins, edit/delete
  audit history, read states, unread counts, search),
  moderation/report/block, attachment metadata only with a
  fake signed-URL adapter, persist-then-deliver via outbox,
  idempotency replay, per-sender rate limit. Added the
  `communication.message.moderated` event schema. Full suite
  159/159 on the real test database. Known limit:
  `communication.conversation.read` is in no identity role
  preset yet (explicit assignment permission works).
- Phase 3 U7: Flutter app foundation — auth state machine,
  secure refresh storage, biometric re-entry, FCM/local
  notifications wiring, deep links, offline outbox.
  `flutter analyze` clean, `flutter test` 55/55. APK build
  BLOCKED (no Android SDK in sandbox); real-device
  verification UNVERIFIED.
- PostgreSQL re-provisioned a second time after a VM
  replacement (same documented procedure); full suite
  re-verified 141/141 on the real test database.

- Spec placed in Scratch-build/; Phase 0 docs (README, TRACK,
  ARCHITECTURE, DECISIONS, TESTING, CHANGELOG) written.
- Go 1.24.0 installed in the sandbox (`~/go-dist/go`).
- Go foundation scaffolded: server entrypoint, health endpoints,
  correlation/trace IDs, structured logging, tenant context,
  module registry, identity domain slice (in-memory, no database yet).
- Verified 2026-12-06: `gofmt` clean, `go vet` pass, `go test ./...`
  7/7 pass, live smoke on :18080 (health live 200, ready 503
  degraded without DB, tenant isolation, correlation IDs).
- Reference discovery landed 2026-12-06 (`e2c8f06`): `docs/reference/`
  with repository inventory, 82-row feature coverage matrix
  (Adopt 24 / Adapt 48 / Reject 10, modules A-M), and known legacy
  problems. No implementation copied; credential files recorded by
  existence only.
- Product scope, domain map, and threat model landed 2026-12-06
  (`65e8943`): 20 bounded contexts mapped acyclically, 18 role
  presets with a permissions matrix, 8 trust boundaries threat
  modelled, ADR-011 (session-issued tenant resolution), ADR-012
  (one canonical model per concept), ADR-013 (no placeholder
  success responses).
- Data platform landed 2026-12-06 (`9ad99a1`): real PostgreSQL
  16.15 provisioned locally, pgx v5.7.5 database layer with
  tenant-scoped helpers, Postgres outbox store, checksum migration
  runner + 0001 outbox migration. 21/21 tests pass against the
  real database, tenant isolation proven.
- Health wiring landed 2026-12-06 (`067c248`): /health/ready now
  performs a real database health check, migrations run at server
  startup with fail-fast, no-DB degraded behaviour preserved.
  24/24 tests pass with a real database, 19 pass / 5 skip without.
- Contracts landed 2026-12-06 (`1179f13`): contract-first OpenAPI
  3.1 (43 paths, 32 schemas) and 5 Phase 1 event schemas, with
  7 contract tests. ADR-014 canonicalises dotted event-type
  names with DOMAIN_MAP as the ownership authority.
- Identity + tenancy landed 2026-12-06 (`ff980ef`): all 12
  contract identity endpoints, Argon2id passwords, refresh
  rotation with family revocation, server-side permissions,
  cross-tenant isolation proven against a real PostgreSQL.
  46/46 tests pass with a real database. ADR-015 records the
  refresh-token cookie (contract gap). Phase 1 gate met.
- Phase 2 approved 2026-12-06. Pilot U1 landed (`cd5f1f4`):
  PostgreSQL 16.15 re-provisioned after a VM replacement
  (eight .debs, cluster 16/main, scratch_test recreated);
  full Phase 1 suite re-verified 46/46 against the real
  test database. Known flake: one parallel-migration race
  on schema_migrations, not reproduced on re-runs; U9 to
  investigate.
- Contracts Phase 2 landed 2026-12-06 (`319e0da`): OpenAPI
  0.2.0-phase2 (90 paths, 120 schemas, 81 Phase 2 operations)
  and 22 new event schemas. Phase 1 operations unchanged
  except the 7 stubs Phase 2 implements. 12 contract tests
  pass; full suite 51/51 on a fresh test database.
- Platform landed 2026-12-06 (`d08c20c`): one shared DB pool
  (identity no longer opens its own), bounded outbox relay
  worker with backoff and dead-lettering, RLS policies on all
  6 tables as defense-in-depth (inert for the owner role today;
  see docs/database/RLS.md). 54/54 tests pass with a real
  database, 32 pass / 22 skip without.
- Academics landed 2026-12-06 (`225df1c`): one structure model
  for schools and higher education, subjects, faculty
  assignments, rosters, tenant isolation (cross-tenant 404).
  Server wiring shares one identity service with academics.
  67/67 tests pass with a real database (sequential run;
  parallel runs flake on cross-package TRUNCATE, see TRACK.md).
- Institution, people, timetable + attendance, and assessment
  landed 2026-12-06 (`6e8a231`, `e1ad82a`, `1dbc489`,
  `9b66389`): tenants registry with FK from identity
  memberships, config + history, campuses, academic years,
  terms, holidays, bootstrap-admin doc (first admin via
  accepted invitation, no seed backdoor); students, guardians,
  consent, admissions (apply/review/decide/enroll); timetable
  slots with conflict detection, substitutions, attendance
  sessions/marking/corrections with approval and absence
  escalation; grading schemes, assessments on one marks model,
  moderation, approval, publication, corrections, report cards
  and transcripts. Integrated in `442b2b4`: all 8 modules wired
  in cmd/server on one shared identity service; role presets
  aligned with PRODUCT_SCOPE 4.3; test seeds create the tenants
  row the 0003 FK requires. 122/122 tests pass with a real
  database (fresh scratch_test_int, serial run), 56 pass /
  66 skip without. Live smoke: school E2E and college variant
  both pass end-to-end via curl; /health/ready 200 db ready.
- QA + gate verification landed 2026-12-06 (`d289a8f`): new
  tests/qa_gate_test.go (school E2E, college E2E,
  tenant-isolation across all 7 new domains, contract
  no-placeholder check) and a TESTING.md QA section. No
  defects found in product code. Parallel-run flake FIXED in
  test helpers only: per-package schema isolation plus a
  migrate retry for the public-schema packages; default
  parallel `go test ./...` now green (6/6 by U9, 3/3
  re-verified by the coordinator on a fresh database).
  126/126 tests pass with a real database (serial run), 56
  pass / 70 skip without. Live smoke: 52/52 curl checks pass.
