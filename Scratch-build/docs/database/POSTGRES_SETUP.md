# PostgreSQL setup (test instance)

## Status

A real PostgreSQL 16.15 runs locally in this sandbox and the
repository tests pass against it. This document records exactly
how it was provisioned, because the sandbox started with no
`psql`, no Docker, and no PostgreSQL.

**Re-provisioned 2026-12-06 after a VM replacement.** The
replacement wiped the installed packages, the cluster data in
`/var/lib/postgresql/16/main`, and the `scratch_test` role and
database (test data only, nothing real lost). The eight `.deb`
files at `~/pgsql-binaries/debs/` survived, as did Go at
`~/go-dist/go`. Re-ran `dpkg -i` on the eight files in the order
listed below, `pg_ctlcluster 16 main start`, recreated the role
and database with the commands above, and re-verified the full
suite: `go test -count=1 ./...` with `TEST_DATABASE_URL` set
gives 46 pass, 0 fail, 0 skip. Deviation from the documented
procedure: none in the install itself; the brief's paths were
written as `~/workspace/pgsql-binaries/` and
`~/workspace/go-dist/`, but the actual locations are
`~/pgsql-binaries/` and `~/go-dist/` directly under home.
`psql` prompts for the role password interactively, so supply
it via `PGPASSWORD` or stdin when scripting the proof query.

**Re-provisioned again 2026-12-06 after a second VM
replacement.** The replacement again wiped the installed
packages, the cluster data in `/var/lib/postgresql/16/main`,
and the `scratch_test` role and database (test data only,
nothing real lost). The eight `.deb` files at
`~/pgsql-binaries/debs/` survived, as did Go 1.24.0 at
`~/go-dist/go`. Re-ran `dpkg -i` on the eight files in the
order listed below, `pg_ctlcluster 16 main start`, recreated
the role and database with the commands above, and re-verified
the full suite from main at `97646f4` (Phase 3 U7 merged):
`go test -count=1 -p 1 -v ./...` with `TEST_DATABASE_URL` set
gives 141 pass, 0 fail, 0 skip; without `TEST_DATABASE_URL`
it gives 64 pass, 0 fail, 77 skip (the 77 database tests skip
`BLOCKED`, never counted as passing). `gofmt -l .` clean,
`go vet ./...` pass. Deviation from the documented procedure:
none.

**Re-provisioned again 2026-12-06 after a third VM
replacement (~13:33 IST).** The replacement again wiped the
installed packages, the cluster data in
`/var/lib/postgresql/16/main`, and the `scratch_test` role and
database (test data only, nothing real lost). The eight `.deb`
files at `~/pgsql-binaries/debs/` survived, as did Go 1.24.0
at `~/go-dist/go` and the Flutter SDK at `~/flutter-sdk`.
Re-ran `dpkg -i` on the eight files in the order listed below,
`pg_ctlcluster 16 main start`, recreated the role and database
with the commands above, and re-verified the full suite from
main at `36735ee`: `go test -count=1 -p 1 -v ./...` with
`TEST_DATABASE_URL` set gives **202 pass, 0 fail, 0 skip** —
the pre-replacement baseline at `38c608f` is fully restored;
without `TEST_DATABASE_URL` it gives 91 pass, 0 fail, 111
skip (the 111 database tests skip `BLOCKED`, never counted as
passing). `gofmt -l .` clean, `go vet ./...` pass. Deviation
from the documented procedure: none.

**Re-provisioned again 2026-12-06 after a fifth VM
replacement (~14:06 IST, uptime 1 min).** The replacement
again wiped the installed packages, the cluster data in
`/var/lib/postgresql/16/main`, and the `scratch_test` role and
all test databases (test data only, nothing real lost). The
eight `.deb` files at `~/pgsql-binaries/debs/` survived, as
did Go 1.24.0 at `~/go-dist/go` and the Flutter SDK at
`~/flutter-sdk`. The re-provision happened mid-task inside
the Phase 4 U8 Flutter worker (its scope was apps/mobile
only, so it did not edit this file): it re-ran `dpkg -i` on
the eight files in the order listed below, `pg_ctlcluster 16
main start`, recreated the role and database with the
commands above plus the worker's `scratch_test_p4u8` and
`scratch_test_p4u8live` databases, and re-ran the Go suite:
`go test -count=1 -p 1 -v ./...` with `TEST_DATABASE_URL`
set gives **278 pass, 0 fail, 0 skip** — the Phase 4
baseline fully restored (the first verbose re-run failed
with 170 failures only because the database was gone at
that moment). `gofmt -l .` clean, `go vet ./...` pass.
Deviation from the documented procedure: none. The
coordinator recorded this paragraph after the merge; the
worker's own re-verification stands.

**Re-provisioned again 2026-12-06 after a fourth VM
replacement (~17:33 IST, uptime 8 min).** The replacement again
wiped the installed packages, the cluster data in
`/var/lib/postgresql/16/main`, and the `scratch_test` role and
database (test data only, nothing real lost). The eight `.deb`
files at `~/pgsql-binaries/debs/` survived, as did Go 1.24.0
at `~/go-dist/go` and the Flutter SDK at `~/flutter-sdk`.
Re-ran `dpkg -i` on the eight files in the order listed below,
`pg_ctlcluster 16 main start`, recreated the role and database
with the commands above, and re-verified the full suite from
main at `b15056f`: `go test -count=1 -p 1 -v ./...` with
`TEST_DATABASE_URL` set gives **209 pass, 0 fail, 0 skip**;
without `TEST_DATABASE_URL` it gives 91 pass, 0 fail, 118
skip (the 118 database tests skip `BLOCKED`, never counted as
passing). `gofmt -l .` clean, `go vet ./...` pass.
`flutter analyze` in `apps/mobile` gives no issues;
`flutter test` gives 106 pass, 2 skipped, 0 fail. Deviation
from the documented procedure: none.

**Re-provisioned again 2026-12-07 after a sixth VM
replacement (~10:36 IST, uptime 43 min).** The replacement
again wiped the installed packages, the cluster data in
`/var/lib/postgresql/16/main`, and the `scratch_test` role and
database (test data only, nothing real lost). The eight `.deb`
files at `~/pgsql-binaries/debs/` survived, as did Go 1.24.0
at `~/go-dist/go` and the Flutter SDK at `~/flutter-sdk`.
Re-ran `dpkg -i` on the eight files in the order listed below,
`pg_ctlcluster 16 main start`, recreated the role and database
with the commands above, and re-verified the full Phase 4
baseline from main at `a9150b9` in worktree
`~/workspace/work-scratch-pg6` (branch `pg-reprovision6`):
`go test -count=1 -p 1 -v ./...` with `TEST_DATABASE_URL` set
gives **286 pass, 0 fail, 0 skip**, confirmed by a second
consecutive green run (17 packages ok, 0 fail); without
`TEST_DATABASE_URL` it gives 108 pass, 0 fail, 178 skip (the
178 database tests skip `BLOCKED`, never counted as passing).
`gofmt -l .` clean, `go vet ./...` pass. `flutter analyze` in
`apps/mobile` gives no issues; `flutter test` gives **130
pass, 4 skipped, 0 fail**. Deviation from the documented
procedure: none.

**Re-provisioned again 2026-12-07 after a seventh VM
replacement (uptime ~15 min).** The replacement again wiped
the installed packages, the cluster data in
`/var/lib/postgresql/16/main`, and the `scratch_test` role and
all test databases (test data only, nothing real lost). The
eight `.deb` files at `~/pgsql-binaries/debs/` survived, as
did Go 1.24.0 at `~/go-dist/go` and the Flutter SDK at
`~/flutter-sdk`. The re-provision happened mid-task inside
the Phase 5 U3 data-platform worker (its scope was migrations
only, so it did not edit this file): it re-ran `dpkg -i` on
the eight files in the order listed below, `pg_ctlcluster 16
main start`, recreated the role and database with the
commands above, and re-ran the full suite on its fresh
database `scratch_test_p5u3`: `go test -count=1 -p 1 -v ./...`
with `TEST_DATABASE_URL` set gives **306 pass, 1 fail,
0 skip** — the single failure was the stale
`TestPhase4LibraryFineInvoiceStaysNull` no-finance-table
assertion, retired by the coordinator in `f3b4961`, after
which the suite is **307 pass, 0 fail, 0 skip** on a fresh
database. Deviation from the documented procedure: none.
The coordinator recorded this paragraph after the merge; the
worker's own re-verification stands.

**Re-provisioned again 2026-12-07 after a tenth VM
replacement (~20:31 IST, uptime ~1h14m).** The replacement again
wiped the installed packages, the cluster data in
`/var/lib/postgresql/16/main`, and the `scratch_test` role and
database (test data only, nothing real lost). The eight `.deb`
files at `~/pgsql-binaries/debs/` survived, as did Go 1.24.0 at
`~/go-dist/go` and the Flutter SDK at `~/flutter-sdk`. Re-ran
`dpkg -i` on the eight files in the order listed below,
`pg_ctlcluster 16 main start`, recreated the role and database
with the commands above, and re-verified the full Phase 5
baseline from main at `48eb87a` in worktree
`~/workspace/work-scratch-pg10` (branch `pg-reprovision10`):
`go test -count=1 -p 1 -v ./...` with `TEST_DATABASE_URL` set
gives **364 pass, 0 fail, 0 skip** under `TZ=Asia/Kolkata` and
again **364 pass, 0 fail, 0 skip** under `TZ=UTC` (20 packages
ok in each run). `flutter analyze` in `apps/mobile` gives no
issues; `flutter test` gives **149 pass, 4 skipped, 0 fail**.
`flutter analyze` in `apps/ui-explorations` gives no issues;
`flutter test` gives **121 pass, 0 skipped, 0 fail**. The
known `TestWSReadEventBroadcast` flake did not appear in
either Go run. Deviation from the documented procedure: none.

**Re-provisioned again 2026-12-08 after an eleventh VM
replacement (~10:29 IST, uptime ~1h).** The replacement again
wiped the installed packages, the cluster data in
`/var/lib/postgresql/16/main`, and the `scratch_test` role and
database (test data only, nothing real lost). The eight `.deb`
files at `~/pgsql-binaries/debs/` survived, as did Go 1.24.0 at
`~/go-dist/go` and the Flutter SDK at `~/flutter-sdk`. Re-ran
`dpkg -i` on the eight files in the order listed below,
`pg_ctlcluster 16 main start`, recreated the role and database
with the commands above, and re-verified the full Phase 6 part 2
baseline from main at `e573e87` in worktree
`~/workspace/work-scratch-pg11` (branch `pg-reprovision11`):
`go test -count=1 -p 1 -v ./...` with `TEST_DATABASE_URL` set
gives **364 pass, 0 fail, 0 skip** under `TZ=Asia/Kolkata` and
again **364 pass, 0 fail, 0 skip** under `TZ=UTC` (20 packages
ok in each run); without `TEST_DATABASE_URL` it gives 141 pass,
0 fail, 223 skip (the 223 database tests skip `BLOCKED`, never
counted as passing). `gofmt -l .` clean, `go vet ./...` pass.
`flutter analyze` in `apps/mobile` gives no issues;
`flutter test` gives **250 pass, 5 skipped, 0 fail**.
`flutter analyze` in `apps/ui-explorations` gives no issues;
`flutter test` gives **121 pass, 0 skipped, 0 fail**. Web
`npm run build` green (849.84 kB JS, chunk-size warning as
before). The known `TestWSReadEventBroadcast` flake did not
appear in either Go run. **Playwright did NOT restore its
baseline: 45 passed, 7 failed, 1 skipped (4.2m) against the
expected 52 passed, 1 skipped.** All 7 failures assert URLs
containing the hard-coded `SEEDED_STUDENT_ID` /
`SEEDED_INVOICE_ID` in `apps/web/tests/helpers.ts` from the
wiped `scratch_web`; the fresh seed created a new student and
new invoice ids, and the app navigates to the correct new ids
(e.g. attendance `?student_id=a92cc836-...` instead of the
stale `5f3f9c96-...`). This is the U7-recorded finding that the
seed helpers must be updated after a re-seed; no code was
changed in this task, so the 7 stay failing here. The first
Playwright run was 42 passed / 10 failed / 1 skipped; the
other 3 failures were seed-reconstruction gaps fixed in the
`scratch_web` data only (admin given one explicit 93-permission
grant covering every domain incl. `hostel.*` / `library.*` /
`transport.*` / `facilities.*`, which no preset grants, and
display names restored incl. `Smoke Parent`), after which the
run is 45 / 7 / 1. Live smoke on the built binary from the
module root (`/health/ready` 200, db ready, 18 modules;
unauthenticated `/api/v1/finance/invoices` 401,
unauthenticated `/api/v1/ws` 401) passes. Deviation from the
documented procedure: `scratch_web` also had to be rebuilt
from scratch (role `web_smoke` + database + the six smoke
users + seed data via `seed-smoke-data.mjs`); the throwaway
seeder (`cmd/seed-smoke-tmp`) was deleted after the run and
is not committed.

**Re-provisioned again 2026-12-08 after a twelfth VM
replacement (~11:41 IST, uptime 3 min — it landed minutes
after the fix-up U2 worker finished).** The replacement again
wiped the installed packages, the cluster data in
`/var/lib/postgresql/16/main`, and every test database (test
data only, nothing real lost). The eight `.deb` files at
`~/pgsql-binaries/debs/` survived, as did Go 1.24.0 at
`~/go-dist/go` and the Flutter SDK at `~/flutter-sdk`. The
coordinator re-provisioned directly (no worker): re-ran
`dpkg -i` on the eight files in the order listed below,
`pg_ctlcluster 16 main start`, recreated the `scratch_test`
role and database plus a fresh `scratch_verify` database, and
re-verified the full fix-up baseline from main at `0d191a5`:
`go test -count=1 -p 1 -v ./...` with `TEST_DATABASE_URL` set
gives **368 pass, 0 fail, 0 skip** under `TZ=Asia/Kolkata` and
again **368 pass, 0 fail, 0 skip** under `TZ=UTC`; without
`TEST_DATABASE_URL` it gives 141 pass, 0 fail, 227 skip (the
+4 skips are U2's 4 new DB tests skipping correctly).
`gofmt -l .` clean, `go vet ./...` pass. `flutter analyze`
in `apps/mobile` gives no issues; `flutter test` gives **259
pass, 4 skipped, 0 fail**. `flutter analyze` in
`apps/ui-explorations` gives no issues; `flutter test` gives
**121 pass, 0 skipped, 0 fail**. Web `npm run build` green.
The known `TestWSReadEventBroadcast` flake did not appear in
either Go run. `scratch_web` also had to be rebuilt again
(role `web_smoke` + database + the six smoke users via a
throwaway `cmd/seed-web-tmp` seeder using the repo's own
`identity.CreateUser` / `CreateMembership` calls, deleted
after the run; admin carries one explicit 94-permission grant
— the union of the `perm*` constants and the `rolePermissions`
map, one more than U1's 93 because the set grew; parent user
id swapped to the value `seed-smoke-data.mjs` hard-codes,
`15d49bc6-b499-4f64-ac5c-a2fb320e9675`, before its membership
existed). Seed data recreated student SMK-0001
(`0136bb41-...`) with invoices INV-000001 (`35d9a21e-...`)
and INV-000002 (`43330e85-...`); `helpers.ts` updated to the
new ids (same 2-line change as U1b). Full Playwright after
the rebuild: **58 passed, 0 skipped**. Note for the next
re-provision: the `web_smoke` role password is reset each
time (test-only value, not recorded in the repo); reset it
with `ALTER ROLE web_smoke LOGIN PASSWORD '...'` and use the
new value in the `DATABASE_URL` for the `:8080` backend.
Deviation from the documented procedure: none in the install
itself.

**Re-provisioned again 2026-12-08 after a thirteenth VM
replacement (~15:52 IST, uptime ~17 min).** The replacement again
wiped the installed packages, the cluster data in
`/var/lib/postgresql/16/main`, and every test database (test
data only, nothing real lost). The eight `.deb` files at
`~/pgsql-binaries/debs/` survived, as did Go 1.24.0 at
`~/go-dist/go` and the Flutter SDK at `~/flutter-sdk`. The
gate10-U1 pilot re-provisioned in worktree
`~/workspace/work-scratch-pg13` (branch `pg-reprovision13`,
base local main `acd775a`, remote main `93513871`): re-ran
`dpkg -i` on the eight files in the order listed below,
`pg_ctlcluster 16 main start`, recreated the `scratch_test`
role and database plus a fresh `scratch_verify` database, and
re-verified the full fix-up baseline:
`go test -count=1 -p 1 -v ./...` with `TEST_DATABASE_URL` set
gives **368 pass, 0 fail, 0 skip** under `TZ=Asia/Kolkata`;
under `TZ=UTC` the first run gave 367 pass / 1 fail
(`TestPhase3TenantIsolationAllPaths`, `timed out waiting for
matching event` at `qa_gate_phase3_test.go:998`, the same
event-wait timing flake the fix-up recorded on that test),
which passed in isolation (2.77s) and the full UTC re-run
gives **368 pass, 0 fail, 0 skip**; without
`TEST_DATABASE_URL` it gives 141 pass, 0 fail, 227 skip (the
227 database tests skip `BLOCKED`, never counted as
passing). `gofmt -l .` clean, `go vet ./...` pass.
`flutter analyze` in `apps/mobile` gives no issues;
`flutter test` gives **259 pass, 4 skipped, 0 fail**.
`flutter analyze` in `apps/ui-explorations` gives no issues;
`flutter test` gives **121 pass, 0 skipped, 0 fail**. Web
`npm run build` green (853.23 kB JS, chunk-size warning as
before; the worktree had no `node_modules`, so it symlinked
the main checkout copy as U1b did, no installs). The known
`TestWSReadEventBroadcast` flake did not appear in any Go
run. `scratch_web` also had to be rebuilt again (role
`web_smoke` + database + the six smoke users via a throwaway
`cmd/seed-web-tmp` seeder using the repo's own
`identity.CreateUser` / `CreateMembership` calls, deleted
after the run; admin carries one explicit 94-permission grant
— the union of the `perm*` constants and the
`rolePermissions` map plus the inline
`platform.tenant.create`, recomputed from the code at
re-provision time; parent user id pinned to the value
`seed-smoke-data.mjs` hard-codes,
`15d49bc6-b499-4f64-ac5c-a2fb320e9675`, before its membership
existed; display names restored incl. `Smoke Parent`).
Seed data recreated student SMK-0001
(`023008a1-...`) with invoices INV-000001 (`fb141a50-...`)
and INV-000002 (`697816eb-...`); `helpers.ts` updated to the
new ids (same 2-line change as U1b). Full Playwright after
the rebuild: **58 passed, 0 skipped** (headless shell 1248).
Live smoke on the built binary from the module root
(`/health/ready` 200, db ready, 18 modules; unauthenticated
`/api/v1/finance/invoices` 401, unauthenticated `/api/v1/ws`
401) passes; the server was stopped afterwards. Note for the
next re-provision: the `web_smoke` role password is reset each
time (test-only value, not recorded in the repo); reset it
with `ALTER ROLE web_smoke LOGIN PASSWORD '...'` and use the
new value in the `DATABASE_URL` for the `:8080` backend.
Deviation from the documented procedure: the `psql -v`
variable form `PASSWORD :'pw'` did not interpolate inside
the `su postgres -c` quoting and errored, so the role was
created from a mode-600 temp SQL file owned by postgres and
deleted right after; nothing else.

**Re-provisioned again 2026-12-08 after a fourteenth VM
replacement (~12:04 IST, uptime 3 min — it landed mid-task
inside the gate-10 U3c worker).** The replacement again wiped
the installed packages, the cluster data in
`/var/lib/postgresql/16/main`, and every test database (test
data only, nothing real lost). The eight `.deb` files at
`~/pgsql-binaries/debs/` survived, as did Go 1.24.0 at
`~/go-dist/go` and the Flutter SDK at `~/flutter-sdk`. The
U3c worker re-provisioned from inside its worktree:
re-installed the debs, `pg_ctlcluster 16 main start`,
recreated the `scratch_test` role and database, a fresh
`scratch_verify` database, the `web_smoke` role and
`scratch_web`, and rebuilt the six smoke users via a
throwaway `cmd/seed-web-tmp` seeder (deleted after the run;
admin carries one explicit grant — the union of all 89
contract `x-required-permission` values plus one assignment
per preset role name, a superset of the 13th-round
94-permission grant; every test exercises only contract
permissions, so behaviour is identical). The fresh seed
created new student/invoice ids, so the worker renamed them
back to the 13th-round values with trigger-disabled updates
in one transaction (student SMK-0001
`023008a1-be3c-fa25-bb84-6b49d4a101f3`, INV-000001
`fb141a50-2191-47d7-b427-3ab2597ad5d2`; zero orphans verified),
so `helpers.ts` needed no change; INV-000002 kept its fresh
id `bf84cca3-3a89-4a6a-b931-3da8e1f52aee` (no test references
it). `scratch_web` now holds exactly 2 attendance sessions
(1 scheduled, 1 closed — the U3 heatmap seed). Full
Playwright after the rebuild: **58 passed, 0 skipped**;
Go **374 pass, 0 fail, 0 skip** under `TZ=Asia/Kolkata`.
Deviation from the documented procedure: the worker set the
`web_smoke` role password to the documented test-only user
password value already recorded in `apps/web/tests/README.md`
and `helpers.ts`, instead of a fresh value — local test data
only, but the next re-provision/verification must reset it
again with `ALTER ROLE web_smoke LOGIN PASSWORD '...'` and
use the new value in the `DATABASE_URL` for the `:8080`
backend, per the standing note above.

**Re-provisioned again 2026-12-08 after a fifteenth VM
replacement (~19:32 IST, uptime 1 min at 19:33 — it landed
mid-task inside the gate-10 coordinator's full Playwright run,
killing it with SIGTERM at ~16.6 min).** The replacement again
wiped the installed packages, the cluster data in
`/var/lib/postgresql/16/main`, and every test database (test
data only, nothing real lost). The eight `.deb` files at
`~/pgsql-binaries/debs/` survived, as did Go 1.24.0 at
`~/go-dist/go` and the Flutter SDK at `~/flutter-sdk`, and all
workspace files (the U4c branch had landed cleanly before the
replacement). The gate10-U5a worker re-provisioned in worktree
`~/workspace/work-scratch-pg15` (branch `pg-reprovision15`,
base local main `9c54b88`, remote main
`b23c694da74d27e87c7151bb8c0805e76ef56844`): re-ran `dpkg -i`
on the eight files in the order listed below,
`pg_ctlcluster 16 main start`, recreated the `scratch_test`
role and database plus a fresh `scratch_verify` database, and
re-verified the full gate-10 baseline:
`go test -count=1 -p 1 -v ./...` with `TEST_DATABASE_URL` set
gives **374 pass, 0 fail, 0 skip** under `TZ=Asia/Kolkata`
and again **374 pass, 0 fail, 0 skip** under `TZ=UTC` (20
packages ok in each run); without `TEST_DATABASE_URL` it gives
141 pass, 0 fail, 233 skip (the 233 database tests skip
`BLOCKED`, never counted as passing). `gofmt -l .` clean,
`go vet ./...` pass. The known `TestWSReadEventBroadcast`
flake did not appear in either Go run. `flutter analyze` in
`apps/mobile` gives no issues; `flutter test` gives **389
pass, 4 skipped, 0 fail**. `flutter analyze` in
`apps/ui-explorations` gives no issues; `flutter test` gives
**121 pass, 0 skipped, 0 fail**. Web `npm run build` green
(1.54s, chunk-size warning as before; the worktree had no
`node_modules`, so it symlinked the main checkout copy, no
installs). `scratch_web` also had to be rebuilt again (role
`web_smoke` with a fresh password — run-time use only, not
recorded in the repo — + database + the six smoke users via a
throwaway `cmd/seed-web-tmp` seeder using the repo's own
`identity.CreateUser` / `CreateMembership` calls, deleted
after the run; admin carries one explicit 95-permission grant
— the union of the `perm*` constants and the
`rolePermissions` map plus the inline
`platform.tenant.create`, recomputed from the code at
re-provision time, one more than the 13th round's 94 because
the set grew; parent user id pinned to the value
`seed-smoke-data.mjs` hard-codes,
`15d49bc6-b499-4f64-ac5c-a2fb320e9675`, before its membership
existed; display names restored incl. `Smoke Parent`). The
fresh seed created new student/invoice ids, so the worker
renamed them back to the 13th-round values with
trigger-disabled updates in one transaction (student SMK-0001
`023008a1-be3c-fa25-bb84-6b49d4a101f3`, INV-000001
`fb141a50-2191-47d7-b427-3ab2597ad5d2`; zero orphans verified
across all 42 referencing-column checks), so `helpers.ts`
needed no change; INV-000002 kept its fresh id
`9236af77-dd94-4500-8081-b1ac0e17e808` (no test references
it). `scratch_web` now holds exactly 2 attendance sessions
(2026-12-07 09:00 closed, 2026-12-06 09:00 scheduled — the U3
heatmap seed). Full Playwright after the rebuild: **93
passed, 0 failed** (19.0m — 58 pre-existing + 35 in
`screen-states.spec.ts`). Live smoke on the built binary from
the module root (`/health/ready` 200, db ready, 18 modules;
unauthenticated `/api/v1/finance/invoices` 401,
unauthenticated `/api/v1/ws` 401; authenticated admin login
reads student SMK-0001 Asha Smoke and invoice INV-000001
issued) passes; the server was stopped afterwards. Note for
the next re-provision: the `web_smoke` role password is reset
each time (test-only value, not recorded in the repo); reset
it with `ALTER ROLE web_smoke LOGIN PASSWORD '...'` and use
the new value in the `DATABASE_URL` for the `:8080` backend.
Deviation from the documented procedure: the rename temp SQL
files were first created mode 660 under this shell's umask
0007, so the postgres user could not read them and the first
rename run silently did nothing (old ids still in place);
`chmod 644` and a re-run applied all 44 updates — verify the
new ids are actually in the tables after any rename run, and
prefer creating such temp files mode 644 (they hold test-only
UUIDs, no secrets).

## What was tried

1. `apt-get update` — started, then made almost no progress in
   over 8 minutes: index files trickled into
   `/var/lib/apt/lists/partial/` from `azure.archive.ubuntu.com`
   through the egress proxy, but the run never completed. It was
   killed once the direct `.deb` path below succeeded. Exact
   symptom: `apt-get update` alive (PID 24049), CPU near zero,
   `/var/lib/apt/lists/` still containing only `auxfiles`, `lock`,
   and `partial` after 8 minutes.
2. Docker — absent. No `docker` or `podman` binary, so no
   container path exists in this sandbox.
3. EDB binary tarball — `curl` to
   `https://get.enterprisedb.com/postgresql/postgresql-16.4-1-linux-x64-binaries.tar.gz`
   returned HTTP 403 `AccessDenied` (111-byte XML error body).
   Dead end.
4. Direct `.deb` download — worked. The Ubuntu archive is
   reachable through the proxy with plain `curl`, so the needed
   packages were fetched individually from
   `http://azure.archive.ubuntu.com/ubuntu/` and installed with
   `dpkg -i`. Dependency closure was resolved by reading the
   `Packages.gz` indexes and checking `dpkg-query` for what was
   already installed. Only five packages were missing.

## Installed packages

PostgreSQL 16.15 (`16.15-0ubuntu0.24.04.1`, Ubuntu 24.04 noble),
from these `.deb` files (kept at `~/pgsql-binaries/debs/`):

- `libpq5_16.15-0ubuntu0.24.04.1_amd64.deb`
- `libllvm17t64_17.0.6-9ubuntu1_amd64.deb`
- `libjson-perl_4.10000-1_all.deb`
- `ssl-cert_1.1.2ubuntu1_all.deb`
- `postgresql-client-common_257build1.1_all.deb`
- `postgresql-client-16_16.15-0ubuntu0.24.04.1_amd64.deb`
- `postgresql-common_257build1.1_all.deb`
- `postgresql-16_16.15-0ubuntu0.24.04.1_amd64.deb`

Install order was the list above, then `postgresql-16`. The
package created cluster `16/main` on port 5432, but the service
did not auto-start (`policy-rc.d denied execution of start`, as
expected in this container). It was started with:

```sh
pg_ctlcluster 16 main start
pg_isready -h 127.0.0.1 -p 5432
# 127.0.0.1:5432 - accepting connections
```

## Proof

```text
$ psql -U scratch_test -h 127.0.0.1 -d scratch_test -c 'select version();'
 PostgreSQL 16.15 (Ubuntu 16.15-0ubuntu0.24.04.1) on x86_64-pc-linux-gnu,
 compiled by gcc (Ubuntu 13.3.0-6ubuntu2~24.04.1) 13.3.0, 64-bit
```

## Test database (test-only credentials)

The test role and database are local-only and hold no real data.
The password below is a documented test-only value, never a
production secret. Do not reuse it anywhere else.

```sh
su postgres -c "psql -c \"CREATE ROLE scratch_test LOGIN PASSWORD 'scratch-test-only';\" \
  -c 'CREATE DATABASE scratch_test OWNER scratch_test;'"
```

Run the repository tests with:

```sh
export PATH="$HOME/go-dist/go/bin:$PATH" GOPATH="$HOME/go" GOTOOLCHAIN=local
export TEST_DATABASE_URL='postgres://scratch_test:scratch-test-only@127.0.0.1:5432/scratch_test'
go test -count=1 ./internal/platform/database/
```

Without `TEST_DATABASE_URL` the database tests skip with a
`BLOCKED` message and are not counted as passing.

## Restarting after a VM replacement

The `.deb` files live outside the VM image at
`~/pgsql-binaries/debs/` (home survives replacements), but the
installed packages, the cluster data in
`/var/lib/postgresql/16/main`, and the role/database do not. After
a replacement, re-run `dpkg -i` on the eight files above, then
`pg_ctlcluster 16 main start`, then recreate the role and
database with the commands above and re-run the tests. If the
home directory itself is ever wiped, re-download the `.deb` files
using the filenames and base URL in "Direct .deb download" above.

## Production note

This instance is a local test database only. Production
PostgreSQL is a separate provisioning decision (managed service
or a host with backups, TLS, and restricted network access) and
is out of scope for this slice.
