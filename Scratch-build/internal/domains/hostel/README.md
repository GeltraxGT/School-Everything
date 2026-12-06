# Hostel domain

Owner of the hostel slice: buildings, blocks, floors, rooms, beds
and capacity, applications with warden and parent approvals,
allocations, transfers, check-in and check-out, the waitlist,
warden and caretaker assignments, duty rosters, out-passes with
approvals and return confirmation, visitors, mess menus and meal
attendance, hostel tickets, roll-calls, incidents, and hostel
inventory with issue, return, and stock checks. Contract
`api/openapi/openapi.json` v0.4.0-phase4, Hostel tag, 81
operations. Schema migration 0012. Events `api/events/hostel.*`
(13 schemas).

## Rules the service enforces

- One active allocation per bed: checked in the service and
  backed by the partial unique index in migration 0012.
- Bed capacity: a room holds at most its capacity in beds, and
  at most its capacity in active allocations.
- Room numbers are unique within a building, checked in the
  service: a room names only its floor, so the database cannot
  express building scope.
- An allocation names bed, room, and building. The service
  resolves room and building from the bed chain (bed to room to
  floor to block to building), never from the request, so the
  chain holds by construction.
- Allocating a bed requires an approved application for the
  student and academic year. Approval never allocates a bed.
- Application approval is one step by default: submitted to
  approved. When the tenant configures parent approval
  (`tenant_configs` sections `hostel.parent_approval_required`
  set to true), approval takes two steps: submitted to
  under_review (warden) and under_review to approved (parent).
  Only the final approval emits `hostel.application.decided`.
  The config read is a read-only, tenant-scoped read of the
  shared configuration store owned by the institution domain.
- Out-pass flow: requested to approved to returned. A return
  after the expected return time lands the out-pass in overdue
  instead of returned, which is the recorded escalation: the
  actual return time stays on the row, and
  `hostel.outpass.returned` still fires. Guardian approval is
  recorded on approve from the request body where the tenant
  requires it.
- Waitlist positions are service-managed queue order: each new
  waiting entry takes max position plus one among waiting
  entries in the tenant. Cancelled entries keep their position.
- Visitor flow: registered to checked_in to checked_out. The
  contract has no visitor approve endpoint, so check-in accepts
  a registered or approved visitor.
- Roll-call counts are computed from the records: present and
  absent count their marks, on_leave counts as neither.
- Incident access is controlled by permission: list, read, and
  update need `hostel.incident.manage`; reporting needs
  `hostel.incident.report`.
- Mess billing is a stub linkage only: no finance reference is
  recorded, and no finance code is built (Phase 5).
- The `decision_note` on the out-pass decide request has no
  column on the out-pass row and is accepted and ignored.
- Asset issue and return move the asset status between
  available and issued. The contract carries no per-unit count
  on those calls, so quantity is untouched by them.

## Events

Writes with a matching schema emit their event in the same
transaction as the row, through `TenantTxWithSetting`:

- application submitted: `hostel.application.submitted`
- application decided: `hostel.application.decided`
- allocation created: `hostel.allocation.created` and
  `hostel.bed.allocated`
- allocation transferred: `hostel.allocation.transferred` (plus
  the created/allocated events for the new allocation row)
- resident checked in: `hostel.resident.checked_in`
- resident checked out: `hostel.resident.checked_out`
- out-pass approved: `hostel.outpass.approved`
- out-pass returned: `hostel.outpass.returned`
- visitor checked in: `hostel.visitor.checked_in`
- roll-call marked: `hostel.rollcall.marked`
- ticket resolved: `hostel.ticket.resolved`
- incident reported: `hostel.incident.reported`

Writes with no matching schema in `api/events` (structure CRUD,
wardens, duty rosters, mess menus, meal attendance, visitor
registration and check-out, ticket creation and triage, asset
issue and return, stock checks, application withdrawal, out-pass
rejection, allocation vacating) persist the row in a transaction
with no outbox row.

## Permissions

Per endpoint, from the contract and PRODUCT_SCOPE section 4.3:
structure read/manage for buildings, blocks, floors, rooms,
beds, wardens, duty rosters; application create/read;
allocation read/manage; leave approve for out-pass decisions;
out-pass create/read; visitor read/manage; mess read/manage;
ticket read/manage; roll-call read and `attendance.mark` for
marking; incident report/manage; inventory read/manage.

## Wiring

The module never opens a database connection. The server opens
the single shared pool and injects it with `ModuleWithDB`;
`ModuleWithService` injects an explicit service for tests.
`Module()` registers with no database, so every endpoint reports
503 `hostel.database_unavailable` instead of placeholder success
(ADR-013). The coordinator wires the module into
`cmd/server/main.go`; this package does not touch it.

## Tests

`hostel_db_test.go` runs against a real PostgreSQL database when
`TEST_DATABASE_URL` is set, in its own `hostel_test` schema, and
skips otherwise. It covers the full student/warden/admin flow
end to end over HTTP, the business rules above, tenant
isolation on every path, 401/403/404 behavior, and the outbox
events for each transition.
