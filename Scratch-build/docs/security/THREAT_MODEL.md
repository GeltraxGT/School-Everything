# THREAT MODEL — Scratch-build Education Platform

Status: Phase 0 threat model. Date: 2026-12-06.
Sources: spec `master-project-prompt-education-platform-v2.md`
sections 2, 3, 6; `ARCHITECTURE.md`; `DECISIONS.md`;
`docs/reference/FEATURE_COVERAGE_MATRIX.md`;
`docs/reference/KNOWN_LEGACY_PROBLEMS.md` (QA-001 to QA-042).
Product scope lives in `../product/PRODUCT_SCOPE.md`. Domain map
lives in `../architecture/DOMAIN_MAP.md`. Domain names, phase
numbers, and role names are identical across all three documents.

## 1. Assets and what is at stake

| Asset | Why it matters |
|---|---|
| Student records, guardian relationships, emergency contacts | Children's personal data. A leak harms minors and breaks trust with parents. |
| Marks, results, transcripts | Academic outcomes. Tampering changes a student's future. |
| Fee ledger, invoices, receipts, payment records | Money. Disagreement between views destroys trust with parents. |
| Messages and conversations | Private communication between children, parents, and teachers. |
| Attendance and location-adjacent records (hostel roll-call, transport mapping) | Knowledge of where a child is. |
| Staff employment records and documents | Employment and identity data. |
| Credentials and sessions | Keys to every asset above. |
| Audit trails | The record that proves what happened. Tampering hides abuse. |
| Configuration (grading, fees, module enablement) | Silent changes alter outcomes for a whole tenant. |
| Backups and exports | A copy of everything, outside the live access controls. |

## 2. Trust boundaries

Eight boundaries are in scope. Each section below lists STRIDE
threats per boundary, the controls that already exist in
`ARCHITECTURE.md` or `DECISIONS.md`, and the controls marked as
future work. A control marked future work is not claimed as done.

- B1: public internet to the Go API (HTTPS).
- B2: web and mobile clients to the Go API.
- B3: Go API internals (domain module to domain module).
- B4: Go API to PostgreSQL.
- B5: outbox and background jobs.
- B6: WebSocket realtime gateway.
- B7: file storage (S3-compatible).
- B8: push providers (FCM, APNs) and other external adapters
  (email, SMS, payment gateway).

STRIDE letters used below: S spoofing, T tampering, R repudiation,
I information disclosure, D denial of service, E elevation of
privilege.

## 3. B1: public internet to the Go API

| ID | Threat | STRIDE | Control | Status |
|---|---|---|---|---|
| B1-1 | An attacker probes unauthenticated endpoints for state-changing operations. | E | No unauthenticated destructive endpoint, ever. Dev reset, if needed at all, is gated behind environment and admin auth. | Existing rule, from QA-001. Enforced in Phase 1. |
| B1-2 | An attacker floods the API to exhaust it or to brute-force logins. | D | Rate limiting as a platform default, not a per-service afterthought. Per-route limits on auth endpoints. Bounded concurrency. | Existing rule, `ARCHITECTURE.md` security baseline. Enforced in Phase 1. QA-006 is the failure this prevents. |
| B1-3 | An attacker sends oversized or malformed bodies to crash handlers or exhaust memory. | D | Request-size limits. Centralized error handling with a stable error envelope that preserves the real status (400, 413), never 500 for a bad body. | Existing rule, `ARCHITECTURE.md` rules 7 and 8. Enforced in Phase 1. QA-007 is the failure this prevents. |
| B1-4 | An attacker exploits a permissive CORS policy or missing security headers. | I, E | CORS allowlists, never `*`. Secure headers on every response. | Existing rule, `ARCHITECTURE.md` security baseline. Enforced in Phase 1. QA-016 is the failure this prevents. |
| B1-5 | An attacker calls debug, test, or diagnostic routes in production. | I, E | Debug, test, and diagnostic routes never ship in a production build. Diagnostics are a protected operator surface. | Existing rule, from KNOWN_LEGACY_PROBLEMS section 1.9. Enforced in Phase 1. |
| B1-6 | An attacker reads configuration or demo state from health endpoints. | I | Health endpoints return status only. `/health/ready` and `/health/live` leak no configuration, no demo-mode state, no secret presence. | Existing rule, from QA-033. Enforced in Phase 1. |
| B1-7 | An attacker exploits a placeholder handler that returns success without storing anything. | T, R | No placeholder success responses in production code. Unimplemented endpoints return an explicit not-implemented status, and the work is tracked, not hidden. | Existing rule, from KNOWN_LEGACY_PROBLEMS section 3.5. See ADR-013. |

## 4. B2: web and mobile clients to the Go API

| ID | Threat | STRIDE | Control | Status |
|---|---|---|---|---|
| B2-1 | A client sends a tenant ID, user ID, role, or conversation ID it does not own, and the server trusts it. | S, E | Never trust a client-provided tenant ID, user ID, role, channel name, or conversation ID. Tenant resolution comes from the authenticated session. Roles resolve server-side from the account. | Existing rule, spec section 3 G and ADR-011. Enforced in Phase 1. QA-002 is the failure this prevents. |
| B2-2 | A parent reads another family's student record, attendance, results, or fees. | I, E | Ownership scoping at repository and query boundaries on every read and write. Parent-child relationships are consulted server-side. | Existing rule, `ARCHITECTURE.md` rule 5. Enforced in Phase 1 for identity, and per domain as each lands. QA-004 is the failure this prevents. |
| B2-3 | A caller pays or marks paid an invoice that belongs to someone else. | T, E | Payment endpoints check ownership and role before recording. Teacher collection and parent payment write to the same ledger with the same checks. | Existing rule, from QA-008 and ADR-012. Enforced in Phase 3. |
| B2-4 | A caller mass-assigns fields on an update, renaming records or setting arbitrary status strings. | T, E | Allowlisted update fields per endpoint. Status values are explicit enums. Validation at system boundaries. | Existing rule, `ARCHITECTURE.md` boundary discipline. Enforced per domain. QA-005 is the failure this prevents. |
| B2-5 | A caller stores script or markup in a field that is later rendered verbatim to another user. | T, I | Input validation and output encoding. Per-field length limits. No verbatim rendering of user input. | Existing rule, `ARCHITECTURE.md` security baseline. Enforced per domain. QA-015 is the failure this prevents. |
| B2-6 | A caller replays a retried write and creates a duplicate payment, message, or import. | T | Client-generated idempotency keys on retried writes: payments, message sends, imports. Duplicate keys return the original result. | Existing rule, spec sections 3 G and 7, `ARCHITECTURE.md` rule 9. Enforced in Phase 3 for payments and messages, Phase 1 for imports. |
| B2-7 | A caller forges a ticket, message, or record with a spoofed author field. | S, R | Authorship is set server-side from the authenticated session. The `from` field is never accepted from the request. | Existing rule, from QA-021. Enforced per domain. |
| B2-8 | A caller creates records with colliding identifiers. | T | UUID or ULID identifiers everywhere. Never millisecond timestamps. | Existing rule, from QA-010. Enforced in Phase 1. |
| B2-9 | A client relies on frontend route hiding as its only access control. | E | Server-side authorization on every endpoint and every WebSocket event. The permission matrix in `PRODUCT_SCOPE.md` section 4.3 is enforced in the API, not the UI. | Existing rule, spec section 2. Enforced in Phase 1. |

## 5. B3: Go API internals (domain to domain)

| ID | Threat | STRIDE | Control | Status |
|---|---|---|---|---|
| B3-1 | A domain writes directly into another domain's tables and corrupts its invariants. | T | No cross-module table writes. A module owns its tables. Other modules read through its interface or approved reporting views and event projections. | Existing rule, `ARCHITECTURE.md` rules 2 and 4. Enforced from Phase 1. |
| B3-2 | A domain reads another domain's tables by direct SQL and bypasses its authorization. | I, E | Direct SQL into another domain's tables is forbidden. Reads go through published interfaces that enforce ownership and scope. | Existing rule, `ARCHITECTURE.md` rule 4. Enforced from Phase 1. |
| B3-3 | Two domains store the same fact and disagree after a write. | T, I | One documented source of truth per calculated value. Grades, balances, and attendance summaries are derived, never stored as parallel snapshots. | Existing rule, from QA-011, QA-012, QA-014. Enforced per domain. See ADR-012. |
| B3-4 | A circular dependency lets a failure or a bad call loop between domains. | D, T | No circular dependencies. The dependency graph in `DOMAIN_MAP.md` section 2 is acyclic. Analytics and audit are event sinks. | Existing rule, `ARCHITECTURE.md` rule 3. Checked at Phase 0 and at each contract review. |
| B3-5 | An event payload leaks student data or secrets to a consumer that should not see it. | I | Event payloads carry opaque IDs, tenant ID, correlation ID, and minimal data. Consumers fetch authorized details through domain interfaces. No secrets in event payloads. | Existing rule, spec section 7. Enforced from Phase 1. |
| B3-6 | A domain event is lost, duplicated, or processed out of order, and a side effect never happens or happens twice. | T, R | Transactional outbox, retries with backoff, idempotency keys, dead-letter tracking. Outbox depth and oldest-event age are monitored. | Existing rule, `ARCHITECTURE.md` rule 9. Enforced from Phase 1. |

## 6. B4: Go API to PostgreSQL

| ID | Threat | STRIDE | Control | Status |
|---|---|---|---|---|
| B4-1 | A query omits the tenant filter and returns another tenant's rows. | I, E | Tenant isolation at repository and query boundaries. Every tenant-owned query carries the tenant predicate. Cross-tenant isolation tests for every data-access path. | Existing rule, `ARCHITECTURE.md` rule 5 and ADR-004. Enforced in Phase 1. |
| B4-2 | A single missing tenant filter anywhere defeats isolation. | I, E | PostgreSQL row-level security as defense in depth, on top of repository-level isolation, not instead of it. | Existing rule, `ARCHITECTURE.md` rule 5 and ADR-004. Future work: RLS policies land with the data-platform unit in Phase 1. |
| B4-3 | A migration corrupts data or cannot roll back. | T, D | Migrations through a maintained tool, forward-compatible, tested up and down where appropriate. Hand-run repair scripts are not a data strategy. | Existing rule, `ARCHITECTURE.md` data section. Enforced from Phase 1. |
| B4-4 | An attacker injects SQL through an unvalidated input. | T, I, E | Parameterized queries through pgx, one access approach, kept consistent. Input validation at boundaries. | Existing rule, `ARCHITECTURE.md` data section. Enforced from Phase 1. QA-038 verified no injection surface in the clean scaffold; the control is kept, not assumed. |
| B4-5 | A backup is taken but never tested, or a backup copy leaks. | I, D | Backup status and restore verification are a support-domain surface. Backups are encrypted and access-controlled. Restore is tested. | Future work: support domain, Phase 5. Backup storage and encryption are an SRE decision recorded here, not yet implemented. |

## 7. B5: outbox and background jobs

| ID | Threat | STRIDE | Control | Status |
|---|---|---|---|---|
| B5-1 | A job runs unbounded and starves the API inside the 0.5 CPU and 512 MB envelope. | D | Bounded concurrency for background jobs, WebSocket handling, and scheduled processing. Bounded goroutines, worker counts, request bodies, and DB connections. | Existing rule, `ARCHITECTURE.md` rules 8 and resource budget. Enforced from Phase 1. |
| B5-2 | A failed job retries forever, or silently stops, and a parent never gets an absence notice. | D, R | Retries with backoff, dead-letter tracking, observable job state, outbox depth and oldest-event age metrics. Failed job and outbox inspection with safe retry controls. | Existing rule, `ARCHITECTURE.md` rule 9. Inspection surface is future work: support domain, Phase 5. |
| B5-3 | A job acts on stale or wrong-tenant data because it carries no tenant context. | I, E | Correlation and tenant IDs propagate to logs, jobs, events, and WebSocket messages. Jobs resolve tenant from the stored event, never from a request. | Existing rule, `ARCHITECTURE.md` rule 6. Enforced from Phase 1. |
| B5-4 | A scheduled reminder fires for the wrong audience or at the wrong time. | I | Reminder jobs read audience and schedule from domain state, not from job parameters. Delivery status and retries are recorded. Quiet hours and preferences are respected. | Future work: notifications domain, Phase 3. |

## 8. B6: WebSocket realtime gateway

| ID | Threat | STRIDE | Control | Status |
|---|---|---|---|---|
| B6-1 | A client subscribes to a conversation it is not a member of. | I, E | Authorize every conversation subscription on the server. Membership is checked at subscribe time and re-checked on send. | Existing rule, spec section 3 G. Enforced in Phase 3. |
| B6-2 | A client sends a message over the socket and bypasses REST validation. | T, E | WebSocket messages go through the same validation, authorization, and persistence path as REST sends. Persist in PostgreSQL before live delivery. | Existing rule, ADR-006. Enforced in Phase 3. |
| B6-3 | A client floods the socket with messages or large payloads. | D | Bounded WebSocket payloads, per-connection rate limits, bounded goroutines. | Existing rule, `ARCHITECTURE.md` rule 8. Enforced in Phase 3. |
| B6-4 | A client claims another user's identity on the socket. | S | The socket handshake authenticates the same session as REST. The user ID comes from the session, never from a socket message. | Existing rule, spec section 3 G. Enforced in Phase 3. |
| B6-5 | Presence and typing events leak who is online to unauthorized users. | I | Presence and typing are delivered only to members of the same conversation. They are ephemeral and never written as permanent messages. | Existing rule, spec section 3 G. Enforced in Phase 3. |
| B6-6 | A reconnecting client misses messages or receives duplicates. | T | Offline recipients retrieve history from the database on reconnect. Idempotency keys prevent duplicate sends after retries. | Existing rule, spec section 3 G. Enforced in Phase 3. |

## 9. B7: file storage

| ID | Threat | STRIDE | Control | Status |
|---|---|---|---|---|
| B7-1 | An uploaded file is served publicly to anyone with the URL. | I | Private objects by default. Short-lived signed URLs, issued only after an authorization check. File metadata in PostgreSQL, bytes in S3-compatible storage. | Existing rule, `ARCHITECTURE.md` data section. Enforced per domain that accepts uploads. |
| B7-2 | An attacker uploads a malicious file type or an oversized file. | T, D | Type sniffing, approved type allowlist, size limits, malware scanning integration if available. One storage adapter, one upload path. | Existing rule, spec section 6. Malware scanning is future work: integration if available, not yet selected. |
| B7-3 | Uploads land in four different destinations with different rules. | I, T | One storage adapter. No local `/uploads` static serving. No user uploads in source control. | Existing rule, from KNOWN_LEGACY_PROBLEMS section 1.10. Enforced from Phase 1. |
| B7-4 | A signed URL is shared and stays valid indefinitely. | I | Short-lived signed URLs with expiry. Attachment fetch is authorized per request. | Existing rule, `ARCHITECTURE.md` data section. Enforced per domain. |

## 10. B8: push providers and external adapters

| ID | Threat | STRIDE | Control | Status |
|---|---|---|---|---|
| B8-1 | A push notification exposes a child's name, marks, or message content on a lock screen. | I | Push payloads contain minimal sensitive content. User preferences and lock-screen privacy are respected. The app reconciles inbox and history with the backend. | Existing rule, spec section 3 G and H. Enforced in Phase 3. |
| B8-2 | A stolen or leaked device token lets an attacker receive another user's pushes. | S, I | Device registrations per user, installation, and platform. Token rotation, logout and revocation, invalid-token cleanup. | Existing rule, ADR-007. Enforced in Phase 3. |
| B8-3 | A push provider silently stops working and nobody notices. | D | One push adapter, one token registry, invalid-token cleanup that is itself monitored. Push attempts and invalid tokens are metrics. | Existing rule, from KNOWN_LEGACY_PROBLEMS section 2.3. Enforced in Phase 3. |
| B8-4 | A service-account credential leaks into the mobile app or source control. | I, E | Service-account and APNs credentials stay server-side only. Secrets come from environment or secret manager only. Never commit credential files. | Existing rule, ADR-007 and spec section 3 H. Enforced from Phase 1. |
| B8-5 | A payment gateway adapter stores card data. | I, E | Payment goes through a gateway adapter. Card data is never stored. | Existing rule, spec section 3 F. Enforced in Phase 3. |
| B8-6 | An email or SMS adapter sends to the wrong audience. | I | Audience targeting is resolved through domain interfaces. Templates are versioned. Delivery status is recorded. | Future work: notifications domain, Phase 3. |

## 11. Tenant-isolation failures

Tenant isolation is the highest-severity failure class in this
platform. A single missing filter exposes one institution's children
to another institution. The controls below are layered. No one layer
is the whole defense.

| Layer | Control | Status |
|---|---|---|
| 1. Session | Tenant comes from the authenticated session. Never from a header or request field. See ADR-011. | Phase 1. |
| 2. Repository | Every tenant-owned query carries the tenant predicate. Isolation is enforced at repository and query boundaries, not in controller filters. | Phase 1. |
| 3. Authorization | Permission checks include scope. A role in tenant A grants nothing in tenant B. | Phase 1. |
| 4. Database | PostgreSQL row-level security as defense in depth. | Future work, Phase 1 with the data-platform unit. |
| 5. Tests | Cross-tenant isolation tests for every data-access path. A domain is not complete until its isolation tests pass. | Phase 1, per domain as it lands. |
| 6. Audit | Sensitive record access is audited with tenant, actor, and workflow. Anomalous cross-tenant access is visible in the audit trail. | Phase 1 for config audit, Phase 5 for the full surface. |
| 7. Support | Platform support access needs a reason, a time limit, and an audit trail. Support never gains unrestricted student-record access. | Phase 5. |

Known isolation failure shapes, from the reference evidence:

- A route that never consults the parent-child link (QA-004). The
  fix is layer 2 and layer 3, applied to every read.
- A database-per-school design where no evidence shows every route
  passing the school UID correctly. The fix is rejecting that
  design outright. See the matrix, module A.
- A log analyzer that calls the audit API without auth. The fix is
  server-side authorization on every endpoint, including audit and
  log reads.

## 12. Authentication and session threats

### 12.1 Must-never-recur: QA-002 demo-mode login

QA-002, from the clean scaffold QA run dated 2026-12-02: demo mode
was on by default, a wrong password was accepted, any phone number
logged in, a role request parameter escalated privilege, and demo
tokens survived a mode flip. The clean scaffold fixed the three
criticals on 2026-12-03 (reset route deleted, demo mode off by
default, public default secret removed with fail-fast startup).
The fix is recorded in `KNOWN_LEGACY_PROBLEMS.md` section 6. This
platform must never reintroduce the pattern.

Controls that prevent recurrence:

- Demo mode is off by default. There is no demo login path in
  production. See `PRODUCT_SCOPE.md` section 7.
- A wrong password is rejected. There is no password bypass.
- Roles resolve server-side from the account and the tenant
  membership. Never from a request parameter. See ADR-011.
- Tokens issued under one mode do not survive a mode change.
  Session revocation is explicit and tested.
- Login validates input types strictly. No `String()` coercion
  of credentials. See QA-022.

### 12.2 Must-never-recur: QA-003 public default secret

QA-003, from the same QA run: a public default JWT secret meant
anyone who could read the repository could forge any token,
including a teacher token. QA-018 is the same root cause's second
symptom. QA-032 is silent secret fallback and uncaught startup
crashes.

Controls that prevent recurrence:

- No public fallback secret exists anywhere in the codebase.
- The server fails fast at startup without a real secret of
  sufficient length. It never starts with a default.
- Secrets come from environment or secret-manager storage only.
  Never commit credential files. See KNOWN_LEGACY_PROBLEMS
  section 1.6.
- Every credential that may have been exposed in the reference
  repositories is rotated. Rotation is advised in the reference
  inventory and is not this platform's code to write.
- Startup crashes are explicit and logged, never silent.

### 12.3 Other auth and session threats

| ID | Threat | STRIDE | Control | Status |
|---|---|---|---|---|
| A-1 | Passwords stored in plaintext, or hashed with a weak or unused algorithm. | I, E | Argon2id password hashing. No plaintext storage. No unused hash dependency. | Existing rule, `ARCHITECTURE.md` security baseline. Enforced in Phase 1. QA-019 is the failure this prevents. |
| A-2 | Password change reports success but changes nothing, or a numeric password bypasses the length check. | T, R | Password change verifies the current password, performs the change, and returns success only when the change happened. Strict input types and length checks. | Existing rule, from QA-009 and ADR-013. Enforced in Phase 1. |
| A-3 | A platform operator requests and reveals a user's password. | I, E | Passwords are hashed and never revealed. Reset flows only. The password-reveal workflow is rejected outright. | Existing rule, from the matrix module M. Enforced in Phase 1. |
| A-4 | Long-lived tokens with no revocation or logout. | S, E | Short-lived access tokens, refresh-token rotation and revocation, explicit logout. | Existing rule, `ARCHITECTURE.md` security baseline. Enforced in Phase 1. QA-017 is the failure this prevents. |
| A-5 | A session endpoint returns raw token claims to the caller. | I | The session endpoint returns a typed profile, never raw claims. | Existing rule, from QA-025. Enforced in Phase 1. |
| A-6 | A role is silently coerced when an invalid value is supplied. | E | Invalid role values are rejected with an error, never coerced. Enums for role and status. | Existing rule, from QA-026. Enforced in Phase 1. |
| A-7 | A privileged role has no second factor. | S, E | MFA support for privileged roles where feasible. Step-up auth for high-risk actions. | Future work: MFA lands with identity hardening after Phase 1. Step-up auth is specified in ADR-008 for biometric unlock. |
| A-8 | Biometric data is stored or sent to the backend. | I | Biometric unlock is device-local only. The OS matches. The app receives a result. Refresh credential lives in Keychain or Keystore. No biometric sample or template is stored or sent anywhere. | Existing rule, ADR-008. Enforced when mobile clients land. |
| A-9 | A brute-force attack runs against login with no lockout or delay. | S, D | Rate limiting and lockout on auth endpoints. Login attempts are logged and audited. | Existing rule, `ARCHITECTURE.md` security baseline. Enforced in Phase 1. QA-006 is the failure this prevents. |
| A-10 | Tokens, passwords, personal data, or message contents appear in logs. | I | Log redaction for tokens, passwords, personal data, and message contents. Structured logs carry correlation, tenant, module, operation, and error code, never payloads. | Existing rule, spec section 6. Enforced from Phase 1. |

## 13. Repudiation and audit threats

| ID | Threat | STRIDE | Control | Status |
|---|---|---|---|---|
| R-1 | A privileged action happens with no record of who did it. | R | Audit privileged actions and sensitive record access with tenant, actor, time, and workflow. | Existing rule, spec section 6. Phase 1 for config audit, Phase 5 for the full surface. |
| R-2 | A marks correction happens with no history, and nobody can tell what changed. | R, T | Correction history on marks, attendance, and configuration. Previous and new values are recorded. | Existing rule, spec module D. Enforced in Phase 2. |
| R-3 | An audit log is edited or deleted to hide abuse. | T, R | Audit events are append-only. No update or delete path exists for audit records. | Existing rule, `DOMAIN_MAP.md` section 3.19. Enforced in Phase 1. |
| R-4 | A support access grant has no reason, no time limit, and no audit trail. | R, E | Support access needs a reason, a time limit, and an explicit audit trail. Grants expire automatically. | Future work: support domain, Phase 5. |
| R-5 | A message edit or delete hides what was said. | R | Message edit and delete policy with audit history. The original content record is retained per retention policy. | Future work: communication domain, Phase 3. |

## 14. Denial of service and resource threats

| ID | Threat | STRIDE | Control | Status |
|---|---|---|---|---|
| D-1 | Large imports exhaust memory or block the API. | D | Streaming for large imports and exports. Pagination everywhere. Bounded request bodies. Import jobs run as bounded background jobs with progress and error downloads. | Existing rule, `ARCHITECTURE.md` resource budget. Import job surface is future work: support domain, Phase 5. |
| D-2 | A dashboard cache hides stale data instead of fixing the source. | T, I | Analytics reads one source of truth per domain. Cache freshness is a performance decision, not a correctness patch. | Existing rule, from KNOWN_LEGACY_PROBLEMS section 5.4. Enforced in Phase 5. |
| D-3 | An unbounded export of student data exhausts the server and leaks data. | D, I | Safe, audited exports with explicit formats and access control. Export requests are jobs, not synchronous responses. | Future work: analytics domain, Phase 5. |
| D-4 | Resource usage grows without characterization. | D | Resource envelope is 0.5 CPU and 512 MB initially. Load-test before claiming the envelope holds. Metrics cover goroutines, memory, DB pool, and queue depth. | Existing rule, `ARCHITECTURE.md` resource budget. Load testing is future work, before any envelope claim. |

## 15. Privacy and data-protection threats

| ID | Threat | STRIDE | Control | Status |
|---|---|---|---|---|
| P-1 | Student data is kept past its retention period. | I | Consent, document access, data retention, and correction workflows per tenant policy. Retention rules are tenant configuration. | Future work: students domain, Phase 2. |
| P-2 | A tenant health overview exposes student data to platform operators. | I | Tenant health shows operational health without unnecessary student data. | Future work: support domain, Phase 5. |
| P-3 | A backup or export copy escapes live access controls. | I | Backups are encrypted and access-controlled. Exports are audited with actor, scope, and format. | Future work: support and analytics domains, Phase 5. |
| P-4 | A parent or student sees another student's results through a shared view. | I | Result visibility rules and publication state are enforced server-side. Unpublished results are invisible to students and parents. | Future work: assessment domain, Phase 2. |
| P-5 | A notification or announcement targets the wrong audience. | I | Audience targeting is resolved through domain interfaces. Announcements carry audience selection, scheduling, and delivery tracking. | Future work: notifications domain, Phase 3. |

## 16. Residual risks and open items

- PostgreSQL row-level security policies are not yet written. The
  data-platform unit owns them in Phase 1. Until then, repository
  isolation and isolation tests are the only layers.
- MFA for privileged roles is not yet implemented. Password plus
  session controls are the interim defense.
- Malware scanning for uploads is not yet selected. Type sniffing,
  allowlists, and size limits are the interim defense.
- Push delivery is never guaranteed. Clients must reconcile inbox
  and history with the backend. This is a product property, not a
  bug to fix later.
- No physical iOS or Android devices exist in the sandbox. Biometric,
  FCM, and APNs flows are unverified on real hardware until the user
  runs them on a device. See `TRACK.md` blockers.
- No PostgreSQL exists in the sandbox yet. Isolation tests against a
  real database are blocked until the data-platform agent provisions
  one or documents a test-only alternative. See `TRACK.md` blockers.
