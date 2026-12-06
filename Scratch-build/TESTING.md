# TESTING

## Commands

```sh
export PATH="$HOME/go-dist/go/bin:$PATH"
go test ./...            # unit + handler tests (in-memory fakes for now)
go test -race ./...      # race detector on relevant packages
go vet ./...
gofmt -l .
```

## Layers

- Unit: domain rules, validation, error envelopes, ID/correlation handling.
- Handler: `httptest`, auth + tenant scoping on every endpoint.
- Repository: against a real test PostgreSQL instance (blocked until
  the data-platform agent provisions one — see TRACK.md).
- Contract: OpenAPI + event-schema tests; consumers build against
  contracts, not implementation.
- Tenant isolation: cross-tenant read/write/export/job/cache/WebSocket
  denial tests for every data-access path.
- Idempotency / retry / outbox failure-recovery tests.
- System scenarios: parent with two children in different classes,
  teacher across sections, campus transfer, elective change, warden
  over two blocks, overnight leave not returned, revoked device,
  duplicate payment/message retry, outbox worker restart mid-flight,
  pool exhaustion, report during peak attendance, limited-permission
  attachment download, role change with old session alive.

## Database tests

Repository tests live in `internal/platform/database/` and run
against a real test PostgreSQL (16.15, local, see
`docs/database/POSTGRES_SETUP.md`). They need
`TEST_DATABASE_URL` set to a disposable database:

```sh
export TEST_DATABASE_URL='postgres://scratch_test:scratch-test-only@127.0.0.1:5432/scratch_test'
go test -count=1 ./internal/platform/database/
```

Without `TEST_DATABASE_URL` the database tests skip with a
`BLOCKED` message. A skip is not a pass: do not report the
tenant-isolation or migration tests as passing unless they ran
against the real database. Never substitute an in-memory fake
for PostgreSQL in these tests.

## Definition of done

Acceptance criteria met; tests added and passing; security and tenant
boundaries checked; formatting/lint/static checks pass; build
succeeds; TRACK.md + CHANGELOG.md updated; no hidden regression;
evidence recorded in the handoff. Never claim PASS without the
command output. Headless verification proves correctness, never feel.
Real-device push/biometric work is UNVERIFIED until run on hardware.

## Phase 2 QA gate (U9, 2026-12-06)

Owner: U9 (QA + gate verification). Worktree branch `qa-gate`.
Fresh test database `scratch_test_u9` (role `scratch_test`); the
shared `scratch_test` database was never used. DSN taken from
`docs/database/POSTGRES_SETUP.md` line 99 with only the database
name swapped to `scratch_test_u9` (two plain `sed` substitutions;
the grouped-alternation form silently never matches). Live smoke
ran on port 18086 against the built binary.

### New tests: `tests/qa_gate_test.go`

Full 8-module registry wired exactly as `cmd/server/main.go`
(one shared identity service, one pool) behind the real
`httpserver` shell, real PostgreSQL, HTTP-level via `httptest`.

- `TestSchoolEndToEnd`: year -> term -> grade structure -> subject
  -> application -> review -> decide -> enroll -> roster -> slot
  -> session -> mark present -> scheme -> exam -> marks 78 ->
  moderate -> approve -> publish -> report card. Asserts marks 78,
  grade B, overall 78, overall grade B.
- `TestCollegeEndToEnd`: programme -> 4-credit course -> internal
  assessment weightage 40 -> marks 85 -> moderate -> approve ->
  publish -> transcript. Asserts credits 4 and weightage 40 survive
  to the published read, transcript grade B.
- `TestTenantIsolationAllDomains`: one read and one write per new
  domain (institution, students, admissions, academics, timetable,
  attendance, assessment). Cross-tenant read/write is 404, never
  403 or 200; unauthenticated is 401 `identity.unauthenticated`;
  wrong-permission is 403 `identity.forbidden`. Also asserts the
  still-open U5 item: duplicate faculty assignment POST is 409
  `academics.assignment_exists`, which the contract does not list.
- `TestContractNoPlaceholder`: unknown path 404, wrong method 405,
  `/api/v1/modules` lists all 8 modules, every domain list endpoint
  unauthenticated is 401, never an empty-list success.

Notes found while writing the tests (not defects):

- Attendance session creation requires
  `academics.timetable.manage`, not just `attendance.mark`
  (the attendance domain's own tests grant the same four
  permissions explicitly to a marking teacher).
- Roster POST returns 201, not 200.
- `GET /api/v1/assessment/report-cards` always returns a one-card
  shell, even for a student with no marks in the caller's tenant.
  Cross-tenant isolation holds: the shell is empty (no assessments,
  no overall percentage), so no tenant-A data leaks; it is a 200
  empty shell rather than a 404, consistent with the documented
  transcript behaviour for unknown students (empty, not 404).
- `GET /api/v1/modules` and the health endpoints live in the
  `httpserver` shell, not in any module's `Routes`; a test env that
  mounts only the registry mux will 404 on them.

### Live-server E2E (built binary, port 18086, real DB)

52 curl checks passed: school flow end to end (report card marks
78 grade B) and college flow (credits 4, weightage 40, published),
plus unauthenticated 401s, unknown path 404, wrong method 405,
cross-tenant student read 404, modules list includes all 8.
Admin seeded only through the documented bootstrap path
(`BOOTSTRAP_ADMIN.md`: `CreateUser` + `CreateMembership`) via a
temporary seeding program that was deleted after the run and never
committed.

### Contract conformance spot-check (OpenAPI 0.2.0-phase2, 90 paths)

Every Phase 2 module route in the contract is live with the same
method and path, and no live route is missing from the contract
(static comparison of `api/openapi/openapi.json` against
`internal/domains/*/module.go` + `httpserver/server.go`).
The 12 contract paths with no live route are future-domain paths
(analytics, audit, communication, facilities, finance, hostel,
hr, library, notifications, support, transport, websocket): they
correctly 404 on the live server rather than returning a
placeholder success. The health and `/api/v1/modules` paths are
live but registered without a method pattern, so a method-based
comparison lists them separately; they were verified live.

### RLS verification

26 RLS policies exist on 26 tables in the test database
(`pg_policies`, migrations 0003-0008), keyed on
`app.current_tenant_id`. The app connects as table owner and never
sets that variable, so RLS is inert for the app connection today,
as documented; enforcement is the service-level tenant scoping
proven by the isolation tests above.

### Parallel-run flake: reproduced, root-caused, FIXED

Reproduced 3/3 default parallel `go test ./...` runs with DSN
before the fix (academics, admissions, attendance, identity
packages failing; assessment, which already used a dedicated
schema, passing every time). Root cause, confirmed: packages
share one database and one public schema; several packages
`TRUNCATE` the shared identity tables (`users`, `sessions`,
`outbox_events`) at every test setup, deleting other packages'
seeded users and outbox rows mid-test, and concurrent migrators
race on `CREATE TABLE` / `schema_migrations` primary-key inserts
(the migrator takes no lock). Timetable and attendance never
truncate at all, so they were pure victims of other packages'
truncates.

Fix (test helpers only, no production code touched): per-package
schema isolation, following the assessment package's precedent.
Each domain package's `testDB` now creates `<package>_test` and
connects with `search_path=<package>_test`; migrations, seeds,
truncates, and outbox rows live in that schema, and unqualified
table names resolve through the pool's `search_path`. The two
packages that must test the public schema itself (`database`,
`httpserver`) keep it and gained the same 5-attempt migrate retry
the admissions package already used, closing the residual
migrator race between them. Files changed:
`internal/domains/*/*_db_test.go` (7 packages),
`internal/platform/database/repository_test.go`,
`internal/platform/httpserver/server_test.go`,
`tests/qa_gate_test.go` (own `qa_gate_test` schema).

Evidence after the fix: default parallel `go test ./...` green
3/3 before the retry addition and 3/3 after it (6/6 total);
serial `-p 1` 126 pass / 0 fail / 0 skip. Plain `go test ./...`
is now safe to run; `-p 1` remains a valid fallback.

### Gate counts (fresh DB `scratch_test_u9`)

- `gofmt -l .`: clean. `go vet ./...`: pass.
- Without `TEST_DATABASE_URL`: 56 pass / 70 skip / 0 fail
  (66 skips before U9's 4 new tests).
- With `TEST_DATABASE_URL`, serial `-p 1`: 126 pass / 0 fail /
  0 skip (122 pre-existing + 4 new QA tests).
- With `TEST_DATABASE_URL`, default parallel: 6/6 runs green
  (3 before the public-schema migrate retry, 3 after).
- Live smoke port 18086: `/health/ready` 200 `db: ready`, all 8
  modules; school + college E2E 52/52 curl checks pass.

### QA defects found

None in product code. Open items carried forward (not new):
U5 proposal (a) 409 `academics.assignment_exists` unlisted in the
contract; report-card empty shell instead of 404 for unknown /
cross-tenant students; 12 future-domain OpenAPI paths with no live
route (correctly 404); RLS inert for the app connection.
