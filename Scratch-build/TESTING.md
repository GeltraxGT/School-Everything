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

## Definition of done

Acceptance criteria met; tests added and passing; security and tenant
boundaries checked; formatting/lint/static checks pass; build
succeeds; TRACK.md + CHANGELOG.md updated; no hidden regression;
evidence recorded in the handoff. Never claim PASS without the
command output. Headless verification proves correctness, never feel.
Real-device push/biometric work is UNVERIFIED until run on hardware.
