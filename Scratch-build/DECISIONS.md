# DECISIONS (ADRs)

## ADR-001 — Modular monolith in Go, not microservices
Date: 2026-12-06. Status: accepted.
One deployable Go backend with microservice-like internal modules.
Alternatives: distributed microservices (rejected: operational cost
and 0.5 CPU / 512 MB envelope), traditional coupled monolith
(rejected: no boundaries, untestable in isolation). Modules must be
extractable later; contracts are the extraction seam.

## ADR-002 — PostgreSQL as primary store
Date: 2026-12-06. Status: accepted.
Durable state, outbox jobs, and modest queues in PostgreSQL.
Alternatives: MySQL (no advantage here), MongoDB (rejected: relational
tenant/academic/finance model fits SQL, FKs + constraints matter).

## ADR-003 — No Redis / Kafka / Elasticsearch initially
Date: 2026-12-06. Status: accepted.
Add only on measured need (cache hot reads, broker throughput).
Keeps the first deployment inside the resource envelope.

## ADR-004 — Tenant = institution
Date: 2026-12-06. Status: accepted.
Tenant boundary is the institution, with campuses/branches inside it.
Users may belong to multiple tenants. Isolation enforced at
repository/query boundaries; RLS as defense-in-depth.

## ADR-005 — Go net/http + Chi (lightweight router)
Date: 2026-12-06. Status: accepted.
`net/http` patterns or Chi; `encoding/json`; `log/slog`;
`coder/websocket` for WebSockets (stdlib has no WebSocket protocol).
No heavy framework until route complexity warrants it.

## ADR-006 — REST + WebSocket, chat persisted first
Date: 2026-12-06. Status: accepted.
Persist a message in PostgreSQL (transaction + outbox) before live
delivery. WebSocket is delivery, not the source of truth. REST for
history, membership, search, recovery. Idempotency keys on sends.

## ADR-007 — Push via FCM, credentials server-side only
Date: 2026-12-06. Status: accepted.
Firebase Admin Go SDK / FCM HTTP v1 adapter, isolated behind an
interface. Service-account and APNs credentials never in the mobile
app or source control. Device registrations per user/installation,
token rotation, revocation, invalid-token cleanup.

## ADR-008 — Biometrics are device-local unlock only
Date: 2026-12-06. Status: accepted.
OS (Face ID / BiometricPrompt) matches; app gets a result. Refresh
credential in Keychain/Keystore, unlocked by biometric success.
Backend still validates refresh token, device, account, authorization.
Step-up auth for high-risk actions. No biometric data stored or sent.

## ADR-009 — Pstack is the engineering workflow, global-harness routes
Date: 2026-12-06. Status: accepted.
Per spec §8: global-harness first, local-pstack primary, narrowest
domain skill after. Record actual skill use in
`docs/skills/SKILL_USAGE_LOG.md`. Skills are guidance, not evidence;
tests and runtime behavior decide PASS.

## ADR-010 — Reference repos are read-only discovery material
Date: 2026-12-06. Status: accepted.
`all old-repos/` is never copied, never pushed, never a source of
truth for the new schema. Credential files in it are recorded by
existence only and never opened or reproduced.

## ADR-011 — Tenant resolution comes from the session, never from the client
Date: 2026-12-06. Status: accepted.
In production, the tenant for a request is resolved from the
authenticated session (memberships stored server-side), not from a
header, a request field, or any client-supplied value. Roles and
scopes resolve the same way, from the account and the tenant
membership, never from a request parameter or a client claim.
Alternatives: trust a client-supplied tenant header (rejected: it
reproduces QA-002, where a role request parameter escalated
privilege, and QA-004, where any token read any student). A
development-only tenant override, if ever needed for local testing,
must be gated behind environment, require an admin credential, and
never ship in a production build. The foundation smoke endpoint
that echoes a tenant from a header is a scaffold probe only, not
the production resolution path. Cross-tenant isolation tests cover
every data-access path.

## ADR-012 — One canonical model per concept: single fee ledger, single communication domain, single marks model
Date: 2026-12-06. Status: accepted.
The reference matrix rejects every duplicated system and this ADR
records the canonical replacements as architecture decisions.
Finance has one fee ledger. Invoices, receipts, balances, summaries,
calendars, teacher collection, parent payment, and analytics are all
derived views of that ledger, never parallel stores. Receipts come
from a monotonic counter, never from a collection length (QA-013).
Communication has one domain, one message store, persistence in
PostgreSQL before live delivery, outbox, idempotency keys, and
server-side authorization on every read and send (ADR-006). The
three parallel chat systems, the legacy message routes, and WhatsApp
as a chat transport are rejected. Assessment has one marks model.
Teacher-created tests and formal exams are two kinds of assessment
on the same model, not two systems. Absent marks stay distinct from
zero. Rankings use competition ranking for ties. Alternatives: keep
the legacy parallel systems and reconcile them later (rejected: the
QA evidence shows reconciliation never happens; QA-011 and QA-012
measure the disagreement). New modules with no legacy constraint
(hostel, higher education, HR, transport operations, staff leave,
payroll, consent and retention) follow the same rule from the start:
one model per concept, decided in `docs/architecture/DOMAIN_MAP.md`.

## ADR-013 — No placeholder success responses; unimplemented means not-implemented
Date: 2026-12-06. Status: accepted.
An endpoint either performs its effect or returns an error. It never
returns success for an unperformed write. Unimplemented endpoints
return an explicit not-implemented status, and the work is tracked,
not hidden. Alternatives: placeholder handlers that validate a
payload and return success (rejected: the old backend's inline marks
handler did exactly this, and the clean scaffold's change-password
endpoint reported success while changing nothing, QA-009). A
misleading-success endpoint is worse than a missing one, because it
tells the caller and the user that data exists when it does not.

## ADR-014 — Canonical event-type form is dotted; DOMAIN_MAP is the ownership authority
Date: 2026-12-06. Status: accepted.
Event types are dotted with snake_case segments, per spec section 7
(`communication.message.created`). DOMAIN_MAP.md is the ownership
authority for which domain emits which event. Canonical Phase 1
events: `identity.user.created`, `identity.session.revoked`,
`institution.tenant.created`, `institution.config.changed`,
`institution.campus.created`. The contracts were first written with
underscore event names and an identity prefix on the tenant event;
both were corrected to the DOMAIN_MAP names before landing, and the
missing campus event was added. Alternatives: underscore form
(rejected: contradicts spec section 7 and DOMAIN_MAP); letting the
contract author decide per event (rejected: one canonical form is
the point of a contract).

## ADR-015 — Refresh token also travels as an HttpOnly cookie (contract gap)
Date: 2026-12-06. Status: accepted.
The OpenAPI contract's `LoginResponse` carries no `refresh_token`
field, so a client that logged in would have no token to present to
`POST /auth/refresh`. Login, refresh, and invitation-accept also set
an HttpOnly `refresh_token` cookie scoped to the refresh path, and
the refresh handler accepts the Authorization Bearer token first
with the cookie as fallback. The rotated token is still returned in
the `RefreshResponse` body per the contract. Alternatives: add
`refresh_token` to `LoginResponse` (rejected for now: it changes the
published contract after landing; the cookie is the smaller,
backwards-compatible fix, and a contract revision can add the field
later if clients need it).
