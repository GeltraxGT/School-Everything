# TRACK — Scratch-build Education Platform

Last updated: 2026-12-06 ~03:45 IST. Lead: Jelly (orchestrator).
Repo: `GeltraxGT/School-Everything`, local `School-Everything/Scratch-build/`.
Remote main at last push: `071fe136` (reference inventory, 56 files
on remote, verified no old-repos). Local main: `38a92eb`.

## Current phase

**Phase 0 — discovery & planning, in progress. Phase 1 — foundation,
started (Go bootstrap + health/observability slice).**

## Completed

- 2026-12-06: Spec placed in Scratch-build/
  (`master-project-prompt-education-platform-v2.md`, 1,430 lines).
- 2026-12-06: Go 1.24.0 installed at `~/go-dist/go` (no Go in sandbox
  before; `go version go1.24.0 linux/amd64`). PostgreSQL / Docker not
  present in sandbox — data-platform agent to verify install path.
- 2026-12-06: Phase 0 docs written: README, TRACK, ARCHITECTURE,
  DECISIONS, TESTING, CHANGELOG, skill usage log.
- 2026-12-06: Go foundation scaffolded (see below) with tests.
- 2026-12-06 ~03:07 IST: Foundation VERIFIED live. `gofmt -l` clean,
  `go vet ./...` pass, `go test ./...` pass (7 tests: 6 httpserver +
  1 outbox). Live smoke on :18080: `/health/live` 200 `{"status":"ok"}`,
  `/health/ready` 503 degraded `db: not-configured`, tenant-a →
  `{"tenant_id":"tenant-a"}`, no tenant → 400
  `identity.tenant_missing`, `/api/v1/modules` → `["identity"]`.
  Correlation IDs assigned + echoed (`X-Correlation-ID`).

## In progress

- Coordinator subagent running Phase 0/1: reference feature matrix,
  domain map, ADRs, API/event contracts, then domain vertical slices.
  20-agent roster per spec addendum §1; orchestrator is not counted
  among the 20. Agents own isolated paths only; integration via the
  lead. Push checkpoints via `../scripts/push-to-github.py` only.
- Foundation slice: `cmd/server` + `internal/platform/*` +
  `internal/domains/identity` (tenant context, correlation IDs,
  health, structured logging, module registry). No database yet.
- 2026-12-06 ~03:50 IST: U3 LANDED (product scope / domain map /
  threat model). Worker in isolated worktree `work-scratch-product`,
  branch `product-domain`, merged ff to main as `65e8943` (4 files,
  +1,215 lines). PRODUCT_SCOPE (18 role presets, 40+ permissions,
  13-area config model), DOMAIN_MAP (20 bounded contexts, acyclic,
  Phase 1: identity/institution/audit-config slice), THREAT_MODEL
  (8 trust boundaries, QA-002/QA-003 as must-never-recur), ADR-011
  session-issued tenant resolution, ADR-012 one canonical model per
  concept, ADR-013 no placeholder success responses. Note: brief
  said 19 contexts, ARCHITECTURE.md lists 20 names; worker mapped
  all 20, correct call. Coordinator verified: secret grep clean,
  ADRs append-only, files match reported sizes.
- 2026-12-06 ~03:45 IST: PILOT U1 LANDED (reference inventory).
  Worker in isolated worktree `work-scratch-reference`, branch
  `pilot-reference`, merged ff to main as `e2c8f06` (3 files,
  +1,051 lines). `docs/reference/` complete: REFERENCE_REPOSITORIES,
  FEATURE_COVERAGE_MATRIX (82 rows, modules A-M, Adopt 24 / Adapt 48 /
  Reject 10), KNOWN_LEGACY_PROBLEMS (QA-001..042 correctly attributed
  to the clean scaffold, not the old backend). Coordinator verified:
  gofmt clean, go vet pass, go test 7/7, secret grep clean. Pilot
  falsified nothing in the brief template; scaling to a rolling
  window (max 7 direct children) with the same brief shape.

## Blockers

- No PostgreSQL in the sandbox yet (`psql`/`pg_isready` not found,
  no Docker). Identity/academics persistence and tenant-isolation
  tests against a real database are blocked until the data-platform
  agent installs / provisions one (or documents a test-only
  alternative). Foundation tests use in-memory fakes and are marked
  as such.
- No physical iOS/Android devices in the sandbox: biometric, FCM/APNs
  and push flows are UNVERIFIED on real hardware until the user runs
  them on a device. Do not claim PASS for those.
- 15 UI directions and the final design choice are Phase 6 and need
  the user's selection — do not lock a visual system early.

## Next actions

1. Coordinator: publish OpenAPI + event contracts before domain
   implementation (contract-first) — next wave, uses DOMAIN_MAP
   interfaces and the matrix decisions (single fee ledger, single
   communication domain, single marks model; hostel / higher-ed /
   HR / transport are new builds with no legacy constraint).
2. Coordinator: identity + tenancy vertical slice with cross-tenant
   isolation tests (Phase 1 gate).
3. Coordinator: data-platform unit — provision a real test
   PostgreSQL (or document the exact blocker); identity persistence
   tests depend on it.
4. Lead: push verified checkpoints periodically; never force-push.

## Agent owners (roster, spec addendum §1)

1 Architecture & contracts · 2 Identity/tenant security · 3 Academic
core · 4 Student lifecycle · 5 Finance · 6 Hostel/campus ops ·
7 Communication · 8 Analytics/reporting · 9 Data platform & DB ·
10 Security & cryptography · 11 React dashboard foundation ·
12 Dashboard product modules · 13 Dashboard analytics/observability UI ·
14 Flutter foundation · 15 Flutter student/parent · 16 Flutter staff/admin ·
17 iOS integration · 18 Android integration · 19 Quality engineering ·
20 SRE/integration/release. Orchestrator: Jelly (lead, not counted).

## Handoff format (every agent)

TASK ID / OWNER / SCOPE / FILES OWNED / FILES CHANGED / CONTRACTS USED /
DECISIONS / IMPLEMENTED / TESTS RUN / TEST RESULTS / KNOWN LIMITATIONS /
BLOCKERS / NEXT SAFE STEP / COMMIT / BRANCH
