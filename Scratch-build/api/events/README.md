# Event contracts

JSON Schema (draft 2020-12) files for the domain events the
Scratch-build platform publishes. Each file is self-contained: the
full envelope is declared inline in every event file, so a consumer
can validate an event against one file with no reference chasing.
`envelope.json` is the canonical envelope definition the event
files follow.

## Files

- `envelope.json` — the canonical envelope every domain event uses.
- `identity.user.created.json` — a user account was created.
- `identity.session.revoked.json` — a session was revoked.
- `institution.tenant.created.json` — a tenant (institution) was
  onboarded.
- `institution.config.changed.json` — tenant configuration changed.
- `institution.campus.created.json` — a campus was created inside
  the session tenant.

## Envelope

Every event carries `event_id`, `event_type`, `event_version`,
`tenant_id`, `occurred_at`, `correlation_id`, `trace_id`,
`idempotency_key`, and `data`. That shape follows spec section 7,
which names the first six fields plus `data`; `trace_id` and
`idempotency_key` are added here because ARCHITECTURE.md rule 9
requires idempotency keys and rule 6 requires correlation and trace
IDs on events. `trace_id` equals `correlation_id` in the foundation
(`internal/platform/observability`) until distributed tracing lands.
`idempotency_key` defaults to `event_id` when the producer has no
distinct key.

Payloads carry identifiers only. No secrets, passwords, tokens, or
unnecessary student data appear in any event. Consumers fetch
authorized details through domain interfaces.

## Persistence mapping (outbox)

Events are written to the transactional outbox in the same
transaction as the business change (migrations/0001_outbox.up.sql,
table `outbox_events`). The mapping is:

| Envelope field | Outbox column |
|---|---|
| `event_id` | `event_id` (UNIQUE, the dedup key) |
| `event_type` | `event_type` |
| `event_version` | `event_version` |
| `tenant_id` | `tenant_id` |
| `occurred_at` | `occurred_at` |
| `correlation_id` | `correlation_id` |
| `data` | `payload` (JSONB) |
| `trace_id` | stored inside `payload`, no dedicated column |
| `idempotency_key` | stored inside `payload`, no dedicated column |

The outbox table has no `trace_id` or `idempotency_key` columns.
That is a known gap, not a contradiction: the relay worker reads
`trace_id` and `idempotency_key` back out of the stored payload
when it re-emits the envelope, and the table's UNIQUE `event_id`
is the primary dedup key. If a later migration adds dedicated
columns, the envelope does not change; only this mapping table
does. The relay worker is not built yet (Phase 1 data-platform
gap, TRACK.md).

## Naming note

Event types here use the dotted form with snake_case segments
(`identity.user.created`, `institution.config.changed`), matching
spec section 7. DOMAIN_MAP is the ownership authority for event
names: section 3.1 names the institution-domain events
(`institution.tenant.created`, `institution.config.changed`,
`institution.campus.created`) and section 3.2 names the identity
events (`identity.user.created`, `identity.session.revoked`); the
names in these files match DOMAIN_MAP exactly. The dotted form in
these files is canonical; the underscore form is rejected, not
kept as an alias.

## Changing an event

`event_version` starts at 1. A backwards-compatible change (an
optional field added to `data`) keeps the version and is noted in
`api/README.md`. A breaking change (a required field added, a field
removed or retyped) increments `event_version` and is announced to
every subscriber before it ships. Consumers must ignore unknown
fields and reject unknown major versions.
