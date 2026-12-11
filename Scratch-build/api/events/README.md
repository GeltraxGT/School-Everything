# Event contracts

JSON Schema (draft 2020-12) files for the domain events the
Scratch-build platform publishes. Each file is self-contained: the
full envelope is declared inline in every event file, so a consumer
can validate an event against one file with no reference chasing.
`envelope.json` is the canonical envelope definition the event
files follow.

## Files

- `envelope.json` — the canonical envelope every domain event uses.
- `identity.user.created.json` — a user account was created.
- `identity.session.revoked.json` — a session was revoked.
- `institution.tenant.created.json` — a tenant (institution) was
  onboarded.
- `institution.config.changed.json` — tenant configuration changed.
- `institution.campus.created.json` — a campus was created inside
  the session tenant.

Phase 2 events (DOMAIN_MAP sections 3.3-3.9, ADR-014 dotted form):

- `admissions.application.submitted.json` — an admission
  application was submitted.
- `admissions.application.decided.json` — an admission application
  was accepted or rejected.
- `admissions.student.enrolled.json` — an accepted applicant was
  enrolled and the student record created.
- `students.student.created.json` — a student record was created.
- `students.student.transferred.json` — a student was transferred
  to another structure.
- `students.student.withdrawn.json` — a student was withdrawn.
- `students.consent.changed.json` — consent was granted or
  withdrawn for a student.
- `guardians.relationship.created.json` — a guardian was linked to
  a student.
- `guardians.relationship.verified.json` — a guardian relationship
  was verified or unverified.
- `academics.structure.changed.json` — an academic structure was
  created or updated.
- `academics.assignment.created.json` — a staff member was assigned
  to a structure and subject.
- `academics.roster.changed.json` — students were added to or
  removed from a structure roster.
- `timetable.slot.created.json` — a timetable slot was created.
- `timetable.slot.changed.json` — a timetable slot was updated or
  deleted.
- `timetable.substitution.approved.json` — a substitution request
  was approved or rejected.
- `attendance.marked.json` — attendance was marked for a session.
- `attendance.corrected.json` — an attendance correction was
  approved and applied.
- `attendance.absence.escalated.json` — an absence was escalated
  under the tenant escalation policy.
- `assessment.marks.entered.json` — marks were entered for an
  assessment.
- `assessment.marks.approved.json` — moderated marks were approved.
- `assessment.results.published.json` — assessment results were
  published.
- `assessment.marks.corrected.json` — a mark was corrected after
  publication.

Phase 3 events (contract brief, ADR-014 dotted form):

- `communication.conversation.created.json` — a conversation was
  created.
- `communication.message.created.json` — a message was persisted
  in a conversation, before any live delivery (ADR-006).
- `communication.message.edited.json` — a message was edited.
- `communication.message.deleted.json` — a message was deleted.
- `communication.message.read.json` — a user marked messages read
  in a conversation.
- `notifications.notification.created.json` — a notification record
  was created for a user.
- `notifications.notification.delivered.json` — a delivery adapter
  confirmed delivery of a notification.
- `notifications.device.registered.json` — a device was registered
  for push delivery.
- `notifications.device.revoked.json` — a device registration was
  revoked.
- `notifications.delivery.failed.json` — delivery of a notification
  was exhausted (all bounded retries failed) and the notification
  is visible as a dead letter. Added by the U6 notifications
  worker (Phase 3) to reconcile DOMAIN_MAP section 3.12, which
  names it and the Phase 3 contract brief did not.
- `notifications.device.invalidated.json` — a device registration
  was invalidated by delivery-adapter feedback (the provider
  rejected the push token permanently). Added by the U6
  notifications worker (Phase 3) to reconcile DOMAIN_MAP section
  3.12, which names it and the Phase 3 contract brief did not.

Phase 4 events (contract brief, ADR-014 dotted form; 27 files,
added by the U2 contracts worker, Phase 4):

Hostel:

- `hostel.application.submitted.json` — a hostel application was
  submitted.
- `hostel.application.decided.json` — a hostel application was
  approved or rejected.
- `hostel.bed.allocated.json` — a bed was allocated to a student.
- `hostel.allocation.created.json` — an allocation record was
  created.
- `hostel.allocation.transferred.json` — a student was transferred
  to another room or bed.
- `hostel.resident.checked_in.json` — a student checked in to the
  hostel.
- `hostel.resident.checked_out.json` — a student checked out or
  vacated.
- `hostel.outpass.approved.json` — an out-pass or leave request was
  approved.
- `hostel.outpass.returned.json` — a student returned from an
  out-pass and the return was confirmed.
- `hostel.student.gate_moved.json` — a resident passed the hostel
  gate, in or out (late flags a return after the out-pass deadline).
- `hostel.visitor.checked_in.json` — a visitor checked in.
- `hostel.rollcall.marked.json` — hostel roll-call was marked.
- `hostel.ticket.resolved.json` — a maintenance or complaint ticket
  was resolved.
- `hostel.incident.reported.json` — a hostel incident was reported.

Library:

- `library.item.issued.json` — a library item was issued. The
  contract brief example `library.book.issued` names the same
  fact; the DOMAIN_MAP name `library.item.issued` is canonical
  per ADR-014.
- `library.item.returned.json` — a library item was returned.
- `library.item.overdue.json` — a library item became overdue.
- `library.reservation.created.json` — a library reservation was
  created.
- `library.fine.recorded.json` — a library fine was recorded
  (finance stub reference only until Phase 5).

Transport:

- `transport.route.assigned.json` — a route was assigned to a
  vehicle and driver. This is a different fact from
  `transport.student.mapped` below.
- `transport.route.changed.json` — a route or its stops changed.
- `transport.student.mapped.json` — a student was mapped to a
  route and stop.
- `transport.trip.status.changed.json` — a trip's pickup/drop
  status changed.
- `transport.vehicle.document.expiring.json` — a vehicle document
  is expiring.

Facilities:

- `facilities.booking.created.json` — a facility booking was
  created.
- `facilities.booking.cancelled.json` — a facility booking was
  cancelled.
- `facilities.maintenance.requested.json` — facility maintenance
  was requested.
- `facilities.maintenance.resolved.json` — facility maintenance
  was resolved.

Phase 5 events (contract brief, ADR-014 dotted form; 10 files,
added by the contracts worker, Phase 5):

Finance (DOMAIN_MAP section 3.10 names the first three; the
other four name spec section 3 F facts):

- `finance.invoice.issued.json` — an invoice was issued on the
  single fee ledger.
- `finance.invoice.overdue.json` — an issued invoice passed its
  due date unpaid.
- `finance.payment.recorded.json` — a payment was recorded
  against an invoice; the receipt is issued in the same
  transaction.
- `finance.receipt.issued.json` — a receipt was issued for a
  payment, from the monotonic per-tenant receipt counter.
- `finance.refund.approved.json` — a refund was approved.
- `finance.waiver.approved.json` — a waiver was approved against
  an invoice.
- `finance.concession.applied.json` — a discount, concession, or
  scholarship was applied to a student.

Analytics (the analytics domain is an event sink; it publishes
only its own run and export lifecycle events):

- `analytics.report.generated.json` — a report run succeeded.
- `analytics.export.completed.json` — an export job finished
  successfully.

Audit (the audit domain is primarily an event sink; this event
is the append confirmation for consumers such as the log
analyzer and support reads):

- `audit.event.recorded.json` — an entry was appended to the
  append-only audit trail.

Naming note (Phase 5): DOMAIN_MAP section 3.10 names only
`finance.invoice.issued`, `finance.payment.recorded`, and
`finance.refund.approved`. The other four finance events name
facts spec section 3 F requires (receipts, waivers,
concessions, overdue handling) and follow the same dotted form;
no event name was invented beyond the brief, the spec, and the
DOMAIN_MAP reconciliation. DOMAIN_MAP sections 3.18-3.19 name
no analytics or audit event types: analytics and audit consume
events from every domain, and the three lifecycle events above
are the only events those two domains publish.

Naming note (Phase 3): DOMAIN_MAP sections 3.11-3.12 name a
partly different set — `communication.message.moderated`,
`notifications.delivery.failed`, and
`notifications.device.invalidated` — and do not name
`communication.message.edited`, `communication.message.deleted`,
`communication.message.read`, `notifications.notification.delivered`,
`notifications.device.registered`, or
`notifications.device.revoked`. The eleven files above follow
the Phase 3 contract brief plus the two U6 reconciliation
additions, which are the authority for this unit; the
coordinator reconciles the DOMAIN_MAP list before the domain
workers build against these events. No event name was invented
beyond the brief and the DOMAIN_MAP reconciliation.

Reconciliation (U6, Phase 3): the two DOMAIN_MAP notification
events missing from the brief — `notifications.delivery.failed`
and `notifications.device.invalidated` — now exist as schema
files above and are published by the notifications domain. The
three brief-only notification events
(`notifications.notification.delivered`,
`notifications.device.registered`,
`notifications.device.revoked`) are also published; they are not
in DOMAIN_MAP section 3.12, which lists only three notification
events. The remaining DOMAIN_MAP-only event,
`communication.message.moderated`, belongs to the communication
domain (U4), not to notifications, and is not added here.

## Envelope

Every event carries `event_id`, `event_type`, `event_version`,
`tenant_id`, `occurred_at`, `correlation_id`, `trace_id`,
`idempotency_key`, and `data`. That shape follows spec section 7,
which names the first six fields plus `data`; `trace_id` and
`idempotency_key` are added here because ARCHITECTURE.md rule 9
requires idempotency keys and rule 6 requires correlation and trace
IDs on events. `trace_id` equals `correlation_id` in the foundation
(`internal/platform/observability`) until distributed tracing lands.
`idempotency_key` defaults to `event_id` when the producer has no
distinct key.

Payloads carry identifiers only. No secrets, passwords, tokens, or
unnecessary student data appear in any event. Consumers fetch
authorized details through domain interfaces.

## Persistence mapping (outbox)

Events are written to the transactional outbox in the same
transaction as the business change (migrations/0001_outbox.up.sql,
table `outbox_events`). The mapping is:

| Envelope field | Outbox column |
|---|---|
| `event_id` | `event_id` (UNIQUE, the dedup key) |
| `event_type` | `event_type` |
| `event_version` | `event_version` |
| `tenant_id` | `tenant_id` |
| `occurred_at` | `occurred_at` |
| `correlation_id` | `correlation_id` |
| `data` | `payload` (JSONB) |
| `trace_id` | stored inside `payload`, no dedicated column |
| `idempotency_key` | stored inside `payload`, no dedicated column |

The outbox table has no `trace_id` or `idempotency_key` columns.
That is a known gap, not a contradiction: the relay worker reads
`trace_id` and `idempotency_key` back out of the stored payload
when it re-emits the envelope, and the table's UNIQUE `event_id`
is the primary dedup key. If a later migration adds dedicated
columns, the envelope does not change; only this mapping table
does. The relay worker is not built yet (Phase 1 data-platform
gap, TRACK.md).

## Naming note

Event types here use the dotted form with snake_case segments
(`identity.user.created`, `institution.config.changed`), matching
spec section 7. DOMAIN_MAP is the ownership authority for event
names: section 3.1 names the institution-domain events
(`institution.tenant.created`, `institution.config.changed`,
`institution.campus.created`) and section 3.2 names the identity
events (`identity.user.created`, `identity.session.revoked`); the
names in these files match DOMAIN_MAP exactly. The dotted form in
these files is canonical; the underscore form is rejected, not
kept as an alias.

## Changing an event

`event_version` starts at 1. A backwards-compatible change (an
optional field added to `data`) keeps the version and is noted in
`api/README.md`. A breaking change (a required field added, a field
removed or retyped) increments `event_version` and is announced to
every subscriber before it ships. Consumers must ignore unknown
fields and reject unknown major versions.
