# PRODUCT SCOPE — Scratch-build Education Platform

Status: Phase 0 product scope. Date: 2026-12-06.
Sources: spec `master-project-prompt-education-platform-v2.md` sections
2, 3, 6; `ARCHITECTURE.md`; `docs/reference/FEATURE_COVERAGE_MATRIX.md`
(82 rows, Adopt 24 / Adapt 48 / Reject 10); `docs/reference/KNOWN_LEGACY_PROBLEMS.md`.
This document defines what the platform is, who uses it, and what Phase
0/1 covers. It does not design Phase 2-5 domains in detail. Domain
boundaries and phases live in `../architecture/DOMAIN_MAP.md`. Threats
live in `../security/THREAT_MODEL.md`. Names, phases, and role names
are identical across all three documents.

## 1. What the platform is

One connected platform for institutions that teach, house, and
administer students. One Go modular monolith serves React web clients
and Flutter mobile clients. One PostgreSQL store holds durable state.
Tenant equals institution. A user may belong to several tenants.

The platform replaces five disconnected reference systems with one
system per concept. The reference matrix records the rejects that
shape this scope. Database-per-school tenancy is rejected. Four
parallel fee systems are rejected. Three parallel chat systems are
rejected. Two parallel marks systems are rejected. The school
marketplace is rejected. Password reveal is rejected. OneSignal as a
second push provider is rejected. WhatsApp as a chat transport is
rejected. A parallel temporary-notification model is rejected. Legacy
chat routes kept beside the new one are rejected.

## 2. Institution types

Four institution types are supported. The type selects the academic
structure, the capability set, and the default module enablement. The
type is configuration, not a separate codebase.

### 2.1 School

Nursery through grade 12. Configurable grades, sections, terms,
houses, transport, and parent relationships. Academic structure is
grade, section, subject. Terms and academic years are configurable.
Houses are optional.

### 2.2 College

Departments, programmes, courses, semesters, batches, credits,
electives, internal assessment, labs, and placements where enabled.
Academic structure is department, programme, course, semester, batch.
Credit-based results apply. Electives are configurable per programme.

### 2.3 University

Faculties or schools, departments, programmes, multi-campus structure,
academic regulations, and research or administrative workflows where
enabled. A university is one tenant with several campuses. Faculties
group departments. Academic regulations are tenant configuration, not
code.

### 2.4 Hostel and residential campus

Buildings, blocks, floors, rooms, beds, allocations, wardens,
visitors, leave, attendance, complaints, mess and meal operations,
inventory, fees, and incidents. A hostel may be a standalone tenant or
a residential unit inside a school, college, or university tenant.
Hostel operations are a new build. No reference repository contains
any hostel workflow. See the matrix, module I, five rows, all Adopt
with no reference evidence.

### 2.5 What is not hard-coded

No school-only class and section model is hard-coded. Academic
structures are configurable per tenant. A tenant enables only the
modules its type and operations need. Module enablement is tenant
configuration, recorded in section 6.

## 3. Tenant model

Tenant equals institution. This is ADR-004.

- One tenant per institution initially, with optional multiple
  campuses or branches inside the tenant.
- A campus is a scope inside a tenant, never a tenant of its own.
- A user may belong to several tenants. Each membership carries its
  own roles and scopes. Never assume one global tenant per account.
- Tenant isolation is enforced at repository and query boundaries.
  PostgreSQL row-level security is defense in depth, not the only
  control. See `ARCHITECTURE.md` rule 5 and ADR-011.
- Tenant resolution in production comes from the authenticated
  session, not from a client-supplied header. See ADR-011.
- Platform-level operators support tenants without gaining
  unrestricted access to student records. Support access needs a
  reason, a time limit, and an explicit audit trail. See spec
  module M.
- Tenant-specific configuration covers branding, academic calendar,
  timezone, locale, grading, currency, policies, enabled modules,
  and notification preferences.
- Cross-tenant isolation tests are required for every data-access
  path. A domain is not complete until its isolation tests pass.

## 4. Users and roles

### 4.1 Role presets

Roles are configurable. The presets below come from spec section 2.
A tenant may rename a preset, add a role, or disable a role. No role
name is hard-coded in business logic. Permissions are the unit of
authorization. Roles are bundles of permissions.

| Role | Typical scope |
|---|---|
| Platform owner | Platform, all tenants, support only |
| Platform support | Platform, all tenants, support only, time-limited |
| Institution owner / principal / director | Tenant |
| Institution administrator | Tenant |
| Campus administrator | Campus |
| Academic coordinator / HOD / dean | Department or faculty |
| Teacher / faculty / instructor | Assigned classes, courses, or sections |
| Class teacher / mentor / tutor | Assigned class or section |
| Student | Own record |
| Parent / guardian | Linked children |
| Accountant / finance officer | Tenant finance |
| Librarian | Tenant library |
| Transport manager / driver | Tenant transport, assigned routes |
| Hostel warden / caretaker | Hostel building or block |
| Security / gate staff | Campus gate operations |
| HR / staff administrator | Tenant staff |
| IT / operations administrator | Tenant operations |
| Auditor / read-only reviewer | Tenant, read-only |

### 4.2 Multiple roles and scoped assignments

Users may hold several roles at once. A parent may be linked to
several children. A staff member may work across departments or
campuses. Each assignment carries a scope. Scopes are tenant, campus,
department or faculty, class or section, hostel building or block,
and resource. An assignment without a scope is invalid. A role
without a scope defaults to the narrowest scope that makes sense
for the role, never to the whole tenant, except for tenant-level
roles named in the table above.

### 4.3 Permissions matrix

Permissions are named `domain.action`. A role holds a set of
permissions. The table below is the Phase 0/1 baseline. Domains in
Phase 2-5 gain their permissions when their contracts are written.
A permission is checked server-side on every endpoint and every
WebSocket event. Frontend route hiding is not authorization.

| Permission | Grants | Preset roles that hold it |
|---|---|---|
| `identity.user.invite` | Invite a user into a tenant | Institution administrator, IT / operations administrator |
| `identity.user.read` | Read user records in scope | Institution administrator, HR / staff administrator, Auditor |
| `identity.user.manage` | Create, update, deactivate users in scope | Institution administrator |
| `identity.role.assign` | Assign roles and scopes | Institution administrator |
| `identity.role.read` | Read roles, permissions, assignments | Institution administrator, Auditor |
| `identity.session.revoke` | Revoke another user's sessions | Institution administrator, IT / operations administrator |
| `institution.profile.read` | Read institution profile and branding | All staff roles in scope, Auditor |
| `institution.profile.manage` | Edit institution profile and branding | Institution owner, Institution administrator |
| `institution.config.manage` | Edit tenant configuration, calendar, grading, module enablement | Institution owner, Institution administrator |
| `institution.campus.manage` | Create and manage campuses | Institution owner, Institution administrator |
| `institution.import.run` | Run bulk imports with preview and rollback | Institution administrator, IT / operations administrator |
| `institution.audit.read` | Read configuration and audit history | Institution administrator, Auditor, Platform support (scoped, time-limited) |
| `students.record.read` | Read a student record | Teacher, Class teacher, Parent (own children only), Student (own record), Accountant, Librarian, Hostel warden, Transport manager |
| `students.record.manage` | Create and update student records | Institution administrator, Academic coordinator |
| `admissions.application.create` | Submit an admission application or record an enquiry | Institution administrator, Academic coordinator, Parent / guardian |
| `admissions.application.review` | Review and decide applications | Institution administrator, Academic coordinator |
| `academics.structure.read` | Read grades, sections, programmes, courses, subjects | Institution administrator, Academic coordinator, Teacher, Class teacher, Auditor |
| `academics.structure.manage` | Manage grades, sections, programmes, courses, subjects | Institution administrator, Academic coordinator |
| `academics.timetable.manage` | Create and edit timetables | Institution administrator, Academic coordinator |
| `attendance.mark` | Mark attendance for assigned sessions | Teacher, Class teacher, Hostel warden (hostel roll-call) |
| `attendance.correct` | Request or approve attendance corrections | Teacher (request), Academic coordinator (approve) |
| `assessment.marks.enter` | Enter marks for assigned assessments | Teacher |
| `assessment.marks.moderate` | Moderate and approve marks | Academic coordinator, Institution administrator |
| `assessment.results.publish` | Publish results | Academic coordinator, Institution administrator |
| `finance.fee.configure` | Configure fee heads, plans, schedules | Institution administrator, Accountant |
| `finance.invoice.read` | Read invoices in scope | Accountant, Parent (own children only), Student (own record) |
| `finance.payment.record` | Record a payment against an invoice | Accountant, Teacher (collection, own scope) |
| `finance.payment.refund` | Approve refunds and waivers | Accountant, Institution administrator |
| `finance.fee.read` | Read fee heads, plans, schedules | Accountant, Institution administrator, Auditor |
| `finance.invoice.manage` | Create and void invoices, create instalments | Accountant, Institution administrator |
| `finance.payment.read` | Read payments and receipts | Accountant, Institution administrator, Parent (own children only), Student (own record) |
| `finance.ledger.read` | Read ledger entries, balances, overdue | Accountant, Institution administrator, Auditor |
| `finance.concession.read` | Read concessions and scholarships in scope | Accountant, Parent (own children only), Student (own record) |
| `finance.concession.manage` | Grant and manage concessions and scholarships | Accountant, Institution administrator |
| `finance.reminder.manage` | Send fee reminders | Accountant, Institution administrator |
| `communication.message.send` | Send messages in authorized conversations | Teacher, Parent, Student, staff roles (per conversation membership) |
| `communication.conversation.manage` | Create and manage conversations and membership | Teacher, Institution administrator |
| `communication.moderate` | Moderate, report, restrict, retain | Institution administrator, Academic coordinator |
| `notifications.preferences.manage` | Manage own notification preferences | Every authenticated user, own preferences only |
| `hostel.allocation.manage` | Allocate rooms and beds, transfers | Hostel warden, Institution administrator |
| `hostel.leave.approve` | Approve out-pass and leave | Hostel warden, Parent (own child, where configured) |
| `hostel.structure.read` | Read hostels, blocks, floors, rooms, beds, occupancy | Hostel warden, Institution administrator, Auditor |
| `hostel.structure.manage` | Create and manage hostel structure and capacity | Hostel warden, Institution administrator |
| `hostel.application.create` | Submit a hostel application | Student, Parent (own children only) |
| `hostel.application.read` | Read hostel applications in scope | Hostel warden, Institution administrator, Student (own record), Parent (own children only) |
| `hostel.allocation.read` | Read allocations, occupancy, waitlist in scope | Hostel warden, Institution administrator, Student (own record), Parent (own children only) |
| `hostel.outpass.create` | Request an out-pass or leave | Student, Parent (own children only) |
| `hostel.outpass.read` | Read out-pass requests and return status | Hostel warden, Institution administrator, Student (own record), Parent (own children only) |
| `hostel.visitor.read` | Read visitor log in scope | Hostel warden, Institution administrator |
| `hostel.visitor.manage` | Register and check visitors in and out | Hostel warden, Institution administrator |
| `hostel.mess.read` | Read mess menus and meal attendance | Student, Parent (own children only), Hostel warden |
| `hostel.mess.manage` | Manage mess menus and meal plans | Hostel warden, Institution administrator |
| `hostel.ticket.read` | Read maintenance and complaint tickets | Student, Hostel warden, Institution administrator |
| `hostel.ticket.manage` | Triage and resolve tickets | Hostel warden, Institution administrator |
| `hostel.rollcall.read` | Read hostel roll-call and attendance | Hostel warden, Institution administrator |
| `hostel.incident.report` | Report a hostel incident | Student, Hostel warden, Teacher |
| `hostel.incident.manage` | Manage incident reports and controlled access | Hostel warden, Institution administrator |
| `hostel.inventory.read` | Read hostel inventory and assets | Hostel warden, Institution administrator, Auditor |
| `hostel.inventory.manage` | Manage hostel inventory, issue and return | Hostel warden, Institution administrator |
| `library.catalogue.read` | Read the library catalogue | Librarian, Teacher, Student, Parent |
| `library.catalogue.manage` | Manage catalogue entries and copies | Librarian, Institution administrator |
| `library.circulation.read` | Read loans, reservations, overdue status | Librarian, Student (own record), Parent (own children only) |
| `library.fine.read` | Read library fines in scope | Librarian, Accountant, Parent (own children only), Student (own record) |
| `library.circulation.manage` | Issue, return, reserve items | Librarian |
| `transport.route.read` | Read routes, stops, assignments in scope | Transport manager, Institution administrator, Parent (own children only), Student (own record) |
| `transport.route.manage` | Manage routes, stops, vehicles, drivers | Transport manager, Institution administrator |
| `transport.vehicle.read` | Read vehicles and documents | Transport manager, Institution administrator |
| `transport.vehicle.manage` | Manage vehicles and document reminders | Transport manager, Institution administrator |
| `transport.driver.manage` | Manage drivers and attendants | Transport manager, Institution administrator |
| `transport.assignment.read` | Read student-route assignments | Transport manager, Institution administrator, Parent (own children only), Student (own record) |
| `transport.assignment.manage` | Assign students to routes and stops | Transport manager, Institution administrator |
| `transport.trip.manage` | Manage trips and pickup/drop status | Transport manager, Institution administrator |
| `facilities.read` | Read facilities, rooms, labs, equipment | Teacher, Institution administrator, Auditor |
| `facilities.booking.read` | Read facility bookings in scope | Teacher, Institution administrator |
| `facilities.booking.manage` | Book rooms, labs, equipment | Teacher, Institution administrator |
| `facilities.inventory.manage` | Manage facility inventory and assets | Institution administrator, IT / operations administrator |
| `facilities.maintenance.read` | Read facility maintenance requests | Institution administrator, IT / operations administrator |
| `facilities.maintenance.manage` | Manage facility maintenance and service requests | Institution administrator, IT / operations administrator |
| `hr.staff.manage` | Manage staff profiles and employment records | HR / staff administrator, Institution administrator |
| `hr.leave.approve` | Approve staff leave | HR / staff administrator, Academic coordinator |
| `analytics.reports.read` | Read institution analytics in scope | Institution owner, Institution administrator, Academic coordinator, Auditor |
| `analytics.dashboard.read` | Read dashboard summaries | Institution owner, Institution administrator, Academic coordinator, Auditor |
| `analytics.report.manage` | Create, update, run, and schedule reports | Institution administrator, Academic coordinator |
| `analytics.metrics.read` | Read infrastructure metrics | IT / operations administrator, Institution administrator |
| `audit.read` | Read audit trails in scope | Auditor, Institution administrator, Platform support (scoped, time-limited) |
| `audit.log.read` | Search application logs and audit events | Auditor, Institution administrator, Platform support (scoped, time-limited) |
| `audit.log.manage` | Manage saved searches and log retention | Institution administrator, IT / operations administrator |
| `audit.export.manage` | Request safe audit exports | Institution administrator, Auditor |
| `support.ticket.manage` | Manage helpdesk tickets | Institution administrator, IT / operations administrator |
| `support.access.grant` | Grant time-limited support access | Platform owner |

Presets as shipped in `internal/domains/identity/roles.go`:

- An Institution administrator can also read students, invoices,
  concessions, transport, library and facilities, and mark attendance.
- A Librarian holds the library permissions and a Transport manager
  the transport permissions.
- A Hostel warden is assigned to one or more hostels (scope
  `hostel_building`) and reads and changes only those. A warden with
  tenant scope sees every hostel. Creating hostels stays with the
  Institution administrator.

Ownership rules narrow every permission above. A parent with
`students.record.read` reads only linked children. A teacher with
`attendance.mark` marks only assigned sessions. A student with
`students.record.read` reads only their own record. The matrix
states the permission. The domain enforces the ownership. This is
the fix for QA-004 and QA-008. See `THREAT_MODEL.md`.

### 4.4 Role resolution

Roles are resolved server-side from the account and the tenant
membership. Never from a request parameter, a header, or a client
claim. This is the fix for QA-002. See ADR-011 and
`THREAT_MODEL.md`.

## 5. Institution configuration model

Tenant configuration is data, not code. One configuration record per
tenant, versioned, with an audit history of every change.

| Configuration area | Contents | Set by |
|---|---|---|
| Identity | Institution type, legal name, short name, contact, address | Institution owner |
| Branding | Logo, colours, name shown to users | Institution administrator |
| Campuses | Campus list, each with timezone, address, scopes | Institution administrator |
| Academic structure | Structure type (school grades, college programmes, university faculties), grades or programmes, sections or batches, terms or semesters | Academic coordinator, Institution administrator |
| Academic calendar | Academic year, terms, holidays, working days | Academic coordinator |
| Grading | Grading schemes, weightage, pass rules | Academic coordinator |
| Finance | Currency, fee heads, plans, schedules, concessions, payment gateway adapter selection | Accountant, Institution administrator |
| Communication | Conversation policies, student-teacher chat policy, retention, moderation | Institution administrator |
| Notifications | Channels enabled, quiet hours defaults, templates, localization | Institution administrator |
| Hostel | Buildings, blocks, warden assignments, out-pass policy, mess policy | Hostel warden, Institution administrator |
| Modules enabled | Which of the 19 domains are active for this tenant | Institution owner, Institution administrator |
| Policies | Consent, data retention, document access, correction workflows | Institution owner |
| Plans and limits | Subscription or plan limits, only if the product requires them | Platform owner |

Configuration changes are audited with actor, tenant, previous
value, new value, and workflow. Configuration audit history is a
Phase 1 requirement, carried from the matrix module A row.

## 6. Phase scope

### 6.1 Phase 0 (this document set)

Discovery and planning. Product scope, domain map, threat model,
reference matrix, contracts. No implementation beyond the existing
foundation scaffold.

### 6.2 Phase 1

Identity and tenancy only. Tenant onboarding and institution
profile. User invitations, identity lifecycle, configurable roles
and scoped assignments. Session and token lifecycle. Tenant
configuration and its audit history. Cross-tenant isolation tests
for every data-access path. Platform operator surface for tenant
health without student-data exposure. Contracts for later phases
are written, not implemented.

### 6.3 Phase 2

Admissions, students, guardians, academics, timetable, attendance,
assessment. Single marks model. Session-based attendance tied to
the timetable. Correction requests with approval trails.

### 6.4 Phase 3

Finance, communication, notifications. Single fee ledger. Single
communication domain. Single push adapter. Payment gateway adapter.
Receipts from a monotonic counter.

### 6.5 Phase 4

Hostel, library, transport, facilities, HR. Hostel is a new build
with no legacy constraint. Transport operations are a new build.
Staff leave and staff attendance are new builds. Payroll only if
explicitly scoped, and never invented without requirements.

### 6.6 Phase 5

Analytics, support operations. Four distinct layers: institution
analytics, operational logs, system monitoring, audit trails. Each
with its own retention, access, and privacy rules. Log analyzer UI.
Outbox and job inspection. Support access with reason and time
limit. Feature flags. Backup status and restore verification.

## 7. Explicitly out of scope

Out of scope for Phase 0/1, and in some cases for the platform as
specified:

- Any Phase 2-5 domain implementation. Mapped in `DOMAIN_MAP.md`,
  not designed here.
- All 15 UI directions and the final design choice. Phase 6, needs
  the user's selection.
- React dashboard and Flutter apps. No UI work in Phase 0/1.
- A payroll engine. Spec module K forbids inventing one without
  requirements.
- The school marketplace. Rejected in the matrix. A school shop is
  a separate product decision if ever required.
- Question-paper generation with an AI provider. Kept only with an
  explicit adapter, policy, audit trail, and cost control. No
  provider is wired by default.
- A second push provider. One push adapter only.
- WhatsApp as a chat transport. WhatsApp may only ever appear as a
  notification adapter under module H.
- Redis, Kafka, RabbitMQ, Elasticsearch. No new infrastructure
  dependency without an architectural justification and a measured
  need. See ADR-003.
- Microservices. The architecture is a modular monolith. See
  ADR-001.
- Debug, test, and diagnostic routes in production builds.
- Password reveal for any operator. Passwords are hashed with
  Argon2id and never revealed. Reset flows only.
- Demo mode in production. Demo mode is off by default, and no
  public fallback secret exists anywhere. See QA-002 and QA-003.
- Any feature that stores card data. Payment goes through a gateway
  adapter. Card data is never stored.
- Biometric samples or templates stored or sent anywhere. Biometric
  unlock is device-local only. See ADR-008.
