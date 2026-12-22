package finance

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// Service owns finance persistence and rules. Handlers do HTTP
// plumbing only; every rule lives here and is tested through the
// service and through HTTP.
type Service struct {
	db           *database.DB
	outbox       *database.PostgresOutbox
	auth         *identity.Service
	adapter      PaymentAdapter
	studentScope StudentScope
}

// StudentScope is the students-domain interface this module
// consumes to narrow own-scope (parent/student) callers to their
// linked children. It is optional: with no scope wired,
// own-scope callers see nothing (fail closed) and staff readers
// are unaffected. The *students.Service satisfies it.
type StudentScope interface {
	VisibleStudentIDs(ctx context.Context, tenant string, auth *identity.AuthContext) ([]string, bool, error)
}

// WithStudentScope wires the students-domain scope used to narrow
// parent and student callers to their linked children.
func (s *Service) WithStudentScope(sc StudentScope) *Service {
	s.studentScope = sc
	return s
}

// visibleStudentIDs returns the student ids the caller may see,
// and whether the caller is narrowed at all. Unrestricted
// callers see everything; narrowed callers see only the ids
// returned, and an empty set means they see nothing.
func (s *Service) visibleStudentIDs(ctx context.Context, tenant string, auth *identity.AuthContext) ([]string, bool, error) {
	if s.studentScope != nil {
		return s.studentScope.VisibleStudentIDs(ctx, tenant, auth)
	}
	if auth != nil && auth.ActiveMembership != nil && identity.MembershipIsOwnScoped(*auth.ActiveMembership) {
		return []string{}, true, nil
	}
	return nil, false, nil
}

// studentVisible reports whether a narrowed caller may see this
// student id. Unrestricted callers see everything.
func (s *Service) studentVisible(ctx context.Context, tenant string, auth *identity.AuthContext, studentID string) (bool, error) {
	ids, narrowed, err := s.visibleStudentIDs(ctx, tenant, auth)
	if err != nil {
		return false, err
	}
	if !narrowed {
		return true, nil
	}
	for _, id := range ids {
		if id == studentID {
			return true, nil
		}
	}
	return false, nil
}

func containsID(ids []string, want string) bool {
	for _, id := range ids {
		if id == want {
			return true
		}
	}
	return false
}

// NewService returns a Service bound to db with the fake payment
// adapter. auth resolves sessions and verifies CSRF tokens for
// the handlers; db must already have migrations applied.
func NewService(db *database.DB, auth *identity.Service) *Service {
	return NewServiceWithAdapter(db, auth, NewFakePaymentAdapter())
}

// NewServiceWithAdapter returns a Service bound to db with an
// explicit payment adapter. Production wiring injects the real
// adapter here; tests inject the fake.
func NewServiceWithAdapter(db *database.DB, auth *identity.Service, adapter PaymentAdapter) *Service {
	if adapter == nil {
		adapter = NewFakePaymentAdapter()
	}
	return &Service{db: db, outbox: database.NewPostgresOutbox(db), auth: auth, adapter: adapter}
}

// Auth exposes the identity service the handlers authenticate with.
func (s *Service) Auth() *identity.Service { return s.auth }

// DB exposes the database handle for cross-domain reads through
// the finance interface (for example the analytics domain reading
// ledger totals). It never exposes another domain's tables.
func (s *Service) DB() *database.DB { return s.db }

func errFinance(code string, status int, message string) error {
	return apperrors.New("finance", code, status, message)
}

func errForbidden(permission string) error {
	return apperrors.New("identity", "identity.forbidden", 403, "Permission "+permission+" is required.")
}

func errNotFound(what string) error {
	return errFinance("finance.not_found", 404, what+" was not found.")
}

func errConflict(code, message string) error {
	return errFinance(code, 409, message)
}

func errValidation(message string) error {
	return errFinance("finance.validation_failed", 400, message)
}

func errIdempotencyConflict() error {
	return errFinance("finance.idempotency_key_conflict", 409, "Idempotency-Key was already used with a different request.")
}

// uuidString formats a 128-bit hex id as a UUID string, for event
// ids, which the event schemas type as uuid.
func uuidString() string {
	h := ids.New()
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

// validUUID reports whether s is a 36-character hyphenated UUID
// of hex digits. The database would reject a malformed value with
// a 500; validation turns it into a 400 at the boundary.
func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
				return false
			}
		}
	}
	return true
}

func validDate(s string) bool {
	_, err := time.Parse("2006-01-02", s)
	return err == nil
}

// requireTenant returns the session tenant. A request without an
// active tenant cannot touch tenant-owned data.
func requireTenant(auth *identity.AuthContext) (string, error) {
	if auth == nil {
		return "", apperrors.New("identity", "identity.unauthenticated", 401, "No valid session was presented.")
	}
	tenant := auth.ActiveTenantID()
	if tenant == "" {
		return "", apperrors.New("identity", "identity.forbidden", 403, "no active tenant for this session")
	}
	return tenant, nil
}

// requirePermission checks the permission against the active
// membership. A missing membership or a missing permission is a
// 403, never a silent pass.
func requirePermission(auth *identity.AuthContext, permission string) (string, error) {
	tenant, err := requireTenant(auth)
	if err != nil {
		return "", err
	}
	if auth.ActiveMembership == nil || !identity.HasPermission(*auth.ActiveMembership, permission) {
		return "", errForbidden(permission)
	}
	return tenant, nil
}

func paginate(page, pageSize, total int) PaginationMeta {
	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return PaginationMeta{Page: page, PageSize: pageSize, TotalItems: total, TotalPages: totalPages}
}

// appendEvent writes one event inside the caller's transaction,
// in the same transaction as the business change (ADR-006).
func appendEvent(ctx context.Context, outbox *database.PostgresOutbox, tx pgx.Tx, eventType, tenant, correlationID string, data map[string]any) error {
	return outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: eventType, EventVersion: 1,
		TenantID: tenant, OccurredAt: time.Now().UTC(), CorrelationID: correlationID,
		Data: data,
	})
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

// fingerprint hashes the canonical JSON of a money-write request
// so a replayed Idempotency-Key with a different request is a
// 409 instead of a silent second charge. The fingerprint is
// computed from the stored row on replay, so no extra column is
// needed; the stored row is the record of the original request.
func fingerprint(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

type querier interface {
	QueryRow(context.Context, string, ...any) pgx.Row
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func existsRow(ctx context.Context, q querier, sql string, args ...any) (bool, error) {
	var found int
	if err := q.QueryRow(ctx, sql, args...).Scan(&found); err != nil {
		return false, err
	}
	return found > 0, nil
}

func studentExists(ctx context.Context, q querier, tenant, studentID string) (bool, error) {
	return existsRow(ctx, q,
		`SELECT count(*) FROM students WHERE tenant_id = $1 AND id = $2`, tenant, studentID)
}

func academicYearExists(ctx context.Context, q querier, tenant, yearID string) (bool, error) {
	return existsRow(ctx, q,
		`SELECT count(*) FROM academic_years WHERE tenant_id = $1 AND id = $2`, tenant, yearID)
}

// nextNumber returns the next monotonic per-tenant number for a
// prefix under the caller's transaction advisory lock, so two
// concurrent issuers cannot take the same number. The unique
// constraint on (tenant_id, number) is the backstop.
func nextNumber(ctx context.Context, tx pgx.Tx, tenant, table, column, prefix string) (string, error) {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, tenant+":"+table); err != nil {
		return "", fmt.Errorf("finance: advisory lock: %w", err)
	}
	var maxNum *int
	q := fmt.Sprintf(`SELECT max(CAST(substr(%s, length($2)+1) AS integer)) FROM %s WHERE tenant_id = $1`, column, table)
	if err := tx.QueryRow(ctx, q, tenant, prefix).Scan(&maxNum); err != nil {
		return "", fmt.Errorf("finance: next number: %w", err)
	}
	n := 1
	if maxNum != nil {
		n = *maxNum + 1
	}
	return fmt.Sprintf("%s%06d", prefix, n), nil
}

// studentBalanceMinor returns the student's ledger balance
// (debits minus credits) inside the caller's transaction.
func studentBalanceMinor(ctx context.Context, tx pgx.Tx, tenant, studentID string) (int64, error) {
	var bal int64
	err := tx.QueryRow(ctx,
		`SELECT COALESCE(sum(debit_amount_minor - credit_amount_minor), 0)
		 FROM finance_ledger_entries WHERE tenant_id = $1 AND student_id = $2`,
		tenant, studentID).Scan(&bal)
	return bal, err
}

// appendLedgerEntry appends one ledger entry in the caller's
// transaction and returns the balance after the entry. Balances
// are derived from ledger entries, never stored as a parallel
// snapshot (ADR-012).
func appendLedgerEntry(ctx context.Context, tx pgx.Tx, tenant string, invoiceID, studentID, referenceID *string, entryType string, debitMinor, creditMinor int64, currency, description string) error {
	if debitMinor <= 0 && creditMinor <= 0 {
		return errValidation("ledger entry needs a debit or a credit amount")
	}
	var student string
	if studentID != nil {
		student = *studentID
	}
	before, err := studentBalanceMinor(ctx, tx, tenant, student)
	if err != nil {
		return err
	}
	after := before + debitMinor - creditMinor
	if after < 0 {
		return errValidation("ledger balance must not go negative")
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO finance_ledger_entries
		 (tenant_id, invoice_id, student_id, reference_id, entry_type,
		  debit_amount_minor, credit_amount_minor, balance_after_minor, currency, description)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		tenant, nullableUUID(invoiceID), nullableUUID(studentID), nullableUUID(referenceID),
		entryType, debitMinor, creditMinor, after, currency, nullableString(&description))
	return err
}

func nullableUUID(s *string) any {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	return *s
}

func nullableString(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func strPtr(s string) *string { return &s }

func timePtr(t time.Time) *time.Time { return &t }

// invoiceRow is the stored shape of an invoice, in minor units.
type invoiceRow struct {
	ID               string
	TenantID         string
	StudentID        string
	AcademicYearID   *string
	FeePlanID        *string
	InvoiceNumber    string
	Status           string
	TotalMinor       int64
	PaidMinor        int64
	OutstandingMinor int64
	Currency         string
	DueDate          string
	IssuedAt         *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

const invoiceColumns = `id::text, tenant_id::text, student_id::text, academic_year_id::text,
	fee_plan_id::text, invoice_number, status, total_amount_minor, paid_amount_minor,
	outstanding_amount_minor, currency, due_date::text, issued_at, created_at, updated_at`

func scanInvoiceRow(row pgx.Row) (invoiceRow, error) {
	var r invoiceRow
	err := row.Scan(&r.ID, &r.TenantID, &r.StudentID, &r.AcademicYearID, &r.FeePlanID,
		&r.InvoiceNumber, &r.Status, &r.TotalMinor, &r.PaidMinor, &r.OutstandingMinor,
		&r.Currency, &r.DueDate, &r.IssuedAt, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

// loadInvoiceLines returns the lines of one invoice in contract shape.
func loadInvoiceLines(ctx context.Context, q querier, tenant, invoiceID string) ([]InvoiceLine, error) {
	rows, err := q.Query(ctx,
		`SELECT amount_minor, currency, description, source_type, source_id::text
		 FROM finance_invoice_lines WHERE tenant_id = $1 AND invoice_id = $2
		 ORDER BY created_at ASC, id ASC`, tenant, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	lines := []InvoiceLine{}
	for rows.Next() {
		var minor int64
		var l InvoiceLine
		if err := rows.Scan(&minor, &l.Currency, &l.Description, &l.SourceType, &l.SourceID); err != nil {
			return nil, err
		}
		l.Amount = MinorToMajor(minor)
		lines = append(lines, l)
	}
	return lines, rows.Err()
}

// effectiveInvoiceStatus derives overdue at read time. A stored
// issued or partially_paid invoice with money outstanding and a due
// date before today reads as overdue. This is the same rule the
// dashboard reconciliation and the overdue list use (due_date <
// today, outstanding > 0, not void or paid), so the list and the
// dashboard agree even when the stored status is stale. dates are
// YYYY-MM-DD, so string order is date order. ListInvoices filters
// with the SQL form of this same rule.
func effectiveInvoiceStatus(status string, outstandingMinor int64, dueDate, today string) string {
	if (status == "issued" || status == "partially_paid") && outstandingMinor > 0 && dueDate < today {
		return "overdue"
	}
	return status
}

func invoiceToContract(r invoiceRow, lines []InvoiceLine) Invoice {
	today := time.Now().UTC().Format("2006-01-02")
	return Invoice{
		ID: r.ID, TenantID: r.TenantID, StudentID: r.StudentID,
		AcademicYearID: r.AcademicYearID, FeePlanID: r.FeePlanID,
		InvoiceNumber: r.InvoiceNumber,
		Status:        effectiveInvoiceStatus(r.Status, r.OutstandingMinor, r.DueDate, today),
		TotalAmount:   MinorToMajor(r.TotalMinor), PaidAmount: MinorToMajor(r.PaidMinor),
		OutstandingAmount: MinorToMajor(r.OutstandingMinor), Currency: r.Currency,
		DueDate: r.DueDate, IssuedAt: r.IssuedAt, Lines: lines,
		CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
	}
}

// refreshInvoiceTotals recomputes paid and outstanding from the
// invoice's payments and approved waivers, then sets the status.
// It runs inside the caller's transaction under the invoice lock.
func refreshInvoiceTotals(ctx context.Context, tx pgx.Tx, tenant, invoiceID string) (invoiceRow, error) {
	var r invoiceRow
	err := tx.QueryRow(ctx,
		`SELECT `+invoiceColumns+` FROM finance_invoices WHERE tenant_id = $1 AND id = $2 FOR UPDATE`,
		tenant, invoiceID).Scan(&r.ID, &r.TenantID, &r.StudentID, &r.AcademicYearID, &r.FeePlanID,
		&r.InvoiceNumber, &r.Status, &r.TotalMinor, &r.PaidMinor, &r.OutstandingMinor,
		&r.Currency, &r.DueDate, &r.IssuedAt, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return r, err
	}
	if r.Status == "void" {
		return r, nil
	}
	var paid, waived int64
	if err := tx.QueryRow(ctx,
		`SELECT COALESCE(sum(amount_minor),0) FROM finance_payments
		 WHERE tenant_id = $1 AND invoice_id = $2 AND status <> 'reversed'`,
		tenant, invoiceID).Scan(&paid); err != nil {
		return r, err
	}
	if err := tx.QueryRow(ctx,
		`SELECT COALESCE(sum(amount_minor),0) FROM finance_waivers
		 WHERE tenant_id = $1 AND invoice_id = $2 AND status = 'approved'`,
		tenant, invoiceID).Scan(&waived); err != nil {
		return r, err
	}
	var refunded int64
	if err := tx.QueryRow(ctx,
		`SELECT COALESCE(sum(amount_minor),0) FROM finance_refunds
		 WHERE tenant_id = $1 AND invoice_id = $2 AND status = 'approved'`,
		tenant, invoiceID).Scan(&refunded); err != nil {
		return r, err
	}
	paid -= refunded
	if paid < 0 {
		paid = 0
	}
	outstanding := r.TotalMinor - paid - waived
	if outstanding < 0 {
		outstanding = 0
	}
	status := r.Status
	switch {
	case outstanding == 0 && r.TotalMinor > 0:
		status = "paid"
	case paid > 0 || waived > 0:
		status = "partially_paid"
	case r.DueDate < time.Now().UTC().Format("2006-01-02"):
		status = "overdue"
	default:
		status = "issued"
	}
	_, err = tx.Exec(ctx,
		`UPDATE finance_invoices SET paid_amount_minor = $1, outstanding_amount_minor = $2,
		 status = $3, updated_at = now() WHERE tenant_id = $4 AND id = $5`,
		paid, outstanding, status, tenant, invoiceID)
	if err != nil {
		return r, err
	}
	r.PaidMinor, r.OutstandingMinor, r.Status = paid, outstanding, status
	return r, nil
}
