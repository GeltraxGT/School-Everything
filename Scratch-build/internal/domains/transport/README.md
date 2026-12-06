# Transport domain

Owns routes, stops, vehicles, vehicle documents, drivers,
attendants, and student-route assignments (migration 0014,
OpenAPI v0.4.0-phase4 Transport tag, 31 operations).

## Rules

- A trip is a pickup or drop leg of an assignment. There is no
  trips table; the latest leg state lives on the assignment row
  as `pickup_status` and `drop_status`. Pickup and drop record
  the leg and emit `transport.trip.status.changed` in the same
  transaction. `recorded_at` is accepted per the contract but
  has no column to persist to; the leg state itself is the
  record.
- The stop-on-route rule is a service rule, not a database
  constraint (migration 0014 says so): an assignment's stop
  must belong to its route, checked on create and on any
  route or stop change. A stop from another route is 409
  `transport.stop_not_on_route`.
- One active assignment per student per academic year is also a
  service rule: a second active assignment for the same student
  and year is the contract's 409 `transport.assignment_exists`.
- Maintenance reminders are derived from vehicle document
  expiry dates; no table holds them. The list returns documents
  expiring within the requested days (default 30) that are not
  already expired. Creating a document that expires within 30
  days emits `transport.vehicle.document.expiring` in the same
  transaction.
- Route creates, route updates, and stop creates and updates
  emit `transport.route.changed` with `change` of `created`,
  `updated`, `stop_created`, or `stop_updated`. Assignment
  creation emits `transport.student.mapped`. Setting a vehicle
  on an assignment emits `transport.route.assigned`. Vehicle,
  driver, and attendant CRUD have no event schema in
  `api/events`, so they write no outbox event.
- Drivers and attendants link to global users. The user must
  exist; users carry no tenant, so no tenant membership is
  required.
