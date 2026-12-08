package finance

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/students"
)

func TestFinanceFeeHeadsCRUD(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	reader := env.login(t, "reader-a@example.test")
	noperm := env.login(t, "noperm-a@example.test")

	// Unauthenticated is 401.
	res := env.do(t, http.MethodGet, "/api/v1/finance/fee-heads", nil, nil, false)
	mustStatus(t, res, http.StatusUnauthorized, "list fee heads unauthenticated")

	// No permission is 403.
	res = env.do(t, http.MethodGet, "/api/v1/finance/fee-heads", nil, noperm, false)
	mustStatus(t, res, http.StatusForbidden, "list fee heads without permission")

	// Create, then duplicate code is 409.
	head := env.seedFeeHead(t, admin)
	if head.Category != "tuition" || head.Code != "TUITION" || !head.IsActive {
		t.Fatalf("fee head shape: %+v", head)
	}
	res = env.do(t, http.MethodPost, "/api/v1/finance/fee-heads",
		map[string]any{"category": "tuition", "code": "TUITION", "name": "Again"}, admin, true)
	mustStatus(t, res, http.StatusConflict, "duplicate fee head code")

	// Reader cannot create (403) but can list and get.
	res = env.do(t, http.MethodPost, "/api/v1/finance/fee-heads",
		map[string]any{"category": "tuition", "code": "OTHER", "name": "Other"}, reader, true)
	mustStatus(t, res, http.StatusForbidden, "reader create fee head")
	res = env.do(t, http.MethodGet, "/api/v1/finance/fee-heads", nil, reader, false)
	mustStatus(t, res, http.StatusOK, "reader list fee heads")
	var list FeeHeadListResponse
	mustDecode(t, res, &list)
	if len(list.Data) != 1 || list.Pagination.TotalItems != 1 {
		t.Fatalf("fee head list: %+v", list)
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/fee-heads/"+head.ID, nil, reader, false)
	mustStatus(t, res, http.StatusOK, "reader get fee head")

	// Cross-tenant id is 404, never another tenant's row.
	adminB := env.login(t, "admin-b@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/finance/fee-heads/"+head.ID, nil, adminB, false)
	mustStatus(t, res, http.StatusNotFound, "cross-tenant fee head is 404")

	// Patch allowlisted fields only.
	res = env.do(t, http.MethodPatch, "/api/v1/finance/fee-heads/"+head.ID,
		map[string]any{"name": "Tuition Fees", "is_active": false}, admin, true)
	mustStatus(t, res, http.StatusOK, "patch fee head")
	var updated FeeHead
	mustDecode(t, res, &updated)
	if updated.Name != "Tuition Fees" || updated.IsActive {
		t.Fatalf("patched fee head: %+v", updated)
	}
	// Bad category is 400.
	res = env.do(t, http.MethodPost, "/api/v1/finance/fee-heads",
		map[string]any{"category": "nope", "code": "X", "name": "X"}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "bad category")
}

func TestFinanceFeePlansAndSchedules(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	head := env.seedFeeHead(t, admin)
	plan := env.seedFeePlan(t, admin, head.ID)
	if plan.Amount != 10000 || plan.Currency != "INR" || plan.InstalmentCount != 2 {
		t.Fatalf("fee plan shape: %+v", plan)
	}
	// Plan against a missing fee head is 404.
	res := env.do(t, http.MethodPost, "/api/v1/finance/fee-plans",
		map[string]any{"fee_head_id": uuidString(), "academic_year_id": env.yearA,
			"name": "Nope", "amount": 10.0, "currency": "INR"}, admin, true)
	mustStatus(t, res, http.StatusNotFound, "plan with missing fee head")
	// Schedule create, duplicate sequence is 409.
	res = env.do(t, http.MethodPost, "/api/v1/finance/fee-schedules",
		map[string]any{"fee_plan_id": plan.ID, "name": "Term 1", "amount": 5000.0,
			"currency": "INR", "due_date": "2026-06-01", "sequence": 1}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create fee schedule")
	var sched FeeSchedule
	mustDecode(t, res, &sched)
	if sched.Amount != 5000 || sched.Sequence != 1 || sched.DueDate != "2026-06-01" {
		t.Fatalf("fee schedule shape: %+v", sched)
	}
	res = env.do(t, http.MethodPost, "/api/v1/finance/fee-schedules",
		map[string]any{"fee_plan_id": plan.ID, "name": "Term 1 again", "amount": 5000.0,
			"currency": "INR", "due_date": "2026-06-01", "sequence": 1}, admin, true)
	mustStatus(t, res, http.StatusConflict, "duplicate schedule sequence")
	res = env.do(t, http.MethodGet, "/api/v1/finance/fee-schedules/"+sched.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get fee schedule")
	res = env.do(t, http.MethodPatch, "/api/v1/finance/fee-plans/"+plan.ID,
		map[string]any{"amount": 12000.0}, admin, true)
	mustStatus(t, res, http.StatusOK, "patch fee plan")
	var patched FeePlan
	mustDecode(t, res, &patched)
	if patched.Amount != 12000 {
		t.Fatalf("patched fee plan amount: %v", patched.Amount)
	}
}

func TestFinanceInvoicePaymentFlow(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")

	// Missing Idempotency-Key is 400.
	res := env.do(t, http.MethodPost, "/api/v1/finance/invoices",
		map[string]any{"student_id": env.students["s1"], "due_date": "2027-03-31",
			"lines": []any{map[string]any{"amount": 100.0, "currency": "INR", "description": "Tuition", "source_type": "other"}}},
		admin, true)
	mustStatus(t, res, http.StatusBadRequest, "invoice without idempotency key")

	inv := env.seedInvoice(t, admin, "inv-1", "2027-03-31", []any{
		map[string]any{"amount": 60.0, "currency": "INR", "description": "Tuition", "source_type": "fee_head"},
		map[string]any{"amount": 40.0, "currency": "INR", "description": "Exam", "source_type": "examination_fee"},
	})
	if inv.TotalAmount != 100 || inv.OutstandingAmount != 100 || inv.PaidAmount != 0 {
		t.Fatalf("invoice totals: %+v", inv)
	}
	if inv.Status != "issued" || len(inv.Lines) != 2 || inv.InvoiceNumber == "" {
		t.Fatalf("invoice shape: %+v", inv)
	}

	// Overpaying is 400; paying more than outstanding never lands.
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": inv.ID, "student_id": env.students["s1"],
			"amount": 100.01, "currency": "INR", "method": "cash"}, admin, true, "pay-over")
	mustStatus(t, res, http.StatusBadRequest, "overpayment rejected")

	// Partial payment: receipt issued, invoice partially paid.
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": inv.ID, "student_id": env.students["s1"],
			"amount": 40.0, "currency": "INR", "method": "upi"}, admin, true, "pay-1")
	mustStatus(t, res, http.StatusCreated, "record partial payment")
	var pay Payment
	mustDecode(t, res, &pay)
	if pay.Amount != 40 || pay.Status != "recorded" || pay.ReceiptID == nil {
		t.Fatalf("payment shape: %+v", pay)
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/receipts/"+*pay.ReceiptID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get receipt")
	var receipt Receipt
	mustDecode(t, res, &receipt)
	if receipt.ReceiptNumber != "RCP-000001" || receipt.Amount != 40 {
		t.Fatalf("receipt shape: %+v", receipt)
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+inv.ID, nil, admin, false)
	var after Invoice
	mustDecode(t, res, &after)
	if after.Status != "partially_paid" || after.PaidAmount != 40 || after.OutstandingAmount != 60 {
		t.Fatalf("invoice after partial payment: %+v", after)
	}

	// Full payment settles the invoice and the ledger reconciles.
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": inv.ID, "student_id": env.students["s1"],
			"amount": 60.0, "currency": "INR", "method": "cash"}, admin, true, "pay-2")
	mustStatus(t, res, http.StatusCreated, "record final payment")
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+inv.ID, nil, admin, false)
	mustDecode(t, res, &after)
	if after.Status != "paid" || after.PaidAmount != 100 || after.OutstandingAmount != 0 {
		t.Fatalf("invoice after full payment: %+v", after)
	}
	// A paid invoice rejects further payment with 409.
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": inv.ID, "student_id": env.students["s1"],
			"amount": 1.0, "currency": "INR", "method": "cash"}, admin, true, "pay-3")
	mustStatus(t, res, http.StatusConflict, "payment on paid invoice")

	// Ledger: invoice debit 100, two payment credits, balance ends 0.
	res = env.do(t, http.MethodGet, "/api/v1/finance/ledger-entries?student_id="+env.students["s1"], nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list ledger entries")
	var ledger LedgerEntryListResponse
	mustDecode(t, res, &ledger)
	if len(ledger.Data) != 3 {
		t.Fatalf("ledger entries: want 3, got %d: %+v", len(ledger.Data), ledger.Data)
	}
	var debit, credit float64
	for _, e := range ledger.Data {
		debit += e.DebitAmount
		credit += e.CreditAmount
	}
	if debit != 100 || credit != 100 {
		t.Fatalf("ledger sums: debit %v credit %v", debit, credit)
	}
	if ledger.Data[0].BalanceAfter != 0 {
		t.Fatalf("ledger balance after: %v", ledger.Data[0].BalanceAfter)
	}
	// Outbox holds the invoice, payment and receipt events.
	types := outboxTypes(t, env, env.tenantA)
	if !containsAll(types, "finance.invoice.issued", "finance.payment.recorded", "finance.receipt.issued") {
		t.Fatalf("outbox events: %v", types)
	}
}

func TestFinanceIdempotency(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	body := map[string]any{"student_id": env.students["s1"], "due_date": "2027-03-31",
		"lines": []any{map[string]any{"amount": 50.0, "currency": "INR", "description": "Tuition", "source_type": "other"}}}

	// Same key, same request: 200 with the original, one row only.
	res := env.doKey(t, http.MethodPost, "/api/v1/finance/invoices", body, admin, true, "idem-inv")
	mustStatus(t, res, http.StatusCreated, "invoice first create")
	var first Invoice
	mustDecode(t, res, &first)
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/invoices", body, admin, true, "idem-inv")
	mustStatus(t, res, http.StatusOK, "invoice replay returns 200")
	var replay Invoice
	mustDecode(t, res, &replay)
	if replay.ID != first.ID {
		t.Fatalf("invoice replay returned a different invoice: %s vs %s", replay.ID, first.ID)
	}
	if n := countRows(t, env, "finance_invoices", env.tenantA); n != 1 {
		t.Fatalf("invoice rows after replay: want 1, got %d", n)
	}
	// Same key, different request: 409 finance.idempotency_key_conflict.
	other := map[string]any{"student_id": env.students["s1"], "due_date": "2027-03-31",
		"lines": []any{map[string]any{"amount": 60.0, "currency": "INR", "description": "Tuition", "source_type": "other"}}}
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/invoices", other, admin, true, "idem-inv")
	mustStatus(t, res, http.StatusConflict, "invoice replay with different request")
	var errBody map[string]any
	mustDecode(t, res, &errBody)
	if errBody["error"].(map[string]any)["code"] != "finance.idempotency_key_conflict" {
		t.Fatalf("conflict code: %v", errBody)
	}
	if n := countRows(t, env, "finance_invoices", env.tenantA); n != 1 {
		t.Fatalf("invoice rows after conflict: want 1, got %d", n)
	}

	// Payment replay: same key returns the original payment, 200.
	payBody := map[string]any{"invoice_id": first.ID, "student_id": env.students["s1"],
		"amount": 50.0, "currency": "INR", "method": "cash"}
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments", payBody, admin, true, "idem-pay")
	mustStatus(t, res, http.StatusCreated, "payment first record")
	var pay1 Payment
	mustDecode(t, res, &pay1)
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments", payBody, admin, true, "idem-pay")
	mustStatus(t, res, http.StatusOK, "payment replay returns 200")
	var pay2 Payment
	mustDecode(t, res, &pay2)
	if pay2.ID != pay1.ID {
		t.Fatalf("payment replay returned a different payment")
	}
	if n := countRows(t, env, "finance_payments", env.tenantA); n != 1 {
		t.Fatalf("payment rows after replay: want 1, got %d", n)
	}
	if n := countRows(t, env, "finance_receipts", env.tenantA); n != 1 {
		t.Fatalf("receipt rows after payment replay: want 1, got %d", n)
	}
	// Payment replay with a different amount is 409.
	diffPay := map[string]any{"invoice_id": first.ID, "student_id": env.students["s1"],
		"amount": 10.0, "currency": "INR", "method": "cash"}
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments", diffPay, admin, true, "idem-pay")
	mustStatus(t, res, http.StatusConflict, "payment replay with different request")

	// Refund replay: same key returns the original refund, 200.
	refBody := map[string]any{"payment_id": pay1.ID, "student_id": env.students["s1"],
		"amount": 10.0, "currency": "INR", "reason": "Duplicate charge"}
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/refunds", refBody, admin, true, "idem-ref")
	mustStatus(t, res, http.StatusCreated, "refund first request")
	var ref1 Refund
	mustDecode(t, res, &ref1)
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/refunds", refBody, admin, true, "idem-ref")
	mustStatus(t, res, http.StatusOK, "refund replay returns 200")
	var ref2 Refund
	mustDecode(t, res, &ref2)
	if ref2.ID != ref1.ID {
		t.Fatalf("refund replay returned a different refund")
	}
	if n := countRows(t, env, "finance_refunds", env.tenantA); n != 1 {
		t.Fatalf("refund rows after replay: want 1, got %d", n)
	}
	// Missing key on payment and refund is 400.
	res = env.do(t, http.MethodPost, "/api/v1/finance/payments", payBody, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "payment without idempotency key")
	res = env.do(t, http.MethodPost, "/api/v1/finance/refunds", refBody, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "refund without idempotency key")
}

func TestFinanceRefundAndWaiverFlow(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	_, pay := env.seedPaidInvoice(t, admin, "rw", 200)

	// A refund cannot exceed the payment it refunds.
	res := env.doKey(t, http.MethodPost, "/api/v1/finance/refunds",
		map[string]any{"payment_id": pay.ID, "student_id": env.students["s1"],
			"amount": 201.0, "currency": "INR", "reason": "Too much"}, admin, true, "ref-big")
	mustStatus(t, res, http.StatusBadRequest, "refund exceeding payment")

	// Request, then approve: money moves back, invoice reopens.
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/refunds",
		map[string]any{"payment_id": pay.ID, "student_id": env.students["s1"],
			"amount": 50.0, "currency": "INR", "reason": "Duplicate charge"}, admin, true, "ref-1")
	mustStatus(t, res, http.StatusCreated, "request refund")
	var ref Refund
	mustDecode(t, res, &ref)
	if ref.Status != "requested" {
		t.Fatalf("refund initial status: %s", ref.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/finance/refunds/"+ref.ID+"/approve",
		map[string]any{"decision_note": "Verified"}, admin, true)
	mustStatus(t, res, http.StatusOK, "approve refund")
	var approved Refund
	mustDecode(t, res, &approved)
	if approved.Status != "approved" || approved.DecidedBy == nil {
		t.Fatalf("approved refund: %+v", approved)
	}
	// Approving again is 409.
	res = env.do(t, http.MethodPost, "/api/v1/finance/refunds/"+ref.ID+"/approve", nil, admin, true)
	mustStatus(t, res, http.StatusConflict, "approve refund twice")
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+pay.InvoiceID, nil, admin, false)
	var inv Invoice
	mustDecode(t, res, &inv)
	if inv.Status != "partially_paid" || inv.PaidAmount != 150 || inv.OutstandingAmount != 50 {
		t.Fatalf("invoice after refund approval: %+v", inv)
	}
	if !containsAll(outboxTypes(t, env, env.tenantA), "finance.refund.approved") {
		t.Fatalf("refund.approved event missing")
	}

	// Reject path: a second refund request is rejected, nothing moves.
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/refunds",
		map[string]any{"payment_id": pay.ID, "student_id": env.students["s1"],
			"amount": 10.0, "currency": "INR", "reason": "Change of mind"}, admin, true, "ref-2")
	mustStatus(t, res, http.StatusCreated, "request second refund")
	var ref2 Refund
	mustDecode(t, res, &ref2)
	res = env.do(t, http.MethodPost, "/api/v1/finance/refunds/"+ref2.ID+"/reject", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "reject refund")
	var rejected Refund
	mustDecode(t, res, &rejected)
	if rejected.Status != "rejected" {
		t.Fatalf("rejected refund status: %s", rejected.Status)
	}

	// Waiver: request then approve reduces the outstanding amount.
	inv2 := env.seedInvoice(t, admin, "wv-inv", "2027-03-31", []any{
		map[string]any{"amount": 100.0, "currency": "INR", "description": "Tuition", "source_type": "other"},
	})
	res = env.do(t, http.MethodPost, "/api/v1/finance/waivers",
		map[string]any{"invoice_id": inv2.ID, "student_id": env.students["s1"],
			"amount": 101.0, "currency": "INR", "reason": "Too big"}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "waiver exceeding outstanding")
	res = env.do(t, http.MethodPost, "/api/v1/finance/waivers",
		map[string]any{"invoice_id": inv2.ID, "student_id": env.students["s1"],
			"amount": 30.0, "currency": "INR", "reason": "Hardship"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "request waiver")
	var w Waiver
	mustDecode(t, res, &w)
	res = env.do(t, http.MethodPost, "/api/v1/finance/waivers/"+w.ID+"/approve", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "approve waiver")
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+inv2.ID, nil, admin, false)
	var invAfter Invoice
	mustDecode(t, res, &invAfter)
	if invAfter.OutstandingAmount != 70 || invAfter.Status != "partially_paid" {
		t.Fatalf("invoice after waiver approval: %+v", invAfter)
	}
	if !containsAll(outboxTypes(t, env, env.tenantA), "finance.waiver.approved") {
		t.Fatalf("waiver.approved event missing")
	}
}

func TestFinanceInstalments(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	inv := env.seedInvoice(t, admin, "inst-inv", "2027-03-31", []any{
		map[string]any{"amount": 100.0, "currency": "INR", "description": "Tuition", "source_type": "other"},
	})
	res := env.do(t, http.MethodPost, "/api/v1/finance/invoices/"+inv.ID+"/instalments",
		map[string]any{"amount": 60.0, "currency": "INR", "due_date": "2026-06-01", "sequence": 1}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create instalment 1")
	var in1 Instalment
	mustDecode(t, res, &in1)
	// Amounts must sum to the invoice total: 60 + 50 exceeds 100.
	res = env.do(t, http.MethodPost, "/api/v1/finance/invoices/"+inv.ID+"/instalments",
		map[string]any{"amount": 50.0, "currency": "INR", "due_date": "2026-09-01", "sequence": 2}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "instalments exceeding total")
	res = env.do(t, http.MethodPost, "/api/v1/finance/invoices/"+inv.ID+"/instalments",
		map[string]any{"amount": 40.0, "currency": "INR", "due_date": "2026-09-01", "sequence": 2}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create instalment 2")
	// Duplicate sequence is 409.
	res = env.do(t, http.MethodPost, "/api/v1/finance/invoices/"+inv.ID+"/instalments",
		map[string]any{"amount": 1.0, "currency": "INR", "due_date": "2026-09-01", "sequence": 2}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "duplicate instalment sequence rejected")
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+inv.ID+"/instalments", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list instalments")
	var list InstalmentListResponse
	mustDecode(t, res, &list)
	if len(list.Data) != 2 || list.Data[0].Sequence != 1 || list.Data[1].Sequence != 2 {
		t.Fatalf("instalment list: %+v", list)
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/instalments/"+in1.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get instalment")
	// Paying the first instalment in full marks it paid.
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": inv.ID, "instalment_id": in1.ID, "student_id": env.students["s1"],
			"amount": 60.0, "currency": "INR", "method": "cash"}, admin, true, "inst-pay")
	mustStatus(t, res, http.StatusCreated, "pay instalment")
	res = env.do(t, http.MethodGet, "/api/v1/finance/instalments/"+in1.ID, nil, admin, false)
	var paid Instalment
	mustDecode(t, res, &paid)
	if paid.Status != "paid" || paid.PaidAt == nil {
		t.Fatalf("instalment after payment: %+v", paid)
	}
}

func TestFinanceConcessionsAndScholarships(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	head := env.seedFeeHead(t, admin)
	res := env.do(t, http.MethodPost, "/api/v1/finance/concessions",
		map[string]any{"student_id": env.students["s1"], "academic_year_id": env.yearA,
			"fee_head_id": head.ID, "type": "percentage_discount", "value_type": "percentage",
			"value": 10.0, "reason": "Merit"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create percentage concession")
	var c Concession
	mustDecode(t, res, &c)
	if c.Value != 10 || c.Status != "active" {
		t.Fatalf("concession shape: %+v", c)
	}
	// Percentage over 100 is 400; mismatched type/value_type is 400.
	res = env.do(t, http.MethodPost, "/api/v1/finance/concessions",
		map[string]any{"student_id": env.students["s1"], "academic_year_id": env.yearA,
			"type": "percentage_discount", "value_type": "percentage", "value": 101.0}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "percentage over 100")
	res = env.do(t, http.MethodPost, "/api/v1/finance/concessions",
		map[string]any{"student_id": env.students["s1"], "academic_year_id": env.yearA,
			"type": "fixed_discount", "value_type": "percentage", "value": 10.0}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "fixed discount with percentage value_type")
	res = env.do(t, http.MethodPost, "/api/v1/finance/concessions",
		map[string]any{"student_id": env.students["s1"], "academic_year_id": env.yearA,
			"type": "fixed_discount", "value_type": "fixed_amount", "value": 500.0,
			"reason": "Sibling"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create fixed concession")
	res = env.do(t, http.MethodPatch, "/api/v1/finance/concessions/"+c.ID,
		map[string]any{"status": "revoked"}, admin, true)
	mustStatus(t, res, http.StatusOK, "revoke concession")
	var revoked Concession
	mustDecode(t, res, &revoked)
	if revoked.Status != "revoked" || revoked.Value != 10 {
		t.Fatalf("revoked concession: %+v", revoked)
	}
	res = env.do(t, http.MethodPost, "/api/v1/finance/scholarships",
		map[string]any{"student_id": env.students["s1"], "academic_year_id": env.yearA,
			"name": "State Merit", "provider": "State", "amount": 2000.0, "currency": "INR"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create scholarship")
	var sc Scholarship
	mustDecode(t, res, &sc)
	if sc.Amount != 2000 || sc.Status != "active" {
		t.Fatalf("scholarship shape: %+v", sc)
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/scholarships/"+sc.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get scholarship")
	res = env.do(t, http.MethodPatch, "/api/v1/finance/scholarships/"+sc.ID,
		map[string]any{"status": "completed"}, admin, true)
	mustStatus(t, res, http.StatusOK, "complete scholarship")
	if !containsAll(outboxTypes(t, env, env.tenantA), "finance.concession.applied") {
		t.Fatalf("concession.applied event missing")
	}
}

func TestFinanceVoidInvoice(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	inv := env.seedInvoice(t, admin, "void-inv", "2027-03-31", []any{
		map[string]any{"amount": 100.0, "currency": "INR", "description": "Tuition", "source_type": "other"},
	})
	res := env.do(t, http.MethodPost, "/api/v1/finance/invoices/"+inv.ID+"/void",
		map[string]any{"reason": "Wrong student"}, admin, true)
	mustStatus(t, res, http.StatusOK, "void invoice")
	var voided Invoice
	mustDecode(t, res, &voided)
	if voided.Status != "void" || voided.OutstandingAmount != 0 {
		t.Fatalf("voided invoice: %+v", voided)
	}
	res = env.do(t, http.MethodPost, "/api/v1/finance/invoices/"+inv.ID+"/void",
		map[string]any{"reason": "Again"}, admin, true)
	mustStatus(t, res, http.StatusConflict, "void invoice twice")
	// A paid invoice cannot be voided.
	inv2, _ := env.seedPaidInvoice(t, admin, "void-paid", 50)
	res = env.do(t, http.MethodPost, "/api/v1/finance/invoices/"+inv2.ID+"/void",
		map[string]any{"reason": "Too late"}, admin, true)
	mustStatus(t, res, http.StatusConflict, "void paid invoice")
}

func TestFinanceBalancesOverdueRemindersReconciliation(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	past := env.seedInvoice(t, admin, "od-inv", "2026-01-01", []any{
		map[string]any{"amount": 80.0, "currency": "INR", "description": "Tuition", "source_type": "other"},
	})
	future := env.seedInvoice(t, admin, "fu-inv", "2027-03-31", []any{
		map[string]any{"amount": 20.0, "currency": "INR", "description": "Exam", "source_type": "examination_fee"},
	})
	res := env.do(t, http.MethodGet, "/api/v1/finance/overdue", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list overdue")
	var overdue InvoiceListResponse
	mustDecode(t, res, &overdue)
	if len(overdue.Data) != 1 || overdue.Data[0].ID != past.ID {
		t.Fatalf("overdue list: %+v", overdue.Data)
	}
	if overdue.Data[0].Status != "overdue" {
		t.Fatalf("overdue invoice status: %s", overdue.Data[0].Status)
	}
	if !containsAll(outboxTypes(t, env, env.tenantA), "finance.invoice.overdue") {
		t.Fatalf("invoice.overdue event missing")
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/balances/"+env.students["s1"], nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get balance")
	var bal OutstandingBalance
	mustDecode(t, res, &bal)
	if bal.TotalOutstanding != 100 || bal.OverdueAmount != 80 || bal.InvoiceCount != 2 {
		t.Fatalf("balance: %+v", bal)
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/balances", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list balances")
	var bals OutstandingBalanceListResponse
	mustDecode(t, res, &bals)
	if len(bals.Data) != 1 {
		t.Fatalf("balance list: %+v", bals.Data)
	}
	// Reminder on the overdue invoice.
	res = env.do(t, http.MethodPost, "/api/v1/finance/invoices/"+past.ID+"/remind", nil, admin, true)
	mustStatus(t, res, http.StatusCreated, "send reminder")
	var rem FeeReminder
	mustDecode(t, res, &rem)
	if rem.Status != "queued" || rem.Channel != "in_app" || rem.Template == nil || *rem.Template != "fee_reminder" {
		t.Fatalf("reminder shape: %+v", rem)
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/reminders/"+rem.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get reminder")
	// Reminder on a paid invoice is 400.
	_, pay := env.seedPaidInvoice(t, admin, "rem-paid", 10)
	_ = pay
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices?status=paid", nil, admin, false)
	var paidList InvoiceListResponse
	mustDecode(t, res, &paidList)
	if len(paidList.Data) != 1 {
		t.Fatalf("paid invoice list: %+v", paidList.Data)
	}
	res = env.do(t, http.MethodPost, "/api/v1/finance/invoices/"+paidList.Data[0].ID+"/remind", nil, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "remind paid invoice")
	// Reconciliation: invoiced 110, collected 10, outstanding 100, overdue 80.
	res = env.do(t, http.MethodGet, "/api/v1/finance/reconciliation", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "reconciliation")
	var recon ReconciliationSummary
	mustDecode(t, res, &recon)
	if recon.TotalInvoiced != 110 || recon.TotalCollected != 10 || recon.TotalOutstanding != 100 || recon.TotalOverdue != 80 {
		t.Fatalf("reconciliation: %+v", recon)
	}
	if recon.TotalRefunded != 0 || recon.UnmatchedGatewayPayments != 0 {
		t.Fatalf("reconciliation refunded/unmatched: %+v", recon)
	}
	_ = future
}

func TestFinanceLibraryFineAndHostelChargeLinkage(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	ctx := context.Background()
	var fineID string
	if err := env.db.Pool().QueryRow(ctx,
		`INSERT INTO library_fines (tenant_id, student_id, amount, currency, reason, status)
		 VALUES ($1, $2, 25.50, 'INR', 'overdue', 'unpaid') RETURNING id::text`,
		env.tenantA, env.students["s1"]).Scan(&fineID); err != nil {
		t.Fatalf("seed library fine: %v", err)
	}
	allocationID := uuidString()
	inv := env.seedInvoice(t, admin, "link-inv", "2027-03-31", []any{
		map[string]any{"amount": 25.5, "currency": "INR", "description": "Library fine", "source_type": "library_fine", "source_id": fineID},
		map[string]any{"amount": 500.0, "currency": "INR", "description": "Hostel charge", "source_type": "hostel_charge", "source_id": allocationID},
	})
	if inv.TotalAmount != 525.5 || len(inv.Lines) != 2 {
		t.Fatalf("linked invoice: %+v", inv)
	}
	var hostelLine *InvoiceLine
	for i := range inv.Lines {
		if inv.Lines[i].SourceType == "hostel_charge" {
			hostelLine = &inv.Lines[i]
		}
	}
	if hostelLine == nil || hostelLine.SourceID == nil || *hostelLine.SourceID != allocationID {
		t.Fatalf("hostel charge line missing: %+v", inv.Lines)
	}
	var linked *string
	if err := env.db.Pool().QueryRow(ctx,
		`SELECT finance_invoice_id::text FROM library_fines WHERE tenant_id = $1 AND id = $2`,
		env.tenantA, fineID).Scan(&linked); err != nil {
		t.Fatalf("read fine link: %v", err)
	}
	if linked == nil || *linked != inv.ID {
		t.Fatalf("fine finance_invoice_id: want %s, got %v", inv.ID, linked)
	}
}

func TestFinanceTenantIsolation(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	adminB := env.login(t, "admin-b@example.test")
	inv := env.seedInvoice(t, admin, "iso-inv", "2027-03-31", []any{
		map[string]any{"amount": 100.0, "currency": "INR", "description": "Tuition", "source_type": "other"},
	})
	res := env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+inv.ID, nil, adminB, false)
	mustStatus(t, res, http.StatusNotFound, "tenant B cannot read tenant A invoice")
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices", nil, adminB, false)
	mustStatus(t, res, http.StatusOK, "tenant B list invoices")
	var list InvoiceListResponse
	mustDecode(t, res, &list)
	if len(list.Data) != 0 {
		t.Fatalf("tenant B invoice list is not empty: %d", len(list.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/balances/"+env.students["s1"], nil, adminB, false)
	mustStatus(t, res, http.StatusNotFound, "tenant B cannot read tenant A student balance")
	// Tenant B cannot pay tenant A's invoice either.
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": inv.ID, "student_id": env.students["s1"],
			"amount": 10.0, "currency": "INR", "method": "cash"}, adminB, true, "iso-pay")
	mustStatus(t, res, http.StatusNotFound, "tenant B cannot pay tenant A invoice")
}

// TestParentFinanceNarrowing proves the parent-facing finance
// reads are own-scoped: a parent lists only a linked child's
// invoices, payments, receipts, concessions, scholarships,
// waivers, and instalments, another family's row by direct id
// is 404, an unlinked parent sees nothing, and staff still read
// every row.
func TestParentFinanceNarrowing(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	ctx := context.Background()

	studentsSvc := students.NewService(env.db)
	env.svc.WithStudentScope(studentsSvc)

	seedParent := func(email string) *identity.User {
		u, err := env.identity.CreateUser(ctx, email, "test-only-password", "Test User")
		if err != nil {
			t.Fatalf("seed user %s: %v", email, err)
		}
		roles := []identity.RoleAssignment{{Role: "parent", ScopeType: "tenant", ScopeID: env.tenantA,
			Permissions: []string{"finance.invoice.read", "finance.payment.read", "finance.concession.read", "students.record.read"}}}
		if _, err := env.identity.CreateMembership(ctx, u.ID, env.tenantA, roles, u.ID); err != nil {
			t.Fatalf("seed membership %s: %v", email, err)
		}
		return u
	}
	parent := seedParent("parent-a@example.test")
	_ = seedParent("parent-none-a@example.test")

	// Link the parent to s1 only, seeding the guardian and
	// relationship rows directly: the finance env's admin holds
	// no students.record.manage, so the students service would
	// refuse the link call.
	var guardianID string
	if err := env.db.Pool().QueryRow(ctx,
		`INSERT INTO guardians (tenant_id, user_id, first_name, last_name)
		 VALUES ($1, $2, 'Parent', 'A') RETURNING id::text`,
		env.tenantA, parent.ID).Scan(&guardianID); err != nil {
		t.Fatalf("seed parent guardian: %v", err)
	}
	if _, err := env.db.Pool().Exec(ctx,
		`INSERT INTO guardian_relationships (tenant_id, guardian_id, student_id, relationship_type)
		 VALUES ($1, $2, $3, 'mother')`, env.tenantA, guardianID, env.students["s1"]); err != nil {
		t.Fatalf("seed parent link: %v", err)
	}

	head := env.seedFeeHead(t, admin)
	lines := []any{map[string]any{"amount": 100.0, "currency": "INR", "description": "Tuition", "source_type": "other"}}
	inv1 := env.seedInvoice(t, admin, "par-inv1", "2027-03-31", lines)
	inv2 := func() Invoice {
		res := env.doKey(t, http.MethodPost, "/api/v1/finance/invoices",
			map[string]any{"student_id": env.students["s2"], "due_date": "2027-03-31", "lines": lines},
			admin, true, "par-inv2")
		mustStatus(t, res, http.StatusCreated, "create invoice for s2")
		var inv Invoice
		mustDecode(t, res, &inv)
		return inv
	}()
	instalment := func(inv Invoice, seq int) Instalment {
		res := env.do(t, http.MethodPost, "/api/v1/finance/invoices/"+inv.ID+"/instalments",
			map[string]any{"amount": 50.0, "currency": "INR", "due_date": "2027-03-31", "sequence": seq}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create instalment")
		var in Instalment
		mustDecode(t, res, &in)
		return in
	}
	inst1 := instalment(inv1, 1)
	inst2 := instalment(inv2, 1)
	waiver := func(inv Invoice, student string) Waiver {
		res := env.do(t, http.MethodPost, "/api/v1/finance/waivers",
			map[string]any{"invoice_id": inv.ID, "student_id": student,
				"amount": 10.0, "currency": "INR", "reason": "Hardship"}, admin, true)
		mustStatus(t, res, http.StatusCreated, "request waiver")
		var w Waiver
		mustDecode(t, res, &w)
		return w
	}
	w1 := waiver(inv1, env.students["s1"])
	w2 := waiver(inv2, env.students["s2"])
	concession := func(student string) Concession {
		res := env.do(t, http.MethodPost, "/api/v1/finance/concessions",
			map[string]any{"student_id": student, "academic_year_id": env.yearA,
				"fee_head_id": head.ID, "type": "percentage_discount", "value_type": "percentage",
				"value": 10.0, "reason": "Merit"}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create concession")
		var c Concession
		mustDecode(t, res, &c)
		return c
	}
	c1 := concession(env.students["s1"])
	c2 := concession(env.students["s2"])
	scholarship := func(student string) Scholarship {
		res := env.do(t, http.MethodPost, "/api/v1/finance/scholarships",
			map[string]any{"student_id": student, "academic_year_id": env.yearA,
				"name": "State Merit", "provider": "State", "amount": 2000.0, "currency": "INR"}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create scholarship")
		var sc Scholarship
		mustDecode(t, res, &sc)
		return sc
	}
	sc1 := scholarship(env.students["s1"])
	sc2 := scholarship(env.students["s2"])
	payment := func(inv Invoice, student string, amount float64, key string) Payment {
		res := env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
			map[string]any{"invoice_id": inv.ID, "student_id": student,
				"amount": amount, "currency": "INR", "method": "cash"}, admin, true, key)
		mustStatus(t, res, http.StatusCreated, "record payment")
		var p Payment
		mustDecode(t, res, &p)
		return p
	}
	pay1 := payment(inv1, env.students["s1"], 90.0, "par-pay1")
	pay2 := payment(inv2, env.students["s2"], 40.0, "par-pay2")
	receiptID := func(student string) string {
		res := env.do(t, http.MethodGet, "/api/v1/finance/receipts?student_id="+student, nil, admin, false)
		mustStatus(t, res, http.StatusOK, "list receipts")
		var list ReceiptListResponse
		mustDecode(t, res, &list)
		if len(list.Data) != 1 {
			t.Fatalf("receipts for %s = %d, want 1", student, len(list.Data))
		}
		return list.Data[0].ID
	}
	r1 := receiptID(env.students["s1"])
	r2 := receiptID(env.students["s2"])

	parentClient := env.login(t, "parent-a@example.test")
	unlinkedClient := env.login(t, "parent-none-a@example.test")

	// Invoices: list holds only the linked child's, a direct
	// read of the other family's invoice is 404.
	res := env.do(t, http.MethodGet, "/api/v1/finance/invoices", nil, parentClient, false)
	var invList InvoiceListResponse
	mustDecode(t, res, &invList)
	if len(invList.Data) != 1 || invList.Data[0].ID != inv1.ID {
		t.Fatalf("parent invoice list = %d items, want only the linked child's invoice", len(invList.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices?student_id="+env.students["s2"], nil, parentClient, false)
	mustDecode(t, res, &invList)
	if len(invList.Data) != 0 {
		t.Fatalf("parent invoice list for another child = %d items, want 0", len(invList.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+inv2.ID, nil, parentClient, false)
	mustStatus(t, res, http.StatusNotFound, "parent reading another family's invoice")
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+inv1.ID, nil, parentClient, false)
	mustStatus(t, res, http.StatusOK, "parent reading linked child's invoice")

	// Instalments: through the invoice and by direct id.
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+inv2.ID+"/instalments", nil, parentClient, false)
	mustStatus(t, res, http.StatusNotFound, "parent listing another family's instalments")
	res = env.do(t, http.MethodGet, "/api/v1/finance/instalments/"+inst2.ID, nil, parentClient, false)
	mustStatus(t, res, http.StatusNotFound, "parent reading another family's instalment")
	res = env.do(t, http.MethodGet, "/api/v1/finance/instalments/"+inst1.ID, nil, parentClient, false)
	mustStatus(t, res, http.StatusOK, "parent reading linked child's instalment")

	// Payments and receipts.
	res = env.do(t, http.MethodGet, "/api/v1/finance/payments", nil, parentClient, false)
	var payList PaymentListResponse
	mustDecode(t, res, &payList)
	if len(payList.Data) != 1 || payList.Data[0].ID != pay1.ID {
		t.Fatalf("parent payment list = %d items, want only the linked child's payment", len(payList.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/payments/"+pay2.ID, nil, parentClient, false)
	mustStatus(t, res, http.StatusNotFound, "parent reading another family's payment")
	res = env.do(t, http.MethodGet, "/api/v1/finance/receipts", nil, parentClient, false)
	var recList ReceiptListResponse
	mustDecode(t, res, &recList)
	if len(recList.Data) != 1 || recList.Data[0].ID != r1 {
		t.Fatalf("parent receipt list = %d items, want only the linked child's receipt", len(recList.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/receipts/"+r2, nil, parentClient, false)
	mustStatus(t, res, http.StatusNotFound, "parent reading another family's receipt")

	// Concessions, scholarships, waivers.
	for _, tc := range []struct{ path, own, other string }{
		{"/api/v1/finance/concessions", c1.ID, c2.ID},
		{"/api/v1/finance/scholarships", sc1.ID, sc2.ID},
		{"/api/v1/finance/waivers", w1.ID, w2.ID},
	} {
		res = env.do(t, http.MethodGet, tc.path, nil, parentClient, false)
		mustStatus(t, res, http.StatusOK, "parent listing "+tc.path)
		var body struct {
			Data []struct {
				StudentID string `json:"student_id"`
			} `json:"data"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode %s list: %v", tc.path, err)
		}
		if len(body.Data) != 1 || body.Data[0].StudentID != env.students["s1"] {
			t.Fatalf("parent %s list = %d items, want only the linked child's row", tc.path, len(body.Data))
		}
		res = env.do(t, http.MethodGet, tc.path+"/"+tc.own, nil, parentClient, false)
		mustStatus(t, res, http.StatusOK, "parent reading linked child's "+tc.path)
		res = env.do(t, http.MethodGet, tc.path+"/"+tc.other, nil, parentClient, false)
		mustStatus(t, res, http.StatusNotFound, "parent reading another family's "+tc.path)
	}

	// An unlinked parent sees nothing; staff still see both.
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices", nil, unlinkedClient, false)
	mustDecode(t, res, &invList)
	if len(invList.Data) != 0 {
		t.Fatalf("unlinked parent invoice list = %d items, want 0", len(invList.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+inv1.ID, nil, unlinkedClient, false)
	mustStatus(t, res, http.StatusNotFound, "unlinked parent reading an invoice")
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices", nil, admin, false)
	mustDecode(t, res, &invList)
	if len(invList.Data) != 2 {
		t.Fatalf("admin invoice list = %d items, want 2", len(invList.Data))
	}
}
