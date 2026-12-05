# API contracts

Contract-first published surface for the Scratch-build education
platform. The identity domain owner builds against these contracts
in Phase 1; no implementation may drift from them without a
contract change recorded here.

## Layout

- `openapi/openapi.json` — OpenAPI 3.1 REST contract, Phase 1 fully
  specified, Phase 2-5 as explicitly marked planned stubs.
  See `openapi/README.md`.
- `openapi/README.md` — what the OpenAPI contract covers and the
  rules it encodes.
- `events/` — JSON Schema files for the event envelope and the
  Phase 1 events. See `events/README.md`.
- `contract_test.go` — Go tests that validate the contracts
  themselves: the OpenAPI document parses, every Phase 1 path has
  a response schema, every `$ref` resolves, every event schema
  parses and declares the envelope fields. Stdlib only.

## Phase 1 scope

Identity, tenancy, and institution configuration. The contract
specifies login, logout, refresh, session revoke, current user,
tenant memberships and tenant selection, invitations, tenant
onboarding and administration, session-tenant profile, campuses,
and configuration with its audit history, plus the health probes.
Events: `identity.user.created`, `identity.session.revoked`,
`institution.tenant.created`, `institution.config.changed`,
`institution.campus.created`.

## Decisions recorded here

- Session-based auth, not header tenancy. The foundation scaffold
  probe `GET /api/v1/identity/tenant` echoes a tenant from the
  `X-Tenant-ID` header; ADR-011 records that as a scaffold probe
  only. This contract defines production auth: a session cookie
  plus a rotating refresh bearer token, with the tenant resolved
  from server-side session memberships. The probe endpoint is not
  part of this contract and must not be treated as the production
  resolution path.
- Event naming. Event types use the dotted form with snake_case
  segments (`identity.user.created`), matching spec section 7 and
  DOMAIN_MAP. The dotted form in `events/` is canonical for
  Phase 1; the underscore form is rejected, not kept as an alias.
  See `events/README.md`.
- Outbox mapping. The outbox table (`migrations/0001_outbox.up.sql`)
  has no `trace_id` or `idempotency_key` columns, so those two
  envelope fields are stored inside `outbox_events.payload`. The
  envelope does not change if columns are added later. See
  `events/README.md`.
- Pagination. The contract defines the pagination shape
  (`page`, `page_size`, `PaginationMeta`). No shared pagination
  helper exists in the foundation yet; the helper must implement
  this shape, not invent another one.
- Planned stubs return 501. Phase 2-5 paths are discoverable but
  unimplemented by design (ADR-013). A stub must never return
  success for an unperformed write.

## Sources

Spec `master-project-prompt-education-platform-v2.md` sections 4,
6, 7, and 14 Phase 1; `ARCHITECTURE.md`; `DECISIONS.md`
(ADR-004, ADR-006, ADR-011, ADR-012, ADR-013);
`docs/architecture/DOMAIN_MAP.md`;
`docs/product/PRODUCT_SCOPE.md`;
`docs/reference/FEATURE_COVERAGE_MATRIX.md` (82 rows, Adopt 24 /
Adapt 48 / Reject 10); foundation code (`cmd/server/main.go`,
`internal/domains/identity/module.go`,
`internal/platform/httpserver/server.go`,
`internal/platform/events/outbox.go`,
`internal/platform/database/outbox.go`,
`internal/platform/observability/observability.go`,
`internal/shared/errors/errors.go`,
`migrations/0001_outbox.up.sql`).

## Verification

From `Scratch-build/` with the Go toolchain on PATH:

```sh
export PATH="$HOME/go-dist/go/bin:$PATH" GOPATH="$HOME/go" GOTOOLCHAIN=local
gofmt -l .
go vet ./...
go test -count=1 ./...
```

`python3 -m json.tool` on each `.json` file under `api/` checks
JSON validity. The OpenAPI document was additionally validated
against the official OpenAPI 3.1 schema
(`spec.openapis.org/oas/3.1/schema/2022-10-07`) with zero errors
during authoring; re-run that check with `jsonschema` whenever the
document changes shape.
