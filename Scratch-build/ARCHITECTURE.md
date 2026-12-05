# ARCHITECTURE — Modular Monolith, microservice-like

One Go backend application, one deployable first. Every business
domain is an independent internal service inside it.

## Mandatory rules (user + spec §4 / addendum §2)

1. Each domain owns handlers, business logic, repositories, models,
   DTOs, validation, tests, events, and module config.
2. Modules communicate through explicit interfaces and published
   contracts (`api/openapi/`, `api/events/`). No cross-module table
   writes, no reaching into another module's internals.
3. No circular dependencies. `internal/domains/*` may depend on
   `internal/platform/*` and `internal/shared/*`, never on each other
   except through a published interface in the consuming module.
4. Database ownership boundaries: a module owns its tables. Other
   modules read via its interface or via approved reporting views /
   event projections, never by direct SQL into its tables.
5. Tenant isolation at repository/query boundaries, not controller
   filters. Tenant = institution. A user may belong to several
   tenants; never assume one global tenant per account. PostgreSQL
   Row-Level Security is defense-in-depth, not the only control.
6. Every request carries correlation + trace IDs, propagated to logs,
   jobs, events, and WebSocket messages.
7. Centralized error handling with a stable error envelope, preserving
   module-specific error codes and context.
8. Background jobs, WebSocket handling, and scheduled processing have
   bounded concurrency and are independently observable.
9. Reliable domain events: transactional outbox, retries with
   backoff, idempotency keys, dead-letter tracking.
10. Modules independently testable, replaceable, extractable into
    standalone services later. API contracts stay stable so React and
    Flutter do not depend on internal implementation.
11. No new microservice or infrastructure dependency without an
    architectural justification and a measured need.

## Topology

```text
React Web (Admin / Staff / Parent / Student)   Flutter (Android / iOS)
                    |                                  |
                    +------------- HTTPS --------------+
                    |                                  |
                    +---------- WebSocket -------------+
                                   |
                            Go Application (single deployable)
                                   |
              Domain Modules | Realtime Gateway | Background Workers
                                   |
                            PostgreSQL (primary store)
                                   |
                    S3 storage | Outbox/jobs in PostgreSQL
                                   |
              External adapters: FCM/APNs, email, SMS, payment, maps
```

## Domains (bounded contexts)

institution, identity, admissions, students, guardians, academics,
timetable, attendance, assessment, finance, communication,
notifications, hostel, library, transport, facilities, hr,
analytics, audit, support. Start with identity + academics +
communication vertical slices; do not create empty packages for every
module on day one.

## Platform (shared infrastructure, no business rules)

config, database, httpserver, auth, tenancy, authorization,
observability, storage, integrations. `internal/shared/`: clock, ids,
pagination, validation, events, errors.

## Observability

Structured `log/slog` with request/correlation/tenant/module/
operation/error-code/duration. Metrics: request count + latency,
error rate by category, DB pool + query latency, goroutines, memory,
WebSocket connections, outbox depth + oldest-event age, job retries /
failures, push attempts + invalid tokens. Health: `/health/live`,
`/health/ready`, `/health/startup`. pprof behind protected access only.

## Data

PostgreSQL + pgx (one access approach, kept consistent). Migrations
via a maintained tool, forward-compatible, tested up/down where
appropriate. UUID/ULID opaque IDs. `created_at`/`updated_at` + actor
audit metadata. File metadata in PostgreSQL, bytes in S3-compatible
storage, private by default, short-lived signed URLs.

## Security baseline

Argon2id password hashing, refresh-token rotation + revocation,
server-side authorization on every endpoint and WebSocket event,
rate limiting, request-size limits, CORS allowlists, secure headers,
input validation, secrets from environment/secret manager only.
Biometric unlock is device-local only: OS matches, app receives a
result, refresh credential lives in Keychain/Keystore. Never store
biometric samples/templates anywhere.

## Resource budget

Initial envelope 0.5 CPU / 512 MB. One Go API process + bounded
worker loop. No Redis/Kafka/RabbitMQ/Elasticsearch until measured.
Bound goroutines, worker counts, request bodies, WebSocket payloads,
DB connections. Pagination everywhere; streaming for large
imports/exports. Load-test before claiming the envelope holds.
