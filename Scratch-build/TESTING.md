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
