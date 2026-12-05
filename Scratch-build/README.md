# Scratch-build — Education Platform (from scratch)

Multi-tenant school, college & university management platform.
Built from first principles in this folder. The old repositories under
`../all old-repos/` are **reference only** — never copied, never pushed.

Spec: `master-project-prompt-education-platform-v2.md` (1,430 lines).

## Architecture (mandatory)

**Microservice-like Modular Monolith** — one Go backend application,
strictly isolated internal modules. Each business domain behaves as an
independent internal service: own handlers, logic, repositories,
models, DTOs, validation, tests, events, config. Modules talk through
explicit interfaces and published contracts only. No circular
dependencies, no direct access to another module's internals.
Database ownership boundaries enforced. Tenant isolation everywhere.

See `ARCHITECTURE.md` and `docs/architecture/`.

## Layout

```text
Scratch-build/
  master-project-prompt-education-platform-v2.md  # the brief (v2 + addendum)
  TRACK.md / DECISIONS.md / ARCHITECTURE.md / TESTING.md / CHANGELOG.md
  docs/            # reference, product, architecture, security, api,
                   # database, testing, operations, skills, ui-explorations
  cmd/server/      # Go entrypoint
  cmd/worker/      # bounded background worker
  internal/platform/   # config, database, httpserver, auth, tenancy,
                       # authorization, observability, storage
  internal/domains/    # identity, academics, students, finance,
                       # communication, notifications, hostel, ...
  internal/shared/     # clock, ids, pagination, validation, events, errors
  migrations/      # PostgreSQL migrations
  api/openapi/     # published REST + event contracts
  apps/            # web-admin, web-portal, mobile (later phases)
  design-explorations/  # 15 scratch UI directions (Phase 6, user picks)
  tests/           # cross-module / contract / E2E
```

## Run (foundation)

```sh
export PATH="$HOME/go-dist/go/bin:$PATH"
go test ./...
go run ./cmd/server   # :8080, /health/live, /health/ready
```

PostgreSQL is the durable store in production; the foundation runs
without a database (health reports `db: not-configured`) until the
data-platform agent wires migrations. No Redis/Kafka/Elasticsearch
until a measured need justifies them. Target envelope: 0.5 CPU / 512 MB.

## Push rule

Everything here pushes to `GeltraxGT/School-Everything` **except**
`../all old-repos/` (local only, enforced by the parent `.gitignore`
and `../scripts/push-to-github.py`). Never commit `.env`, Firebase
service-account JSON, keys, or production data.

## Phases

0 Discovery & planning — reference matrix, domain map, ADRs, contracts.
1 Foundation — Go bootstrap, identity + tenancy, observability.
2 Academic core. 3 Communication & mobile. 4 Hostel & campus ops.
5 Finance & analytics. 6 UI selection & production hardening.

Gate for Phase 0: scope + architecture approved before large-scale
implementation. Track progress in `TRACK.md`.
