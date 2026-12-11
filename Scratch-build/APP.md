# APP.md — School-Everything: the complete product brief

Version 1 · 2026-12-11 · Author: Opus 5.5 (lead) · Builders: DeepSeek agents A and B
Scope: the whole product: mobile app, web dashboards, Owner console, Go backend.
This file sits on top of `ARCHITECTURE.md` and `DECISIONS.md`. Where this file adds
a rule, the rule is new. Where it is silent, the older docs still apply.

---

## 1. What we are building

One multi-tenant platform. Each tenant is one **institution**, which can be:

| Institution type | Academic shape (`academic_structures.kind`) | Typical people |
|---|---|---|
| `school` (Nursery → Class 12) | `grade` (Nursery, LKG, UKG, 1…12) → `section` (7-A) | parents, students, class teachers, subject teachers, wardens, drivers |
| `college` | `faculty`/`department` → `programme` (B.Sc CS) → `semester` → `batch` | students (often adults), guardians optional, faculty, HoDs, wardens |
| `university` | same as college, plus multiple campuses | same as college |

Every student is either a **day scholar** or a **hosteller** (`students.residency`).
Hostellers get hostel allocation, out-pass, gate in/out, roll-call, mess, visitors.
Day scholars get transport and campus gate in/out, with no out-pass.

### 1.1 Who signs in, and what they see

The role always comes from the server-side membership, never from the client (ADR-011).

| Role | Surface | Home shows | Can do |
|---|---|---|---|
| **Parent / guardian** | mobile (primary), web portal | child switcher → each child's attendance today, timetable, results, fees due, hostel status (in/out, out-pass), bus, notices | pay fees, approve out-pass (parent approval), chat with teacher, apply leave, download receipts/report cards |
| **Student** | mobile | own timetable, attendance, assignments, results, fees, hostel (room, mess menu, out-pass), library loans | request out-pass, submit assignments, chat, view transcript (college) |
| **Teacher / faculty** | mobile + web | today's periods, attendance to mark, marks to enter, approvals | mark attendance (works offline), enter marks, post notices, chat with parents |
| **Warden / gate guard** | mobile | who is out now, late returns, roll-call due, visitor queue | approve out-pass, record gate IN/OUT (works offline, batch sync), roll-call, visitors |
| **Institution admin / principal** | web admin dashboard | KPIs: enrolment, attendance, dues, hostel occupancy | everything inside their tenant, limited to the modules their plan allows |
| **Platform owner / developer** (us) | web **Owner console** | all tenants, plans, usage, blocks, errors | create, suspend or activate institutions; switch modules on or off per tenant; set plan and rate limits; block IPs, users or tenants; read the audit trail |

Sign-in flow (mobile): Splash → Institution select → Login → Biometric opt-in → Role
picker (if several) → Child picker (parents with several children) → Home.
On resume, the lock screen returns the user to the exact screen they left.

---

## 2. What already exists (verified 2026-12-11)

- **Go backend** (`cmd/server`, ~49k lines, 18 domain modules, 364 tests): identity
  (Argon2id, sessions, refresh rotation, CSRF, invitations), institution (tenants of
  type school/college/university, campuses, years/terms, holidays, config), students
  plus guardians and consent, admissions, academics (all structure kinds above),
  timetable, attendance (sessions, corrections), assessment (marks, moderation,
  report cards, transcripts), finance (single ledger, invoices, instalments,
  payments via a fake adapter, receipts, refunds, waivers, scholarships, reminders),
  hostel (buildings → beds, applications, allocations, check-in/out, transfer,
  waitlist, wardens, duty rosters, **out-passes with approve/reject/return**,
  visitors, mess, tickets, roll-calls, incidents, inventory), library, transport,
  facilities, communication (chat persisted before delivery, idempotency keys),
  notifications (inbox, devices, FCM adapter), analytics, audit/log analyzer,
  WebSocket gateway, transactional outbox.
- **React web** (`apps/web`): admin, staff, parent and student dashboards.
- **Flutter mobile** (`apps/mobile`, ~30k lines): role shells for Parent/Student,
  Teacher and Warden, a child picker, hostel/out-pass pages, roll-call, fees → pay
  → receipt, chat, an in-memory outbox and a connectivity monitor.
- `platform_owner` and `platform_support` membership roles are already recognised by
  the institution module (`isPlatformOwner`) for tenant create, activate and suspend.

## 3. Gaps this brief closes

| # | Gap | Fix | Wave |
|---|---|---|---|
| G1 | No rate limiting outside login and chat | Edge rate limiter, token buckets per session or IP, per-tenant multiplier | 1 |
| G2 | No way to sell or restrict features per institution | Tenant entitlements: module on/off per tenant, enforced at the edge and mirrored in the UI | 1 |
| G3 | No Owner/Developer console | `platform` domain plus `/owner` web pages | 1 |
| G4 | No API blocking or kill switch | Blocklist (IP, user, tenant), with optional expiry | 1 |
| G5 | Every poll re-downloads the full JSON | ETag + `304 Not Modified`, gzip, `Cache-Control: private, no-cache` | 1 |
| G6 | Mobile outbox is lost when the app is killed; no backoff | Persisted outbox, exponential backoff with jitter, honours `Retry-After`, replays on network change | 1 |
| G7 | No day-scholar vs hosteller flag | `students.residency` | 2 |
| G8 | Hostel IN/OUT is only check-in/out of an allocation, with no gate log | `hostel_gate_movements`: gate IN/OUT per student, linked to the out-pass, late flag, offline batch sync, guardian notified | 2 |
| G9 | Demo data covers one school only | Seed a college and a Nursery–12 school, hostellers, day scholars and a platform owner | 2 |

---

## 4. Architecture changes

The modular monolith stays (ADR-001). Nothing here needs Redis or Kafka (ADR-003).
Everything new sits in one new platform package, one new domain, and small
additions to hostel and students.

### 4.1 Request path (new)

```
client ─► observability (correlation id, log)
        ─► edge.Recover            panic → 500 envelope, never a dropped connection
        ─► edge.BodyLimit          1 MiB default (uploads route-specific)
        ─► edge.Identify           session cookie → (tenant, user) via Resolver, 30 s cache
        ─► edge.Block              IP / user / tenant blocklist → 403 platform.blocked
        ─► edge.RateLimit          token bucket → 429 platform.rate_limited + Retry-After
        ─► edge.Entitlement        /api/v1/<module>/… disabled for tenant → 403 platform.feature_disabled
        ─► edge.Gzip               Accept-Encoding: gzip, JSON/text ≥ 1 KiB
        ─► edge.ETag               GET 200 → W/"hash"; If-None-Match match → 304, empty body
        ─► mux → domain handler    (still does its own authN/authZ — the edge is not a substitute)
```

Rules:
- **WebSocket bypass**: requests carrying `Upgrade: websocket` skip Gzip and ETag,
  and are never wrapped in a writer without `http.Hijacker`.
- **Fail open on policy outage**: if the policy store errors, allow the request and
  log `edge.policy_unavailable`. Blocks and entitlements are a business control, not
  the security boundary. Domain authorization still runs.
- **Always-on modules** (never blocked by entitlements): `identity`, `institution`,
  `platform`, `notifications`, `health`, `ws`, `modules`, `metrics`.
- The edge never reads request bodies and never logs tokens.

### 4.2 Rate limiting

Token bucket keyed by `class + subject`. The subject is the session token's SHA-256
prefix if a cookie is present, otherwise the client IP. `X-Forwarded-For` is trusted
only when `TRUST_PROXY=1`.

| Class | Matches | Rate | Burst |
|---|---|---|---|
| `auth` | `/api/v1/identity/auth/login`, `/refresh`, `/invitations/*/accept` | 10 / min | 5 (always keyed by IP) |
| `write` | any non-GET/HEAD/OPTIONS | 120 / min | 30 |
| `read` | GET/HEAD | 600 / min | 120 |

- The tenant plan multiplies the rate (free 0.5, standard 1, premium 2, enterprise 4).
- The limiter map is bounded at 100k keys; idle buckets (10 min) are swept every
  minute; when full, the oldest buckets are dropped. Memory stays inside the
  512 MB envelope.
- Every response carries `X-RateLimit-Limit` and `X-RateLimit-Remaining`; a 429 also
  carries `Retry-After` (seconds).
- Per-process limits are fine for a single deployable. A second instance would need
  a shared store (Postgres, or Redis once measured). That is a recorded ceiling, not
  a blocker.

### 4.3 Entitlements and plans (Owner controls)

- `tenant_entitlements(tenant_id, module, enabled)`. A missing row means enabled, so
  existing tenants keep working.
- `tenant_plans(tenant_id, plan, rate_multiplier, max_students, max_staff, notes)`.
- Modules that can be toggled: `admissions, academics, timetable, attendance,
  assessment, finance, communication, hostel, library, transport, facilities,
  analytics, audit, students, guardians`.
- `GET /api/v1/platform/entitlements/me` lets web and mobile hide disabled modules
  (tabs, bento tiles, nav). The server still enforces them at the edge.
- The policy cache refreshes every 30 s, and immediately after any Owner write in
  the same process.

### 4.4 Network efficiency and offline (mobile-first, expensive data)

Goal: the fewest bytes and round trips; nothing lost on Wi-Fi → mobile-data handover
or tunnels.

1. **Conditional GET everywhere.** The edge ETags every GET 200. The client stores
   `{etag, body}` per URL (disk, LRU 5 MB) and sends `If-None-Match`; a 304 costs
   about 200 bytes instead of the full payload.
2. **gzip** on every JSON response ≥ 1 KiB: typically 70–85 % smaller.
3. **Pagination everywhere** (already in place); mobile lists use `page_size=20`.
4. **Writes go through the persisted outbox** with a stable `Idempotency-Key`
   (generated once at enqueue time). The server returns the original result on a
   replay, so a write sent during a network switch and retried later happens exactly
   once.
5. **Retry policy**: retry on network errors, 408, 429, 502, 503 and 504. Backoff is
   `min(30 s, 0.5 s·2^n) + jitter(0–250 ms)`, with at most 8 attempts, then the item
   is parked as failed and shown to the user. A 429 waits for `Retry-After`. Never
   retry other 4xx errors.
6. **Connectivity change** (Wi-Fi ↔ cellular, offline → online) triggers an
   immediate outbox flush and a revalidation of the current screen only.
7. **Batch endpoints for high-volume offline capture**: gate movements
   (`POST /hostel/gate-movements/batch`, up to 200) and attendance marking (existing
   `mark` endpoint takes a list).
8. **Timeouts**: connect 10 s, receive 20 s. Show cached data with an "Offline ·
   updated 3 min ago" banner rather than a spinner.
9. **WebSocket** only while the chat screen is open; elsewhere, push notifications
   and conditional GET.

### 4.5 Worst cases, and what happens

| Scenario | Behaviour |
|---|---|
| Network drops mid-POST (request sent, response lost) | Client retries with the same Idempotency-Key, so the server replays the stored result and nothing is duplicated |
| App killed with queued writes | Outbox persisted to disk, replayed on next launch |
| Wi-Fi → mobile data handover | Connectivity listener flushes the outbox and revalidates the current view with ETag |
| Guard records 40 gate movements offline | Stored locally with `client_movement_id` + `client_recorded_at`, sent as one batch, deduplicated server-side by `(tenant, client_movement_id)` |
| Bot hammers login | `auth` bucket keyed by IP: 429 after 5 burst; Owner can block the IP |
| One tenant floods the API | Per-session buckets, scaled by the tenant plan; Owner can block the tenant |
| Owner disables Hostel for a school | Edge returns 403 `platform.feature_disabled`; apps hide the tab on next `entitlements/me` |
| Policy DB unreachable | Edge fails open (logs); domain authZ still protects data |
| Server restarts | Limiter state resets (acceptable); sessions and outbox are in Postgres |
| Huge JSON response (> 2 MiB) | ETag skipped (streamed through), gzip still applies |
| Student goes OUT without an approved out-pass | 409 `hostel.out_pass_required`; warden can override with `override_reason` (audited) |
| Student returns after `return_by` | IN recorded with `late=true`, out-pass marked returned, guardian notified |
| Clock skew on device | Server time is authoritative (`recorded_at`); device time kept as `client_recorded_at` for audit |
| Parent tries another child's data | Existing own-scope checks; cross-tenant IDs return 404, never 403 |

---

## 5. New API surface (contracts)

All responses use the existing envelope `{"error":{"code","module","message"}}`.
Cross-tenant IDs return 404. Unsafe methods require CSRF (existing rule).

### 5.1 Platform (operator = active membership with role `platform_owner`, `platform_developer` or `platform_support`; support is read-only)

| Method & path | Body / query | Returns |
|---|---|---|
| `GET /api/v1/platform/me` | — | `{operator:bool, role}` |
| `GET /api/v1/platform/tenants` | `?status=` | `{data:[{id, legal_name, short_name, type, status, plan, disabled_modules:[…]}]}` |
| `GET /api/v1/platform/tenants/{tenantId}/entitlements` | — | `{tenant_id, modules:{name:bool…}}` (all toggleable modules listed) |
| `PUT /api/v1/platform/tenants/{tenantId}/entitlements` | `{modules:{hostel:false,…}}` | same as GET |
| `GET /api/v1/platform/tenants/{tenantId}/plan` | — | `{tenant_id, plan, rate_multiplier, max_students, max_staff, notes}` |
| `PUT /api/v1/platform/tenants/{tenantId}/plan` | `{plan, max_students?, max_staff?, notes?}` | same |
| `GET /api/v1/platform/blocks` | `?active=true` | `{data:[{id, kind, value, reason, expires_at, created_at}]}` |
| `POST /api/v1/platform/blocks` | `{kind:"ip"\|"user"\|"tenant", value, reason, expires_at?}` | 201 block |
| `DELETE /api/v1/platform/blocks/{blockId}` | — | 204 (sets `revoked_at`) |
| `GET /api/v1/platform/usage` | — | `{since, data:[{tenant_id, requests, rate_limited, blocked}]}` (in-memory since start) |
| `GET /api/v1/platform/audit` | `?page` | `{data:[{actor_user_id, action, target, detail, created_at}]}` |
| `GET /api/v1/platform/entitlements/me` | any signed-in user with an active tenant | `{tenant_id, plan, modules:{…}}` |

Tenant create, activate and suspend stay on the existing `/api/v1/institution/tenants…`
endpoints; the Owner console calls them.

### 5.2 Wave 2: students and hostel

| Method & path | Notes |
|---|---|
| `PATCH /api/v1/students/{id}` | accepts `residency: "day_scholar" \| "hosteller"` |
| `GET /api/v1/students?residency=hosteller` | filter |
| `POST /api/v1/hostel/gate-movements` | `{student_id, direction:"in"\|"out", out_pass_id?, client_movement_id, client_recorded_at?, override_reason?, note?}` → 201, or 200 on replay |
| `POST /api/v1/hostel/gate-movements/batch` | `{movements:[…≤200]}` → `{results:[{client_movement_id, status:"created"\|"duplicate"\|"error", movement?, error?}]}` |
| `GET /api/v1/hostel/gate-movements` | `?student_id&from&to&page` |
| `GET /api/v1/hostel/presence` | `{out:[{student_id, since, out_pass_id, return_by, overdue}]}` |

Event `hostel.student.gate_moved` (dotted, ADR-014) goes through the outbox in the
same transaction; notifications fan it out to guardians.

## 6. Data model (new migrations)

- `0020_platform.up.sql`: `tenant_entitlements`, `tenant_plans`, `platform_blocks`,
  `platform_audit`. These are platform-level tables with no RLS, owned by
  `internal/domains/platform`.
- `0021_residency_gate.up.sql` (wave 2): `students.residency` (owner: students),
  `hostel_gate_movements` (owner: hostel, RLS like the other hostel tables, unique
  `(tenant_id, client_movement_id)`).

## 7. Build plan: who does what

The lead (Opus) writes the spec, splits the work, reviews every file, integrates,
and runs the tests. DeepSeek agents write code in parallel on separate files; two
agents never own the same file.

**Wave 1**
- **Agent A**: `internal/platform/edge/` (all middleware in §4.1–4.2) + unit tests.
  Pure stdlib, depends only on a `Policy` interface.
- **Agent B**: `internal/domains/platform/` (migration 0020, service with policy
  cache implementing `edge.Policy`, handlers §5.1) + unit tests.
- **Agent A**: web `apps/web/src/pages/Owner.tsx` (Owner console). **Agent B**:
  mobile `core/network/api_client.dart` ETag cache + retry, `core/storage/outbox.dart`
  persistence.
- **Lead**: wire edge + platform into `httpserver.New` / `cmd/server/main.go`, add
  `platform_developer` to the role tables, `ListTenants` on institution, routes in
  the web nav, then build, vet, run tests against Postgres, and a live smoke test.

**Wave 2**: residency + gate movements (Agent A: hostel; Agent B: students +
seed), then the lead integrates and runs the tests.

## 8. Acceptance (what "done" means)

- `go build ./... && go vet ./...` clean; existing tests still pass.
- Live: login 6× quickly from one IP → the 6th is 429 with `Retry-After`.
- Owner disables `hostel` for a tenant → `GET /api/v1/hostel/out-passes` → 403
  `platform.feature_disabled`; re-enable → 200.
- `GET` twice with `If-None-Match` → second response 304 with an empty body.
- `curl -H 'Accept-Encoding: gzip'` on a list endpoint → `Content-Encoding: gzip`.
- Block an IP → 403 `platform.blocked`; unblock → OK.
- WebSocket `/api/v1/ws` still upgrades.
- Mobile: queued write survives an app restart and is sent exactly once.

## 9. Status (2026-12-11)

Built and verified: edge chain (§4.1), owner console API + web page (§5.1),
hostel gate IN/OUT (§5.2, migration 0022), student residency (0021),
mobile ETag revalidation + durable outbox, demo seed. Full Go suite, web
build and the touched Flutter tests pass; the §8 smoke checks were run live
(429 on the 6th login, 304 on revalidation, gzip 5.1 KB → 0.9 KB,
feature switch-off → `platform.feature_disabled`, IP block → 403,
WebSocket upgrade 101).

Run the demo locally:

    go run ./cmd/seed && go run ./cmd/seeddemo     # DATABASE_URL set
    go run ./cmd/server                            # then apps/web: npm run dev

Logins (password `smoke-test-only`): owner@ (owner console), admin@,
teacher@, warden@, guard@, parent@ (K-12 school); college-admin@,
lecturer@, college-warden@, college-guard@, college-parent@ (college).
All `@smoke.test`.

Also fixed on the way: tenant admins could invite a `platform_owner`
(now refused); web writes failed after any page reload (lost CSRF, now
refreshed once); mobile decoded JSON as latin-1; no role could create
hostels or allocate beds (admin and warden presets now can).

Open items:
- `apps/mobile/lib/main.dart` has uncommitted user changes, so the durable
  outbox is not switched on yet: pass `store: SecureOutboxStore()` to
  `Outbox(...)` there and `await outbox.restore()` at startup.
- Mobile gate screen for guards (the web page and API are done).
- Rate limits and usage counters are per process; a second API instance
  needs a shared store.
- Parents/students have no hostel-wide out-pass read: the out-pass list is
  not narrowed per family yet, so they see their child via the gate log.
