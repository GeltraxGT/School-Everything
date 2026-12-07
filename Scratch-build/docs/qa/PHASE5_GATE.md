# Phase 5 QA Gate — evidence (U8)

Gate: spec §14 — "Financial idempotency, auditability and report
correctness pass."

Scope: QA gate tests ONLY. No production code, no contract edits,
no migrations, no Flutter code, no TRACK.md/CHANGELOG.md, no
cmd/server/main.go, no push. Worktree
`/home/hatch/workspace/work-scratch-qagate5`, branch
`qa-gate-phase5`, based on main `d5ac7f9`. Fresh test database
`scratch_test_p5u8` (plus `scratch_test_p5u8live` for the live
smoke only).

## Gate tests

`Scratch-build/tests/qa_gate_phase5_test.go` — 7 tests, all against
the FULL 18-module registry wired exactly as cmd/server/main.go
wires it, over a real PostgreSQL database and a real httptest
server. The env (`newP5Env`) mirrors the Phase 4 gate env and
adds the Phase 5 tables to the truncate.

| Test | Gate criterion |
| --- | --- |
| `TestPhase5FeeToPaymentE2E` | (1) Fee-to-payment E2E with idempotency, receipt, ledger, refund |
| `TestPhase5LedgerAndAuditExports` | (2) Ledger and audit exports: totals, tenant scoping, redaction |
| `TestPhase5AnalyticsReconciliation` | (3) Analytics reconciliation against seeded rows |
| `TestPhase5LogIngestionAndSearch` | (4) Log ingestion and search, correlation trace, redaction |
| `TestPhase5TenantIsolationAllNewDomains` | (5) Tenant isolation across finance, analytics, audit |
| `TestPhase5ContractSpotCheck` | (6) Contract spot-check: 88 ops, 10 events, version |
| `TestPhase5RolePresetsCarryPhase5Permissions` | Presets carry all 19 Phase 5 permissions |

### What each gate test proves

**Fee-to-payment E2E.** Fee head (tuition/TUITION) → fee plan
(10000 INR, 2 instalments) → fee schedule (5000, seq 1) →
invoice (lines 6000 fee_head + 4000 examination_fee, total
10000 = sum of lines, linked to the plan) → concession (fixed
500, event `finance.concession.applied`, invoice totals
unchanged) → payment 4000 (upi) with receipt `RCP-000001`,
invoice partially_paid 4000/6000 → replay of the same
Idempotency-Key returns the original payment with 200 and
creates no second payment or receipt row → same key with a
different amount is 409 `finance.idempotency_key_conflict` →
missing key is 400 → payment 6000 settles the invoice (paid,
10000/0) → payment on a paid invoice is 409
`finance.invoice_already_paid` → ledger has 3 entries (invoice
debit 10000, two payment credits), debit = credit = 10000,
balance after 0 → reconciliation 10000/10000/0/0 and the
identity collected + outstanding = invoiced holds → refund
2000 requested and approved (invoice partially_paid 8000/2000,
event `finance.refund.approved`) → ledger has 4 entries
(debit 12000, credit 10000, balance after 2000) →
reconciliation after refund is invoiced 10000, collected 10000
(gross), outstanding 2000, refunded 2000, and the net identity
collected − refunded + outstanding = invoiced holds.

**Ledger and audit exports.** Analytics finance export (CSV)
carries header + the one tenant-A invoice row with totals
2500.00/1000.00/1500.00; the tenant-B invoice never appears
(checked by UUID: invoice numbers are per-tenant monotonic,
so both tenants legitimately number their first invoice
INV-000001); PDF export is 400; cross-tenant download and get
are 404; tenant B's export list is empty. Audit export (scope
`audit_events`, domain finance) carries the seeded finance row,
redacts the seeded `api_key` to `[redacted]`, and contains no
tenant-B row and no unfiltered hostel row; cross-tenant
download is 404; each export writes one
`audit.export.requested` trail row.

**Analytics reconciliation.** U5 seed pattern with fresh seeds
(3 enrolled, 1 transferred, 1 withdrawn; 2 enrolled
applications; 2 sessions with 2 present, 1 absent, 1 late; 1
published assessment with marks 80, 40, one absent; invoices
1000.00 + 500.00 with one 600.00 payment; 4 beds, 2 occupied).
Dashboards equal the seeded records: enrollment total 3, new 2,
transfers 1/1, withdrawals 1 (and by year, total 3 with the
year echoed); attendance sessions 2, present 2, absent 1, late
1, rate 0.5, escalated 1; academic assessments 2, absent marks
1, published 3, pass rate 0.5, average 60 (absent excluded);
finance invoiced 1500, collected 600, outstanding 900, overdue
500, rate 0.4, INR (void invoice excluded) — and the finance
dashboard agrees with `/finance/reconciliation` over the same
rows; hostel beds 4, occupied 2, rate 0.5, pending 1,
outpasses 1, tickets 1. Report run on the enrollment report
counts 3 rows and emits `analytics.report.generated`; the
finance export carries all three seeded invoice rows.

**Log ingestion and search.** Seeded audit events and app-log
rows are searchable by severity (2 errors), module (1 hostel),
correlation id (2 tenant-A rows), free text (2), and paging
(page 2 of 3, 1 row); invalid severity is 400;
unauthenticated is 401. Audit events filter by
domain+action (1 row) and actor+time (2 rows); cross-tenant
get is 404. Correlation `corr-gate-1` traces 2 logs + 1 audit
event in time order; unknown id is 404; an id existing only in
tenant A is 404 for tenant B; an id existing in both tenants
returns only the caller's own row. UPDATE/DELETE on
`audit_events` and `app_log_entries` are rejected by the
append-only triggers. POST/PATCH/DELETE on
`/api/v1/audit/logs` and `/api/v1/audit/events` are 404/405 and
write no rows: there is no public ingestion endpoint.
Redaction holds in both CSV exports: the seeded
`sk-live-GATE-SECRET-9Z` and `password=hunter2-gate-secret`
never appear; both CSVs carry `[redacted]`.

**Tenant isolation.** Finance: cross-tenant invoice read 404
(no invoice number leak), cross-tenant payment write 404,
unauthenticated read/write 401, reader without `fee.configure`
or `payment.record` 403, tenant-B ledger list empty. Analytics:
cross-tenant report read/run 404, unauthenticated dashboard
and report write 401, reader without `report.manage` or
`metrics.read` 403, tenant-B enrollment dashboard 0 students
in tenant B. Audit: cross-tenant event read 404, tenant-B
export succeeds in its own tenant with 0 records,
unauthenticated event read and log search 401, reader without
`export.manage` or `log.manage` 403, cross-tenant correlation
trace 404. Every tenant-B list endpoint returns 200 with zero
rows.

**Contract spot-check.** `/health/ready` 200, db ready, all 18
modules listed. OpenAPI version `0.5.0-phase5`, 274 paths, 400
operations, 88 Phase 5 operations, 383 schemas. Every Phase 5
operation, unauthenticated, returns 401 (88/88 checked). All
10 Phase 5 event schemas parse, declare the full envelope,
carry the matching `event_type` const, and are listed in
`api/events/README.md`. GET `/api/v1/finance/invoices`
authenticated returns 200: the Phase 3/4 404 drift is resolved.

**Role presets.** All 19 Phase 5 permissions (11 finance, 4
analytics, 4 audit) are exercised by users holding ONLY the
preset role, with no explicit grant: accountant creates fee
heads, invoices, payments, refunds, concessions, reminders;
auditor reads fee heads and the ledger, lists audit events and
logs, creates audit exports; parent reads invoices, payments,
concessions; institution administrator reads dashboards,
reports, and metrics, creates reports and saved searches. The
auditor preset cannot record a payment (403): presets are
fail-closed per permission. One correction from the first run:
the parent preset holds no `finance.fee.read` — the auditor
preset is the one that reads fee heads.

## Fixes applied during the gate (test-side only)

Five failures on the first gate run, all test bugs except one
live drift (Finding 1 below):

1. The invoice helper never sent `fee_plan_id`, so the
   invoice-plan link assertion failed. Fixed the helper to
   carry the plan id.
2. The tenant-B leak check compared invoice numbers, but
   numbers are monotonic per tenant (both first invoices are
   INV-000001). The check now compares the tenant-B invoice
   UUID.
3. The reconciliation test requested a finance export against
   an enrollment-scoped report; the service correctly rejected
   it with 400. The test now creates a finance-scoped report
   for the export.
4. The cross-tenant correlation assertion used an id that
   exists in both tenants; tenant B correctly returns its own
   row. The test now asserts 404 for an id existing only in
   tenant A, and asserts tenant B's own trace returns only its
   row.
5. The preset test assumed the parent preset holds
   `finance.fee.read`; it does not. The auditor preset reads
   fee heads.

## Full verification set (exact counts)

| Check | Command / evidence | Result |
| --- | --- | --- |
| `gofmt -l .` | clean | **Clean** |
| `go vet ./...` | pass | **Pass** |
| Go suite, with DB | `go test -count=1 -p 1 -v ./...` with `TEST_DATABASE_URL` on `scratch_test_p5u8` | **362 PASS / 0 FAIL / 0 SKIP** (355 coordinator baseline + 7 gate tests); log `/tmp/qa5-full-db.log` |
| Go suite, without DB | `go test -count=1 -p 1 -v ./...` without `TEST_DATABASE_URL` | **141 PASS / 0 FAIL / 221 SKIP** (141 baseline + 7 gate tests skipping `BLOCKED`, never counted as passing); log `/tmp/qa5-full-nodb.log` |
| Gate tests alone | `go test -count=1 -p 1 -run TestPhase5... ./tests/` on `scratch_test_p5u8` | **7 PASS / 0 FAIL** (re-run after the final state, green) |
| Live smoke | built binary `~/workspace/.qa5-tmp/qa5-server` on `:18101` against `scratch_test_p5u8live`, killed after | **PASS** — 29/29 checks, see trace below |
| Flutter | out of scope for this unit (no Flutter code touched) | **Not run** |

### Live smoke trace (server on port 18101)

```text
$ DATABASE_URL=<redacted> ADDR=:18101 qa5-server
$ curl -s http://127.0.0.1:18101/health/ready
{"status":"ok","db":"ready","modules":["identity","institution","students","admissions",
"academics","timetable","attendance","assessment","hostel","library","transport","facilities",
"finance","analytics","audit","communication","notifications","websocket"]}
OK health/ready (200)
OK health db ready
OK health modules include finance analytics audit
OK health modules count 18
OK unauthenticated finance invoices (401)
OK login smoke admin (200)
OK create academic year (201)
OK create grade structure (201)
OK create admissions application (201)
OK review application (200)
OK decide application (200)
OK enroll student (201)
OK enrolled student id present
OK create fee head (201)
OK create fee plan (201)
OK create invoice (201)
OK invoice total 10000
OK record payment 4000 (201)
OK payment has receipt
OK replay payment same key (200)
OK replay returns original payment
OK record payment 6000 (201)
OK get invoice after payment (200)
OK invoice paid 10000/0
OK reconciliation (200)
OK reconciliation 10000/10000/0
OK finance dashboard (200)
OK dashboard agrees with reconciliation
OK GET /api/v1/modules includes finance analytics audit
SMOKE PASS
$ curl http://127.0.0.1:18101/health/ready  # connection refused, port closed
```

E2E covered over HTTP: login, year, grade structure,
admissions application → review → decide → enroll, fee head →
fee plan → invoice (6000 + 4000) → payment 4000 with receipt →
idempotent replay returning the original payment → payment
6000 → invoice paid 10000/0 → reconciliation and finance
dashboard agreeing at 10000/10000/0. The smoke admin was
provisioned through the identity service calls (the documented
BOOTSTRAP_ADMIN step 2 path, `CreateUser` + `CreateMembership`),
never by hand-inserted rows; the provisioner was a temporary
`cmd/provision-smoke` package, deleted before commit.

## Findings (production behaviour, no code changed)

1. **Double-decide error code drift (new, measured live).**
   The contract's 409 example for
   `POST /api/v1/finance/refunds/{refundId}/approve` promises
   `finance.refund_already_decided`, but the live service
   returns `finance.refund_not_requested` on a second decide
   (`internal/domains/finance/service_payments.go:1079`). The
   same shape holds for reject (`:1156`) and for waivers
   (`finance.waiver_not_requested` at `:1346` and `:1407`,
   where the contract promises
   `finance.waiver_already_decided`). The money behaviour is
   correct: the second decide is a 409 and the invoice totals
   read after the attempt are unchanged (partially_paid
   8000/2000). The gate asserts the live code. This needs a
   contract revision (or a service change) by the coordinator,
   the same way the Phase 4 `hostel.bed_unavailable` drift was
   resolved by a contract revision. It does not block the gate:
   the status is right, the money does not move twice, and
   only the error-code string differs from the contract
   example.

## Known limitations (pinned, not fixed)

- (a) A concession is a standalone grant record: creating one
  does not change any invoice total (no invoice-adjustment
  path exists). The gate asserts the invoice is unchanged
  after the concession lands.
- (b) Reconciliation `TotalCollected` is gross payments, not
  net of refunds: after a refund, collected + outstanding !=
  invoiced; the net identity is collected − refunded +
  outstanding = invoiced.
- (c) Report runs and exports are synchronous; export CSV
  lives in service memory (restart loses it); no PDF export
  (CSV only).
- (d) Several finance writes have no outbox event (no
  schema): fee heads, plans, schedules, instalments.
- (e) Parent/student own-scope narrowing is tenant +
  permission only.
- (f) No reporting views exist; dashboards aggregate source
  tables tenant-scoped at read time.
- (g) `TestWSReadEventBroadcast` is a known parallel-run
  timing flake; it did not fail in the full run here (362/362
  green, no re-run needed).
- (h) Real-device results: none in scope, none claimed.
  Flutter was not run (no Flutter code in this unit).

## Criterion-by-criterion table (spec §14)

| Criterion | Evidence | Result |
| --- | --- | --- |
| Financial idempotency | `TestPhase5FeeToPaymentE2E` (replay 200 same id, conflict 409 `finance.idempotency_key_conflict`, missing key 400, one payment row and one receipt row after replay); live smoke replay over HTTP | PASS |
| Auditability | `TestPhase5LogIngestionAndSearch` (append-only triggers, no ingestion endpoint, correlation trace, audit trail row per export); `TestPhase5LedgerAndAuditExports` (redaction, tenant scoping) | PASS |
| Report correctness | `TestPhase5AnalyticsReconciliation` (all five dashboards equal seeded rows; report run row count 3; export rows); finance dashboard agrees with reconciliation live | PASS |
| Tenant isolation | `TestPhase5TenantIsolationAllNewDomains` (404/401/403 across finance, analytics, audit) | PASS |
| Contract | `TestPhase5ContractSpotCheck` (version 0.5.0-phase5, 274/400/88/383, 88/88 live 401s, 10 event schemas, invoices route live 200) | PASS, with Finding 1 |
| Role presets | `TestPhase5RolePresetsCarryPhase5Permissions` (all 19 permissions exercised by preset-only users) | PASS |
| Full suites green | Go 362/0/0 with DB, 141/0/221 without; live smoke PASS | PASS |

## GATE VERDICT: MET

Financial idempotency, auditability and report correctness pass:
the fee-to-payment flow reconciles end to end with idempotent
replay, the refund path moves money back and recomputes totals,
ledger and audit exports are tenant-scoped with redaction
holding, every dashboard number equals its seeded records, logs
and audit events are searchable with correlation traces, tenant
isolation holds on every new Phase 5 path, the contract counts
and live routes check out, and all 19 Phase 5 permissions are
carried by the role presets. One finding stands: the
double-decide error code drift (Finding 1), which needs a
contract revision by the coordinator and does not change any
money behaviour.

## Files

- `Scratch-build/tests/qa_gate_phase5_test.go` (new, 7 tests)
- `Scratch-build/docs/qa/PHASE5_GATE.md` (new, this report)

No production code, contract, migration, Flutter, TRACK.md,
CHANGELOG.md, or main.go change. No push. Branch
`qa-gate-phase5`, commit pending (see handoff).
