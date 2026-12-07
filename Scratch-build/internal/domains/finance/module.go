// Module registers the finance domain with no database. Use it
// only when no pool exists; handlers return 503.
package finance

import (
	"net/http"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// Module registers the finance domain with no database. Use it
// only when no pool exists; handlers return 503.
func Module() registry.Module {
	return moduleWithHandler(&handler{svc: nil})
}

// ModuleWithDB registers the finance domain over the shared pool
// db. A nil db is the same as Module: no database, handlers
// return 503. The module never opens its own pool. The payment
// adapter is the fake adapter; wire a real adapter with
// ModuleWithService and NewServiceWithAdapter.
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	return ModuleWithService(NewService(db, identity.NewService(db)))
}

// ModuleWithService registers the finance domain over an explicit
// service. Tests use this to inject a test database.
func ModuleWithService(svc *Service) registry.Module {
	return moduleWithHandler(&handler{svc: svc})
}

func moduleWithHandler(h *handler) registry.Module {
	return registry.Module{
		Name:   "finance",
		Prefix: "/api/v1/finance",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/finance/fee-heads", func(w http.ResponseWriter, r *http.Request) {
				h.listFeeHeads(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/fee-heads", func(w http.ResponseWriter, r *http.Request) {
				h.createFeeHead(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/fee-heads/{feeHeadId}", func(w http.ResponseWriter, r *http.Request) {
				h.getFeeHead(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/finance/fee-heads/{feeHeadId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateFeeHead(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/fee-plans", func(w http.ResponseWriter, r *http.Request) {
				h.listFeePlans(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/fee-plans", func(w http.ResponseWriter, r *http.Request) {
				h.createFeePlan(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/fee-plans/{feePlanId}", func(w http.ResponseWriter, r *http.Request) {
				h.getFeePlan(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/finance/fee-plans/{feePlanId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateFeePlan(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/fee-schedules", func(w http.ResponseWriter, r *http.Request) {
				h.listFeeSchedules(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/fee-schedules", func(w http.ResponseWriter, r *http.Request) {
				h.createFeeSchedule(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/fee-schedules/{feeScheduleId}", func(w http.ResponseWriter, r *http.Request) {
				h.getFeeSchedule(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/finance/fee-schedules/{feeScheduleId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateFeeSchedule(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/invoices", func(w http.ResponseWriter, r *http.Request) {
				h.listInvoices(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/invoices", func(w http.ResponseWriter, r *http.Request) {
				h.createInvoice(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/invoices/{invoiceId}", func(w http.ResponseWriter, r *http.Request) {
				h.getInvoice(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/invoices/{invoiceId}/void", func(w http.ResponseWriter, r *http.Request) {
				h.voidInvoice(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/invoices/{invoiceId}/remind", func(w http.ResponseWriter, r *http.Request) {
				h.remindInvoice(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/invoices/{invoiceId}/instalments", func(w http.ResponseWriter, r *http.Request) {
				h.listInstalments(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/invoices/{invoiceId}/instalments", func(w http.ResponseWriter, r *http.Request) {
				h.createInstalment(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/instalments/{instalmentId}", func(w http.ResponseWriter, r *http.Request) {
				h.getInstalment(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/concessions", func(w http.ResponseWriter, r *http.Request) {
				h.listConcessions(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/concessions", func(w http.ResponseWriter, r *http.Request) {
				h.createConcession(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/concessions/{concessionId}", func(w http.ResponseWriter, r *http.Request) {
				h.getConcession(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/finance/concessions/{concessionId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateConcession(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/scholarships", func(w http.ResponseWriter, r *http.Request) {
				h.listScholarships(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/scholarships", func(w http.ResponseWriter, r *http.Request) {
				h.createScholarship(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/scholarships/{scholarshipId}", func(w http.ResponseWriter, r *http.Request) {
				h.getScholarship(w, r)
			})
			mux.HandleFunc("PATCH /api/v1/finance/scholarships/{scholarshipId}", func(w http.ResponseWriter, r *http.Request) {
				h.updateScholarship(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/payments", func(w http.ResponseWriter, r *http.Request) {
				h.listPayments(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/payments", func(w http.ResponseWriter, r *http.Request) {
				h.recordPayment(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/payments/{paymentId}", func(w http.ResponseWriter, r *http.Request) {
				h.getPayment(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/receipts", func(w http.ResponseWriter, r *http.Request) {
				h.listReceipts(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/receipts/{receiptId}", func(w http.ResponseWriter, r *http.Request) {
				h.getReceipt(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/refunds", func(w http.ResponseWriter, r *http.Request) {
				h.listRefunds(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/refunds", func(w http.ResponseWriter, r *http.Request) {
				h.requestRefund(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/refunds/{refundId}", func(w http.ResponseWriter, r *http.Request) {
				h.getRefund(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/refunds/{refundId}/approve", func(w http.ResponseWriter, r *http.Request) {
				h.approveRefund(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/refunds/{refundId}/reject", func(w http.ResponseWriter, r *http.Request) {
				h.rejectRefund(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/waivers", func(w http.ResponseWriter, r *http.Request) {
				h.listWaivers(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/waivers", func(w http.ResponseWriter, r *http.Request) {
				h.requestWaiver(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/waivers/{waiverId}", func(w http.ResponseWriter, r *http.Request) {
				h.getWaiver(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/waivers/{waiverId}/approve", func(w http.ResponseWriter, r *http.Request) {
				h.approveWaiver(w, r)
			})
			mux.HandleFunc("POST /api/v1/finance/waivers/{waiverId}/reject", func(w http.ResponseWriter, r *http.Request) {
				h.rejectWaiver(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/ledger-entries", func(w http.ResponseWriter, r *http.Request) {
				h.listLedgerEntries(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/ledger-entries/{ledgerEntryId}", func(w http.ResponseWriter, r *http.Request) {
				h.getLedgerEntry(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/balances", func(w http.ResponseWriter, r *http.Request) {
				h.listBalances(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/balances/{studentId}", func(w http.ResponseWriter, r *http.Request) {
				h.getBalance(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/overdue", func(w http.ResponseWriter, r *http.Request) {
				h.listOverdue(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/reminders", func(w http.ResponseWriter, r *http.Request) {
				h.listReminders(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/reminders/{reminderId}", func(w http.ResponseWriter, r *http.Request) {
				h.getReminder(w, r)
			})
			mux.HandleFunc("GET /api/v1/finance/reconciliation", func(w http.ResponseWriter, r *http.Request) {
				h.getReconciliation(w, r)
			})
		},
	}
}
