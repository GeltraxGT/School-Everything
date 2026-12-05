# DOMAIN MAP — Bounded Contexts

Status: Phase 0 domain map. Date: 2026-12-06.
Sources: spec `master-project-prompt-education-platform-v2.md`
sections 2, 3, 6; `ARCHITECTURE.md`; `docs/reference/FEATURE_COVERAGE_MATRIX.md`;
`docs/reference/KNOWN_LEGACY_PROBLEMS.md`.
Product scope lives in `../product/PRODUCT_SCOPE.md`. Threats live in
`../security/THREAT_MODEL.md`. Domain names, phase numbers, and role
names are identical across all three documents.

## 1. Rules that govern this map

- Each domain owns its handlers, business logic, repositories, models,
  DTOs, validation, tests, events, and module config. See
  `ARCHITECTURE.md` rule 1.
- Modules communicate through explicit interfaces and published
  contracts. No cross-module table writes. No reaching into another
  module's internals. See `ARCHITECTURE.md` rule 2.
- No circular dependencies. A domain may depend on
  `internal/platform/*` and `internal/shared/*`, and on another
  domain only through a published interface in the consuming module.
  See `ARCHITECTURE.md` rule 3.
- A domain owns its tables. Other domains read through its interface
  or through approved reporting views and event projections, never by
  direct SQL into its tables. See `ARCHITECTURE.md` rule 4.
- Tenant isolation sits at repository and query boundaries, not in
  controller filters. See `ARCHITECTURE.md` rule 5.
- Analytics and audit are event sinks. They consume events from every
  domain and no domain depends on them. This keeps the graph acyclic.
- Events carry opaque IDs, tenant ID, correlation ID, and minimal
  data. Consumers fetch authorized details through domain interfaces.
  See spec section 7.
- Phase numbers are fixed here. Phase 1 is identity and tenancy only.
  Phase 2-5 domains are mapped, not designed in detail.

## 2. Dependency graph

Read top to bottom. An arrow means the lower domain depends on the
upper one through a published interface or an event subscription.
Nothing points upward into a domain that already depends on it.

```text
platform tenancy (shared, no domain dependencies)
  identity
    institution
      admissions
        students
          guardians
          academics
            timetable
              attendance
              assessment
      finance
      communication
      notifications
      hostel
      library
      transport
      facilities
      hr
  analytics (event sink, depends on all domains by subscription only)
  audit (event sink, depends on all domains by subscription only)
  support (reads institution, audit, identity; no domain depends on it)
```

Dependency direction is checked by this rule. A domain may depend
only on a domain listed above it, on the platform layer, or on the
shared layer. Analytics, audit, and support sit at the bottom as
sinks and readers. No domain depends on them. That is what makes the
graph acyclic.

## 3. Domain entries

Each entry names owned data, the published interface and contract,
upstream and downstream dependencies, and the phase. Upstream means
this domain depends on it. Downstream means another domain depends
on this one. Event subscriptions are listed as downstream where the
consumer is an event sink.

### 3.1 institution

- Phase: 1.
- Owned data: tenant record, institution profile, campuses and
  branches, branding, tenant configuration (academic structure type,
  calendar, timezone, locale, grading, currency, policies, enabled
  modules, notification preferences), academic year, terms, semesters,
  holidays, working days, configuration audit history.
- Published interface: tenant registry read (tenant by ID, tenant by
  domain, enabled modules, campus list), configuration read (typed
  configuration values per tenant), configuration change events.
- Contract: `api/openapi/institution.yaml` (Phase 1), events
  `institution.tenant.created`, `institution.config.changed`,
  `institution.campus.created` in `api/events/`.
- Upstream: identity (authorization interface for configuration
  changes), platform tenancy (tenant registry storage).
- Downstream: every domain reads tenant configuration and enabled
  modules through this interface. Admissions, academics, finance,
  hostel, and notifications read configuration values. Support reads
  tenant health data.
- Notes: the tenant onboarding workflow carries approval and a
  config audit history, which the old flow lacked. See matrix
  module A.

### 3.2 identity

- Phase: 1.
- Owned data: user accounts, credentials (Argon2id hashes only),
  sessions and refresh tokens, device registrations for auth,
  role definitions, permission bundles, tenant memberships, scoped
  role assignments, invitations, password reset requests.
- Published interface: authenticate, refresh and revoke sessions,
  resolve roles and scopes for a user in a tenant, authorize a
  permission for a user in a tenant in a scope, invite and manage
  users, read memberships.
- Contract: `api/openapi/identity.yaml` (Phase 1), events
  `identity.user.created`, `identity.user.deactivated`,
  `identity.role.assigned`, `identity.session.revoked` in
  `api/events/`.
- Upstream: platform tenancy (tenant registry), institution
  (tenant existence for membership creation).
- Downstream: every domain calls the authorization interface.
  Admissions creates accounts from accepted applications.
  Students links accounts to student records. Communication
  authorizes conversation membership. Notifications reads device
  registrations and preferences.
- Notes: one identity domain replaces four parallel auth systems
  in the old backend. Roles resolve server-side from the account,
  never from the request. See QA-002 and ADR-011.

### 3.3 admissions

- Phase: 2.
- Owned data: enquiries, applications, application documents,
  review decisions, admission decisions, enrollment state
  transitions.
- Published interface: submit and review applications, decide
  admissions, enroll an accepted applicant (creates the student
  record through the students interface).
- Contract: `api/openapi/admissions.yaml` (Phase 2), events
  `admissions.application.submitted`,
  `admissions.application.decided`, `admissions.student.enrolled`
  in `api/events/`.
- Upstream: students (enrollment target), identity (account
  creation for admitted students), guardians (guardian linkage at
  enrollment), institution (academic year and terms).
- Downstream: students (receives enrollments), notifications
  (decision and enrollment events), analytics (enrollment events).

### 3.4 students

- Phase: 2.
- Owned data: student profiles, student identifiers and roll
  numbers, enrollment status, transfers, promotions, withdrawals,
  alumni status, emergency contacts, approved documents, consent
  records, data retention records, ID card issuance and revocation.
- Published interface: student record read (scoped by ownership),
  enrollment lifecycle transitions, identifier and duplicate
  detection, consent and retention operations.
- Contract: `api/openapi/students.yaml` (Phase 2), events
  `students.student.created`, `students.student.transferred`,
  `students.student.withdrawn`, `students.consent.changed` in
  `api/events/`.
- Upstream: identity (account linkage), guardians (relationship
  reads), institution (academic year, structure).
- Downstream: guardians (linked children), academics (rosters),
  attendance (session rosters), assessment (candidate lists),
  finance (invoice targets), hostel (resident roster), library
  (borrower records), transport (transport mapping), analytics
  (enrollment and lifecycle events).

### 3.5 guardians

- Phase: 2.
- Owned data: guardian profiles, parent-child relationships,
  relationship type and verification state, emergency contact
  priority, guardian consent grants.
- Published interface: guardian record read, relationship read
  (children of a guardian, guardians of a student), relationship
  verification.
- Contract: `api/openapi/guardians.yaml` (Phase 2), events
  `guardians.relationship.created`,
  `guardians.relationship.verified` in `api/events/`.
- Upstream: identity (guardian accounts), students (student
  records to link).
- Downstream: students (ownership checks consult relationships),
  finance (invoice recipients), communication (teacher-parent
  conversations), notifications (guardian notification targets),
  hostel (guardian approval for out-pass).

### 3.6 academics

- Phase: 2.
- Owned data: academic structures (grades and sections for
  schools; faculties, departments, programmes, courses, semesters,
  batches for higher education), subject and course catalogues,
  faculty assignments, class rosters, academic records per student
  per term.
- Published interface: structure read (grades, sections,
  programmes, courses), subject and course catalogue read, faculty
  assignment read and manage, roster read.
- Contract: `api/openapi/academics.yaml` (Phase 2), events
  `academics.structure.changed`,
  `academics.assignment.created`, `academics.roster.changed` in
  `api/events/`.
- Upstream: institution (academic year, terms, structure type),
  students (roster members), identity (staff accounts for
  assignments).
- Downstream: timetable (sections, subjects, assignments),
  attendance (session definitions), assessment (assessment
  subjects and candidates), HR (reads assignments for workload),
  analytics (academic structure events).

### 3.7 timetable

- Phase: 2.
- Owned data: timetable slots, room and lab allocations for
  academic slots, substitution records, schedule changes, conflict
  detection results.
- Published interface: timetable read per class, section, teacher,
  or room; slot create and change; substitution request and
  approval.
- Contract: `api/openapi/timetable.yaml` (Phase 2), events
  `timetable.slot.created`, `timetable.slot.changed`,
  `timetable.substitution.approved` in `api/events/`.
- Upstream: academics (sections, subjects, assignments,
  rosters), institution (calendar, working days, holidays).
- Downstream: attendance (sessions are tied to timetable slots),
  facilities (reads slot allocations for room usage), analytics
  (schedule events).

### 3.8 attendance

- Phase: 2.
- Owned data: attendance sessions, student attendance records,
  staff attendance records, late arrival and early departure
  states, absence reasons, correction requests and approval trails,
  attendance configuration per tenant.
- Published interface: mark attendance for a session, read
  attendance per student or per session, request and approve
  corrections, read attendance summaries.
- Contract: `api/openapi/attendance.yaml` (Phase 2), events
  `attendance.marked`, `attendance.corrected`,
  `attendance.absence.escalated` in `api/events/`.
- Upstream: timetable (sessions), students (roster), academics
  (sections), identity (staff roster for staff attendance),
  institution (attendance configuration).
- Downstream: notifications (absence and escalation events),
  analytics (attendance trends), guardians (read through the
  students interface, never directly).

### 3.9 assessment

- Phase: 2.
- Owned data: exam types, assessments (teacher-created tests and
  formal exams on one marks model), grading schemes and weightage,
  marks entries, moderation records, approvals, publication state,
  correction history, grade calculations, transcripts and
  report cards.
- Published interface: assessment create and manage, marks entry,
  moderation and approval, result publication, correction history
  read, transcript and report-card generation.
- Contract: `api/openapi/assessment.yaml` (Phase 2), events
  `assessment.marks.entered`, `assessment.marks.approved`,
  `assessment.results.published`, `assessment.marks.corrected`
  in `api/events/`.
- Upstream: academics (subjects, courses, rosters), students
  (candidates), institution (grading schemes, exam schedule).
- Downstream: notifications (publication events), analytics
  (performance trends), students (result visibility through the
  assessment interface with publication rules).

### 3.10 finance

- Phase: 3.
- Owned data: the single fee ledger, fee heads, fee plans,
  schedules, concessions, scholarships, fines, invoices, receipts
  (monotonic counter), payments, refunds, waivers, instalments,
  approval workflows, reconciliation records, finance audit trail.
- Published interface: invoice read and create, payment record
  against an invoice, refund and waiver approval, balance and
  outstanding read, fee category registration (hostel, transport,
  examination, library fines register as categories).
- Contract: `api/openapi/finance.yaml` (Phase 3), events
  `finance.invoice.issued`, `finance.payment.recorded`,
  `finance.refund.approved` in `api/events/`.
- Upstream: students (invoice targets), guardians (payers),
  institution (currency, fee configuration), hostel (hostel fee
  category), transport (transport fee category), library (fine
  category).
- Downstream: notifications (invoice and payment events),
  analytics (fee collection views, derived from the ledger),
  support (finance audit reads). Every fee view is derived from
  the single ledger. See ADR-012.
- Notes: one fee ledger replaces four disconnected fee systems.
  Teacher collection and parent payment write to the same ledger.
  See QA-011, QA-012, QA-013, QA-014.

### 3.11 communication

- Phase: 3.
- Owned data: conversations (direct, group, class, department,
  hostel, teacher-parent, student-teacher, staff, announcement),
  conversation memberships, messages (persisted in PostgreSQL
  before delivery), attachments metadata, message edit and delete
  history, reactions, pinned messages, read states, mute and
  archive settings, moderation records, reports and blocks,
  retention records.
- Published interface: conversation create and manage, membership
  manage, message send (idempotency key), message history read,
  search, edit and delete with audit, attachment fetch, read
  state update.
- Contract: `api/openapi/communication.yaml` (Phase 3), WebSocket
  event schema `api/events/communication.yaml`, events
  `communication.message.created`,
  `communication.conversation.created`,
  `communication.message.moderated` in `api/events/`.
- Upstream: identity (membership and authorization), students
  and guardians (audience resolution through published read
  interfaces), academics (class and department groups), hostel
  (hostel groups).
- Downstream: notifications (message-created events for delivery),
  audit (moderation and edit history events), analytics
  (communication usage events, content excluded).
- Notes: one communication domain replaces three parallel chat
  systems. Messages persist before live delivery. WebSocket is
  delivery, not the source of truth. See ADR-006 and ADR-012.
  Typing and presence are ephemeral and never stored as messages.

### 3.12 notifications

- Phase: 3.
- Owned data: notification records with lifecycle and retention,
  in-app inbox state, device registrations per user, installation,
  and platform, delivery status and retries, dead-letter records,
  templates with localization, user and tenant preferences, quiet
  hours, category policies, announcement delivery records,
  scheduled reminders.
- Published interface: notification inbox read and mark-read,
  preference manage (own preferences only), device registration
  and revocation, template read, delivery status read, scheduled
  reminder create.
- Contract: `api/openapi/notifications.yaml` (Phase 3), events
  `notifications.notification.created`,
  `notifications.delivery.failed`,
  `notifications.device.invalidated` in `api/events/`.
- Upstream: identity (users, device registrations, preferences),
  communication (message events), finance (invoice and payment
  events), assessment (publication events), attendance (absence
  and escalation events), admissions (decision events).
- Downstream: platform integrations (FCM, email, SMS adapters
  are called by this domain, never by other domains). No domain
  depends on notifications. It is a delivery sink for events.
- Notes: one push adapter. One notification record with a
  lifecycle. No parallel temporary-notification model. Push
  payloads contain minimal sensitive content. Delivery is never
  guaranteed. Clients reconcile inbox and history with the
  backend. See ADR-007.

### 3.13 hostel

- Phase: 4.
- Owned data: buildings, blocks, floors, rooms, beds, capacity,
  allocations, transfers, check-in and check-out records,
  occupancy history, warden and caretaker assignments, duty
  rosters, out-pass and leave requests with approvals and return
  confirmations, hostel attendance and roll-call, visitor records,
  complaints and maintenance tickets (hostel-scoped), mess menus,
  meal preferences, meal attendance, inventory and assets, issue
  and return records, incident reports.
- Published interface: building, room, and bed read; allocation
  manage; out-pass request and approval; roll-call mark; visitor
  register and check-in; complaint create; mess menu read; incident
  report create.
- Contract: `api/openapi/hostel.yaml` (Phase 4), events
  `hostel.allocation.created`, `hostel.outpass.approved`,
  `hostel.rollcall.marked`, `hostel.incident.reported` in
  `api/events/`.
- Upstream: students (resident roster), guardians (out-pass
  approval), identity (warden accounts), institution (hostel
  configuration), support (ticket creation interface for
  complaints and maintenance).
- Downstream: finance (hostel fee category registration),
  attendance (hostel attendance is separate from class
  attendance; no shared table), notifications (out-pass and
  incident events), analytics (occupancy events).
- Notes: new build. No reference evidence exists. No legacy
  constraint applies.

### 3.14 library

- Phase: 4.
- Owned data: catalogue, copies, circulation records, reservations,
  overdue notices, fines (as finance fee category entries, not a
  separate store).
- Published interface: catalogue search, issue and return,
  reservation create, overdue list, fine read.
- Contract: `api/openapi/library.yaml` (Phase 4), events
  `library.item.issued`, `library.item.returned`,
  `library.item.overdue` in `api/events/`.
- Upstream: students (borrowers), identity (librarian accounts),
  finance (fine category registration).
- Downstream: notifications (overdue events), analytics
  (circulation events).

### 3.15 transport

- Phase: 4.
- Owned data: routes, stops, vehicles, driver and attendant
  assignments, student transport mapping, vehicle documents,
  maintenance reminders.
- Published interface: route and stop read and manage, vehicle
  read and manage, student transport mapping read and manage,
  document expiry read.
- Contract: `api/openapi/transport.yaml` (Phase 4), events
  `transport.route.changed`,
  `transport.vehicle.document.expiring`,
  `transport.student.mapped` in `api/events/`.
- Upstream: students (transport mapping), guardians (notification
  targets for transport events), identity (driver accounts),
  institution (transport configuration).
- Downstream: finance (transport fee category registration),
  notifications (document expiry and route change events),
  analytics (transport events).
- Notes: new build for operations. The old system had only a
  transport fee configuration, no routes, stops, vehicles, or
  drivers.

### 3.16 facilities

- Phase: 4.
- Owned data: facilities, rooms, labs, equipment, bookings,
  maintenance records.
- Published interface: facility and room read, booking create and
  manage, maintenance request create.
- Contract: `api/openapi/facilities.yaml` (Phase 4), events
  `facilities.booking.created`,
  `facilities.maintenance.requested` in `api/events/`.
- Upstream: institution (campuses), timetable (slot allocations
  read for room usage), identity (booking users).
- Downstream: support (maintenance tickets), notifications
  (booking and maintenance events), analytics (facility usage).

### 3.17 hr

- Phase: 4.
- Owned data: staff profiles, employment records, department
  assignments, staff attendance records, leave requests, approvals,
  balances, document expiry reminders, workload records.
- Published interface: staff record read and manage, leave request
  and approval, leave balance read, document expiry read.
- Contract: `api/openapi/hr.yaml` (Phase 4), events
  `hr.staff.created`, `hr.leave.requested`, `hr.leave.approved`,
  `hr.document.expiring` in `api/events/`.
- Upstream: identity (staff accounts), academics (assignments
  read for workload), attendance (staff attendance events),
  institution (departments, campuses).
- Downstream: notifications (leave and document events), analytics
  (staff workload events), finance (payroll only if explicitly
  scoped; no dependency is created by this map).
- Notes: new build. No staff leave, staff attendance, or payroll
  workflow exists in any reference repo. Payroll is not invented
  here.

### 3.18 analytics

- Phase: 5.
- Owned data: derived views and projections only. No domain writes
  here. Attendance trends, enrollment trends, academic performance
  aggregates, fee collection aggregates (derived from the finance
  ledger), hostel occupancy aggregates, staff workload aggregates,
  operational summaries. Saved report definitions. Export job
  records.
- Published interface: report read per scope, trend read, export
  request (safe, audited export with explicit formats).
- Contract: `api/openapi/analytics.yaml` (Phase 5), consumes
  events from every domain through projections in `api/events/`.
- Upstream: every domain, by event subscription and approved
  reporting views only. Never by direct SQL into domain tables.
- Downstream: none. No domain depends on analytics.
- Notes: analytics reads one source of truth per domain. A shorter
  cache TTL is not a correctness fix. See KNOWN_LEGACY_PROBLEMS
  section 5.4. Absent marks stay distinct from zero. Rankings use
  competition ranking for ties. See matrix module D.

### 3.19 audit

- Phase: 1 for configuration audit. Phase 5 for the full audit
  surface.
- Owned data: append-only audit events (who changed what, when,
  under which tenant, from which authorized workflow), config
  change records, privileged action records, sensitive record
  access records, support access records.
- Published interface: audit event append (internal, event
  driven), audit read per tenant and scope, audit export (safe,
  audited).
- Contract: `api/openapi/audit.yaml` (Phase 1 for config audit,
  Phase 5 for the full surface), consumes events from every
  domain in `api/events/`.
- Upstream: every domain, by event subscription only.
- Downstream: none. No domain depends on audit. Support reads
  audit trails through this interface.
- Notes: audit is append-only. Audit events never contain secrets,
  passwords, tokens, or message contents. The log analyzer UI in
  Phase 5 is the read surface for this domain. See spec module L
  layer 4.

### 3.20 support

- Phase: 5.
- Owned data: helpdesk tickets with lifecycle (open, in progress,
  resolved, closed), ticket messages (server-set authorship),
  tenant health records (operational health without student data),
  failed job and outbox inspection records, integration health and
  webhook delivery status, data import job progress and error
  records, feature flags, tenant configuration history reads,
  support access grants (reason, time limit, audit trail), backup
  status and restore verification records.
- Published interface: ticket create and manage, tenant health
  read, job and outbox inspection with safe retry, integration
  health read, import job progress read, support access grant and
  revoke.
- Contract: `api/openapi/support.yaml` (Phase 5), events
  `support.ticket.created`, `support.ticket.resolved`,
  `support.access.granted` in `api/events/`.
- Upstream: institution (tenant health data), audit (audit reads),
  identity (support access grants and revocation), finance,
  communication, and others (ticket creation is offered through
  this interface; callers pass tenant, actor, and category).
- Downstream: none. No domain depends on support. Hostel and
  facilities create tickets through the support interface, which
  is a caller relationship, not a dependency of support on them.
- Notes: the old ticket system had no lifecycle and a spoofable
  author field (QA-021). Ticket IDs are UUID or ULID, never
  `Date.now()`. See QA-010.

## 4. Shared platform and cross-cutting concerns

These are platform infrastructure, not domains. They carry no
business rules. They live in `internal/platform/*` and
`internal/shared/*` per `ARCHITECTURE.md`.

- config: environment and secret-manager configuration. Fail fast
  at startup without a real secret. No public fallback secret.
- database: PostgreSQL access through pgx, one access approach,
  migrations through a maintained tool.
- httpserver: routing, correlation IDs, error envelope, pagination,
  request-size limits, rate limiting, CORS allowlists, secure
  headers.
- auth: Argon2id hashing, refresh-token rotation and revocation,
  session lifecycle.
- tenancy: tenant registry, tenant context propagation, isolation
  enforcement helpers at repository boundaries.
- authorization: permission checks, scope resolution, ownership
  rules.
- observability: structured logs, metrics, health endpoints,
  outbox depth and job observability, pprof behind protected
  access only.
- storage: one storage adapter, file metadata in PostgreSQL, bytes
  in S3-compatible storage, private by default, short-lived signed
  URLs.
- integrations: FCM, email, SMS, payment gateway adapters behind
  interfaces. Credentials server-side only.

## 5. Cross-domain rules

- A domain never writes to another domain's tables.
- A domain never reads another domain's tables by direct SQL.
- A domain reads another domain through its published interface or
  through an approved reporting view or event projection.
- Calculated values have one documented source of truth. Grades,
  balances, and attendance summaries are derived, never stored as
  parallel snapshots. See QA-011, QA-012, QA-014.
- Identifiers are UUID or ULID everywhere. Never millisecond
  timestamps. See QA-010.
- Status values are explicit enums with a migration strategy.
  Never free-text status strings. See QA-005.
- Updates use allowlisted fields. No mass assignment. See QA-005.
- An endpoint either performs its effect or returns an error.
  Never return success for an unperformed write. See QA-009 and
  the placeholder handler pattern in KNOWN_LEGACY_PROBLEMS
  section 3.5.
- Every write that needs a reliable side effect uses a transaction
  plus an outbox record. Retries use backoff. Failures go to a
  dead-letter record. See `ARCHITECTURE.md` rule 9.
