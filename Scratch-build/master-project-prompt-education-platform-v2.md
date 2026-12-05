# Master Project Prompt — Multi-Tenant School, College & University Management Platform

> **Purpose:** Give an autonomous coding team / coding agent a complete, execution-ready brief to design and build a new education-management platform from scratch. This is a product, architecture, engineering, UI exploration, testing, operations, and delivery specification — not a request to copy or migrate the old repositories.

---

## 0. Mission and operating rules

Build a production-minded, multi-tenant platform for **schools, colleges, universities, and institutions with hostels**. It must include the institution-facing web applications, mobile applications, shared backend, communication system, analytics, audit logs, operational monitoring, and administrative tooling.

The platform should be designed from first principles. The existing repositories are **reference material for feature discovery and workflow understanding only**. Do not copy their implementation, inherit their architecture, or assume their data model is correct.

### Non-negotiable rules

1. **Architecture before implementation.** Inspect the reference repositories, produce a feature inventory, domain map, architecture decision records (ADRs), threat model, data model, API contracts, and delivery plan before major coding.
2. **Pstack is the primary engineering workflow.** Use the connected `local-pstack` parent first for planning, execution strategy, parallel orchestration, implementation, testing, root-cause fixing, performance work, refactoring, and shipping. Treat its principles as the default engineering rules.
3. **Use `global-harness` as the skill router.** Route ECC as reference-only if useful, then Pstack, then the narrowest relevant domain skill. Do not read every skill in every bundle indiscriminately. Read only the leaf skills needed for the current task.
4. **Use Muse-connected skills deliberately.** Skills are available and connected according to the inventory supplied with this brief. Verify the actual skill path and read its instructions before relying on it. Do not claim a skill was used if it was not read and applied.
5. **Parallelize by bounded ownership.** Multiple agents may work simultaneously, but they must not edit the same files or shared contracts without an explicit owner and integration protocol.
6. **Test behavior, not implementation details.** Add unit, integration, contract, security, migration, and end-to-end tests as appropriate. A feature is not complete because it compiles.
7. **Prove it works.** Run the relevant tests, formatters, linters, static checks, build, and smoke tests. Report exact commands and results. Never claim PASS without evidence.
8. **Fix root causes.** Do not hide failing tests, weaken assertions, skip tests, add broad lint suppressions, or patch symptoms without explaining the cause.
9. **Keep the project resumable.** Maintain `TRACK.md`, `DECISIONS.md`, `ARCHITECTURE.md`, `TESTING.md`, and `CHANGELOG.md`. Update the track after every meaningful work unit.
10. **Ship progressively to GitHub.** Commit coherent, tested increments and push to the connected GitHub repository at agreed checkpoints. Never force-push, rewrite shared history, or commit secrets.
11. **Security and privacy by default.** Treat student, parent, staff, attendance, academic, financial, health, identity, and disciplinary data as sensitive. Apply least privilege, tenant isolation, auditability, retention rules, and secure defaults.
12. **Do not over-engineer the first deployment.** Begin with a modular monolith and a single deployable Go backend. Add distributed infrastructure only when a measured requirement justifies it.

### Success criteria

The result should be a coherent platform where a school, college, or university can configure its own academic structure and workflows without requiring a fork of the application. A tenant must never access another tenant's data. Web and mobile clients must share stable APIs and authorization rules. The system must remain operable on a very small server profile and have a clear path to scale horizontally.

---

## 1. Reference repositories — inspect, learn, do not copy

The following repositories exist under `all old-repos/`. Treat them as read-only reference sources unless the user explicitly authorizes otherwise.

```text
all old-repos/
├── Logs_Analyzer/        # 26 files, ~1.2 MB
│   ├── src/ (App.jsx, api.js, components/, pages/, utils/)
│   ├── public/, index.html, package.json, vite.config.js, vercel.json
│   └── README.md, screenshot-ui.png, banner.webp
│
├── school-backend/       # 347 files, ~73 MB
│   ├── server.js, package.json, Dockerfile, docker-compose.yml
│   ├── controllers/ (50+), models/ (50+), routes/ (60+)
│   ├── middleware/, services/, jobs/, scripts/, utils/, config/
│   ├── uploads/, Jelly_Reports/
│   └── .env, firebase-service-account.json, CREDENTIALS_TO_SHARE.txt
│
├── school-management/    # 233 files, ~9.8 MB
│   ├── app/, components/, hooks/, lib/, src/, styles/, public/
│   ├── package.json, next.config.mjs, tailwind.config.ts, tsconfig.json
│   └── API_OPTIMIZATION_SUMMARY.md, TEST_MARKS_IMPLEMENTATION_TRACKER.md
│
├── school_admin/         # 99 files, ~2.9 MB
│   ├── app/, components/, hooks/, lib/, images/, styles/, public/
│   └── package.json, next.config.mjs, tailwind.config.ts, tsconfig.json
│
└── school_app/           # 178 files, ~250 MB
    ├── app/, components/, config/, constants/, contexts/, hooks/
    ├── services/, scripts/, types/, utils/, assets/, ios/, logo/
    ├── app.json, eas.json, metro.config.js, package.json
    └── Firebase configuration files may exist in this reference tree
```

### Reference inspection procedure

- Inspect directory structure, README files, route names, model/schema names, screen names, feature trackers, and visible workflows.
- Search for features and business rules, not implementation snippets to transplant.
- Build a **Reference Feature Matrix** with columns: feature, reference repository, observed workflow, user roles, known edge cases, confidence, new-platform decision.
- Identify duplicated, inconsistent, incomplete, or unsafe behavior in the old projects.
- Do not copy `.env`, Firebase service-account JSON, API keys, signing keys, private certificates, production data, user uploads, or credentials.
- Never print secrets to terminal output, logs, reports, commits, prompts, or generated documentation.
- If a credential file is encountered, record only its existence and advise secure rotation if it may have been exposed. Do not open or reproduce its contents.
- Do not reuse the old Firebase setup blindly. Design a clean environment-specific configuration and secret-management strategy.
- The old projects are not the source of truth for the new schema. The new domain model must be justified independently.

### Required discovery outputs

Create:

- `docs/reference/REFERENCE_REPOSITORIES.md`
- `docs/reference/FEATURE_COVERAGE_MATRIX.md`
- `docs/reference/KNOWN_LEGACY_PROBLEMS.md`
- `docs/product/PRODUCT_SCOPE.md`
- `docs/architecture/DOMAIN_MAP.md`

The feature matrix must cover all relevant modules, including features that are not obvious from folder names.

---

## 2. Product scope and tenant model

### Institution types

Support at minimum:

- Schools: nursery through grade 12, configurable grades, sections, terms, houses, transport, parent relationships.
- Colleges: departments, programmes, courses, semesters, batches, credits, electives, internal assessment, labs, placements where enabled.
- Universities: faculties/schools, departments, programmes, multi-campus structure, academic regulations, research/administrative workflows where enabled.
- Hostels/residential campuses: buildings, blocks, floors, rooms, beds, allocations, wardens, visitors, leave, attendance, complaints, mess/meal operations, inventory, fees and incidents.

Do not hard-code a school-only class/section model. Use configurable academic structures and institution-specific capabilities.

### Multi-tenancy

Model the institution as the tenant boundary. Support:

- One tenant per institution initially, with optional multiple campuses/branches.
- Tenant-specific configuration, branding, academic calendar, timezone, locale, grading, currency, policies, enabled modules, and notification preferences.
- Platform-level operators who can support tenants without gaining unrestricted access to student records.
- Tenant-level owners and administrators.
- Campus-level, department-level, class/section-level, hostel-level, and resource-level scopes.
- Explicit cross-tenant isolation tests for every data-access path.

Use a clear authorization model combining role-based access control (RBAC) with scoped permissions/attributes where required. Do not rely only on frontend route hiding.

### Core user roles

Design for configurable roles, with common presets:

- Platform owner / platform support
- Institution owner / principal / director
- Institution administrator
- Campus administrator
- Academic coordinator / HOD / dean
- Teacher / faculty / instructor
- Class teacher / mentor / tutor
- Student
- Parent / guardian
- Accountant / finance officer
- Librarian
- Transport manager / driver
- Hostel warden / caretaker
- Security / gate staff
- HR / staff administrator
- IT / operations administrator
- Auditor / read-only reviewer

Users may have multiple roles and scoped assignments. A parent may be linked to multiple children; a staff member may work across departments or campuses. Model these relationships explicitly.

---

## 3. Product modules — one connected platform

Design modules as bounded domains inside one modular monolith. Each module owns its business rules and interfaces. Avoid circular dependencies.

### A. Platform and institution administration

- Tenant onboarding, institution profile, campuses, branding and configuration.
- Academic year, terms, semesters, calendars, holidays and working days.
- Institution type and module enablement.
- User invitations, identity lifecycle, role and permission management.
- Bulk import/export with validation, preview, error reports and rollback strategy.
- Configuration audit history.
- Subscription/plan limits only if required by the product.

### B. Admissions and student lifecycle

- Enquiry, application, document submission, review and admission decisions.
- Student profiles, guardian relationships, emergency contacts and approved documents.
- Enrollment, transfers, promotion, withdrawal, alumni status.
- Student identifiers and duplicate detection.
- Consent, document access, data retention and correction workflows.

### C. Academics and timetable

- Grades/classes/sections for schools.
- Faculties, departments, programmes, courses, semesters and batches for higher education.
- Subject/course catalogues, faculty assignments and class rosters.
- Timetable generation and conflict detection.
- Substitution, room/lab allocation and schedule changes.
- Attendance sessions, attendance corrections and approval trails.
- Academic calendar and exam schedule.

### D. Assessments, exams and results

- Exam types, assessments, grading schemes and configurable weightage.
- Marks entry, moderation, approvals, result publication and correction history.
- Grade calculations and transcript/report-card generation.
- Internal assessment, practical/lab assessment and credit-based results.
- Student/parent visibility rules and result publication notifications.
- Import/export and audit trails for result changes.

### E. Attendance and leave

- Student attendance, staff attendance and hostel attendance.
- Manual, QR, device or approved integration-based capture.
- Late arrival, early departure, absence reasons and correction requests.
- Parent notifications and escalation policies.
- Staff leave requests, approvals and balances.
- Hostel out-pass, overnight leave, return confirmation and guardian approval where configured.

### F. Fees and finance

- Fee heads, fee plans, schedules, concessions, scholarships and fines.
- Student/guardian invoices, receipts, outstanding balances and payment reconciliation.
- Refunds, waivers, instalments and approval workflows.
- Hostel, transport, examination and other optional fee categories.
- Payment gateway integration through an adapter; never store card data.
- Finance audit trail and exports.

### G. Communication and collaboration — first-class platform domain

Implement this as a shared service used by all institution modules, not as a standalone toy chat page.

**Conversation types**

- Direct one-to-one conversations.
- Small and large group conversations.
- Class/section groups.
- Department/faculty groups.
- Hostel block/room groups.
- Teacher-parent conversations.
- Student-teacher conversations, subject to institution policy.
- Staff/admin channels.
- Institution announcements and targeted broadcasts.
- Support/helpdesk conversations.

**Messaging features**

- Persistent text messages.
- Attachments: images, PDF and approved document types.
- Message edit/delete policy with audit history.
- Replies/threading if justified by UX.
- Reactions, pinned messages and search.
- Typing indicators and online presence.
- Sent/delivered/read states.
- Unread counts and per-conversation mute/archive settings.
- Moderation, report, block/restrict and retention controls.
- Message pagination and missed-message recovery.
- Rate limits, spam controls and attachment size/type limits.

**Important chat architecture rules**

- Persist a message in PostgreSQL before attempting live delivery.
- Use a transaction and an outbox record for reliable asynchronous side effects.
- WebSockets deliver live events to connected clients; REST APIs provide history, membership management, search and recovery.
- Use client-generated idempotency keys to prevent duplicate sends after retries.
- Authorize every conversation read, subscription, send, attachment fetch and membership change on the server.
- Never trust a client-provided tenant ID, user ID, role, channel name or conversation ID.
- Typing and presence events are ephemeral and should not be written as permanent chat messages.
- Offline recipients retrieve history from the database when they reconnect.
- Push notifications should contain minimal sensitive content; respect user preferences and lock-screen privacy.
- Add retention, export and deletion policies suitable for institutional records.

### H. Notifications and reminders — shared platform service

Support:

- In-app notification inbox.
- Push notifications for Android and iOS.
- Web push only if required and explicitly designed.
- Email and SMS adapters where needed.
- Scheduled reminders and recurring notices.
- Announcement delivery and audience targeting.
- Delivery status, retries, invalid device token cleanup and dead-letter/error visibility.
- User-level and tenant-level notification preferences.
- Quiet hours, category preferences and role-specific policies.
- Deep links into the relevant app screen.
- Notification templates with localization.
- Deduplication and idempotency.

**Flutter / mobile push approach**

- Flutter receives remote notifications with `firebase_messaging`.
- Use `flutter_local_notifications` for local presentation and scheduled/local notification UX where appropriate.
- Android uses FCM delivery and the Android notification permission flow on supported OS versions.
- iOS requires Push Notifications capability, APNs configuration, permission handling, correct entitlements and background-mode configuration only where required.
- The Go backend uses the Firebase Admin Go SDK or a carefully isolated FCM HTTP v1 adapter.
- Keep service-account credentials and APNs credentials out of the mobile app and source control.
- Store device registrations per user, installation and platform. Support multiple devices per user, token rotation, logout/revocation and invalid-token cleanup.
- Test foreground, background, terminated, permission-denied, token-refresh and deep-link flows on real devices.
- Do not promise guaranteed push delivery. The app must reconcile its notification inbox and chat history with the backend.

### I. Hostel and residential operations

- Hostel buildings, blocks, floors, rooms, beds and capacity.
- Allocation, transfer, check-in/check-out and occupancy history.
- Student eligibility, room preferences and allocation approvals.
- Warden/caretaker assignment and duty rosters.
- Out-pass/leave requests, approvals, guardian notification and return confirmation.
- Hostel attendance and roll-call.
- Visitor registration, approvals and check-in/out.
- Complaints, maintenance tickets, escalation and resolution.
- Mess menus, meal preferences, meal attendance and optional billing.
- Inventory/assets, issue/return and stock checks.
- Incident reports and controlled access.
- Hostel fees and financial reconciliation.
- Emergency announcements and broadcast workflows.

### J. Library, transport, facilities and services

Build as configurable modules:

- Library catalogue, circulation, reservations, overdue notices and fines.
- Routes, stops, vehicles, driver/attendant assignments, student transport mapping.
- Vehicle documents and maintenance reminders.
- Facilities, rooms, labs, equipment, booking and maintenance.
- Helpdesk/service requests and escalation.

### K. HR and staff administration

- Staff profiles, employment records and department assignment.
- Attendance, leave, timetables and workload.
- Document expiry reminders and controlled document storage.
- Payroll integration only if explicitly scoped; do not invent a payroll engine without requirements.

### L. Analytics, reports and operational insight

Create distinct analytics layers:

1. **Institution analytics:** attendance trends, enrollment, academic performance, fees, hostel occupancy, staff workload and operational summaries.
2. **Operational logs:** structured application events, request IDs, errors, audit events and background-job outcomes.
3. **System monitoring:** CPU, memory, goroutines, database pool, latency, throughput, WebSocket connections, queue/outbox lag and error rates.
4. **Audit trails:** who changed what, when, under which tenant and from which authorized workflow.
5. **Log analyzer UI:** filters, saved searches, correlation IDs, error grouping, time ranges and safe export.

Do not confuse product analytics, audit logs, application logs and infrastructure metrics. They have different retention, access and privacy requirements.

### M. Admin and support operations

- Tenant health overview without exposing unnecessary student data.
- Failed job/outbox inspection and safe retry controls.
- Integration health and webhook delivery status.
- Data import job progress and error downloads.
- Feature flags and tenant configuration history.
- Audit log review and support access with reason, time limit and explicit audit trail.
- Backup status and restore verification.

---

## 4. Recommended architecture

### Architectural style

Start with a **modular monolith** in Go, not microservices. Keep clear internal boundaries and ports/adapters so a domain can be extracted later if real scale or organizational needs justify it.

### High-level topology

```text
React Web Apps                         Flutter Mobile Apps
(Admin / Staff / Parent / Student)     (Android / iOS)
          |                                  |
          +------------- HTTPS --------------+
          |                                  |
          +---------- WebSocket -------------+
                             |
                      Go Application
                  (single deployable first)
                             |
       +---------------------+---------------------+
       |                     |                     |
  Domain Modules        Realtime Gateway       Background Workers
       |                     |                     |
       +---------------------+---------------------+
                             |
                  PostgreSQL (primary store)
                             |
             +---------------+----------------+
             |               |                |
         S3 storage      Outbox/jobs      Optional cache
         attachments    in PostgreSQL    only if justified
             |
     External adapters: FCM/APNs, email, SMS,
     payment gateway, maps, import/export
```

### Suggested Go project structure

Adapt names after domain discovery, but preserve domain ownership:

```text
cmd/
  server/
  worker/
internal/
  platform/
    config/
    database/
    httpserver/
    auth/
    tenancy/
    authorization/
    observability/
    storage/
    integrations/
  domains/
    institution/
    identity/
    admissions/
    students/
    guardians/
    academics/
    timetable/
    attendance/
    assessment/
    finance/
    communication/
    notifications/
    hostel/
    library/
    transport/
    facilities/
    hr/
    analytics/
    audit/
    support/
  shared/
    clock/
    ids/
    pagination/
    validation/
    events/
    errors/
migrations/
api/
  openapi/
  events/
apps/
  web-admin/
  web-portal/
  mobile/
docs/
scripts/
tests/
```

Do not create empty packages for every possible module on day one. Establish the module boundary and implement vertical slices in priority order.

### Domain boundaries and dependency rules

- Domain modules own their entities, use cases, validation and persistence interfaces.
- Shared platform code provides infrastructure, not business rules.
- Communication and notifications consume domain events through explicit interfaces; other domains must not reach into their tables.
- Analytics reads from approved queries, reporting views or event projections; it must not become a second source of truth.
- Audit records are append-oriented and access-controlled.
- Avoid a generic “god service” or one giant `utils` package.
- Avoid circular imports and direct cross-domain database writes.
- Use an outbox pattern for durable events that must be published after a transaction.
- Use explicit transaction boundaries and document consistency expectations.

---

## 5. Resource budget: 0.5 CPU and 512 MB RAM

Treat this as a strict initial deployment constraint, not a claim that every workload will fit. A school platform with many concurrent WebSocket users, reports and background jobs may exceed it. Measure with realistic load tests and define a safe concurrency envelope.

### Initial deployment principles

- One Go API process and a tightly bounded worker loop initially.
- PostgreSQL may be managed separately; if colocated, reserve memory for it explicitly.
- Avoid Redis, Kafka, RabbitMQ, Elasticsearch and multiple always-on services until a measured requirement justifies them.
- Use PostgreSQL for durable state, outbox jobs and modest queue workloads initially.
- Bound goroutines, worker counts, request bodies, WebSocket payloads and database connections.
- Use pagination and indexed queries; never load an entire class, message history or report into memory.
- Use streaming for large imports/exports and file uploads.
- Avoid generating large PDFs or analytics reports inside latency-sensitive request handlers.
- Set request deadlines, idle timeouts, read/write limits and graceful shutdown.
- Use compression selectively; measure CPU cost.
- Cache only measured hot data, with a clear invalidation strategy.
- Avoid unbounded in-memory presence maps or notification buffers.
- Keep logs structured but prevent high-volume debug logs in production.
- Configure database pool limits for the CPU/memory budget and verify with load tests.

### Initial technology choices

| Concern | First choice | Add something else only when |
|---|---|---|
| HTTP server | Go `net/http` | A router improves clarity; Chi is a lightweight option |
| Routing | `net/http` patterns or Chi | Route complexity warrants it |
| JSON | `encoding/json` | Profiling proves serialization is a bottleneck |
| Logging | `log/slog` | A collector/export pipeline is needed |
| Runtime metrics | `runtime/metrics` | External metrics collection is needed |
| Profiling | `net/http/pprof` behind protected access | Never expose pprof publicly |
| Tests | `testing`, `httptest` | Specialized test tooling adds clear value |
| WebSockets | `coder/websocket` | Standard library does not provide WebSocket protocol support |
| Database | PostgreSQL + `pgx` or `database/sql` | Choose one access approach and keep it consistent |
| Migrations | A maintained migration tool | Do not hand-edit production schema |
| Push | FCM via Firebase Admin Go SDK / HTTP v1 adapter | Another provider is required |
| Mobile | Flutter packages | Choose packages based on verified platform support |
| Files | S3-compatible object storage | Local disk only for development/test |
| Queue | PostgreSQL outbox + bounded worker | Throughput/latency proves a broker is necessary |
| Cache | None initially | Repeated hot reads are measured and need caching |

### Go versus Rust versus Node/Python

Use Go for the core backend because it offers a practical balance of low memory overhead, simple concurrency, fast builds and maintainability. Rust may provide tighter control and strong performance, but it increases implementation complexity and is not necessary for this product's initial workload. Node.js and Python remain valid for separate tooling or data tasks, but avoid splitting the core business backend across languages without a concrete reason.

---

## 6. Data model, security and privacy requirements

### Data modelling

- Use UUID/ULID or another consistent opaque identifier strategy.
- Include tenant scope in all tenant-owned records and access paths.
- Use foreign keys and unique constraints where appropriate.
- Add indexes based on actual query patterns.
- Use explicit status enums or constrained values with migration strategy.
- Include `created_at`, `updated_at`, and actor/audit metadata where appropriate.
- Use soft deletion only when business/legal retention requires it; do not make every table soft-deletable by default.
- Store file metadata and object keys in PostgreSQL, not file bytes.
- Keep a documented source of truth for calculated values such as grades, balances and attendance summaries.

### Security baseline

- Password hashing using a modern password-hashing algorithm.
- Secure session/token lifecycle, refresh rotation and revocation.
- MFA support for privileged roles where feasible.
- Server-side authorization on every endpoint and WebSocket event.
- Tenant isolation at repository/query boundaries, not merely controller filters.
- CSRF protection where cookie-based browser sessions are used.
- CORS allowlists, secure headers, rate limiting and request-size limits.
- Input validation and output encoding.
- Secure file upload: type sniffing, size limits, malware scanning integration if available, private objects and short-lived signed URLs.
- Secrets from environment/secret manager; never commit `.env`.
- Audit privileged actions and sensitive record access.
- Redact tokens, passwords, personal data and message contents from logs.
- Backups, restore tests, retention and incident response plan.
- Threat model for student/guardian data, payments, chat, exports and support access.

---

## 7. API and event contract strategy

- Publish OpenAPI specifications for REST APIs.
- Publish a versioned WebSocket event schema.
- Use consistent error envelopes, pagination and validation errors.
- Include request/correlation IDs across HTTP, WebSocket, jobs and logs.
- Use idempotency keys for retried writes such as payments, message sends and imports.
- Version public APIs deliberately; avoid breaking mobile clients that may not update immediately.
- Generate typed client models only after API contracts stabilize.
- Document authentication, tenant selection, permission checks and rate limits for every module.

### Example event envelope

```json
{
  "event_id": "opaque-event-id",
  "event_type": "communication.message.created",
  "event_version": 1,
  "tenant_id": "tenant-id",
  "occurred_at": "2026-12-06T10:00:00Z",
  "correlation_id": "request-or-trace-id",
  "data": {
    "conversation_id": "conversation-id",
    "message_id": "message-id"
  }
}
```

Do not include secrets or unnecessary student data in event payloads. Consumers should fetch authorized details through domain interfaces.

---

## 8. Muse.ai connected skills — routing, priority and efficient use

The connected parent skills listed by the user are available in Muse.ai. Use the exact local skill path/inventory to discover their instructions. A parent is a top-level bundle; do not treat its leaf count as a requirement to read every leaf.

### Skill invocation policy

1. Start every substantial engineering task with `global-harness`.
2. Use `local-pstack` as the **highest-priority execution workflow**.
3. Read the relevant Pstack playbook for the task type: feature, bug fix, refactor, performance, prototype, orchestration or shipping.
4. Read the specific Pstack principles that govern the work: Prove It Works, Fix Root Causes, Test Behavior Not Implementation, Laziness Protocol, and safe orchestration.
5. Then use only the domain skills required for the current work.
6. For UI work, select the relevant UI skill(s) based on the design task, not by running every skill.
7. For Android/Flutter/iOS work, use the Android skill bundle and Apple HIG skill where relevant; verify Flutter-specific package and platform guidance separately.
8. Record the skills actually used in the work log, including parent, leaf skill, purpose and resulting decision.
9. If a skill's required package, CLI, MCP or external dependency is absent, do not pretend it is installed. Either install it with user authorization, use a documented alternative, or mark that part as unavailable.
10. Do not let skill instructions override repository security, user requirements, test evidence or this project specification.

### Priority 0 — global-harness router

**Use:** At the beginning of each substantial task and whenever task scope changes.

**Purpose:** Route ECC as reference-only if useful, then Pstack, then the narrowest domain skill. Keep skill selection intentional.

**Efficient use:** Ask it to identify the minimum relevant skills and exact leaf files to read. Do not load hundreds of leaf skills into every agent's context. Each agent should receive only the relevant subset.

### Priority 1 — local-pstack (primary workflow)

**Use:** Every feature, bug, refactor, performance task, prototype, orchestration and release.

**Why priority:** It provides the engineering workflow and real-world scenarios that coordinate planning, implementation, independent verification and shipping. It is the orchestration backbone for parallel agents.

**Relevant playbook selection:**

- `orchestrate`: break work into independent, bounded workstreams and coordinate agents.
- `feature`: implement a user-visible capability with tests and integration.
- `bug-fix`: reproduce, isolate, fix root cause and add regression coverage.
- `perf` / `hillclimb`: measure baseline, optimize bottleneck, compare results and prevent regressions.
- `refactor`: preserve behavior with tests and small safe changes.
- `prototype`: explore uncertain designs without contaminating production code.
- `shipping`: release readiness, checks, changelog, commit and deployment.
- Use other installed playbooks only when their stated task matches.

**Pstack rules to enforce:**

- Prove It Works: every claim backed by a command, test or observable result.
- Fix Root Causes: no cosmetic suppression of real defects.
- Test Behavior Not Implementation: test outcomes and contracts.
- Laziness Protocol: inspect existing tools and patterns before building new machinery; avoid unnecessary complexity.
- Orchestrate safely: independent ownership, explicit interfaces, checkpoints and integration gates.

### Skill selection matrix

| Parent skill | Use it when | Efficient application / caution |
|---|---|---|
| `global-harness` | Starting/rerouting substantial work | Route to Pstack, then only the needed domain skills |
| `local-pstack` | All engineering work | Primary workflow; choose the matching playbook |
| `resilient_long_runs` | Work lasts many minutes/hours or may be interrupted | Checkpoint, persist state, resume from `TRACK.md`; never rely on transient context |
| `local-skills` | UI review across layout, type, color, accessibility, writing and UX | Use as a multi-lens review; apply relevant leaf skills |
| `designer-skills` | Research, product UX, design critique, design systems and UX decisions | Large bundle: read only the leaf relevant to the current question |
| `local-apple-design-skill` | iOS/iPadOS/macOS interaction and native-feeling mobile UI | Review navigation, controls, platform conventions, accessibility and HIG |
| `local-astryx` | React web screens using the Astryx React component system | Prefer real installed components; check version and API before coding |
| `shadcn` | React web component composition or shadcn migration | Use actual installed package/registry; do not merely imitate component names |
| `local-prototyper-ui` | Accessible dialogs, popovers, menus, toasts and primitives | Verify Base UI package availability; avoid fake APIs or hand-built stand-ins without reason |
| `local-panelui` | React Native / Expo or PanelUI web/mobile component work | Verify target package is installed; do not assume native components work in Flutter |
| `local-opensourceui` | Fast exploration of copyable React/Next UI patterns | Inspect copied code; independently fix contrast, semantics and keyboard issues |
| `ui-sdk` | Agent-operable UI, UI SDK patterns and accessibility testing | Verify package availability and framework compatibility before using |
| `design-taste-frontend` | Reduce generic/AI-looking UI and improve copy/visual restraint | Use as a taste lens, then verify hierarchy, accessibility and usability |
| `local-emil-design-eng` | Component polish, interaction details and animation decisions | Apply focused guidance; avoid unnecessary motion |
| `interface_polish` | Final UI quality review | Fast polish pass and verdict before acceptance |
| `local-make-interfaces-feel-better` | Improve tactile feel, spacing, radii, type and touch targets | Use during polish; preserve consistency |
| `motion_design` | Motion design and animation audit | Decide whether motion helps; include reduced-motion fallback |
| `local-12-principles-of-animation` | Meaningful animation choreography | Apply selectively; do not animate every element |
| `local-accessible-animation` | Reduced-motion and motion accessibility | Include full, reduced and static behavior tiers |
| `local-animate` | Staged entrances and editorial timing | Use for targeted transitions, not global decoration |
| `local-component-contracts-figma` | Figma variables/component sets from contract JSON | Use when design tokens/components need a Figma contract |
| `balise-visual-references` | Collect and analyze visual references | Extract transferable principles; do not copy a reference wholesale |
| `awwwards-inspiration` | High-level visual inspiration research | Its full value depends on the Awwwards MCP; if unavailable, label output as text-only inspiration |
| `oil-ui` | Explore and compare design directions | Useful for 3-direction exploration; run contrast and interaction checks after |
| `android/skills` | Android platform, performance, navigation, permissions, profiler, ANR and testing | Select exact Android leaf skills; Flutter is not Jetpack Compose, so validate Flutter-specific implementation |
| `free_game_asset_sourcing` | Only if the platform later contains game-like assets | Verify license, format and usage rights |
| `generated_sprite_verification` | Only for generated sprite assets | Not a general UI or app test tool |

### Efficiency rules for skill use

- **Do not invoke all 27 parents for every task.** It increases context, cost and contradictory advice.
- Use Pstack + one domain skill + one reviewer skill as the normal pattern.
- For UI exploration, use a small design pod: `oil-ui` or `designer-skills` for directions, `local-skills` for multi-lens critique, `local-apple-design-skill` for Apple surfaces, and `interface_polish` for final polish.
- For Flutter/iOS, add `android/skills` only for Android-specific concerns and `local-apple-design-skill` for Apple platform review. Verify Flutter packages and iOS setup from their official documentation.
- For backend work, Pstack is primary; use relevant language/database/security skills if present in the local inventory.
- Skills are guidance, not evidence. Tests and runtime behavior decide whether work passes.
- Record skill selection in `docs/skills/SKILL_USAGE_LOG.md`.

---

## 9. Multi-agent engineering — parallel work without interference

Use Pstack orchestration. Agents should operate as independent contributors with explicit boundaries. The goal is parallel progress, not multiple agents editing the same files.

### Roles

A recommended team:

1. **Lead architect / orchestrator**
   - Owns architecture, scope, task graph, interfaces, ADRs and integration.
   - Does not casually edit every module.
   - Assigns bounded tasks and resolves conflicts.

2. **Reference researcher**
   - Read-only inspection of `all old-repos/`.
   - Produces feature matrix and workflow findings.
   - Never copies implementation into the new codebase.

3. **Backend foundation agent**
   - Owns Go application bootstrap, config, database connection, migrations framework, health endpoints and common middleware.

4. **Domain agents**
   - Each owns one bounded domain, such as identity/tenancy, academics, finance, hostel, communication or notifications.
   - Each owns its package directory, tests and domain documentation.

5. **Web UI agents**
   - Each owns a separate app route, screen family or design prototype directory.
   - Uses agreed design tokens and API contracts.

6. **Flutter agent**
   - Owns Flutter app architecture, navigation, device registration, notification handling and mobile UI.

7. **QA / test agent**
   - Writes independent unit, integration, contract, security and end-to-end tests.
   - Does not silently modify feature code to make tests pass.
   - Reports reproducible failures to the owning agent.

8. **Security reviewer**
   - Reviews tenant isolation, authorization, secrets, file access, logs, data exposure and threat model.

9. **Performance / operations reviewer**
   - Measures CPU, RAM, database connections, latency, goroutines, WebSockets and worker load.

10. **Release / GitHub integrator**
    - Integrates approved work, runs full checks, prepares changelog and pushes tested checkpoints.
    - Only this role or the lead should perform shared-branch integration unless a different policy is agreed.

### Work allocation rules

- Assign each agent a unique ownership area and list exact allowed directories/files.
- One agent owns shared API contracts, common database migrations and shared design tokens at a time.
- Other agents may propose changes through a contract request or pull request; they must not independently edit shared files.
- Do not assign two agents to the same file.
- Prefer separate worktrees or branches per agent. If the environment cannot create isolated worktrees, use separate branches/directories and do not let agents share a mutable working tree.
- Give every task a stable ID, acceptance criteria, dependencies, file ownership and test command.
- Agents must announce interface changes before implementation.
- Keep shared contracts backward-compatible until the integration checkpoint.
- Merge small increments frequently; avoid long-lived divergent branches.
- The lead resolves conflicts; agents do not overwrite one another's work.
- No agent may push directly to the protected main branch.
- No agent may run destructive commands, reset another agent's branch, or modify another agent's files.
- Avoid parallelizing tightly coupled schema/API work. First agree the contract, then split implementation.

### Example task board

| Workstream | Owner | Allowed area | Depends on |
|---|---|---|---|
| Reference feature inventory | Research agent | `docs/reference/` | None |
| Go foundation | Backend agent A | `cmd/`, `internal/platform/` | Architecture contract |
| Identity + tenancy | Backend agent B | `internal/domains/identity/`, `tenancy/` | DB conventions |
| Academics | Backend agent C | `internal/domains/academics/` | Identity contract |
| Communication | Backend agent D | `internal/domains/communication/` | Identity + event contract |
| Notifications | Backend agent E | `internal/domains/notifications/` | Event contract |
| Flutter foundation | Mobile agent | `apps/mobile/` | API/auth contract |
| Web admin UI | Web agent A | `apps/web-admin/` | UI tokens |
| Student/parent UI | Web agent B | `apps/web-portal/` | UI tokens |
| Independent QA | QA agent | `tests/`, test reports | Contracts + running builds |
| Integration | Lead/release agent | Shared integration | All task PRs |

### Required agent handoff format

Each agent must report:

```text
TASK ID:
OWNER:
SCOPE:
FILES OWNED:
FILES CHANGED:
CONTRACTS USED:
DECISIONS:
IMPLEMENTED:
TESTS RUN:
TEST RESULTS:
KNOWN LIMITATIONS:
BLOCKERS:
NEXT SAFE STEP:
COMMIT / BRANCH:
```

### Integration loop

1. Lead defines task and interface.
2. Agent reads Pstack task playbook and only relevant domain skill.
3. Agent inspects existing code and tests.
4. Agent implements a small vertical slice.
5. Agent runs focused tests and static checks.
6. Independent QA agent reviews behavior and adds/executes tests.
7. Agent fixes root causes and reruns checks.
8. Lead reviews API/schema/security compatibility.
9. Integrator merges the branch.
10. Full affected test suite and build run.
11. Update `TRACK.md`, `CHANGELOG.md` and relevant docs.
12. Commit and push the verified checkpoint.
13. Continue with the next slice.

---

## 10. UI exploration — create 10–12 genuinely different designs

Before committing to the final visual system, create **12 distinct scratch design directions** for the main web admin dashboard and a representative mobile screen. These are visual prototypes only, not 12 production implementations.

The user must be able to compare them side by side and choose a direction. Do not silently pick one.

### Design exploration requirements

- Create 10–12 materially different directions, not color swaps of one layout.
- Each direction must have a distinct information hierarchy, navigation model, density, typography, spacing, component language and visual personality.
- Use the same realistic sample data and core task scenario so comparisons are fair.
- Include at least one dashboard overview, one student/profile or academic detail view, and a mobile adaptation or companion screen for each direction.
- Use realistic institutional data labels, empty states, loading states, error states and permissions.
- Do not invent actual institution metrics and present them as real. Mark prototype data as sample/demo data.
- Keep the prototypes isolated under `design-explorations/` or another dedicated folder. They must not contaminate production components.
- Each design must have its own README with rationale, strengths, weaknesses, accessibility considerations, responsive behavior and implementation cost.
- Add screenshots at consistent viewport sizes.
- Include a comparison page or gallery to navigate between all concepts.
- Do not use generated images as a substitute for functional UI prototypes.

### Suggested 12 directions

1. **Quiet Academic Editorial** — calm, typographic, content-first, generous whitespace; suited to principals and academic leaders who review reports.
2. **Modern Institutional Workspace** — structured professional SaaS dashboard with strong navigation and dense operational information.
3. **Data Operations Console** — high information density, filters, tables, logs and monitoring; suited to IT/admin and operations teams.
4. **Warm Human-Centered Campus** — approachable colors, friendly language and student/parent-focused hierarchy.
5. **Apple-Inspired Native Clarity** — restrained materials, clear grouped lists, careful typography and platform-aware mobile behavior; do not imitate Apple branding.
6. **Modular Card Workspace** — configurable dashboard panels and role-specific widgets; assess whether cards add value or create clutter.
7. **Timetable-First Academic Planner** — calendar/grid-centered experience for teachers, students and coordinators.
8. **Finance and Records Precision** — high legibility, tabular numbers, status clarity, audit-friendly forms and transaction workflows.
9. **Campus / Hostel Operations Board** — occupancy, rooms, visitor activity, out-passes, complaints and duty status.
10. **Compact Utility Interface** — fast keyboard-friendly workflows, minimal decoration and high task throughput.
11. **Accessible High-Contrast System** — strong contrast, clear focus, large touch targets and reduced visual ambiguity.
12. **Hybrid Adaptive System** — combine the best proven elements from the strongest directions into a coherent system, only after the comparison and user selection.

### Required design rationale

For each direction explain:

- Target roles and jobs-to-be-done.
- Information architecture and navigation model.
- Visual hierarchy and density.
- Typography, color and spacing principles.
- Component strategy and responsive behavior.
- Accessibility and keyboard/touch behavior.
- Strengths and trade-offs.
- Risks for large datasets and long workflows.
- Estimated implementation complexity.
- Which modules it suits best and which it does not.
- Why it may or may not be the final platform direction.

### UI skill workflow

For each design pass:

1. `global-harness` routes the task.
2. `local-pstack` uses the prototype/orchestration workflow.
3. `oil-ui` can explore multiple directions and check DESIGN.md conflicts.
4. `designer-skills` or `balise-visual-references` can inform research and transferable principles.
5. `local-skills` reviews layout, typography, colors, accessibility, writing and UI.
6. `local-apple-design-skill` reviews iOS-native surfaces and interactions.
7. `local-emil-design-eng`, `motion_design`, `local-accessible-animation` and `interface_polish` are used selectively for interaction polish and motion.
8. Independent visual QA checks screenshots at fixed viewports and keyboard/touch interactions.
9. The user chooses a direction before the production design system is locked.

Do not combine all 12 into one incoherent design. The hybrid is a thirteenth implementation only if the user approves combining selected principles.

### UI acceptance checks

- WCAG-oriented contrast checks; target WCAG 2.2 AA for normal text and controls where applicable.
- Visible keyboard focus and logical tab order.
- Semantic HTML and accessible names.
- Touch targets suitable for mobile use.
- Responsive behavior at agreed desktop, tablet and phone widths.
- Empty, loading, error, success and disabled states.
- Reduced-motion support.
- No dead buttons, fake links or decorative controls that look interactive.
- Tables and charts remain usable with large datasets.
- Realistic content does not break layout.
- Checkers must report exact defects and screenshots; a green score is not a substitute for human review.

---

## 11. Testing strategy — continuous, layered and adversarial

Testing must be part of each implementation task, not a final phase.

### Go backend

- Unit tests for domain rules and validation.
- Repository tests against a real test PostgreSQL instance.
- HTTP handler tests with `httptest`.
- API contract tests.
- Migration up/down or forward-compatibility tests as appropriate.
- Tenant isolation tests across all repositories and handlers.
- Authorization matrix tests for roles/scopes.
- Concurrency tests for attendance, message sends, fee payments and allocation conflicts.
- Idempotency and retry tests.
- Outbox failure/recovery tests.
- Fuzz tests for parsers and risky input boundaries where appropriate.
- Race detector on relevant packages.
- Benchmarks for hot paths, but only report measured results.

### Flutter / iOS / Android

- Unit tests for state and business logic.
- Widget tests for forms, navigation, loading/error/empty states and permission flows.
- Integration tests for authentication, deep links, push notifications and chat.
- Platform tests on real iOS and Android devices for push and background behavior.
- Accessibility and text scaling checks.
- Offline/reconnect and poor-network tests.

### React web

- Component tests for key interactions.
- Route and authorization tests.
- API contract tests.
- End-to-end workflows for admissions, attendance, results, fees, chat, hostel and admin operations.
- Responsive visual regression screenshots.
- Keyboard and screen-reader-oriented checks.

### System-level scenarios

Test realistic scenarios, not only happy paths:

- Parent has two children in different classes.
- Teacher works across two sections and multiple subjects.
- Student transfers campus during a term.
- University student changes electives.
- Warden manages more than one hostel block.
- Hostel student requests overnight leave and does not return on time.
- Admin attempts to access another tenant's student record.
- User is removed from a group while connected by WebSocket.
- A mobile device loses connectivity and reconnects after several messages.
- FCM token rotates or becomes invalid.
- Push permission is denied.
- Duplicate payment/message request is retried.
- Outbox worker stops midway and resumes.
- Database connection pool is exhausted.
- A report is requested during peak attendance.
- A user with limited permissions tries to download an attachment URL.
- A staff member changes role while an old session remains active.

### Definition of done

A task is done only when:

- Acceptance criteria are met.
- Tests are added and pass.
- Security and tenant boundaries are checked.
- Formatting, linting and static checks pass.
- Build succeeds.
- Relevant docs and `TRACK.md` are updated.
- No known regression is hidden.
- Evidence is recorded in the handoff.

---

## 12. Observability, logs, analytics and monitoring

Implement observability as a first-class platform capability.

### Structured application logs

Use Go `log/slog` initially. Include:

- Timestamp and severity.
- Service/version/environment.
- Request ID and correlation ID.
- Tenant ID only where safe and necessary.
- Actor ID only where safe and necessary.
- Domain/module and operation.
- Error code and safe error context.
- Duration/status for HTTP and job operations.

Never log passwords, auth tokens, service-account credentials, payment secrets, private message bodies, uploaded document contents or unnecessary personal data.

### Metrics

Use native Go runtime metrics and a small internal metrics interface. Track:

- Process CPU and memory.
- Heap allocation and GC pauses.
- Goroutine count.
- HTTP request count, latency and error rate.
- Database pool usage and query latency.
- WebSocket active connections and disconnects.
- Message send/delivery failures.
- Outbox queue depth and oldest-event age.
- Worker job counts, retries and failures.
- Push delivery attempts and invalid-token counts.
- Import/export job duration and failure counts.

Use OpenTelemetry/Prometheus-compatible exporters only when needed by the deployment and supported by the chosen environment. Do not add a heavyweight observability stack to a 512 MB instance without sizing it.

### Health endpoints

- `/health/live`: process is alive.
- `/health/ready`: dependencies needed to serve traffic are ready.
- `/health/startup`: optional startup completion.
- Protect diagnostic endpoints. Never expose pprof or internal metrics with sensitive labels publicly.

### Logs Analyzer

Build the log analyzer as a separate UI surface backed by a safe query API. It should support time filters, severity, module, correlation ID, grouped errors, saved searches and export permissions. Avoid giving ordinary school users access to infrastructure logs.

---

## 13. GitHub workflow and progressive delivery

### Repository setup

- Create a new repository only after the user confirms its name and visibility if it does not already exist.
- Keep the new project separate from `all old-repos/`.
- Add `.gitignore`, `.editorconfig`, license decision, contribution guide and security policy as appropriate.
- Protect the default branch.
- Require CI checks before merge.
- Use feature branches or isolated worktrees per agent.
- Never commit secrets, `.env`, Firebase service-account files, signing keys, private data, uploads, build artifacts or local databases.

### Commit strategy

Use small, descriptive, task-linked commits, for example:

```text
docs: add domain architecture and reference feature matrix
chore: bootstrap Go modular monolith
feat(identity): add tenant-scoped authentication
feat(communication): persist direct messages
feat(notifications): register mobile installations
test(tenancy): cover cross-tenant access denial
perf(api): bound database pool and worker concurrency
```

### Progressive push checkpoints

Push after each coherent, tested milestone:

1. Documentation and architecture baseline.
2. Repository skeleton and CI.
3. Database/migration foundation.
4. Identity and tenancy vertical slice.
5. First academic workflow.
6. Communication and notifications vertical slice.
7. Hostel vertical slice.
8. Finance and reporting vertical slices.
9. Web/mobile app foundations.
10. Monitoring, security and performance baseline.
11. Release candidate and deployment docs.

Before every push:

- Check `git status`.
- Inspect diff and staged files.
- Run relevant tests and checks.
- Scan for secrets.
- Update `TRACK.md` and `CHANGELOG.md`.
- Commit only files owned by the task.
- Push the feature branch.
- Open/update a PR or use the agreed integration flow.
- Never claim a push succeeded unless the Git operation reports success.

### CI pipeline

At minimum:

- Formatting.
- Lint/static analysis.
- Unit tests.
- Integration tests where infrastructure is available.
- Build.
- Dependency/security checks.
- Secret scanning.
- Migration validation.
- Frontend typecheck/lint/tests/build.
- Flutter analyze/tests/build for supported targets.

---

## 14. Delivery phases and gates

### Phase 0 — discovery and planning

- Inspect reference repositories safely.
- Build feature matrix and legacy findings.
- Define user roles and permissions.
- Define institution configuration model.
- Write domain map, ADRs, threat model and data model.
- Produce implementation roadmap and task graph.

**Gate:** User/lead approves product scope and architecture before large-scale implementation.

### Phase 1 — foundation

- New repository and CI.
- Go application bootstrap.
- Configuration and secrets strategy.
- PostgreSQL migrations and transaction conventions.
- Identity, tenancy and authorization.
- Structured logging, health endpoints and baseline tests.

**Gate:** Cross-tenant isolation tests pass.

### Phase 2 — academic core

- Institution/campus setup.
- Academic year, classes/sections or programme/semester structures.
- Students, guardians, staff and enrollment.
- Timetable and attendance.
- Assessment and results.

**Gate:** End-to-end school and college workflows pass.

### Phase 3 — communication and mobile delivery

- Conversations, membership and messages.
- WebSocket delivery and reconnect recovery.
- Notification inbox and outbox.
- Device registration and FCM/APNs delivery.
- Flutter push handling and deep links.

**Gate:** Online/offline chat, retries, device revocation and tenant isolation pass.

### Phase 4 — hostel and campus operations

- Hostel structure, allocations, wardens and occupancy.
- Out-pass, visitor, attendance, complaints and mess.
- Transport, library and facilities as prioritized.

**Gate:** Complete student/warden/admin workflows pass.

### Phase 5 — finance and analytics

- Fee plans, invoices, payments, receipts and reconciliation.
- Institution analytics and report generation.
- Audit logs and log analyzer.
- Operational monitoring.

**Gate:** Financial idempotency, auditability and report correctness pass.

### Phase 6 — UI selection and production hardening

- Deliver 10–12 scratch design directions.
- Present comparison and rationale.
- User selects direction.
- Build final React and Flutter design systems.
- Accessibility, responsive, performance and security hardening.
- Load test against the 0.5 CPU / 512 MB target.
- Deployment, backup and restore runbooks.

**Gate:** User approves the visual direction and release evidence supports deployment.

---

## 15. Project tracking and documentation

Maintain these files continuously:

```text
TRACK.md
  Current phase, completed tasks, in-progress tasks, blockers,
  next actions, agent owners, last verified commit.

DECISIONS.md
  Architecture decisions, alternatives, trade-offs, date and status.

ARCHITECTURE.md
  System overview, module boundaries, dependencies and deployment.

docs/
  reference/
  product/
  architecture/
  security/
  api/
  database/
  testing/
  operations/
  skills/
  ui-explorations/

CHANGELOG.md
  User-visible and operational changes by milestone.

TESTING.md
  Commands, test layers, local dependencies and known gaps.

docs/skills/SKILL_USAGE_LOG.md
  Skill parent/leaf, agent, purpose, decision influenced and date.
```

At every context switch or long-running handoff, update `TRACK.md` with exact next steps and current branch/commit. A new agent must be able to resume from the files without relying on chat history.

---

## 16. Final master instruction to the coding team

Work as a coordinated senior engineering organization, not as a code generator.

Start with the reference repositories and product discovery. Do not immediately generate the whole application. Use Pstack as the primary workflow and `global-harness` as the router. Choose the minimum relevant Muse-connected skills for each task and record their use. Prioritize a secure modular monolith in Go, PostgreSQL as the durable source of truth, WebSockets for real-time communication, and FCM/APNs delivery for mobile push. Keep the initial deployment within the 0.5 CPU / 512 MB constraint through bounded concurrency and measured resource budgets.

Use multiple specialized sub-agents in parallel only when tasks have explicit ownership boundaries and stable contracts. Isolate their branches/worktrees, test their work independently, integrate through reviewed checkpoints, and update GitHub progressively. Do not allow concurrent edits to shared files or migrations without coordination.

Create 10–12 genuinely different UI scratch designs, document and justify each one, show them together for comparison, and wait for the user's choice before locking the production visual system.

Build incrementally in vertical slices. For every slice: plan, implement, test, review, fix root causes, verify, document, commit and push. Maintain resumable project tracking. Never report a feature, test, deployment or push as complete without evidence.

The final result must be a cohesive school, college, university and hostel platform with shared identity, tenant isolation, academics, finance, communication, push notifications, mobile apps, analytics, audit logs, monitoring and support operations — designed as one system with clear module boundaries and a measured path to scale.



---

# Version 2 Addendum — 20-Agent Execution, Architecture, Biometrics, Encryption, and 15 UI Concepts

This addendum is authoritative where it expands or clarifies earlier instructions. Preserve the original project requirements and apply the following additions.

## 1. Parallel execution model: 20 specialized sub-agents

Use **20 active specialist sub-agents at peak concurrency**, coordinated by one lead/orchestrator agent. The orchestrator is not counted among the 20. Do not launch 20 agents merely to maximize a number: keep them busy on independent, contract-defined work and reduce concurrency when dependencies or review capacity make it counterproductive.

### Agent roster and ownership

| # | Sub-agent | Primary ownership | Required output |
|---:|---|---|---|
| 1 | Architecture & system contracts | Domain boundaries, architecture decisions, API/event contracts, dependency map | Architecture diagrams, ADRs, OpenAPI/event schemas |
| 2 | Identity, access & tenant security | Authentication, RBAC/ABAC, tenant context, session lifecycle | Auth module, permission matrix, isolation tests |
| 3 | Academic core backend | Institutions, campuses, academic years, departments, programs, classes, courses, sections | Go domain modules and migrations |
| 4 | Student lifecycle backend | Admissions, enrolment, student/guardian profiles, transfers, documents | Go APIs, workflows, tests |
| 5 | Finance backend | Fee plans, invoices, payments, concessions, receipts, reconciliation | Finance module, audit and idempotency tests |
| 6 | Hostel & campus operations backend | Hostels, rooms/beds, allocations, mess, visitors, transport, assets | Operations modules and workflows |
| 7 | Communication backend | In-app notifications, chat, WebSocket gateway, message history, read states | Messaging APIs, events, delivery/retry tests |
| 8 | Analytics & reporting backend | Aggregations, dashboards, exports, scheduled reports | Query contracts, report jobs, performance evidence |
| 9 | Data platform & database | PostgreSQL schema quality, migrations, indexes, backup/restore, query plans | Migration pipeline, data integrity and load tests |
| 10 | Security & cryptography | Threat model, encryption design, key lifecycle, secure storage contracts, security review | Threat model, security controls, abuse-case tests |
| 11 | React dashboard foundation | Web app shell, routing, design tokens, component contracts, accessibility | Dashboard foundation and design-system package |
| 12 | Dashboard product modules | Admin, admissions, academics, finance, hostel, staff workflows | Working web screens wired to agreed contracts |
| 13 | Dashboard analytics & observability UI | Analytics, logs, audit views, health/monitoring dashboards | Analytics and operations UI |
| 14 | Flutter foundation & shared app architecture | Flutter structure, navigation, state, networking, offline/error patterns | Shared Flutter foundation and platform contracts |
| 15 | Flutter student & parent experience | Student/guardian home, attendance, timetable, results, fees, notices, chat | Student/parent app flows |
| 16 | Flutter staff & administrator experience | Staff attendance, class tools, approvals, notices, operations | Staff/admin app flows |
| 17 | iOS platform integration | Face ID/device authentication, Keychain, APNs configuration, deep links, iOS lifecycle | iOS integration and physical-device test evidence |
| 18 | Android platform integration | Android biometric prompt, Keystore, FCM configuration, permissions, lifecycle | Android integration and physical-device test evidence |
| 19 | Quality engineering & independent verification | Unit, integration, contract, tenant-isolation, E2E, accessibility, regression | Independent test reports; reproducible defects |
| 20 | SRE, integration & release engineering | CI/CD, environments, deployment, observability, release gates, integration coordination | Pipelines, deployment manifests, runbooks, release evidence |

The lead/orchestrator maintains the project plan, resolves ownership disputes, approves contract changes, sequences integration, and prevents agents from silently changing shared interfaces.

### How to make 20 agents efficient rather than chaotic

1. **Architecture before parallel coding.** Agent 1 publishes bounded contexts, dependency rules, data ownership, API contracts, event schemas, naming conventions, and a module dependency graph before dependent implementation begins.
2. **One owner per file/module.** Assign explicit paths and ownership. No two agents edit the same files concurrently unless the orchestrator explicitly coordinates a handoff.
3. **Isolated workspaces.** Give each coding agent its own Git worktree/branch. Do not let agents overwrite a shared working tree.
4. **Contract-first integration.** Publish OpenAPI schemas, event definitions, DTOs, error formats, pagination conventions, tenant context rules, and versioning rules before parallel consumers build against them.
5. **Dependency-aware waves.** Start independent workstreams together. Block only work that genuinely depends on an unfinished contract. Use mocks/stubs generated from approved contracts where appropriate.
6. **Small, reviewable changes.** Agents commit focused changes, attach test output, and open PRs. No giant end-of-project branches.
7. **Independent verification.** Agent 19 tests behavior and security boundaries rather than approving an implementation because its author says it works. The orchestrator does not waive failed tests to keep parallel work moving.
8. **Integration budget.** Reserve meaningful capacity for contract reviews, integration, regression fixes, and deployment. If reviewers or CI become the bottleneck, pause new coding rather than increasing merge pressure.
9. **Daily checkpoint artifacts.** Every agent updates its task status, branch/PR, changed paths, decisions, tests run, known defects, blockers, and next step in the project tracker.
10. **No false completion.** A task is complete only when its acceptance criteria pass in CI and the integrated application—not merely the agent's isolated branch—works.

### Measuring parallel efficiency

Track:
- Lead time from task start to merged, verified change.
- Cycle time spent waiting on dependencies/reviews.
- PR rework rate and merge-conflict rate.
- Contract mismatch and integration defect counts.
- Test pass rate and escaped regression rate.
- Work completed per agent-day, adjusted for review and integration cost.
- Build/test queue time and CI reliability.

Compare 20-agent throughput against a smaller baseline using the same scope and acceptance criteria. Do not claim linear speedup. If coordination overhead, rework, or integration defects rise faster than verified throughput, reduce active concurrency or split the work into better-isolated tasks.

## 2. Architecture direction and implementation boundaries

Use a **modular monolith first**, with independently testable Go modules and explicit domain boundaries. Do not start with a large microservice fleet. The deployment can separate workers, WebSocket handling, or scheduled jobs when operational evidence justifies it, while preserving clear module contracts.

### Proposed high-level architecture

```text
Flutter iOS / Android                 React Web Admin
         |                                  |
         +------------ HTTPS ---------------+
                          |
                 API Gateway / Go HTTP API
                          |
       +------------------+-------------------+
       |                  |                   |
  Identity & Tenant   Academic Domains   Communication
       |                  |                   |
       +------------------+-------------------+
                          |
                 Application Services
                          |
       +------------------+-------------------+
       |                  |                   |
   PostgreSQL         Object Storage       Job Workers
       |                                      |
  Tenant-scoped data                    Push / Email / Reports
                                              |
                                      FCM -> APNs / Android
                          |
                 WebSocket Realtime
                          |
                 Chat / Live Events

Cross-cutting: audit logs, structured logs, metrics, traces,
rate limits, secrets management, backups, alerting, CI/CD.
```

### Architectural rules

- Model institutions as tenants, with explicit tenant context resolved and authorized on every request. A user may belong to more than one institution; never assume one global tenant per account.
- Enforce tenant scoping in service/repository boundaries and consider PostgreSQL Row-Level Security as defense in depth. Test cross-tenant reads, writes, exports, background jobs, caches, WebSocket subscriptions, and file access.
- Keep domain ownership clear: each module owns its tables and business rules. Cross-module access must use published application interfaces/events, not arbitrary table writes.
- Use PostgreSQL as the primary relational source of truth. Add Redis only when a measured need exists (cache, distributed rate limiting, ephemeral coordination); do not make it mandatory for the first deployment.
- Use object storage for uploaded documents/media with private-by-default access, short-lived signed URLs, malware scanning where appropriate, and tenant-aware authorization.
- Use an outbox pattern for reliable domain events and notification jobs. Make payment, admission, and other retryable operations idempotent.
- Use REST/JSON for ordinary app operations and WebSockets for realtime chat/live updates. Store chat history and authorization in the backend; WebSocket connectivity is not the source of truth.
- Keep background work outside request handlers. Use bounded queues, retries with backoff, dead-letter handling, and observable job states.
- Define API versioning, error envelopes, pagination, filtering, sorting, and idempotency conventions centrally.
- Design for a constrained initial deployment, but load-test the real stack. Measure CPU, memory, DB connections, goroutines, p95/p99 latency, queue depth, WebSocket connections, and notification delivery. Do not promise that every feature will fit in 0.5 CPU / 512 MB without measured evidence.

## 3. Biometric re-login reduction: Face ID and Android biometrics

Add a secure **biometric app-unlock / session re-entry** feature so users do not need to type their account password repeatedly after the first successful login.

### iOS

- Support Face ID through the operating system's Local Authentication APIs and Flutter's maintained `local_auth` integration (verify current package/platform support before implementation).
- Configure the required iOS usage description and Face ID entitlement/capability correctly.
- Store refresh credentials only in the iOS Keychain using appropriate access-control settings. Where appropriate, require successful device-owner authentication to access the protected credential.
- Do not store face images, face templates, biometric samples, or biometric secrets in the app or backend.

### Android

- Use Android's system BiometricPrompt through a maintained Flutter plugin/platform integration.
- Support strong biometrics such as fingerprint or face authentication when the device and OS classify them as suitable. Do not assume every Android face-unlock implementation meets the platform's strong-biometric security level.
- Use Android Keystore-backed cryptographic protection for device credentials where supported.
- Provide device PIN/pattern/password fallback according to product security policy and OS capabilities.

### Shared authentication behavior

1. User signs in with the normal secure account flow on a new device.
2. Explain and request consent to enable biometric unlock; do not force it.
3. Register the device and issue short-lived access tokens plus rotating, revocable refresh credentials.
4. Store refresh credentials in Keychain/Keystore-protected storage. A successful local biometric/device-owner check unlocks access to the credential; the app then refreshes the server session.
5. On refresh-token rotation, replace the stored credential securely and invalidate/revoke the prior token according to the server policy.
6. Support biometric enrollment changes, device passcode changes, revoked devices, expired sessions, server-side logout, account suspension, and lost-device recovery.
7. Provide password-based re-authentication fallback when biometrics are unavailable, disabled, locked out, or fail.
8. Require fresh authentication for high-risk actions such as changing payout/bank details, exporting sensitive records, changing security settings, or performing privileged administration.
9. Allow users/admins to view and revoke trusted devices/sessions. A server logout or administrator revocation must invalidate future refreshes even if local biometric unlock still succeeds.
10. Never treat a biometric success alone as proof that a server session is valid. The backend must still validate the refresh token, device/session status, account status, and authorization.

**Privacy rule:** biometric matching is performed by the device operating system. The app and backend receive an authentication result, not biometric data. Never build a custom face-scanning database or upload fingerprints/face templates.

### Acceptance tests

- First login works without biometrics.
- User can opt in/out in settings.
- Face ID works on supported physical iPhones; unsupported/simulator cases degrade gracefully.
- Android fingerprint and supported strong face biometrics work through system prompts.
- PIN/passcode/password fallback works according to policy.
- Invalid, expired, rotated, replayed, and revoked refresh tokens are rejected.
- Lost-device revocation blocks future refreshes.
- Biometric enrollment changes and OS lockout are handled safely.
- No biometric samples, secrets, or raw credentials appear in logs, analytics, crash reports, backups, or ordinary preferences.
- Sensitive actions trigger step-up authentication.

## 4. Encryption, secrets, and data protection

Create a threat model and data classification before implementing cryptography. Use well-reviewed platform and library primitives; **never invent custom encryption algorithms or protocols**.

### Transport and storage

- Enforce HTTPS/TLS for all client/API traffic and secure WebSocket connections (`wss`). Disable cleartext production traffic.
- Encrypt database volumes, object storage, backups, snapshots, and persistent disks at rest using managed encryption where available.
- Use envelope encryption with keys managed by a KMS or equivalent managed key-management system for highly sensitive data and application-level encrypted fields where justified.
- Keep encryption keys separate from encrypted data. Define key access policies, rotation, revocation, recovery, and audit trails.
- Store device refresh credentials in iOS Keychain and Android Keystore-backed secure storage, not ordinary preferences or plaintext files.
- Hash passwords with a modern password-hashing algorithm such as Argon2id (or a carefully configured, supported alternative). Never encrypt passwords reversibly.
- Encrypt especially sensitive fields at application level when the threat model requires it. Document which fields, why, and how search/indexing/reporting will work without weakening protection.
- Use private object buckets and short-lived signed links; verify authorization before issuing links.
- Protect exports, generated reports, local caches, temporary files, and backups to the same standard as primary records.
- Apply least-privilege access to production data and keys; separate developer, staging, and production secrets.

### Operational controls

- Use a secrets manager or deployment secret store. Never commit `.env`, service-account JSON, Firebase private keys, signing keys, API tokens, or production credentials.
- Redact passwords, tokens, session IDs, payment data, personal documents, and sensitive student information from logs and telemetry.
- Maintain audit trails for access to sensitive records, administrative actions, exports, permission changes, and device/session revocation.
- Define retention, deletion, backup expiry, incident response, breach notification, and access-review procedures.
- Add dependency scanning, secret scanning, static analysis, container/image scanning, and security regression tests to CI.
- Document threat assumptions and limitations. Encryption at rest does not protect data from an already-authorized compromised application process; authorization, device security, monitoring, and operational controls remain necessary.

## 5. Fifteen completely scratch-built UI design directions

Create **15 genuinely different visual design concepts**, not 15 color variations of one dashboard. Each concept must cover both:
- A representative React web dashboard experience.
- A corresponding Flutter mobile experience with layouts adapted to phone interaction, not merely shrunk desktop screens.

This means 15 design directions, each represented on web and mobile. Build prototypes from scratch using the agreed domain requirements and design primitives. Existing repositories, component libraries, and skill bundles may be studied for inspiration or evaluated as references, but do not copy their screens or treat them as the final design.

### The 15 design directions

1. **Institutional Swiss Grid** — precise typography, strict alignment, restrained color, high information density.
2. **Modern Academic Editorial** — editorial hierarchy, generous whitespace, strong headings, calm academic character.
3. **Neo-Brutalist Campus** — bold geometry, confident borders, expressive typography, deliberately unconventional hierarchy while preserving usability.
4. **Soft Spatial / Glass** — layered surfaces, depth, translucent panels used sparingly and accessibly.
5. **Warm Human-Centered** — warm neutrals, friendly shapes, approachable student/parent workflows.
6. **Data Command Center** — dense but readable operational dashboards, live status, tables, monitoring, keyboard-first desktop.
7. **Minimal Native Productivity** — platform-aware patterns, fast task completion, low visual noise, excellent mobile ergonomics.
8. **Color-Coded Academic Atlas** — clear visual identities for schools, departments, courses, grades, terms, and student states.
9. **Modern Financial Operations** — precise money hierarchy, reconciliation, fee states, invoices, receipts, and audit visibility.
10. **Campus Wayfinding System** — maps, locations, hostel/campus navigation, room and facility context.
11. **Cardless Information Architecture** — strong grids, rows, dividers, typography, and tables instead of excessive cards.
12. **Modular Bento Workspace** — configurable role-based workspaces with carefully varied module sizes and clear priorities.
13. **Accessible High-Contrast Utility** — robust contrast, scalable typography, visible focus, reduced-motion support, and clear states.
14. **Playful Student Companion** — expressive but mature student-facing mobile experience, progress, schedules, achievements, and notices.
15. **Premium Institutional Suite** — refined enterprise identity, subtle motion, polished tables, navigation, and responsive layouts.

### Required prototype coverage for every direction

- Web: login/session entry, admin overview, student directory/detail, attendance, timetable, fees/payment status, analytics/reporting, audit/logs or system health.
- Flutter: login/biometric re-entry, student/parent home, timetable, attendance, results, fee status, notifications, chat, profile/security settings.
- Include realistic empty, loading, error, permission-denied, offline, and success states.
- Include light/dark mode where it makes sense, accessibility checks, responsive breakpoints, and motion/reduced-motion behavior.
- Use representative realistic sample data, not lorem ipsum or arbitrary charts.
- Keep the same task and content across concepts so comparison is fair.

### Evaluation and selection

Score each direction using the same rubric:
- Task completion speed and clarity.
- Information hierarchy and scanability.
- Accessibility and contrast.
- Mobile ergonomics and platform fit.
- Data-dense screen usability.
- Visual distinctiveness and consistency.
- Component reuse and maintainability.
- Performance and implementation complexity.

Provide screenshots or runnable prototypes, a concise rationale, rubric scores, and trade-offs. Do not silently choose a winner. Recommend the strongest two or three, explain why, and wait for the product owner to select the final direction before applying it across the entire platform. Once selected, consolidate the chosen direction into one design system and remove prototype-only duplication.

## 6. Updated project acceptance checklist

The project is not ready for release until all of the following are evidenced:

- [ ] 20-agent ownership plan, isolated workspaces, dependency graph, contracts, and integration gates are documented.
- [ ] 15 distinct scratch-built design directions exist, each with web and Flutter representations.
- [ ] Product owner has reviewed the concepts and selected the production design direction.
- [ ] First-login and biometric re-entry flows are implemented and tested on supported physical iOS and Android devices.
- [ ] Password/passcode fallback, token rotation, device revocation, and step-up authentication are tested.
- [ ] Threat model, data classification, encryption/key-management plan, and secret-handling rules are reviewed.
- [ ] Tenant isolation and role authorization tests cover APIs, jobs, exports, files, chat, caches, and realtime subscriptions.
- [ ] CI runs unit, integration, contract, E2E, security, and regression suites.
- [ ] Deployment, backup/restore, monitoring, alerting, incident response, and rollback procedures are documented.
- [ ] Performance and resource claims are supported by repeatable measurements on the intended deployment profile.

