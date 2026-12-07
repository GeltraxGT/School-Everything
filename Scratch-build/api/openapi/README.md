# OpenAPI contract

`openapi.json` is the contract-first REST API for the Scratch-build
education platform. It is the published contract the identity domain
owner builds against in Phase 1. It is not generated from code, and
code must be written to match it.

## Status

Version `0.5.0-phase5`. OpenAPI 3.1. Validated against the official
OpenAPI 3.1 schema with zero errors (see `api/contract_test.go` for
the structural checks that run in CI; the full schema validation was
run once during authoring with `jsonschema` against
`spec.openapis.org/oas/3.1/schema/2022-10-07`).

## What is Phase 1

Identity, tenancy, and institution configuration only.

- Identity: login, logout, refresh, current user, tenant
  memberships, tenant selection, session list and revoke,
  invitations (create, list, cancel, accept).
- Institution: tenant onboarding and administration (platform
  roles), session-tenant read and update, campuses, configuration
  and its audit history.
- Health: `/health/live`, `/health/ready`, `/health/startup`, and
  the foundation `/api/v1/modules` endpoint.

## What is Phase 2

The academic core. Every Phase 2 operation is fully specified:
path, method, request and response schemas, the error envelope,
pagination on every list, tenant from the session (ADR-011), and
one `x-required-permission` per operation. Phase 1 operations are
unchanged; the only Phase 1 change is the contract version and
this section.

- Institution academic calendar: academic years, terms, holidays
  (`/api/v1/institution/academic-years`, `.../terms`,
  `/api/v1/institution/holidays`). 12 operations.
- Admissions: enquiries and applications, review, decide, enroll
  (`/api/v1/admissions/...`). 9 operations.
- Students: records, transfer, promote, withdraw, consent
  (`/api/v1/students/...`). 9 operations.
- Guardians: profiles and parent-child relationships
  (`/api/v1/guardians/...`, `/api/v1/students/{studentId}/guardians`).
  7 operations.
- Academics: structures (grades/sections for schools; faculties,
  departments, programmes, courses, semesters, batches for higher
  education), subjects, faculty assignments, rosters
  (`/api/v1/academics/...`). 11 operations. A duplicate active
  faculty assignment (same staff member, structure, subject, and
  academic year) returns 409 `academics.assignment_exists`.
- Timetable: slots, conflict checks, substitutions
  (`/api/v1/timetable/...`). 9 operations.
- Attendance: sessions, marking, corrections, summaries
  (`/api/v1/attendance/...`). 9 operations.
- Assessment: assessments, grading schemes, marks, moderation,
  approval, publication, corrections, transcripts, report cards
  (`/api/v1/assessment/...`). 15 operations.

81 Phase 2 operations across 54 paths (90 paths total). The 7
Phase 2 planned stubs from Phase 1 kept their path and method;
only the `501` stub was replaced by the real operation:
`/api/v1/academics/structures`,
`/api/v1/admissions/applications`, `/api/v1/assessment/assessments`,
`/api/v1/attendance/sessions`, `/api/v1/guardians`,
`/api/v1/students`, `/api/v1/timetable`.

### New permissions (Phase 2)

PRODUCT_SCOPE section 4.3 says Phase 2-5 domains gain their
permissions when their contracts are written. Phase 2 adds two:

- `admissions.application.create` — submit applications and record
  enquiries (review and decisions keep
  `admissions.application.review`).
- `academics.structure.read` — read academic structures, subjects,
  and faculty assignments (writes keep
  `academics.structure.manage`).

Every other Phase 2 permission already exists in the Phase 0/1
matrix: `institution.profile.read`,
`institution.config.manage`, `students.record.read`,
`students.record.manage`, `academics.structure.manage`,
`academics.timetable.manage`, `attendance.mark`,
`attendance.correct`, `assessment.marks.enter`,
`assessment.marks.moderate`, `assessment.results.publish`.

### Deliberately not Phase 2

- HR staff (`/api/v1/hr/staff`) stays a Phase 4 planned stub
  returning 501. DOMAIN_MAP section 3.17 puts staff profiles,
  leave, and document expiry in Phase 4; Phase 2 covers staff
  only as faculty assignments inside academics.
- No new institution-domain events: DOMAIN_MAP section 3.1 names
  only `institution.tenant.created`,
  `institution.config.changed`, and `institution.campus.created`,
  so academic-year and term changes are covered by
  `institution.config.changed`. No event name was invented.
- No `admissions.application.reviewed` or `assessment.created`
  event: DOMAIN_MAP names `admissions.application.decided` and
  the marks lifecycle events only.

### Stubs remaining (Phase 5)

5 paths, each still `x-planned: true` returning 501:
`/api/v1/analytics/reports`, `/api/v1/audit/events`,
`/api/v1/finance/invoices`, `/api/v1/hr/staff`,
`/api/v1/support/tickets`. The HR stub stays planned in this
phase: DOMAIN_MAP section 3.17 puts staff profiles, leave, and
document expiry in Phase 4 as a stub, and the Phase 4 brief
keeps HR a stub; no HR operation is added here.

## What is Phase 4

Hostel and campus operations. Every Phase 4 operation is fully
specified: path, method, request and response schemas, the error
envelope, pagination on every list, tenant from the session
(ADR-011), idempotency on retried writes, and one
`x-required-permission` per operation. Phase 1, Phase 2, and
Phase 3 operations are byte-identical except the contract
version and this section; the only other Phase 1/2/3 change is
the four stub GETs below, whose path and method are unchanged
and whose `501` stub is replaced by the real operation.

- Hostel structure: buildings, blocks, floors, rooms, beds
  (`/api/v1/hostel/buildings`, `.../blocks`, `.../floors`,
  `.../rooms`, `.../beds`). 20 operations.
- Hostel applications, allocations, waitlist: applications with
  approve, reject, and withdraw; allocations with transfer,
  check-in, check-out, and vacate; waitlist with cancel
  (`/api/v1/hostel/applications`, `.../allocations`,
  `.../waitlist`). 17 operations. Approving an application
  does not allocate a bed. Allocating a bed requires an
  approved application and the bed becomes occupied; transfer,
  check-out, and vacate free the bed. A duplicate active
  application returns 409 `hostel.application_exists`; an
  occupied bed returns 409 `hostel.bed_unavailable`;
  a check-in of an already checked-in resident returns 409
  `hostel.already_checked_in`.
- Wardens and duty rosters (`/api/v1/hostel/wardens`,
  `.../duty-rosters`). 7 operations.
- Out-passes: requests with approve, reject, and return
  confirmation (`/api/v1/hostel/out-passes`). 6 operations.
  An overlapping active out-pass returns 409
  `hostel.outpass_overlaps`. Guardian approval is recorded
  where the tenant requires it.
- Visitors: registration with gate check-in and check-out
  (`/api/v1/hostel/visitors`). 5 operations.
- Mess: menus and meal attendance (`/api/v1/hostel/mess/...`).
  5 operations.
- Hostel tickets: complaints and maintenance tickets with
  triage and resolution (`/api/v1/hostel/tickets`). 6
  operations.
- Hostel roll-call (`/api/v1/hostel/roll-calls`). 3
  operations. Roll-call is separate from class attendance
  and shares no table with it (DOMAIN_MAP 3.13); marking
  uses the existing `attendance.mark` permission.
- Incidents: report with controlled access
  (`/api/v1/hostel/incidents`). 4 operations. Restricted
  incidents are readable only by wardens and administrators;
  no incident detail beyond identifiers ever appears in an
  event.
- Hostel inventory and stock checks
  (`/api/v1/hostel/inventory`, `.../stock-checks`). 8
  operations, including asset issue and return.
- Library: catalogue, copies, loans (issue, return, renew),
  reservations (cancel, fulfil), overdue list, fines
  (`/api/v1/library/...`). 21 operations. Issuing an
  unavailable copy returns 409 `library.copy_not_available`;
  a duplicate active reservation returns 409
  `library.reservation_exists`. Fines are a finance stub
  reference only: a fine records `finance_category`
  `library_fines` and `finance_invoice_id` is null until a
  finance invoice exists in Phase 5; no finance
  implementation is invented here.
- Transport: routes, stops, vehicles, vehicle documents,
  drivers, attendants, student-route assignment, pickup and
  drop status, maintenance reminders
  (`/api/v1/transport/...`). 31 operations. A duplicate
  active assignment returns 409
  `transport.assignment_exists`.
- Facilities: facilities, rooms, bookings (cancel, approve),
  inventory, stock checks, maintenance requests (resolve),
  audit trail (`/api/v1/facilities/...`). 26 operations. A
  conflicting booking window returns 409
  `facilities.booking_conflicts`. The audit trail is read
  under the existing `audit.read` permission.

159 Phase 4 operations across 101 paths (213 paths total, 315
operations). The 4 Phase 4 planned stubs from Phase 1 kept
their path and method; only the `501` stub was replaced by
the real operation: `/api/v1/hostel/buildings`,
`/api/v1/library/catalogue`, `/api/v1/transport/routes`,
`/api/v1/facilities`.

### New permissions (Phase 4)

PRODUCT_SCOPE section 4.3 says Phase 2-5 domains gain their
permissions when their contracts are written. Phase 4 adds
34 permissions (PRODUCT_SCOPE itself is coordinator-owned and
is not edited by this contract unit; the declarations here
are the contract record, and the coordinator records them in
PRODUCT_SCOPE section 4.3):

- `hostel.structure.read`, `hostel.structure.manage` — read
  and manage hostel buildings, blocks, floors, rooms, beds,
  wardens, and duty rosters.
- `hostel.application.create`, `hostel.application.read` —
  submit and read hostel applications and waitlist entries.
- `hostel.allocation.read` — read allocations and waitlist
  entries (allocation writes keep the existing
  `hostel.allocation.manage`).
- `hostel.outpass.create`, `hostel.outpass.read` — request
  and read out-passes (approval keeps the existing
  `hostel.leave.approve`).
- `hostel.visitor.read`, `hostel.visitor.manage` — read and
  manage visitor registrations and gate check-in/out.
- `hostel.mess.read`, `hostel.mess.manage` — read and manage
  mess menus and meal attendance.
- `hostel.ticket.read`, `hostel.ticket.manage` — read and
  manage hostel tickets.
- `hostel.rollcall.read` — read roll-calls (marking uses the
  existing `attendance.mark`).
- `hostel.incident.report`, `hostel.incident.manage` —
  report incidents and manage them with controlled access.
- `hostel.inventory.read`, `hostel.inventory.manage` — read
  and manage hostel inventory and stock checks.
- `library.catalogue.read`, `library.catalogue.manage` —
  read and manage the catalogue and copies.
- `library.circulation.read` — read loans and reservations
  (issue, return, renew, reserve keep the existing
  `library.circulation.manage`).
- `library.fine.read` — read library fines.
- `transport.route.read` — read routes and stops (writes
  keep the existing `transport.route.manage`).
- `transport.vehicle.read`, `transport.vehicle.manage` —
  read and manage vehicles, documents, and maintenance
  reminders.
- `transport.driver.manage` — manage drivers and
  attendants.
- `transport.assignment.read`,
  `transport.assignment.manage` — read and manage
  student-route assignment.
- `transport.trip.manage` — record pickup and drop status.
- `facilities.read` — read facilities and rooms.
- `facilities.booking.read` — read bookings (writes keep
  the existing `facilities.booking.manage`).
- `facilities.inventory.manage` — manage facilities
  inventory and stock checks.
- `facilities.maintenance.read`,
  `facilities.maintenance.manage` — read and manage
  facilities maintenance requests.

The other Phase 4 permissions already exist in the matrix:
`hostel.allocation.manage`, `hostel.leave.approve`,
`library.circulation.manage`, `transport.route.manage`,
`facilities.booking.manage`, `attendance.mark`,
`audit.read`.

### Phase 4 events

27 new event schemas in `api/events/`, dotted form per
ADR-014, DOMAIN_MAP sections 3.13-3.16 as the ownership
authority. Hostel (13): `hostel.application.submitted`,
`hostel.application.decided`, `hostel.bed.allocated`,
`hostel.allocation.created`, `hostel.allocation.transferred`,
`hostel.resident.checked_in`, `hostel.resident.checked_out`,
`hostel.outpass.approved`, `hostel.outpass.returned`,
`hostel.rollcall.marked`, `hostel.incident.reported`,
`hostel.visitor.checked_in`, `hostel.ticket.resolved`.
Library (5): `library.item.issued`, `library.item.returned`,
`library.item.overdue`, `library.reservation.created`,
`library.fine.recorded`. Transport (5):
`transport.route.changed`, `transport.route.assigned`,
`transport.vehicle.document.expiring`,
`transport.student.mapped`, `transport.trip.status.changed`.
Facilities (4): `facilities.booking.created`,
`facilities.booking.cancelled`,
`facilities.maintenance.requested`,
`facilities.maintenance.resolved`. Reconciliation note: the
brief examples `library.book.issued` and
`transport.route.assigned` name the same business facts as
the DOMAIN_MAP events `library.item.issued` (issue) and
`transport.student.mapped` (student mapped to a route); the
DOMAIN_MAP name is canonical per ADR-014, and
`transport.route.assigned` here means a route assigned to a
vehicle and driver, which is a different fact from a student
mapping. No event name was invented beyond the brief and the
DOMAIN_MAP reconciliation.

### Deliberately not Phase 4

- HR staff (`/api/v1/hr/staff`) stays a Phase 4 planned stub
  returning 501. HR is a stub in this phase per the brief;
  no staff profile, leave, or document-expiry operation is
  added.
- No finance implementation. Library fines carry only a
  `finance_invoice_id` stub reference, null until Phase 5
  finance. Hostel and transport fee categories are not
  created here; finance is Phase 5.
- No dead-letter listing, unread-count, or template
  management HTTP path (Phase 3 gate limitation (c)). Those
  belong to a later unit, not to Phase 4.
- The finance 404-not-501 drift (Phase 3 gate Finding 1)
  is Phase 5's problem and is not fixed here.
- No `hostel.emergency.broadcast` operation or event: spec
  section 3 I names emergency announcements, but no
  DOMAIN_MAP event or contract operation is defined for
  them; announcements go through the existing notification
  and communication domains.

## What is Phase 5

Finance and analytics. Every Phase 5 operation is fully specified:
path, method, request and response schemas, the error envelope,
pagination on every list, tenant from the session (ADR-011),
idempotency on retried writes, and one `x-required-permission`
per operation. Phase 1-4 operations are byte-identical except the
contract version and this section; the only other changes are the
three stub GETs below, whose path and method are unchanged and
whose `501` stub is replaced by the real operation, and the
`LibraryFine` description, which now states how Phase 5 finance
links a fine to its invoice.

- Finance: fee heads, plans, and schedules (`/api/v1/finance/fee-heads`,
  `.../fee-plans`, `.../fee-schedules`). 12 operations.
- Invoices on the single fee ledger, with void, reminders, and
  instalments (`/api/v1/finance/invoices`, `.../instalments`).
  8 operations. The existing stub `GET /api/v1/finance/invoices`
  (previously 501 `platform.not_implemented`, while the live server
  answered 404 — the Phase 3 gate Finding 1 drift) is now a real
  operation; no finance operation returns 501.
- Discounts, concessions, and scholarships (`/api/v1/finance/concessions`,
  `.../scholarships`). 8 operations.
- Payments and receipts (`/api/v1/finance/payments`,
  `.../receipts`). 5 operations. Recording a payment issues its
  receipt from the monotonic per-tenant receipt counter; a retried
  payment never issues a second receipt.
- Refunds and waivers with approval workflows (`/api/v1/finance/refunds`,
  `.../waivers`). 10 operations.
- Ledger, balances, overdue handling, reminders, reconciliation
  (`/api/v1/finance/ledger-entries`, `.../balances`, `.../overdue`,
  `.../reminders`, `.../reconciliation`). 8 operations.
- Analytics dashboards: enrollment, attendance, academic, finance,
  hostel (`/api/v1/analytics/dashboard/...`). 5 operations.
  Summaries are derived from domain events and reporting views,
  never by direct reads of another domain's tables. Product
  analytics, audit logs, application logs, and infrastructure
  metrics stay distinct namespaces.
- Reports, runs, scheduled reports, exports, metrics
  (`/api/v1/analytics/reports`, `.../report-runs`,
  `.../scheduled-reports`, `.../exports`, `.../metrics`). 17
  operations. Exports are CSV only; PDF export is out of scope
  in this contract and no PDF path is defined.
- Audit trail and the log analyzer (`/api/v1/audit/events`,
  `.../logs`, `.../correlation/{correlationId}`,
  `.../error-groups`, `.../saved-searches`, `.../exports`).
  15 operations. Logs are written by the platform, never by
  clients: there is no public log-ingestion write endpoint.
  Audit exports are safe exports: CSV only, permission-gated,
  and the export itself is recorded in the audit trail.

88 Phase 5 operations across 64 paths (274 paths total, 400
operations, 383 schemas). The 3 Phase 5 planned stubs kept their
path and method; only the `501` stub was replaced by the real
operation: `/api/v1/finance/invoices`,
`/api/v1/analytics/reports`, `/api/v1/audit/events`.

### Invoice linkage (Phase 4 left it NULL)

Library fines and hostel charges link to invoices through
`finance_invoice_id` and invoice lines. A library fine charged
onto an invoice appears as an invoice line with `source_type`
`library_fine` and `source_id` of the fine, and the fine record's
`finance_invoice_id` is set to that invoice (null only until the
fine is charged). Phase 4 defined no separate hostel charge
record, so a hostel charge is itself an invoice line with
`source_type` `hostel_charge` and `source_id` of the allocation
that incurred the charge; the invoice id is the linkage. Hostel
and transport fee categories register as fee heads under
`finance.fee.configure`; examination fees are a fee head too.

### Idempotency (Phase 5)

Every Phase 5 write documents its idempotency story. Retried
writes send an `Idempotency-Key` header; replaying the same key
with the same request returns the original result instead of
performing the write twice, and the write and its outbox event
commit in one transaction (ADR-006 persist-then-deliver). The
key is required on the three money writes where a retry without
one cannot be told apart from a second charge — invoice create,
payment record, refund request — and a missing key is rejected
with 400 `finance.validation_failed`, while replaying a key with
a different request returns 409 `finance.idempotency_key_conflict`.

### New permissions (Phase 5)

PRODUCT_SCOPE section 4.3 says Phase 2-5 domains gain their
permissions when their contracts are written. Phase 5 adds 13
permissions (PRODUCT_SCOPE itself is coordinator-owned and is
not edited by this contract unit; the declarations here are the
contract record, and the coordinator records them in
PRODUCT_SCOPE section 4.3):

- `finance.fee.read` — read fee heads, plans, and schedules
  (writes keep the existing `finance.fee.configure`).
- `finance.invoice.manage` — create and void invoices, create
  instalments (reads keep the existing `finance.invoice.read`).
- `finance.payment.read` — read payments and receipts (recording
  keeps the existing `finance.payment.record`).
- `finance.ledger.read` — read ledger entries, balances, overdue
  invoices, reminders, and the reconciliation summary.
- `finance.concession.read`, `finance.concession.manage` — read
  and manage discounts, concessions, and scholarships, and
  request waivers (waiver and refund approval keeps the existing
  `finance.payment.refund`).
- `finance.reminder.manage` — send fee reminders.
- `analytics.dashboard.read` — read dashboard summaries.
- `analytics.report.manage` — create, update, run, and schedule
  reports and request exports (reads keep the existing
  `analytics.reports.read`).
- `analytics.metrics.read` — read infrastructure metrics
  (platform and institution administrators only; no student data).
- `audit.log.read`, `audit.log.manage` — search application logs,
  read error groups and correlation traces, and read and manage
  saved searches (audit trail reads keep the existing
  `audit.read`).
- `audit.export.manage` — request safe audit exports.

The other Phase 5 permissions already exist in the matrix:
`finance.fee.configure`, `finance.invoice.read`,
`finance.payment.record`, `finance.payment.refund`,
`analytics.reports.read`, `audit.read`.

### Phase 5 events

10 new event schemas in `api/events/`, dotted form per ADR-014.
DOMAIN_MAP section 3.10 names three finance events
(`finance.invoice.issued`, `finance.payment.recorded`,
`finance.refund.approved`); the other four finance events name
spec section 3 F facts (receipts from the monotonic counter,
waivers, concessions, overdue handling). Analytics and audit are
event sinks, so they publish only their own lifecycle events:
`analytics.report.generated`, `analytics.export.completed`,
`audit.event.recorded`. See `api/events/README.md`.

### Deliberately not Phase 5

- HR staff (`/api/v1/hr/staff`) and support tickets
  (`/api/v1/support/tickets`) stay planned stubs returning 501.
  HR and support are out of Phase 5 scope.
- PDF export is out of scope: no PDF path is defined and no PDF
  library is assumed. CSV is the supported export format for
  both analytics and audit exports.
- No public log-ingestion write endpoint. Logs are written by the
  platform (slog); the contract is the safe query surface only.
- No payment gateway credentials and no card data anywhere.
  Gateway payments carry only the gateway reference; card data
  is never stored (PRODUCT_SCOPE section 7).
- No finance operation is a 501 stub. The Phase 3 gate Finding 1
  drift (finance 404-not-501) is resolved by the real operations,
  not by changing the live server's 404.

## What is Phase 3

Communication and notifications. Every Phase 3 operation is fully
specified: path, method, request and response schemas, the error
envelope, pagination on every list, tenant from the session
(ADR-011), idempotency on retried writes, and one
`x-required-permission` per operation. Phase 1 and Phase 2
operations are byte-identical except the contract version; the only
other Phase 1/2 change is this section and the stubs list above.

- Communication: conversations, membership, messages, replies,
  reactions, pins, search (`/api/v1/communication/...`). 29
  operations. Messages are persisted in PostgreSQL before any live
  delivery (ADR-006); sends take a client idempotency key in the
  `Idempotency-Key` header or `client_idempotency_key` and replay
  returns the original message. Mute and archive change only the
  requesting user's own view. Non-members receive 404, not 403,
  so membership cannot be probed.
- WebSocket: the realtime gateway (`GET /api/v1/ws`, 101) delivers
  `WebSocketEvent` frames only; REST provides history, membership,
  search, and recovery. A reconnect passes `last_event_id` to
  replay missed events from the persisted outbox. Typing and
  presence events are ephemeral and are never persisted as
  messages.
- Attachments: metadata only (object key, type, size). Bytes live
  in private object storage behind short-lived signed URLs and
  never in PostgreSQL. Creating an attachment returns a signed
  upload URL; reading one returns a fresh signed download URL.
- Notifications: inbox, preferences, templates, device
  registrations (`/api/v1/notifications/...`). 11 operations. The
  inbox is the source of truth; push delivery is never
  guaranteed. Preferences are per-user only and include quiet
  hours, per-category choices, and lock-screen privacy. Device
  tokens are write-only: accepted on registration, never returned,
  never logged, never emitted in events.
- The 3 Phase 3 planned stubs from Phase 1 kept their path and
  method; only the `501` stub was replaced by the real operation:
  `/api/v1/communication/conversations`,
  `/api/v1/notifications/inbox`, `/api/v1/ws`.

41 Phase 3 operations across 29 paths (116 paths total, 160
operations). The finance stub `/api/v1/finance/invoices` keeps
`x-phase: 3` and stays planned; it belongs to a later phase, not
to this communication and notifications unit.

### New permissions (Phase 3)

PRODUCT_SCOPE section 4.3 says Phase 2-5 domains gain their
permissions when their contracts are written. Phase 3 adds four:

- `communication.conversation.read` — list and read conversations,
  messages, members, read states, unread counts, search results,
  and attachments, and report messages, block users, and mute or
  archive for oneself (all membership-gated).
- `notifications.inbox.read` — list, read, and mark-read one's own
  notification inbox.
- `notifications.device.manage` — register, list, and revoke one's
  own device registrations.
- `notifications.template.read` — read notification templates.

The other Phase 3 permissions already exist in the matrix:
`communication.message.send` (send, edit and delete one's own
messages, react, pin), `communication.conversation.manage`
(create conversations, manage membership),
`communication.moderate` (restrict members; reports are reviewed
under this permission), and
`notifications.preferences.manage` (own preferences only).

### Deliberately not Phase 3

- Notification template management (create, update, delete) is
  read-only in this contract; templates are listed and read only.
  Template management is a later Phase 3 unit.
- Tenant-level notification defaults are not in this contract;
  user preferences cover the per-user surface and tenant defaults
  live in institution configuration.
- No `communication.message.moderated`,
  `notifications.delivery.failed`, or
  `notifications.device.invalidated` event: DOMAIN_MAP sections
  3.11-3.12 name those three, but the Phase 3 contract brief
  names a different nine (see `api/events/README.md`). The
  coordinator reconciles the two lists; no event name was
  invented here beyond the brief.

## Planned stubs

Every not-yet-built domain has one representative path marked
`x-planned: true` with `x-phase` and `x-domain`. Each stub returns
`501` with the standard error envelope (`platform.not_implemented`)
until its phase lands. That is ADR-013: an endpoint either performs
its effect or returns an error, never placeholder success. Do not
build a client against a stub as if it worked.

## Rules the contract encodes

- Tenant from the session. For every tenant-scoped path the tenant
  comes from the authenticated session (server-side memberships),
  never from a client-supplied tenant field, header, or query
  parameter (ADR-011). The only exception is the platform-operator
  tenant administration paths under
  `/api/v1/institution/tenants/{tenantId}`, where the path parameter
  names the tenant being administered, not the caller's session
  tenant. Multi-tenant users switch the session's active tenant
  only through `POST /api/v1/identity/auth/tenant/select`, with a
  membership that belongs to them.
- Authentication. A session cookie (`session_id`, HttpOnly, Secure,
  SameSite=Lax) authenticates every call except login, invitation
  accept, refresh, and the health probes. Unsafe requests under the
  cookie must also send `X-CSRF-Token` with the `csrf_token` from
  login or refresh. The refresh token is a Bearer token accepted
  only by `POST /api/v1/identity/auth/refresh`, and it rotates on
  every use. No secret value appears in this contract except the
  login password in the request body and the rotated refresh token
  in the refresh response; neither is ever logged.
- Error envelope. Every error is
  `{"error": {"code": "<module>.<reason>", "module": "<module>",
  "message": "..."}}`, matching `internal/shared/errors` and the
  foundation tenant handler. `details` carries machine-readable
  context only, never secrets. Validation failures use
  `<module>.validation_failed` with `details.field_errors`, an
  array of `{field, code, message}`.
- Correlation IDs. Every request carries `X-Correlation-ID`,
  assigned by the server when the client sends none and echoed on
  every response. The foundation trace ID equals the correlation
  ID until distributed tracing lands.
- Pagination. Every list is paginated (`page`, `page_size`, default
  20, maximum 100) and returns `PaginationMeta` with
  `total_items` and `total_pages`. There is no unpaged list
  endpoint. The pagination shape in this contract is the definition
  the shared pagination helper must implement; no such helper
  exists in the foundation yet.
- Idempotency. Retried writes accept an `Idempotency-Key` header.
  Replaying the same key with the same request returns the original
  result instead of performing the write twice.
- Permissions. Each operation carries `x-required-permission`
  naming the `domain.action` permission checked server-side
  (PRODUCT_SCOPE section 4.3). Frontend route hiding is not
  authorization.
- Identifiers are UUID or ULID opaque strings. Timestamps are
  RFC 3339 UTC. Allowlisted updates only: update bodies list the
  fields that may change, and `id` and `tenant_id` are never
  updatable through them.

## Changing this contract

The contract is versioned deliberately. A breaking change needs a
new contract version and a migration note in `api/README.md`.
Adding a path or a response field is backwards compatible; removing
or renaming one is not. Mobile clients may not update immediately,
so do not break them silently.
