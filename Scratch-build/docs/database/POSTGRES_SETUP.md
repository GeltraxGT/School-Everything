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
