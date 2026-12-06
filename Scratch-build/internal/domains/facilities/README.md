# Facilities domain

Owns facilities, rooms, bookings, inventory assets, maintenance
requests, stock checks, and the audit trail (migration 0015,
OpenAPI v0.4.0-phase4 Facilities tag, 26 operations).

## Rules

- One active booking per facility window. The trigger in
  migration 0015 enforces it: a requested or approved booking
  overlaps another requested or approved booking for the same
  facility when their time ranges overlap and they name the same
  room, or when either names no room. The service turns the
  trigger exception into the contract's 409
  `facilities.booking_conflict`. Rejected, cancelled, and
  completed bookings never block.
- A booking's room, when given, must belong to the booked
  facility. A room from another facility is 400; a room from
  another tenant is 404.
- The booker, the maintenance reporter, and the stock checker
  are the session user. No request field names them.
- Approving a booking moves it from `requested` to `approved`.
  Cancelling works from `requested` or `approved`. Updating a
  booking works only while it is `requested` or `approved`, and
  the overlap trigger still guards the new window.
- Issuing and returning an asset are status changes through
  PATCH: `issued` means out, `available` means back.
- A stock check starts with a discrepancy count of zero. The
  contract create request carries no count.
- The audit trail is append-only in intent. The service writes
  one row for every booking change (create, approve, cancel,
  update) and every inventory change (asset create and update,
  stock-check create), in the same transaction as the change.
  It never updates or deletes audit rows.
- Booking creation and cancellation, and maintenance request
  and resolution, each write their outbox event in the same
  transaction as the business change (ADR-006). A PATCH that
  moves a maintenance request to `resolved` emits the resolved
  event too. Facility, room, asset, and stock-check writes
  have no event schema in `api/events`, so they write no outbox
  event. The approve decision note is accepted per the contract
  but has no column to persist to.
