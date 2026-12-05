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
