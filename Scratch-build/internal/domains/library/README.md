# Library domain

Owns the catalogue, copies, loans, reservations, overdue notices,
and fines (migration 0013, OpenAPI v0.4.0-phase4 Library tag, 21
operations).

## Rules

- Catalogue counts are service-owned. Creating a copy raises
  `total_copies` and `available_copies` by one. Issuing a loan
  lowers `available_copies` by one and marks the copy `on_loan`.
  Returning a loan restores both. Moving a copy out of or into
  `available` through PATCH adjusts `available_copies` by one.
  A copy becomes `on_loan` only by issuing a loan.
- One active loan per copy. The partial unique index in migration
  0013 enforces it, and the service pre-checks copy status so the
  conflict surfaces as 409 `library.copy_unavailable` (the
  contract wording) instead of a database error.
- One active reservation per student per item. Same shape: the
  partial unique index plus a 409 `library.reservation_exists`.
  Queue positions are one past the highest active position.
- Fulfilling a reservation issues a loan for the named copy. The
  contract fulfil request carries no due date, so the loan runs
  14 days from issue (`DefaultLoanDays`).
- Fines are a finance stub only. `finance_invoice_id` is always
  NULL and the column carries no foreign key (Phase 5 owns
  finance). There is no POST /fines endpoint in the contract;
  `RecordFine` is a service method for overdue and damage
  handling. `MarkOverdue` is a service method for a scheduled job
  or an operator; it flips past-due loans to `overdue` and emits
  one `library.item.overdue` event per loan.
- Catalogue and copy CRUD have no event schema in `api/events`,
  so they write no outbox event. Loan issue, loan return, overdue
  marking, fine recording, reservation creation, and reservation
  fulfilment each write their event in the same transaction as
  the business change (ADR-006, `TenantTxWithSetting`).
