// Package finance owns the single fee ledger (ADR-012): fee heads,
// plans and schedules, invoices and their lines, instalments,
// concessions, scholarships, payments, receipts, refunds, waivers,
// ledger entries, fee reminders and overdue records. Other modules
// must not read its tables directly; they use its published
// interface. Library fines link through finance_invoice_id and
// hostel charges are invoice lines with source_type hostel_charge.
//
// Money is integer minor units (paise for INR) plus a 3-char ISO
// 4217 currency everywhere inside the service. Contract amounts
// are decimal major units at the HTTP boundary only; the boundary
// converts with MajorToMinor and rejects fractional minor units.
// No float money is stored or used in any calculation.
//
// Tenant resolution comes from the authenticated session, never
// from a request field (ADR-011). Cross-tenant ids are 404, never
// 403. Every write that has a defined event schema persists its
// row and its outbox event in the same transaction through
// TenantTxWithSetting (ADR-006); writes with no matching schema
// persist the row with no outbox row, following the hostel domain
// precedent. No real payment-gateway credentials, keys or card
// data exist anywhere in this module; gateway payments carry only
// a gateway reference, and the adapter is isolated behind
// PaymentAdapter with a fake implementation for tests.
package finance

import (
	"math"
	"strings"
	"time"
)

// Permissions enforced here, per the OpenAPI contract and
// PRODUCT_SCOPE section 4.3. The 13 Phase 5 permissions are
// enforced exactly as the contract names them; the identity role
// presets in internal/domains/identity/roles.go do not yet carry
// the nine new ones, so memberships must grant them explicitly
// until the coordinator extends the presets.
const (
	permFeeRead          = "finance.fee.read"
	permFeeConfigure     = "finance.fee.configure"
	permInvoiceRead      = "finance.invoice.read"
	permInvoiceManage    = "finance.invoice.manage"
	permPaymentRecord    = "finance.payment.record"
	permPaymentRead      = "finance.payment.read"
	permPaymentRefund    = "finance.payment.refund"
	permLedgerRead       = "finance.ledger.read"
	permConcessionRead   = "finance.concession.read"
	permConcessionManage = "finance.concession.manage"
	permReminderManage   = "finance.reminder.manage"
)

// Event types, per api/events (ADR-014 dotted form). Only these
// seven finance events have schemas; all other finance writes
// persist with no outbox row.
const (
	eventInvoiceIssued     = "finance.invoice.issued"
	eventInvoiceOverdue    = "finance.invoice.overdue"
	eventPaymentRecorded   = "finance.payment.recorded"
	eventReceiptIssued     = "finance.receipt.issued"
	eventRefundApproved    = "finance.refund.approved"
	eventWaiverApproved    = "finance.waiver.approved"
	eventConcessionApplied = "finance.concession.applied"
)

// MajorToMinor converts a contract decimal major-unit amount to
// integer minor units. It rejects non-finite, negative and
// fractional-minor-unit values so money never silently rounds.
func MajorToMinor(amount float64) (int64, error) {
	if math.IsNaN(amount) || math.IsInf(amount, 0) {
		return 0, errFinance("finance.validation_failed", 400, "amount is not a finite number")
	}
	if amount < 0 {
		return 0, errFinance("finance.validation_failed", 400, "amount must not be negative")
	}
	scaled := amount * 100
	rounded := math.Round(scaled)
	if math.Abs(scaled-rounded) > 1e-6 {
		return 0, errFinance("finance.validation_failed", 400, "amount has more than two decimal places")
	}
	if rounded > math.MaxInt64 {
		return 0, errFinance("finance.validation_failed", 400, "amount is too large")
	}
	return int64(rounded), nil
}

// MinorToMajor renders integer minor units as a contract decimal
// major-unit amount. This is a boundary rendering only; no
// calculation uses the result.
func MinorToMajor(minor int64) float64 {
	return float64(minor) / 100
}

// validCurrency reports whether s is a 3-letter ISO 4217 code.
func validCurrency(s string) bool {
	if len(s) != 3 {
		return false
	}
	for _, c := range s {
		if c < 'A' || c > 'Z' {
			return false
		}
	}
	return true
}

func normalizeCurrency(s string) string { return strings.ToUpper(strings.TrimSpace(s)) }

// FeeHead is the contract FeeHead shape.
type FeeHead struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Category    string    `json:"category"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description *string   `json:"description,omitempty"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type FeeHeadCreateRequest struct {
	Category    string  `json:"category"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	IsActive    *bool   `json:"is_active,omitempty"`
}

type FeeHeadUpdateRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
	IsActive    *bool   `json:"is_active,omitempty"`
}

type FeeHeadListResponse struct {
	Data       []FeeHead      `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// FeePlan is the contract FeePlan shape.
type FeePlan struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	FeeHeadID       string    `json:"fee_head_id"`
	AcademicYearID  string    `json:"academic_year_id"`
	Name            string    `json:"name"`
	Amount          float64   `json:"amount"`
	Currency        string    `json:"currency"`
	InstalmentCount int       `json:"instalment_count,omitempty"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type FeePlanCreateRequest struct {
	FeeHeadID       string  `json:"fee_head_id"`
	AcademicYearID  string  `json:"academic_year_id"`
	Name            string  `json:"name"`
	Amount          float64 `json:"amount"`
	Currency        string  `json:"currency"`
	InstalmentCount *int    `json:"instalment_count,omitempty"`
	IsActive        *bool   `json:"is_active,omitempty"`
}

type FeePlanUpdateRequest struct {
	Name     *string  `json:"name,omitempty"`
	Amount   *float64 `json:"amount,omitempty"`
	IsActive *bool    `json:"is_active,omitempty"`
}

type FeePlanListResponse struct {
	Data       []FeePlan      `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// FeeSchedule is the contract FeeSchedule shape.
type FeeSchedule struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	FeePlanID string    `json:"fee_plan_id"`
	Name      string    `json:"name"`
	Amount    float64   `json:"amount"`
	Currency  string    `json:"currency"`
	DueDate   string    `json:"due_date"`
	Sequence  int       `json:"sequence"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type FeeScheduleCreateRequest struct {
	FeePlanID string  `json:"fee_plan_id"`
	Name      string  `json:"name"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	DueDate   string  `json:"due_date"`
	Sequence  *int    `json:"sequence,omitempty"`
}

type FeeScheduleUpdateRequest struct {
	Name     *string  `json:"name,omitempty"`
	Amount   *float64 `json:"amount,omitempty"`
	DueDate  *string  `json:"due_date,omitempty"`
	IsActive *bool    `json:"is_active,omitempty"`
}

type FeeScheduleListResponse struct {
	Data       []FeeSchedule  `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// InvoiceLine is one line of an invoice. Amount is a contract
// decimal; source_type hostel_charge with source_id of the
// allocation is the hostel charge linkage, and library_fine with
// source_id of the fine links the fine record back through
// finance_invoice_id.
type InvoiceLine struct {
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	Description string  `json:"description"`
	SourceType  string  `json:"source_type"`
	SourceID    *string `json:"source_id,omitempty"`
}

// Invoice is the contract Invoice shape. Totals are derived from
// lines, payments, approved waivers and concessions and are
// maintained by the service, never a second source of truth.
type Invoice struct {
	ID                string        `json:"id"`
	TenantID          string        `json:"tenant_id"`
	StudentID         string        `json:"student_id"`
	AcademicYearID    *string       `json:"academic_year_id,omitempty"`
	FeePlanID         *string       `json:"fee_plan_id,omitempty"`
	InvoiceNumber     string        `json:"invoice_number"`
	Status            string        `json:"status"`
	TotalAmount       float64       `json:"total_amount"`
	PaidAmount        float64       `json:"paid_amount"`
	OutstandingAmount float64       `json:"outstanding_amount"`
	Currency          string        `json:"currency"`
	DueDate           string        `json:"due_date"`
	IssuedAt          *time.Time    `json:"issued_at,omitempty"`
	Lines             []InvoiceLine `json:"lines"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

type InvoiceCreateRequest struct {
	StudentID      string        `json:"student_id"`
	AcademicYearID *string       `json:"academic_year_id,omitempty"`
	FeePlanID      *string       `json:"fee_plan_id,omitempty"`
	DueDate        string        `json:"due_date"`
	Lines          []InvoiceLine `json:"lines,omitempty"`
}

type InvoiceVoidRequest struct {
	Reason string `json:"reason"`
}

type InvoiceListResponse struct {
	Data       []Invoice      `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// Instalment is the contract Instalment shape.
type Instalment struct {
	ID        string     `json:"id"`
	TenantID  string     `json:"tenant_id"`
	InvoiceID string     `json:"invoice_id"`
	StudentID string     `json:"student_id"`
	Amount    float64    `json:"amount"`
	Currency  string     `json:"currency"`
	DueDate   string     `json:"due_date"`
	Sequence  int        `json:"sequence"`
	Status    string     `json:"status"`
	PaidAt    *time.Time `json:"paid_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type InstalmentCreateRequest struct {
	Amount   float64 `json:"amount"`
	Currency string  `json:"currency"`
	DueDate  string  `json:"due_date"`
	Sequence int     `json:"sequence"`
}

type InstalmentListResponse struct {
	Data       []Instalment   `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// Concession is the contract Concession shape. Value is a
// percentage (0-100) for percentage_discount and a major-unit
// amount for fixed_discount and concession.
type Concession struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	StudentID      string    `json:"student_id"`
	AcademicYearID string    `json:"academic_year_id"`
	FeeHeadID      *string   `json:"fee_head_id,omitempty"`
	Type           string    `json:"type"`
	ValueType      string    `json:"value_type"`
	Value          float64   `json:"value"`
	Reason         *string   `json:"reason,omitempty"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ConcessionCreateRequest struct {
	StudentID      string  `json:"student_id"`
	AcademicYearID string  `json:"academic_year_id"`
	FeeHeadID      *string `json:"fee_head_id,omitempty"`
	Type           string  `json:"type"`
	ValueType      string  `json:"value_type"`
	Value          float64 `json:"value"`
	Reason         *string `json:"reason,omitempty"`
}

type ConcessionUpdateRequest struct {
	Reason *string `json:"reason,omitempty"`
	Status *string `json:"status,omitempty"`
}

type ConcessionListResponse struct {
	Data       []Concession   `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// Scholarship is the contract Scholarship shape.
type Scholarship struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	StudentID      string    `json:"student_id"`
	AcademicYearID string    `json:"academic_year_id"`
	Name           string    `json:"name"`
	Provider       *string   `json:"provider,omitempty"`
	Amount         float64   `json:"amount"`
	Currency       string    `json:"currency"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ScholarshipCreateRequest struct {
	StudentID      string  `json:"student_id"`
	AcademicYearID string  `json:"academic_year_id"`
	Name           string  `json:"name"`
	Provider       *string `json:"provider,omitempty"`
	Amount         float64 `json:"amount"`
	Currency       string  `json:"currency"`
}

type ScholarshipUpdateRequest struct {
	Status *string `json:"status,omitempty"`
}

type ScholarshipListResponse struct {
	Data       []Scholarship  `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// Payment is the contract Payment shape.
type Payment struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	InvoiceID        string    `json:"invoice_id"`
	InstalmentID     *string   `json:"instalment_id,omitempty"`
	StudentID        string    `json:"student_id"`
	Amount           float64   `json:"amount"`
	Currency         string    `json:"currency"`
	Method           string    `json:"method"`
	GatewayReference *string   `json:"gateway_reference,omitempty"`
	Status           string    `json:"status"`
	PaidAt           time.Time `json:"paid_at"`
	ReceiptID        *string   `json:"receipt_id,omitempty"`
	RecordedBy       *string   `json:"recorded_by,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type PaymentCreateRequest struct {
	InvoiceID        string  `json:"invoice_id"`
	InstalmentID     *string `json:"instalment_id,omitempty"`
	StudentID        string  `json:"student_id"`
	Amount           float64 `json:"amount"`
	Currency         string  `json:"currency"`
	Method           string  `json:"method"`
	GatewayReference *string `json:"gateway_reference,omitempty"`
}

type PaymentListResponse struct {
	Data       []Payment      `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// Receipt is the contract Receipt shape. Receipt numbers are
// monotonic per tenant.
type Receipt struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenant_id"`
	PaymentID     string    `json:"payment_id"`
	InvoiceID     string    `json:"invoice_id"`
	StudentID     string    `json:"student_id"`
	ReceiptNumber string    `json:"receipt_number"`
	Amount        float64   `json:"amount"`
	Currency      string    `json:"currency"`
	IssuedAt      time.Time `json:"issued_at"`
	CreatedAt     time.Time `json:"created_at"`
}

type ReceiptListResponse struct {
	Data       []Receipt      `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// Refund is the contract Refund shape.
type Refund struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	PaymentID string    `json:"payment_id"`
	InvoiceID *string   `json:"invoice_id,omitempty"`
	StudentID string    `json:"student_id"`
	Amount    float64   `json:"amount"`
	Currency  string    `json:"currency"`
	Reason    string    `json:"reason"`
	Status    string    `json:"status"`
	DecidedBy *string   `json:"decided_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type RefundCreateRequest struct {
	PaymentID string  `json:"payment_id"`
	InvoiceID *string `json:"invoice_id,omitempty"`
	StudentID string  `json:"student_id"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Reason    string  `json:"reason"`
}

type RefundDecisionRequest struct {
	DecisionNote *string `json:"decision_note,omitempty"`
}

type RefundListResponse struct {
	Data       []Refund       `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// Waiver is the contract Waiver shape.
type Waiver struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	InvoiceID string    `json:"invoice_id"`
	StudentID string    `json:"student_id"`
	Amount    float64   `json:"amount"`
	Currency  string    `json:"currency"`
	Reason    string    `json:"reason"`
	Status    string    `json:"status"`
	DecidedBy *string   `json:"decided_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type WaiverCreateRequest struct {
	InvoiceID string  `json:"invoice_id"`
	StudentID string  `json:"student_id"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Reason    string  `json:"reason"`
}

type WaiverDecisionRequest struct {
	DecisionNote *string `json:"decision_note,omitempty"`
}

type WaiverListResponse struct {
	Data       []Waiver       `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// LedgerEntry is the contract LedgerEntry shape. Entries are
// append-only in the database.
type LedgerEntry struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	InvoiceID    *string   `json:"invoice_id,omitempty"`
	StudentID    *string   `json:"student_id,omitempty"`
	ReferenceID  *string   `json:"reference_id,omitempty"`
	EntryType    string    `json:"entry_type"`
	DebitAmount  float64   `json:"debit_amount"`
	CreditAmount float64   `json:"credit_amount"`
	BalanceAfter float64   `json:"balance_after"`
	Currency     string    `json:"currency"`
	Description  *string   `json:"description,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type LedgerEntryListResponse struct {
	Data       []LedgerEntry  `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// FeeReminder is the contract FeeReminder shape. Template is a
// notification template reference, never free text carrying
// amounts.
type FeeReminder struct {
	ID        string     `json:"id"`
	TenantID  string     `json:"tenant_id"`
	InvoiceID string     `json:"invoice_id"`
	StudentID string     `json:"student_id"`
	Channel   string     `json:"channel"`
	Template  *string    `json:"template,omitempty"`
	Status    string     `json:"status"`
	SentAt    *time.Time `json:"sent_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type FeeReminderListResponse struct {
	Data       []FeeReminder  `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// OutstandingBalance is the contract OutstandingBalance shape,
// derived from invoices and the ledger at read time.
type OutstandingBalance struct {
	StudentID        string    `json:"student_id"`
	TotalOutstanding float64   `json:"total_outstanding"`
	OverdueAmount    float64   `json:"overdue_amount"`
	InvoiceCount     int       `json:"invoice_count"`
	OldestDueDate    *string   `json:"oldest_due_date,omitempty"`
	Currency         string    `json:"currency"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type OutstandingBalanceListResponse struct {
	Data       []OutstandingBalance `json:"data"`
	Pagination PaginationMeta       `json:"pagination"`
}

// ReconciliationSummary is the contract ReconciliationSummary
// shape, derived at read time.
type ReconciliationSummary struct {
	TenantID                 string    `json:"tenant_id"`
	AsOf                     time.Time `json:"as_of"`
	Currency                 string    `json:"currency"`
	TotalInvoiced            float64   `json:"total_invoiced"`
	TotalCollected           float64   `json:"total_collected"`
	TotalOutstanding         float64   `json:"total_outstanding"`
	TotalOverdue             float64   `json:"total_overdue"`
	TotalRefunded            float64   `json:"total_refunded"`
	UnmatchedGatewayPayments int       `json:"unmatched_gateway_payments"`
}

// PaginationMeta mirrors identity.PaginationMeta so list responses
// carry the contract pagination shape without importing identity
// response types into finance DTOs.
type PaginationMeta struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}
