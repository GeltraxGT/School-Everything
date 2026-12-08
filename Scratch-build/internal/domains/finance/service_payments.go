package finance

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// ---- concessions ----

const concessionColumns = `id::text, tenant_id::text, student_id::text, academic_year_id::text,
	fee_head_id::text, type, value_type, value_minor, value_percent, reason, status, created_at, updated_at`

func scanConcession(row pgx.Row) (Concession, error) {
	var c Concession
	var minor *int64
	var percent *float64
	err := row.Scan(&c.ID, &c.TenantID, &c.StudentID, &c.AcademicYearID, &c.FeeHeadID,
		&c.Type, &c.ValueType, &minor, &percent, &c.Reason, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if err == nil {
		switch c.ValueType {
		case "percentage":
			if percent != nil {
				c.Value = *percent
			}
		default:
			if minor != nil {
				c.Value = MinorToMajor(*minor)
			}
		}
	}
	return c, err
}

// CreateConcession grants a discount or concession to a student.
func (s *Service) CreateConcession(ctx context.Context, auth *identity.AuthContext, req ConcessionCreateRequest, correlationID string) (Concession, error) {
	tenant, err := requirePermission(auth, permConcessionManage)
	if err != nil {
		return Concession{}, err
	}
	if !validUUID(req.StudentID) || !validUUID(req.AcademicYearID) {
		return Concession{}, errValidation("student_id and academic_year_id must be valid UUIDs")
	}
	if req.FeeHeadID != nil && !validUUID(*req.FeeHeadID) {
		return Concession{}, errValidation("fee_head_id must be a valid UUID")
	}
	switch req.Type {
	case "percentage_discount", "fixed_discount", "concession":
	default:
		return Concession{}, errValidation("type is invalid")
	}
	var minorPtr *int64
	var percentPtr *float64
	switch req.ValueType {
	case "percentage":
		if req.Type == "fixed_discount" {
			return Concession{}, errValidation("fixed_discount needs value_type fixed_amount")
		}
		if req.Value < 0 || req.Value > 100 {
			return Concession{}, errValidation("percentage value must be between 0 and 100")
		}
		percentPtr = &req.Value
	case "fixed_amount":
		if req.Type == "percentage_discount" {
			return Concession{}, errValidation("percentage_discount needs value_type percentage")
		}
		minor, err := MajorToMinor(req.Value)
		if err != nil {
			return Concession{}, err
		}
		if minor <= 0 {
			return Concession{}, errValidation("value must be positive")
		}
		minorPtr = &minor
	default:
		return Concession{}, errValidation("value_type is invalid")
	}
	if req.Reason != nil && len(*req.Reason) > 512 {
		return Concession{}, errValidation("reason is at most 512 characters")
	}
	var created Concession
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := studentExists(ctx, tx, tenant, req.StudentID)
		if err != nil {
			return err
		}
		if !ok {
			return errNotFound("Student")
		}
		ok, err = academicYearExists(ctx, tx, tenant, req.AcademicYearID)
		if err != nil {
			return err
		}
		if !ok {
			return errNotFound("Academic year")
		}
		if req.FeeHeadID != nil {
			ok, err := existsRow(ctx, tx,
				`SELECT count(*) FROM finance_fee_heads WHERE tenant_id = $1 AND id = $2`, tenant, *req.FeeHeadID)
			if err != nil {
				return err
			}
			if !ok {
				return errNotFound("Fee head")
			}
		}
		var minor *int64
		var percent *float64
		err = tx.QueryRow(ctx,
			`INSERT INTO finance_concessions
			 (tenant_id, student_id, academic_year_id, fee_head_id, type, value_type,
			  value_minor, value_percent, reason)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING `+concessionColumns,
			tenant, req.StudentID, req.AcademicYearID, nullableUUID(req.FeeHeadID), req.Type,
			req.ValueType, minorPtr, percentPtr, nullableString(req.Reason)).Scan(
			&created.ID, &created.TenantID, &created.StudentID, &created.AcademicYearID, &created.FeeHeadID,
			&created.Type, &created.ValueType, &minor, &percent, &created.Reason, &created.Status,
			&created.CreatedAt, &created.UpdatedAt)
		if err != nil {
			return err
		}
		switch created.ValueType {
		case "percentage":
			if percent != nil {
				created.Value = *percent
			}
		default:
			if minor != nil {
				created.Value = MinorToMajor(*minor)
			}
		}
		return appendEvent(ctx, s.outbox, tx, eventConcessionApplied, tenant, correlationID, map[string]any{
			"concession_id": created.ID, "student_id": created.StudentID,
			"academic_year_id": created.AcademicYearID, "type": created.Type,
		})
	})
	if err != nil {
		return Concession{}, err
	}
	return created, nil
}

// ListConcessions lists concessions of the session tenant.
func (s *Service) ListConcessions(ctx context.Context, auth *identity.AuthContext, page, pageSize int, studentID, status string) (ConcessionListResponse, error) {
	tenant, err := requirePermission(auth, permConcessionRead)
	if err != nil {
		return ConcessionListResponse{}, err
	}
	if studentID != "" && !validUUID(studentID) {
		return ConcessionListResponse{}, errValidation("student_id must be a valid UUID")
	}
	ids, narrowed, err := s.visibleStudentIDs(ctx, tenant, auth)
	if err != nil {
		return ConcessionListResponse{}, err
	}
	if narrowed && len(ids) == 0 {
		return ConcessionListResponse{Data: []Concession{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	if narrowed && studentID != "" && !containsID(ids, studentID) {
		return ConcessionListResponse{Data: []Concession{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	where := "WHERE tenant_id = $1"
	args := []any{tenant}
	if studentID != "" {
		args = append(args, studentID)
		where += fmt.Sprintf(" AND student_id = $%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if narrowed {
		args = append(args, ids)
		where += fmt.Sprintf(" AND student_id = ANY($%d)", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_concessions `+where, args...).Scan(&total); err != nil {
		return ConcessionListResponse{}, fmt.Errorf("finance: count concessions: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+concessionColumns+` FROM finance_concessions `+where+
			fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)),
		args...)
	if err != nil {
		return ConcessionListResponse{}, fmt.Errorf("finance: list concessions: %w", err)
	}
	defer rows.Close()
	out := ConcessionListResponse{Data: []Concession{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		c, err := scanConcession(rows)
		if err != nil {
			return ConcessionListResponse{}, fmt.Errorf("finance: scan concession: %w", err)
		}
		out.Data = append(out.Data, c)
	}
	return out, rows.Err()
}

// GetConcession reads one concession of the session tenant.
func (s *Service) GetConcession(ctx context.Context, auth *identity.AuthContext, concessionID string) (Concession, error) {
	tenant, err := requirePermission(auth, permConcessionRead)
	if err != nil {
		return Concession{}, err
	}
	if !validUUID(concessionID) {
		return Concession{}, errValidation("concessionId is not a valid UUID")
	}
	c, err := scanConcession(s.db.Pool().QueryRow(ctx,
		`SELECT `+concessionColumns+` FROM finance_concessions WHERE tenant_id = $1 AND id = $2`, tenant, concessionID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Concession{}, errNotFound("Concession")
		}
		return Concession{}, err
	}
	visible, err := s.studentVisible(ctx, tenant, auth, c.StudentID)
	if err != nil {
		return Concession{}, err
	}
	if !visible {
		return Concession{}, errNotFound("Concession")
	}
	return c, nil
}

// UpdateConcession updates only the allowlisted fields of a concession.
func (s *Service) UpdateConcession(ctx context.Context, auth *identity.AuthContext, concessionID string, req ConcessionUpdateRequest) (Concession, error) {
	tenant, err := requirePermission(auth, permConcessionManage)
	if err != nil {
		return Concession{}, err
	}
	if !validUUID(concessionID) {
		return Concession{}, errValidation("concessionId is not a valid UUID")
	}
	if req.Status != nil {
		switch *req.Status {
		case "active", "revoked", "expired":
		default:
			return Concession{}, errValidation("status is invalid")
		}
	}
	if req.Reason != nil && len(*req.Reason) > 512 {
		return Concession{}, errValidation("reason is at most 512 characters")
	}
	var updated Concession
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var minor *int64
		var percent *float64
		err := tx.QueryRow(ctx,
			`UPDATE finance_concessions SET
			 reason = COALESCE($3, reason), status = COALESCE($4, status), updated_at = now()
			 WHERE tenant_id = $1 AND id = $2 RETURNING `+concessionColumns,
			tenant, concessionID, nullableString(req.Reason), nullableString(req.Status)).Scan(
			&updated.ID, &updated.TenantID, &updated.StudentID, &updated.AcademicYearID, &updated.FeeHeadID,
			&updated.Type, &updated.ValueType, &minor, &percent, &updated.Reason, &updated.Status,
			&updated.CreatedAt, &updated.UpdatedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Concession")
			}
			return err
		}
		// Re-read through the scanner so the value renders correctly.
		full, err := scanConcession(tx.QueryRow(ctx,
			`SELECT `+concessionColumns+` FROM finance_concessions WHERE tenant_id = $1 AND id = $2`, tenant, concessionID))
		if err != nil {
			return err
		}
		updated = full
		return nil
	})
	if err != nil {
		return Concession{}, err
	}
	return updated, nil
}

// ---- scholarships ----

const scholarshipColumns = `id::text, tenant_id::text, student_id::text, academic_year_id::text,
	name, provider, amount_minor, currency, status, created_at, updated_at`

func scanScholarship(row pgx.Row) (Scholarship, error) {
	var sc Scholarship
	var minor int64
	err := row.Scan(&sc.ID, &sc.TenantID, &sc.StudentID, &sc.AcademicYearID, &sc.Name,
		&sc.Provider, &minor, &sc.Currency, &sc.Status, &sc.CreatedAt, &sc.UpdatedAt)
	if err == nil {
		sc.Amount = MinorToMajor(minor)
	}
	return sc, err
}

// CreateScholarship creates a scholarship for a student.
func (s *Service) CreateScholarship(ctx context.Context, auth *identity.AuthContext, req ScholarshipCreateRequest, correlationID string) (Scholarship, error) {
	tenant, err := requirePermission(auth, permConcessionManage)
	if err != nil {
		return Scholarship{}, err
	}
	if !validUUID(req.StudentID) || !validUUID(req.AcademicYearID) {
		return Scholarship{}, errValidation("student_id and academic_year_id must be valid UUIDs")
	}
	if strings.TrimSpace(req.Name) == "" || len(req.Name) > 128 {
		return Scholarship{}, errValidation("name is required and at most 128 characters")
	}
	if req.Provider != nil && len(*req.Provider) > 128 {
		return Scholarship{}, errValidation("provider is at most 128 characters")
	}
	minor, err := MajorToMinor(req.Amount)
	if err != nil {
		return Scholarship{}, err
	}
	if minor <= 0 {
		return Scholarship{}, errValidation("amount must be positive")
	}
	currency := normalizeCurrency(req.Currency)
	if !validCurrency(currency) {
		return Scholarship{}, errValidation("currency must be a 3-letter ISO 4217 code")
	}
	var created Scholarship
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := studentExists(ctx, tx, tenant, req.StudentID)
		if err != nil {
			return err
		}
		if !ok {
			return errNotFound("Student")
		}
		ok, err = academicYearExists(ctx, tx, tenant, req.AcademicYearID)
		if err != nil {
			return err
		}
		if !ok {
			return errNotFound("Academic year")
		}
		err = tx.QueryRow(ctx,
			`INSERT INTO finance_scholarships
			 (tenant_id, student_id, academic_year_id, name, provider, amount_minor, currency)
			 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+scholarshipColumns,
			tenant, req.StudentID, req.AcademicYearID, req.Name, nullableString(req.Provider),
			minor, currency).Scan(
			&created.ID, &created.TenantID, &created.StudentID, &created.AcademicYearID, &created.Name,
			&created.Provider, &minor, &created.Currency, &created.Status, &created.CreatedAt, &created.UpdatedAt)
		if err != nil {
			return err
		}
		created.Amount = MinorToMajor(minor)
		return appendEvent(ctx, s.outbox, tx, eventConcessionApplied, tenant, correlationID, map[string]any{
			"concession_id": created.ID, "student_id": created.StudentID,
			"academic_year_id": created.AcademicYearID, "type": "scholarship",
		})
	})
	if err != nil {
		return Scholarship{}, err
	}
	return created, nil
}

// ListScholarships lists scholarships of the session tenant.
func (s *Service) ListScholarships(ctx context.Context, auth *identity.AuthContext, page, pageSize int, studentID, status string) (ScholarshipListResponse, error) {
	tenant, err := requirePermission(auth, permConcessionRead)
	if err != nil {
		return ScholarshipListResponse{}, err
	}
	if studentID != "" && !validUUID(studentID) {
		return ScholarshipListResponse{}, errValidation("student_id must be a valid UUID")
	}
	ids, narrowed, err := s.visibleStudentIDs(ctx, tenant, auth)
	if err != nil {
		return ScholarshipListResponse{}, err
	}
	if narrowed && len(ids) == 0 {
		return ScholarshipListResponse{Data: []Scholarship{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	if narrowed && studentID != "" && !containsID(ids, studentID) {
		return ScholarshipListResponse{Data: []Scholarship{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	where := "WHERE tenant_id = $1"
	args := []any{tenant}
	if studentID != "" {
		args = append(args, studentID)
		where += fmt.Sprintf(" AND student_id = $%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if narrowed {
		args = append(args, ids)
		where += fmt.Sprintf(" AND student_id = ANY($%d)", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_scholarships `+where, args...).Scan(&total); err != nil {
		return ScholarshipListResponse{}, fmt.Errorf("finance: count scholarships: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+scholarshipColumns+` FROM finance_scholarships `+where+
			fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)),
		args...)
	if err != nil {
		return ScholarshipListResponse{}, fmt.Errorf("finance: list scholarships: %w", err)
	}
	defer rows.Close()
	out := ScholarshipListResponse{Data: []Scholarship{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		sc, err := scanScholarship(rows)
		if err != nil {
			return ScholarshipListResponse{}, fmt.Errorf("finance: scan scholarship: %w", err)
		}
		out.Data = append(out.Data, sc)
	}
	return out, rows.Err()
}

// GetScholarship reads one scholarship of the session tenant.
func (s *Service) GetScholarship(ctx context.Context, auth *identity.AuthContext, scholarshipID string) (Scholarship, error) {
	tenant, err := requirePermission(auth, permConcessionRead)
	if err != nil {
		return Scholarship{}, err
	}
	if !validUUID(scholarshipID) {
		return Scholarship{}, errValidation("scholarshipId is not a valid UUID")
	}
	sc, err := scanScholarship(s.db.Pool().QueryRow(ctx,
		`SELECT `+scholarshipColumns+` FROM finance_scholarships WHERE tenant_id = $1 AND id = $2`, tenant, scholarshipID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Scholarship{}, errNotFound("Scholarship")
		}
		return Scholarship{}, err
	}
	visible, err := s.studentVisible(ctx, tenant, auth, sc.StudentID)
	if err != nil {
		return Scholarship{}, err
	}
	if !visible {
		return Scholarship{}, errNotFound("Scholarship")
	}
	return sc, nil
}

// UpdateScholarship updates only the allowlisted fields of a scholarship.
func (s *Service) UpdateScholarship(ctx context.Context, auth *identity.AuthContext, scholarshipID string, req ScholarshipUpdateRequest) (Scholarship, error) {
	tenant, err := requirePermission(auth, permConcessionManage)
	if err != nil {
		return Scholarship{}, err
	}
	if !validUUID(scholarshipID) {
		return Scholarship{}, errValidation("scholarshipId is not a valid UUID")
	}
	if req.Status != nil {
		switch *req.Status {
		case "active", "revoked", "expired", "completed":
		default:
			return Scholarship{}, errValidation("status is invalid")
		}
	}
	var updated Scholarship
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var minor int64
		err := tx.QueryRow(ctx,
			`UPDATE finance_scholarships SET status = COALESCE($3, status), updated_at = now()
			 WHERE tenant_id = $1 AND id = $2 RETURNING `+scholarshipColumns,
			tenant, scholarshipID, nullableString(req.Status)).Scan(
			&updated.ID, &updated.TenantID, &updated.StudentID, &updated.AcademicYearID, &updated.Name,
			&updated.Provider, &minor, &updated.Currency, &updated.Status, &updated.CreatedAt, &updated.UpdatedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Scholarship")
			}
			return err
		}
		updated.Amount = MinorToMajor(minor)
		return nil
	})
	if err != nil {
		return Scholarship{}, err
	}
	return updated, nil
}

// ---- payments and receipts ----

var paymentMethods = map[string]bool{
	"cash": true, "bank_transfer": true, "card": true, "upi": true, "cheque": true, "gateway": true,
}

const paymentColumns = `id::text, tenant_id::text, invoice_id::text, instalment_id::text,
	student_id::text, amount_minor, currency, method, gateway_reference, status,
	paid_at, receipt_id::text, recorded_by::text, created_at, updated_at`

func scanPayment(row pgx.Row) (Payment, error) {
	var p Payment
	var minor int64
	err := row.Scan(&p.ID, &p.TenantID, &p.InvoiceID, &p.InstalmentID, &p.StudentID,
		&minor, &p.Currency, &p.Method, &p.GatewayReference, &p.Status, &p.PaidAt,
		&p.ReceiptID, &p.RecordedBy, &p.CreatedAt, &p.UpdatedAt)
	if err == nil {
		p.Amount = MinorToMajor(minor)
	}
	return p, err
}

type paymentCreateFingerprint struct {
	InvoiceID    string
	InstalmentID *string
	StudentID    string
	Amount       float64
	Currency     string
	Method       string
}

// RecordPayment records a payment against an invoice and issues
// its receipt from the monotonic receipt counter. The payment,
// its receipt, its ledger entry and the outbox events commit in
// one transaction (ADR-006). The Idempotency-Key header is
// required; replay rules match CreateInvoice. A payment must not
// exceed the invoice outstanding amount, and a paid invoice
// rejects further payment with 409 finance.invoice_already_paid.
func (s *Service) RecordPayment(ctx context.Context, auth *identity.AuthContext, req PaymentCreateRequest, idempotencyKey, correlationID string) (Payment, bool, error) {
	tenant, err := requirePermission(auth, permPaymentRecord)
	if err != nil {
		return Payment{}, false, err
	}
	if strings.TrimSpace(idempotencyKey) == "" {
		return Payment{}, false, errValidation("Idempotency-Key header is required")
	}
	if !validUUID(req.InvoiceID) || !validUUID(req.StudentID) {
		return Payment{}, false, errValidation("invoice_id and student_id must be valid UUIDs")
	}
	if req.InstalmentID != nil && !validUUID(*req.InstalmentID) {
		return Payment{}, false, errValidation("instalment_id must be a valid UUID")
	}
	if !paymentMethods[req.Method] {
		return Payment{}, false, errValidation("method is invalid")
	}
	minor, err := MajorToMinor(req.Amount)
	if err != nil {
		return Payment{}, false, err
	}
	if minor <= 0 {
		return Payment{}, false, errValidation("amount must be positive")
	}
	currency := normalizeCurrency(req.Currency)
	if !validCurrency(currency) {
		return Payment{}, false, errValidation("currency must be a 3-letter ISO 4217 code")
	}
	paidAt := time.Now().UTC()
	var created Payment
	var replayed bool
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var existing Payment
		var existingMinor int64
		err := tx.QueryRow(ctx,
			`SELECT `+paymentColumns+` FROM finance_payments WHERE tenant_id = $1 AND idempotency_key = $2`,
			tenant, idempotencyKey).Scan(
			&existing.ID, &existing.TenantID, &existing.InvoiceID, &existing.InstalmentID, &existing.StudentID,
			&existingMinor, &existing.Currency, &existing.Method, &existing.GatewayReference, &existing.Status,
			&existing.PaidAt, &existing.ReceiptID, &existing.RecordedBy, &existing.CreatedAt, &existing.UpdatedAt)
		if err == nil {
			existing.Amount = MinorToMajor(existingMinor)
			want := fingerprint(paymentCreateFingerprint{InvoiceID: req.InvoiceID, InstalmentID: req.InstalmentID, StudentID: req.StudentID, Amount: req.Amount, Currency: currency, Method: req.Method})
			got := fingerprint(paymentCreateFingerprint{InvoiceID: existing.InvoiceID, InstalmentID: existing.InstalmentID, StudentID: existing.StudentID, Amount: existing.Amount, Currency: existing.Currency, Method: existing.Method})
			if want != got {
				return errIdempotencyConflict()
			}
			created = existing
			replayed = true
			return nil
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		var inv invoiceRow
		err = tx.QueryRow(ctx,
			`SELECT `+invoiceColumns+` FROM finance_invoices WHERE tenant_id = $1 AND id = $2 FOR UPDATE`,
			tenant, req.InvoiceID).Scan(&inv.ID, &inv.TenantID, &inv.StudentID, &inv.AcademicYearID, &inv.FeePlanID,
			&inv.InvoiceNumber, &inv.Status, &inv.TotalMinor, &inv.PaidMinor, &inv.OutstandingMinor,
			&inv.Currency, &inv.DueDate, &inv.IssuedAt, &inv.CreatedAt, &inv.UpdatedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Invoice")
			}
			return err
		}
		if inv.Status == "void" {
			return errValidation("cannot pay a void invoice")
		}
		if inv.Status == "paid" || inv.OutstandingMinor == 0 {
			return errConflict("finance.invoice_already_paid", "This invoice is already fully paid.")
		}
		if req.StudentID != inv.StudentID {
			return errValidation("student_id does not match the invoice")
		}
		if currency != inv.Currency {
			return errValidation("payment currency must match the invoice currency")
		}
		if minor > inv.OutstandingMinor {
			return errValidation("payment exceeds the invoice outstanding amount")
		}
		var instalment *Instalment
		if req.InstalmentID != nil {
			in, err := scanInstalment(tx.QueryRow(ctx,
				`SELECT `+instalmentColumns+` FROM finance_instalments WHERE tenant_id = $1 AND id = $2 FOR UPDATE`,
				tenant, *req.InstalmentID))
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return errNotFound("Instalment")
				}
				return err
			}
			if in.InvoiceID != req.InvoiceID {
				return errValidation("instalment does not belong to the invoice")
			}
			instalment = &in
		}
		// Confirm through the isolated adapter before persisting.
		adapterRes, err := s.adapter.RecordPayment(ctx, AdapterPaymentRequest{
			InvoiceID: req.InvoiceID, StudentID: req.StudentID, AmountMinor: minor,
			Currency: currency, Method: req.Method,
			GatewayReference: nullableStringVal(req.GatewayReference),
		})
		if err != nil {
			return errFinance("finance.payment_failed", 400, "payment adapter declined the payment")
		}
		gatewayRef := req.GatewayReference
		if adapterRes.GatewayReference != "" {
			gatewayRef = &adapterRes.GatewayReference
		}
		var recordedBy *string
		if auth.User.ID != "" {
			recordedBy = &auth.User.ID
		}
		var payment Payment
		err = tx.QueryRow(ctx,
			`INSERT INTO finance_payments
			 (tenant_id, invoice_id, instalment_id, student_id, amount_minor, currency,
			  method, gateway_reference, paid_at, recorded_by, idempotency_key)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING `+paymentColumns,
			tenant, req.InvoiceID, nullableUUID(req.InstalmentID), req.StudentID, minor, currency,
			req.Method, nullableString(gatewayRef), paidAt, nullableUUID(recordedBy), idempotencyKey).Scan(
			&payment.ID, &payment.TenantID, &payment.InvoiceID, &payment.InstalmentID, &payment.StudentID,
			&minor, &payment.Currency, &payment.Method, &payment.GatewayReference, &payment.Status,
			&payment.PaidAt, &payment.ReceiptID, &payment.RecordedBy, &payment.CreatedAt, &payment.UpdatedAt)
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("finance.conflict", "a payment with this idempotency key already exists")
			}
			return err
		}
		payment.Amount = MinorToMajor(minor)
		receiptNumber, err := nextNumber(ctx, tx, tenant, "finance_receipts", "receipt_number", "RCP-")
		if err != nil {
			return err
		}
		var receipt Receipt
		err = tx.QueryRow(ctx,
			`INSERT INTO finance_receipts
			 (tenant_id, payment_id, invoice_id, student_id, receipt_number, amount_minor, currency)
			 VALUES ($1, $2, $3, $4, $5, $6, $7)
			 RETURNING id::text, tenant_id::text, payment_id::text, invoice_id::text, student_id::text,
			  receipt_number, amount_minor, currency, issued_at, created_at`,
			tenant, payment.ID, req.InvoiceID, req.StudentID, receiptNumber, minor, currency).Scan(
			&receipt.ID, &receipt.TenantID, &receipt.PaymentID, &receipt.InvoiceID, &receipt.StudentID,
			&receipt.ReceiptNumber, &minor, &receipt.Currency, &receipt.IssuedAt, &receipt.CreatedAt)
		if err != nil {
			return err
		}
		receipt.Amount = MinorToMajor(minor)
		if _, err := tx.Exec(ctx,
			`UPDATE finance_payments SET receipt_id = $3 WHERE tenant_id = $1 AND id = $2`,
			tenant, payment.ID, receipt.ID); err != nil {
			return err
		}
		payment.ReceiptID = &receipt.ID
		if instalment != nil && instalment.Status == "pending" {
			var paidInstalment int64
			if err := tx.QueryRow(ctx,
				`SELECT COALESCE(sum(amount_minor),0) FROM finance_payments
				 WHERE tenant_id = $1 AND instalment_id = $2 AND status <> 'reversed'`,
				tenant, instalment.ID).Scan(&paidInstalment); err != nil {
				return err
			}
			var instMinor int64
			if err := tx.QueryRow(ctx,
				`SELECT amount_minor FROM finance_instalments WHERE tenant_id = $1 AND id = $2`,
				tenant, instalment.ID).Scan(&instMinor); err != nil {
				return err
			}
			if paidInstalment >= instMinor {
				if _, err := tx.Exec(ctx,
					`UPDATE finance_instalments SET status = 'paid', paid_at = now(), updated_at = now()
					 WHERE tenant_id = $1 AND id = $2`, tenant, instalment.ID); err != nil {
					return err
				}
			}
		}
		if err := appendLedgerEntry(ctx, tx, tenant, &req.InvoiceID, &req.StudentID, &payment.ID,
			"payment_recorded", 0, minor, currency, "Payment for invoice "+inv.InvoiceNumber); err != nil {
			return err
		}
		if _, err := refreshInvoiceTotals(ctx, tx, tenant, req.InvoiceID); err != nil {
			return err
		}
		if err := appendEvent(ctx, s.outbox, tx, eventPaymentRecorded, tenant, correlationID, map[string]any{
			"payment_id": payment.ID, "invoice_id": req.InvoiceID, "student_id": req.StudentID,
			"receipt_id": receipt.ID, "amount": MinorToMajor(minor), "currency": currency,
		}); err != nil {
			return err
		}
		if err := appendEvent(ctx, s.outbox, tx, eventReceiptIssued, tenant, correlationID, map[string]any{
			"receipt_id": receipt.ID, "payment_id": payment.ID, "invoice_id": req.InvoiceID,
			"student_id": req.StudentID, "receipt_number": receiptNumber,
		}); err != nil {
			return err
		}
		created = payment
		return nil
	})
	if err != nil {
		return Payment{}, false, err
	}
	return created, replayed, nil
}

func nullableStringVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// ListPayments lists payments of the session tenant, most recent first.
func (s *Service) ListPayments(ctx context.Context, auth *identity.AuthContext, page, pageSize int, invoiceID, studentID, status string) (PaymentListResponse, error) {
	tenant, err := requirePermission(auth, permPaymentRead)
	if err != nil {
		return PaymentListResponse{}, err
	}
	ids, narrowed, err := s.visibleStudentIDs(ctx, tenant, auth)
	if err != nil {
		return PaymentListResponse{}, err
	}
	if narrowed && len(ids) == 0 {
		return PaymentListResponse{Data: []Payment{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	if narrowed && studentID != "" && !containsID(ids, studentID) {
		return PaymentListResponse{Data: []Payment{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	where, args := paymentFilter(tenant, invoiceID, studentID, status)
	if narrowed {
		args = append(args, ids)
		where += fmt.Sprintf(" AND student_id = ANY($%d)", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_payments `+where, args...).Scan(&total); err != nil {
		return PaymentListResponse{}, fmt.Errorf("finance: count payments: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+paymentColumns+` FROM finance_payments `+where+
			fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)),
		args...)
	if err != nil {
		return PaymentListResponse{}, fmt.Errorf("finance: list payments: %w", err)
	}
	defer rows.Close()
	out := PaymentListResponse{Data: []Payment{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		p, err := scanPayment(rows)
		if err != nil {
			return PaymentListResponse{}, fmt.Errorf("finance: scan payment: %w", err)
		}
		out.Data = append(out.Data, p)
	}
	return out, rows.Err()
}

func paymentFilter(tenant, invoiceID, studentID, status string) (string, []any) {
	where := "WHERE tenant_id = $1"
	args := []any{tenant}
	if invoiceID != "" {
		args = append(args, invoiceID)
		where += fmt.Sprintf(" AND invoice_id = $%d", len(args))
	}
	if studentID != "" {
		args = append(args, studentID)
		where += fmt.Sprintf(" AND student_id = $%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	return where, args
}

// GetPayment reads one payment of the session tenant.
func (s *Service) GetPayment(ctx context.Context, auth *identity.AuthContext, paymentID string) (Payment, error) {
	tenant, err := requirePermission(auth, permPaymentRead)
	if err != nil {
		return Payment{}, err
	}
	if !validUUID(paymentID) {
		return Payment{}, errValidation("paymentId is not a valid UUID")
	}
	p, err := scanPayment(s.db.Pool().QueryRow(ctx,
		`SELECT `+paymentColumns+` FROM finance_payments WHERE tenant_id = $1 AND id = $2`, tenant, paymentID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Payment{}, errNotFound("Payment")
		}
		return Payment{}, err
	}
	visible, err := s.studentVisible(ctx, tenant, auth, p.StudentID)
	if err != nil {
		return Payment{}, err
	}
	if !visible {
		return Payment{}, errNotFound("Payment")
	}
	return p, nil
}

// ListReceipts lists receipts of the session tenant, most recent first.
func (s *Service) ListReceipts(ctx context.Context, auth *identity.AuthContext, page, pageSize int, invoiceID, studentID string) (ReceiptListResponse, error) {
	tenant, err := requirePermission(auth, permPaymentRead)
	if err != nil {
		return ReceiptListResponse{}, err
	}
	ids, narrowed, err := s.visibleStudentIDs(ctx, tenant, auth)
	if err != nil {
		return ReceiptListResponse{}, err
	}
	if narrowed && len(ids) == 0 {
		return ReceiptListResponse{Data: []Receipt{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	if narrowed && studentID != "" && !containsID(ids, studentID) {
		return ReceiptListResponse{Data: []Receipt{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	where := "WHERE tenant_id = $1"
	args := []any{tenant}
	if invoiceID != "" {
		args = append(args, invoiceID)
		where += fmt.Sprintf(" AND invoice_id = $%d", len(args))
	}
	if studentID != "" {
		args = append(args, studentID)
		where += fmt.Sprintf(" AND student_id = $%d", len(args))
	}
	if narrowed {
		args = append(args, ids)
		where += fmt.Sprintf(" AND student_id = ANY($%d)", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_receipts `+where, args...).Scan(&total); err != nil {
		return ReceiptListResponse{}, fmt.Errorf("finance: count receipts: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT id::text, tenant_id::text, payment_id::text, invoice_id::text, student_id::text,
		  receipt_number, amount_minor, currency, issued_at, created_at
		 FROM finance_receipts `+where+
			fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)),
		args...)
	if err != nil {
		return ReceiptListResponse{}, fmt.Errorf("finance: list receipts: %w", err)
	}
	defer rows.Close()
	out := ReceiptListResponse{Data: []Receipt{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		var r Receipt
		var minor int64
		if err := rows.Scan(&r.ID, &r.TenantID, &r.PaymentID, &r.InvoiceID, &r.StudentID,
			&r.ReceiptNumber, &minor, &r.Currency, &r.IssuedAt, &r.CreatedAt); err != nil {
			return ReceiptListResponse{}, fmt.Errorf("finance: scan receipt: %w", err)
		}
		r.Amount = MinorToMajor(minor)
		out.Data = append(out.Data, r)
	}
	return out, rows.Err()
}

// GetReceipt reads one receipt of the session tenant.
func (s *Service) GetReceipt(ctx context.Context, auth *identity.AuthContext, receiptID string) (Receipt, error) {
	tenant, err := requirePermission(auth, permPaymentRead)
	if err != nil {
		return Receipt{}, err
	}
	if !validUUID(receiptID) {
		return Receipt{}, errValidation("receiptId is not a valid UUID")
	}
	var r Receipt
	var minor int64
	err = s.db.Pool().QueryRow(ctx,
		`SELECT id::text, tenant_id::text, payment_id::text, invoice_id::text, student_id::text,
		  receipt_number, amount_minor, currency, issued_at, created_at
		 FROM finance_receipts WHERE tenant_id = $1 AND id = $2`, tenant, receiptID).Scan(
		&r.ID, &r.TenantID, &r.PaymentID, &r.InvoiceID, &r.StudentID,
		&r.ReceiptNumber, &minor, &r.Currency, &r.IssuedAt, &r.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Receipt{}, errNotFound("Receipt")
		}
		return Receipt{}, err
	}
	r.Amount = MinorToMajor(minor)
	visible, err := s.studentVisible(ctx, tenant, auth, r.StudentID)
	if err != nil {
		return Receipt{}, err
	}
	if !visible {
		return Receipt{}, errNotFound("Receipt")
	}
	return r, nil
}

// ---- refunds ----

const refundColumns = `id::text, tenant_id::text, payment_id::text, invoice_id::text,
	student_id::text, amount_minor, currency, reason, status, decided_by::text, created_at, updated_at`

func scanRefund(row pgx.Row) (Refund, error) {
	var r Refund
	var minor int64
	err := row.Scan(&r.ID, &r.TenantID, &r.PaymentID, &r.InvoiceID, &r.StudentID,
		&minor, &r.Currency, &r.Reason, &r.Status, &r.DecidedBy, &r.CreatedAt, &r.UpdatedAt)
	if err == nil {
		r.Amount = MinorToMajor(minor)
	}
	return r, err
}

type refundCreateFingerprint struct {
	PaymentID string
	InvoiceID *string
	StudentID string
	Amount    float64
	Currency  string
	Reason    string
}

// RequestRefund requests a refund. Requesting one moves no money
// and forgives nothing: an approval workflow decides it. The
// Idempotency-Key header is required; replay rules match
// CreateInvoice. A refund cannot exceed the payment it refunds.
func (s *Service) RequestRefund(ctx context.Context, auth *identity.AuthContext, req RefundCreateRequest, idempotencyKey, correlationID string) (Refund, bool, error) {
	tenant, err := requirePermission(auth, permPaymentRefund)
	if err != nil {
		return Refund{}, false, err
	}
	if strings.TrimSpace(idempotencyKey) == "" {
		return Refund{}, false, errValidation("Idempotency-Key header is required")
	}
	if !validUUID(req.PaymentID) || !validUUID(req.StudentID) {
		return Refund{}, false, errValidation("payment_id and student_id must be valid UUIDs")
	}
	if req.InvoiceID != nil && !validUUID(*req.InvoiceID) {
		return Refund{}, false, errValidation("invoice_id must be a valid UUID")
	}
	if strings.TrimSpace(req.Reason) == "" || len(req.Reason) > 512 {
		return Refund{}, false, errValidation("reason is required and at most 512 characters")
	}
	minor, err := MajorToMinor(req.Amount)
	if err != nil {
		return Refund{}, false, err
	}
	if minor <= 0 {
		return Refund{}, false, errValidation("amount must be positive")
	}
	currency := normalizeCurrency(req.Currency)
	if !validCurrency(currency) {
		return Refund{}, false, errValidation("currency must be a 3-letter ISO 4217 code")
	}
	var created Refund
	var replayed bool
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var existing Refund
		var existingMinor int64
		err := tx.QueryRow(ctx,
			`SELECT `+refundColumns+` FROM finance_refunds WHERE tenant_id = $1 AND idempotency_key = $2`,
			tenant, idempotencyKey).Scan(
			&existing.ID, &existing.TenantID, &existing.PaymentID, &existing.InvoiceID, &existing.StudentID,
			&existingMinor, &existing.Currency, &existing.Reason, &existing.Status, &existing.DecidedBy,
			&existing.CreatedAt, &existing.UpdatedAt)
		if err == nil {
			existing.Amount = MinorToMajor(existingMinor)
			// A request that omits invoice_id stores the payment's
			// invoice, so the replay comparison uses the effective
			// invoice id on both sides.
			wantInvoiceID := req.InvoiceID
			if wantInvoiceID == nil {
				wantInvoiceID = existing.InvoiceID
			}
			want := fingerprint(refundCreateFingerprint{PaymentID: req.PaymentID, InvoiceID: wantInvoiceID, StudentID: req.StudentID, Amount: req.Amount, Currency: currency, Reason: req.Reason})
			got := fingerprint(refundCreateFingerprint{PaymentID: existing.PaymentID, InvoiceID: existing.InvoiceID, StudentID: existing.StudentID, Amount: existing.Amount, Currency: existing.Currency, Reason: existing.Reason})
			if want != got {
				return errIdempotencyConflict()
			}
			created = existing
			replayed = true
			return nil
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		payment, err := scanPayment(tx.QueryRow(ctx,
			`SELECT `+paymentColumns+` FROM finance_payments WHERE tenant_id = $1 AND id = $2`,
			tenant, req.PaymentID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Payment")
			}
			return err
		}
		if req.StudentID != payment.StudentID {
			return errValidation("student_id does not match the payment")
		}
		if req.InvoiceID != nil && *req.InvoiceID != payment.InvoiceID {
			return errValidation("invoice_id does not match the payment")
		}
		if currency != payment.Currency {
			return errValidation("refund currency must match the payment currency")
		}
		var paymentMinor int64
		if err := tx.QueryRow(ctx,
			`SELECT amount_minor FROM finance_payments WHERE tenant_id = $1 AND id = $2`,
			tenant, req.PaymentID).Scan(&paymentMinor); err != nil {
			return err
		}
		var alreadyRefunded int64
		if err := tx.QueryRow(ctx,
			`SELECT COALESCE(sum(amount_minor),0) FROM finance_refunds
			 WHERE tenant_id = $1 AND payment_id = $2 AND status IN ('approved','processed')`,
			tenant, req.PaymentID).Scan(&alreadyRefunded); err != nil {
			return err
		}
		if minor+alreadyRefunded > paymentMinor {
			return errValidation("refund exceeds the payment it refunds")
		}
		invoiceID := payment.InvoiceID
		if req.InvoiceID != nil {
			invoiceID = *req.InvoiceID
		}
		err = tx.QueryRow(ctx,
			`INSERT INTO finance_refunds
			 (tenant_id, payment_id, invoice_id, student_id, amount_minor, currency, reason, idempotency_key)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING `+refundColumns,
			tenant, req.PaymentID, invoiceID, req.StudentID, minor, currency, req.Reason, idempotencyKey).Scan(
			&created.ID, &created.TenantID, &created.PaymentID, &created.InvoiceID, &created.StudentID,
			&minor, &created.Currency, &created.Reason, &created.Status, &created.DecidedBy,
			&created.CreatedAt, &created.UpdatedAt)
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("finance.conflict", "a refund with this idempotency key already exists")
			}
			return err
		}
		created.Amount = MinorToMajor(minor)
		return nil
	})
	if err != nil {
		return Refund{}, false, err
	}
	return created, replayed, nil
}

// ListRefunds lists refunds of the session tenant.
func (s *Service) ListRefunds(ctx context.Context, auth *identity.AuthContext, page, pageSize int, studentID, status string) (RefundListResponse, error) {
	tenant, err := requirePermission(auth, permPaymentRefund)
	if err != nil {
		return RefundListResponse{}, err
	}
	where := "WHERE tenant_id = $1"
	args := []any{tenant}
	if studentID != "" {
		args = append(args, studentID)
		where += fmt.Sprintf(" AND student_id = $%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_refunds `+where, args...).Scan(&total); err != nil {
		return RefundListResponse{}, fmt.Errorf("finance: count refunds: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+refundColumns+` FROM finance_refunds `+where+
			fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)),
		args...)
	if err != nil {
		return RefundListResponse{}, fmt.Errorf("finance: list refunds: %w", err)
	}
	defer rows.Close()
	out := RefundListResponse{Data: []Refund{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		r, err := scanRefund(rows)
		if err != nil {
			return RefundListResponse{}, fmt.Errorf("finance: scan refund: %w", err)
		}
		out.Data = append(out.Data, r)
	}
	return out, rows.Err()
}

// GetRefund reads one refund of the session tenant.
func (s *Service) GetRefund(ctx context.Context, auth *identity.AuthContext, refundID string) (Refund, error) {
	tenant, err := requirePermission(auth, permPaymentRefund)
	if err != nil {
		return Refund{}, err
	}
	if !validUUID(refundID) {
		return Refund{}, errValidation("refundId is not a valid UUID")
	}
	r, err := scanRefund(s.db.Pool().QueryRow(ctx,
		`SELECT `+refundColumns+` FROM finance_refunds WHERE tenant_id = $1 AND id = $2`, tenant, refundID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Refund{}, errNotFound("Refund")
		}
		return Refund{}, err
	}
	return r, nil
}

// ApproveRefund approves a refund. The approved refund moves
// money back through the payment adapter, writes its ledger
// entry and outbox event, and recomputes the invoice totals in
// one transaction.
func (s *Service) ApproveRefund(ctx context.Context, auth *identity.AuthContext, refundID string, req RefundDecisionRequest, correlationID string) (Refund, error) {
	tenant, err := requirePermission(auth, permPaymentRefund)
	if err != nil {
		return Refund{}, err
	}
	if !validUUID(refundID) {
		return Refund{}, errValidation("refundId is not a valid UUID")
	}
	var decided Refund
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		r, err := scanRefund(tx.QueryRow(ctx,
			`SELECT `+refundColumns+` FROM finance_refunds WHERE tenant_id = $1 AND id = $2 FOR UPDATE`,
			tenant, refundID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Refund")
			}
			return err
		}
		if r.Status != "requested" {
			return errConflict("finance.refund_not_requested", "Only a requested refund can be approved.")
		}
		payment, err := scanPayment(tx.QueryRow(ctx,
			`SELECT `+paymentColumns+` FROM finance_payments WHERE tenant_id = $1 AND id = $2`,
			tenant, r.PaymentID))
		if err != nil {
			return err
		}
		var minor int64
		if err := tx.QueryRow(ctx,
			`SELECT amount_minor FROM finance_refunds WHERE tenant_id = $1 AND id = $2`,
			tenant, refundID).Scan(&minor); err != nil {
			return err
		}
		if _, err := s.adapter.RefundPayment(ctx, AdapterRefundRequest{
			RefundID: refundID, PaymentID: r.PaymentID, AmountMinor: minor,
			Currency: r.Currency, GatewayReference: nullableStringVal(payment.GatewayReference),
		}); err != nil {
			return errFinance("finance.payment_failed", 400, "payment adapter declined the refund")
		}
		var decidedBy *string
		if auth.User.ID != "" {
			decidedBy = &auth.User.ID
		}
		if _, err := tx.Exec(ctx,
			`UPDATE finance_refunds SET status = 'approved', decided_by = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2`, tenant, refundID, nullableUUID(decidedBy)); err != nil {
			return err
		}
		invoiceID := payment.InvoiceID
		if r.InvoiceID != nil {
			invoiceID = *r.InvoiceID
		}
		if err := appendLedgerEntry(ctx, tx, tenant, &invoiceID, &r.StudentID, &refundID,
			"refund_approved", minor, 0, r.Currency, "Refund approved"); err != nil {
			return err
		}
		if _, err := refreshInvoiceTotals(ctx, tx, tenant, invoiceID); err != nil {
			return err
		}
		if err := appendEvent(ctx, s.outbox, tx, eventRefundApproved, tenant, correlationID, map[string]any{
			"refund_id": refundID, "payment_id": r.PaymentID, "invoice_id": invoiceID,
			"student_id": r.StudentID, "amount": MinorToMajor(minor), "currency": r.Currency,
		}); err != nil {
			return err
		}
		decided, err = scanRefund(tx.QueryRow(ctx,
			`SELECT `+refundColumns+` FROM finance_refunds WHERE tenant_id = $1 AND id = $2`, tenant, refundID))
		return err
	})
	if err != nil {
		return Refund{}, err
	}
	return decided, nil
}

// RejectRefund rejects a refund. Nothing is refunded or waived.
func (s *Service) RejectRefund(ctx context.Context, auth *identity.AuthContext, refundID string, req RefundDecisionRequest) (Refund, error) {
	tenant, err := requirePermission(auth, permPaymentRefund)
	if err != nil {
		return Refund{}, err
	}
	if !validUUID(refundID) {
		return Refund{}, errValidation("refundId is not a valid UUID")
	}
	var decided Refund
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		r, err := scanRefund(tx.QueryRow(ctx,
			`SELECT `+refundColumns+` FROM finance_refunds WHERE tenant_id = $1 AND id = $2 FOR UPDATE`,
			tenant, refundID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Refund")
			}
			return err
		}
		if r.Status != "requested" {
			return errConflict("finance.refund_not_requested", "Only a requested refund can be rejected.")
		}
		var decidedBy *string
		if auth.User.ID != "" {
			decidedBy = &auth.User.ID
		}
		if _, err := tx.Exec(ctx,
			`UPDATE finance_refunds SET status = 'rejected', decided_by = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2`, tenant, refundID, nullableUUID(decidedBy)); err != nil {
			return err
		}
		decided, err = scanRefund(tx.QueryRow(ctx,
			`SELECT `+refundColumns+` FROM finance_refunds WHERE tenant_id = $1 AND id = $2`, tenant, refundID))
		return err
	})
	if err != nil {
		return Refund{}, err
	}
	return decided, nil
}

// ---- waivers ----

const waiverColumns = `id::text, tenant_id::text, invoice_id::text, student_id::text,
	amount_minor, currency, reason, status, decided_by::text, created_at, updated_at`

func scanWaiver(row pgx.Row) (Waiver, error) {
	var w Waiver
	var minor int64
	err := row.Scan(&w.ID, &w.TenantID, &w.InvoiceID, &w.StudentID,
		&minor, &w.Currency, &w.Reason, &w.Status, &w.DecidedBy, &w.CreatedAt, &w.UpdatedAt)
	if err == nil {
		w.Amount = MinorToMajor(minor)
	}
	return w, err
}

// RequestWaiver requests a waiver against an invoice. Requesting
// one moves no money and forgives nothing: an approval workflow
// decides it.
func (s *Service) RequestWaiver(ctx context.Context, auth *identity.AuthContext, req WaiverCreateRequest) (Waiver, error) {
	tenant, err := requirePermission(auth, permConcessionManage)
	if err != nil {
		return Waiver{}, err
	}
	if !validUUID(req.InvoiceID) || !validUUID(req.StudentID) {
		return Waiver{}, errValidation("invoice_id and student_id must be valid UUIDs")
	}
	if strings.TrimSpace(req.Reason) == "" || len(req.Reason) > 512 {
		return Waiver{}, errValidation("reason is required and at most 512 characters")
	}
	minor, err := MajorToMinor(req.Amount)
	if err != nil {
		return Waiver{}, err
	}
	if minor <= 0 {
		return Waiver{}, errValidation("amount must be positive")
	}
	currency := normalizeCurrency(req.Currency)
	if !validCurrency(currency) {
		return Waiver{}, errValidation("currency must be a 3-letter ISO 4217 code")
	}
	var created Waiver
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var inv invoiceRow
		err := tx.QueryRow(ctx,
			`SELECT `+invoiceColumns+` FROM finance_invoices WHERE tenant_id = $1 AND id = $2`,
			tenant, req.InvoiceID).Scan(&inv.ID, &inv.TenantID, &inv.StudentID, &inv.AcademicYearID, &inv.FeePlanID,
			&inv.InvoiceNumber, &inv.Status, &inv.TotalMinor, &inv.PaidMinor, &inv.OutstandingMinor,
			&inv.Currency, &inv.DueDate, &inv.IssuedAt, &inv.CreatedAt, &inv.UpdatedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Invoice")
			}
			return err
		}
		if req.StudentID != inv.StudentID {
			return errValidation("student_id does not match the invoice")
		}
		if currency != inv.Currency {
			return errValidation("waiver currency must match the invoice currency")
		}
		if minor > inv.OutstandingMinor {
			return errValidation("waiver exceeds the invoice outstanding amount")
		}
		err = tx.QueryRow(ctx,
			`INSERT INTO finance_waivers
			 (tenant_id, invoice_id, student_id, amount_minor, currency, reason)
			 VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+waiverColumns,
			tenant, req.InvoiceID, req.StudentID, minor, currency, req.Reason).Scan(
			&created.ID, &created.TenantID, &created.InvoiceID, &created.StudentID,
			&minor, &created.Currency, &created.Reason, &created.Status, &created.DecidedBy,
			&created.CreatedAt, &created.UpdatedAt)
		if err != nil {
			return err
		}
		created.Amount = MinorToMajor(minor)
		return nil
	})
	if err != nil {
		return Waiver{}, err
	}
	return created, nil
}

// ListWaivers lists waivers of the session tenant.
func (s *Service) ListWaivers(ctx context.Context, auth *identity.AuthContext, page, pageSize int, studentID, status string) (WaiverListResponse, error) {
	tenant, err := requirePermission(auth, permConcessionRead)
	if err != nil {
		return WaiverListResponse{}, err
	}
	ids, narrowed, err := s.visibleStudentIDs(ctx, tenant, auth)
	if err != nil {
		return WaiverListResponse{}, err
	}
	if narrowed && len(ids) == 0 {
		return WaiverListResponse{Data: []Waiver{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	if narrowed && studentID != "" && !containsID(ids, studentID) {
		return WaiverListResponse{Data: []Waiver{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	where := "WHERE tenant_id = $1"
	args := []any{tenant}
	if studentID != "" {
		args = append(args, studentID)
		where += fmt.Sprintf(" AND student_id = $%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if narrowed {
		args = append(args, ids)
		where += fmt.Sprintf(" AND student_id = ANY($%d)", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_waivers `+where, args...).Scan(&total); err != nil {
		return WaiverListResponse{}, fmt.Errorf("finance: count waivers: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+waiverColumns+` FROM finance_waivers `+where+
			fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)),
		args...)
	if err != nil {
		return WaiverListResponse{}, fmt.Errorf("finance: list waivers: %w", err)
	}
	defer rows.Close()
	out := WaiverListResponse{Data: []Waiver{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		w, err := scanWaiver(rows)
		if err != nil {
			return WaiverListResponse{}, fmt.Errorf("finance: scan waiver: %w", err)
		}
		out.Data = append(out.Data, w)
	}
	return out, rows.Err()
}

// GetWaiver reads one waiver of the session tenant.
func (s *Service) GetWaiver(ctx context.Context, auth *identity.AuthContext, waiverID string) (Waiver, error) {
	tenant, err := requirePermission(auth, permConcessionRead)
	if err != nil {
		return Waiver{}, err
	}
	if !validUUID(waiverID) {
		return Waiver{}, errValidation("waiverId is not a valid UUID")
	}
	w, err := scanWaiver(s.db.Pool().QueryRow(ctx,
		`SELECT `+waiverColumns+` FROM finance_waivers WHERE tenant_id = $1 AND id = $2`, tenant, waiverID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Waiver{}, errNotFound("Waiver")
		}
		return Waiver{}, err
	}
	visible, err := s.studentVisible(ctx, tenant, auth, w.StudentID)
	if err != nil {
		return Waiver{}, err
	}
	if !visible {
		return Waiver{}, errNotFound("Waiver")
	}
	return w, nil
}

// ApproveWaiver approves a waiver. An approved waiver reduces
// the invoice outstanding amount, writes its ledger entry and
// outbox event, and recomputes the invoice totals in one
// transaction.
func (s *Service) ApproveWaiver(ctx context.Context, auth *identity.AuthContext, waiverID string, req WaiverDecisionRequest, correlationID string) (Waiver, error) {
	tenant, err := requirePermission(auth, permPaymentRefund)
	if err != nil {
		return Waiver{}, err
	}
	if !validUUID(waiverID) {
		return Waiver{}, errValidation("waiverId is not a valid UUID")
	}
	var decided Waiver
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		w, err := scanWaiver(tx.QueryRow(ctx,
			`SELECT `+waiverColumns+` FROM finance_waivers WHERE tenant_id = $1 AND id = $2 FOR UPDATE`,
			tenant, waiverID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Waiver")
			}
			return err
		}
		if w.Status != "requested" {
			return errConflict("finance.waiver_not_requested", "Only a requested waiver can be approved.")
		}
		var minor int64
		if err := tx.QueryRow(ctx,
			`SELECT amount_minor FROM finance_waivers WHERE tenant_id = $1 AND id = $2`,
			tenant, waiverID).Scan(&minor); err != nil {
			return err
		}
		var decidedBy *string
		if auth.User.ID != "" {
			decidedBy = &auth.User.ID
		}
		if _, err := tx.Exec(ctx,
			`UPDATE finance_waivers SET status = 'approved', decided_by = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2`, tenant, waiverID, nullableUUID(decidedBy)); err != nil {
			return err
		}
		if err := appendLedgerEntry(ctx, tx, tenant, &w.InvoiceID, &w.StudentID, &waiverID,
			"waiver_approved", 0, minor, w.Currency, "Waiver approved"); err != nil {
			return err
		}
		if _, err := refreshInvoiceTotals(ctx, tx, tenant, w.InvoiceID); err != nil {
			return err
		}
		if err := appendEvent(ctx, s.outbox, tx, eventWaiverApproved, tenant, correlationID, map[string]any{
			"waiver_id": waiverID, "invoice_id": w.InvoiceID, "student_id": w.StudentID,
			"amount": MinorToMajor(minor), "currency": w.Currency,
		}); err != nil {
			return err
		}
		decided, err = scanWaiver(tx.QueryRow(ctx,
			`SELECT `+waiverColumns+` FROM finance_waivers WHERE tenant_id = $1 AND id = $2`, tenant, waiverID))
		return err
	})
	if err != nil {
		return Waiver{}, err
	}
	return decided, nil
}

// RejectWaiver rejects a waiver. Nothing is refunded or waived.
func (s *Service) RejectWaiver(ctx context.Context, auth *identity.AuthContext, waiverID string, req WaiverDecisionRequest) (Waiver, error) {
	tenant, err := requirePermission(auth, permPaymentRefund)
	if err != nil {
		return Waiver{}, err
	}
	if !validUUID(waiverID) {
		return Waiver{}, errValidation("waiverId is not a valid UUID")
	}
	var decided Waiver
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		w, err := scanWaiver(tx.QueryRow(ctx,
			`SELECT `+waiverColumns+` FROM finance_waivers WHERE tenant_id = $1 AND id = $2 FOR UPDATE`,
			tenant, waiverID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Waiver")
			}
			return err
		}
		if w.Status != "requested" {
			return errConflict("finance.waiver_not_requested", "Only a requested waiver can be rejected.")
		}
		var decidedBy *string
		if auth.User.ID != "" {
			decidedBy = &auth.User.ID
		}
		if _, err := tx.Exec(ctx,
			`UPDATE finance_waivers SET status = 'rejected', decided_by = $3, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2`, tenant, waiverID, nullableUUID(decidedBy)); err != nil {
			return err
		}
		decided, err = scanWaiver(tx.QueryRow(ctx,
			`SELECT `+waiverColumns+` FROM finance_waivers WHERE tenant_id = $1 AND id = $2`, tenant, waiverID))
		return err
	})
	if err != nil {
		return Waiver{}, err
	}
	return decided, nil
}

// ---- ledger, balances, overdue, reminders, reconciliation ----

const ledgerColumns = `id::text, tenant_id::text, invoice_id::text, student_id::text,
	reference_id::text, entry_type, debit_amount_minor, credit_amount_minor,
	balance_after_minor, currency, description, created_at`

func scanLedgerEntry(row pgx.Row) (LedgerEntry, error) {
	var e LedgerEntry
	var debit, credit, after int64
	err := row.Scan(&e.ID, &e.TenantID, &e.InvoiceID, &e.StudentID, &e.ReferenceID,
		&e.EntryType, &debit, &credit, &after, &e.Currency, &e.Description, &e.CreatedAt)
	if err == nil {
		e.DebitAmount = MinorToMajor(debit)
		e.CreditAmount = MinorToMajor(credit)
		e.BalanceAfter = MinorToMajor(after)
	}
	return e, err
}

// ListLedgerEntries lists append-only ledger entries of the
// session tenant, most recent first.
func (s *Service) ListLedgerEntries(ctx context.Context, auth *identity.AuthContext, page, pageSize int, studentID, invoiceID, entryType string) (LedgerEntryListResponse, error) {
	tenant, err := requirePermission(auth, permLedgerRead)
	if err != nil {
		return LedgerEntryListResponse{}, err
	}
	where := "WHERE tenant_id = $1"
	args := []any{tenant}
	if studentID != "" {
		args = append(args, studentID)
		where += fmt.Sprintf(" AND student_id = $%d", len(args))
	}
	if invoiceID != "" {
		args = append(args, invoiceID)
		where += fmt.Sprintf(" AND invoice_id = $%d", len(args))
	}
	if entryType != "" {
		args = append(args, entryType)
		where += fmt.Sprintf(" AND entry_type = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_ledger_entries `+where, args...).Scan(&total); err != nil {
		return LedgerEntryListResponse{}, fmt.Errorf("finance: count ledger entries: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+ledgerColumns+` FROM finance_ledger_entries `+where+
			fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)),
		args...)
	if err != nil {
		return LedgerEntryListResponse{}, fmt.Errorf("finance: list ledger entries: %w", err)
	}
	defer rows.Close()
	out := LedgerEntryListResponse{Data: []LedgerEntry{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		e, err := scanLedgerEntry(rows)
		if err != nil {
			return LedgerEntryListResponse{}, fmt.Errorf("finance: scan ledger entry: %w", err)
		}
		out.Data = append(out.Data, e)
	}
	return out, rows.Err()
}

// GetLedgerEntry reads one ledger entry of the session tenant.
func (s *Service) GetLedgerEntry(ctx context.Context, auth *identity.AuthContext, ledgerEntryID string) (LedgerEntry, error) {
	tenant, err := requirePermission(auth, permLedgerRead)
	if err != nil {
		return LedgerEntry{}, err
	}
	if !validUUID(ledgerEntryID) {
		return LedgerEntry{}, errValidation("ledgerEntryId is not a valid UUID")
	}
	e, err := scanLedgerEntry(s.db.Pool().QueryRow(ctx,
		`SELECT `+ledgerColumns+` FROM finance_ledger_entries WHERE tenant_id = $1 AND id = $2`, tenant, ledgerEntryID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return LedgerEntry{}, errNotFound("Ledger entry")
		}
		return LedgerEntry{}, err
	}
	return e, nil
}

// ListBalances lists outstanding fee balances of the session
// tenant, derived from invoices at read time.
func (s *Service) ListBalances(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (OutstandingBalanceListResponse, error) {
	tenant, err := requirePermission(auth, permLedgerRead)
	if err != nil {
		return OutstandingBalanceListResponse{}, err
	}
	today := time.Now().UTC().Format("2006-01-02")
	rows, err := s.db.Pool().Query(ctx,
		`SELECT student_id::text, currency,
		 COALESCE(sum(outstanding_amount_minor),0),
		 COALESCE(sum(CASE WHEN due_date < $2::date THEN outstanding_amount_minor ELSE 0 END),0),
		 count(*), min(due_date)::text
		 FROM finance_invoices
		 WHERE tenant_id = $1 AND status NOT IN ('void','paid') AND outstanding_amount_minor > 0
		 GROUP BY student_id, currency ORDER BY student_id ASC`, tenant, today)
	if err != nil {
		return OutstandingBalanceListResponse{}, fmt.Errorf("finance: list balances: %w", err)
	}
	defer rows.Close()
	all := []OutstandingBalance{}
	now := time.Now().UTC()
	for rows.Next() {
		var b OutstandingBalance
		var totalMinor, overdueMinor int64
		if err := rows.Scan(&b.StudentID, &b.Currency, &totalMinor, &overdueMinor, &b.InvoiceCount, &b.OldestDueDate); err != nil {
			return OutstandingBalanceListResponse{}, fmt.Errorf("finance: scan balance: %w", err)
		}
		b.TotalOutstanding = MinorToMajor(totalMinor)
		b.OverdueAmount = MinorToMajor(overdueMinor)
		b.UpdatedAt = now
		all = append(all, b)
	}
	if err := rows.Err(); err != nil {
		return OutstandingBalanceListResponse{}, err
	}
	start := (page - 1) * pageSize
	if start > len(all) {
		start = len(all)
	}
	end := start + pageSize
	if end > len(all) {
		end = len(all)
	}
	return OutstandingBalanceListResponse{Data: all[start:end], Pagination: paginate(page, pageSize, len(all))}, nil
}

// GetBalance reads the outstanding fee balance for one student.
func (s *Service) GetBalance(ctx context.Context, auth *identity.AuthContext, studentID string) (OutstandingBalance, error) {
	tenant, err := requirePermission(auth, permLedgerRead)
	if err != nil {
		return OutstandingBalance{}, err
	}
	if !validUUID(studentID) {
		return OutstandingBalance{}, errValidation("studentId is not a valid UUID")
	}
	ok, err := studentExists(ctx, s.db.Pool(), tenant, studentID)
	if err != nil {
		return OutstandingBalance{}, err
	}
	if !ok {
		return OutstandingBalance{}, errNotFound("Student")
	}
	today := time.Now().UTC().Format("2006-01-02")
	var b OutstandingBalance
	var totalMinor, overdueMinor int64
	var count int
	var oldest *string
	var currency string
	err = s.db.Pool().QueryRow(ctx,
		`SELECT COALESCE(sum(outstanding_amount_minor),0),
		 COALESCE(sum(CASE WHEN due_date < $2::date THEN outstanding_amount_minor ELSE 0 END),0),
		 count(*), min(due_date)::text, COALESCE(max(currency),'INR')
		 FROM finance_invoices
		 WHERE tenant_id = $1 AND student_id = $3 AND status NOT IN ('void','paid') AND outstanding_amount_minor > 0`,
		tenant, today, studentID).Scan(&totalMinor, &overdueMinor, &count, &oldest, &currency)
	if err != nil {
		return OutstandingBalance{}, err
	}
	b.StudentID = studentID
	b.TotalOutstanding = MinorToMajor(totalMinor)
	b.OverdueAmount = MinorToMajor(overdueMinor)
	b.InvoiceCount = count
	b.OldestDueDate = oldest
	b.Currency = currency
	b.UpdatedAt = time.Now().UTC()
	return b, nil
}

// ListOverdue lists invoices past their due date and still
// unpaid, oldest due date first. Overdue is derived from invoice
// status and due date; the call also materialises the open
// overdue record and the finance.invoice.overdue event for each
// invoice newly past due, in one transaction.
func (s *Service) ListOverdue(ctx context.Context, auth *identity.AuthContext, page, pageSize int, studentID, correlationID string) (InvoiceListResponse, error) {
	tenant, err := requirePermission(auth, permLedgerRead)
	if err != nil {
		return InvoiceListResponse{}, err
	}
	if studentID != "" && !validUUID(studentID) {
		return InvoiceListResponse{}, errValidation("student_id must be a valid UUID")
	}
	today := time.Now().UTC().Format("2006-01-02")
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT `+invoiceColumns+` FROM finance_invoices
			 WHERE tenant_id = $1 AND due_date < $2::date AND outstanding_amount_minor > 0
			 AND status NOT IN ('void','paid') FOR UPDATE`, tenant, today)
		if err != nil {
			return err
		}
		var due []invoiceRow
		for rows.Next() {
			r, err := scanInvoiceRow(rows)
			if err != nil {
				rows.Close()
				return err
			}
			due = append(due, r)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		for _, r := range due {
			dueDate, _ := time.Parse("2006-01-02", r.DueDate)
			days := int(time.Now().UTC().Sub(dueDate).Hours() / 24)
			if days < 0 {
				days = 0
			}
			if _, err := tx.Exec(ctx,
				`INSERT INTO finance_overdue_records
				 (tenant_id, invoice_id, student_id, amount_minor, currency, due_date, days_overdue)
				 VALUES ($1, $2, $3, $4, $5, $6, $7)
				 ON CONFLICT (tenant_id, invoice_id) WHERE status = 'open' DO UPDATE
				 SET amount_minor = EXCLUDED.amount_minor, days_overdue = EXCLUDED.days_overdue,
				 updated_at = now()`,
				tenant, r.ID, r.StudentID, r.OutstandingMinor, r.Currency, r.DueDate, days); err != nil {
				return err
			}
			if r.Status != "overdue" {
				if _, err := tx.Exec(ctx,
					`UPDATE finance_invoices SET status = 'overdue', updated_at = now()
					 WHERE tenant_id = $1 AND id = $2`, tenant, r.ID); err != nil {
					return err
				}
				if err := appendEvent(ctx, s.outbox, tx, eventInvoiceOverdue, tenant, correlationID, map[string]any{
					"invoice_id": r.ID, "student_id": r.StudentID,
					"outstanding_amount": MinorToMajor(r.OutstandingMinor), "currency": r.Currency,
				}); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return InvoiceListResponse{}, err
	}
	where := "WHERE tenant_id = $1 AND due_date < $2::date AND outstanding_amount_minor > 0 AND status NOT IN ('void','paid')"
	args := []any{tenant, today}
	if studentID != "" {
		args = append(args, studentID)
		where += fmt.Sprintf(" AND student_id = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_invoices `+where, args...).Scan(&total); err != nil {
		return InvoiceListResponse{}, fmt.Errorf("finance: count overdue: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+invoiceColumns+` FROM finance_invoices `+where+
			fmt.Sprintf(" ORDER BY due_date ASC, id ASC LIMIT $%d OFFSET $%d", len(args)-1, len(args)),
		args...)
	if err != nil {
		return InvoiceListResponse{}, fmt.Errorf("finance: list overdue: %w", err)
	}
	defer rows.Close()
	out := InvoiceListResponse{Data: []Invoice{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		r, err := scanInvoiceRow(rows)
		if err != nil {
			return InvoiceListResponse{}, fmt.Errorf("finance: scan overdue invoice: %w", err)
		}
		lines, err := loadInvoiceLines(ctx, s.db.Pool(), tenant, r.ID)
		if err != nil {
			return InvoiceListResponse{}, err
		}
		out.Data = append(out.Data, invoiceToContract(r, lines))
	}
	return out, rows.Err()
}

// SendReminder records a fee reminder for one invoice through
// the notifications domain, using a notification template. The
// reminder row is the record; delivery itself is the
// notifications domain's job.
func (s *Service) SendReminder(ctx context.Context, auth *identity.AuthContext, invoiceID string, correlationID string) (FeeReminder, error) {
	tenant, err := requirePermission(auth, permReminderManage)
	if err != nil {
		return FeeReminder{}, err
	}
	if !validUUID(invoiceID) {
		return FeeReminder{}, errValidation("invoiceId is not a valid UUID")
	}
	var created FeeReminder
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var inv invoiceRow
		err := tx.QueryRow(ctx,
			`SELECT `+invoiceColumns+` FROM finance_invoices WHERE tenant_id = $1 AND id = $2`,
			tenant, invoiceID).Scan(&inv.ID, &inv.TenantID, &inv.StudentID, &inv.AcademicYearID, &inv.FeePlanID,
			&inv.InvoiceNumber, &inv.Status, &inv.TotalMinor, &inv.PaidMinor, &inv.OutstandingMinor,
			&inv.Currency, &inv.DueDate, &inv.IssuedAt, &inv.CreatedAt, &inv.UpdatedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Invoice")
			}
			return err
		}
		if inv.Status == "void" || inv.Status == "paid" {
			return errValidation("cannot remind on a void or paid invoice")
		}
		template := "fee_reminder"
		err = tx.QueryRow(ctx,
			`INSERT INTO finance_fee_reminders
			 (tenant_id, invoice_id, student_id, channel, template, status)
			 VALUES ($1, $2, $3, 'in_app', $4, 'queued')
			 RETURNING id::text, tenant_id::text, invoice_id::text, student_id::text,
			  channel, template, status, sent_at, created_at, updated_at`,
			tenant, invoiceID, inv.StudentID, template).Scan(
			&created.ID, &created.TenantID, &created.InvoiceID, &created.StudentID,
			&created.Channel, &created.Template, &created.Status, &created.SentAt,
			&created.CreatedAt, &created.UpdatedAt)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE finance_overdue_records SET last_reminded_at = now(), updated_at = now()
			 WHERE tenant_id = $1 AND invoice_id = $2 AND status = 'open'`,
			tenant, invoiceID); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return FeeReminder{}, err
	}
	return created, nil
}

// ListReminders lists fee reminders of the session tenant.
func (s *Service) ListReminders(ctx context.Context, auth *identity.AuthContext, page, pageSize int, invoiceID, status string) (FeeReminderListResponse, error) {
	tenant, err := requirePermission(auth, permLedgerRead)
	if err != nil {
		return FeeReminderListResponse{}, err
	}
	where := "WHERE tenant_id = $1"
	args := []any{tenant}
	if invoiceID != "" {
		args = append(args, invoiceID)
		where += fmt.Sprintf(" AND invoice_id = $%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_fee_reminders `+where, args...).Scan(&total); err != nil {
		return FeeReminderListResponse{}, fmt.Errorf("finance: count reminders: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT id::text, tenant_id::text, invoice_id::text, student_id::text,
		  channel, template, status, sent_at, created_at, updated_at
		 FROM finance_fee_reminders `+where+
			fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)),
		args...)
	if err != nil {
		return FeeReminderListResponse{}, fmt.Errorf("finance: list reminders: %w", err)
	}
	defer rows.Close()
	out := FeeReminderListResponse{Data: []FeeReminder{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		var r FeeReminder
		if err := rows.Scan(&r.ID, &r.TenantID, &r.InvoiceID, &r.StudentID, &r.Channel,
			&r.Template, &r.Status, &r.SentAt, &r.CreatedAt, &r.UpdatedAt); err != nil {
			return FeeReminderListResponse{}, fmt.Errorf("finance: scan reminder: %w", err)
		}
		out.Data = append(out.Data, r)
	}
	return out, rows.Err()
}

// GetReminder reads one fee reminder of the session tenant.
func (s *Service) GetReminder(ctx context.Context, auth *identity.AuthContext, reminderID string) (FeeReminder, error) {
	tenant, err := requirePermission(auth, permLedgerRead)
	if err != nil {
		return FeeReminder{}, err
	}
	if !validUUID(reminderID) {
		return FeeReminder{}, errValidation("reminderId is not a valid UUID")
	}
	var r FeeReminder
	err = s.db.Pool().QueryRow(ctx,
		`SELECT id::text, tenant_id::text, invoice_id::text, student_id::text,
		  channel, template, status, sent_at, created_at, updated_at
		 FROM finance_fee_reminders WHERE tenant_id = $1 AND id = $2`, tenant, reminderID).Scan(
		&r.ID, &r.TenantID, &r.InvoiceID, &r.StudentID, &r.Channel,
		&r.Template, &r.Status, &r.SentAt, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return FeeReminder{}, errNotFound("Fee reminder")
		}
		return FeeReminder{}, err
	}
	return r, nil
}

// GetReconciliation reads the reconciliation summary for the
// session tenant: what was invoiced, collected, refunded, and is
// still owed, plus gateway payments matching no recorded payment.
// With no external gateway feed, unmatched gateway payments are
// gateway-method payments recorded with no gateway reference.
func (s *Service) GetReconciliation(ctx context.Context, auth *identity.AuthContext, from, to *time.Time) (ReconciliationSummary, error) {
	tenant, err := requirePermission(auth, permLedgerRead)
	if err != nil {
		return ReconciliationSummary{}, err
	}
	var sum ReconciliationSummary
	sum.TenantID = tenant
	sum.AsOf = time.Now().UTC()
	sum.Currency = "INR"
	today := time.Now().UTC().Format("2006-01-02")
	// Invoices: args are tenant, today, then optional from/to.
	invArgs := []any{tenant, today}
	invWhere := "WHERE tenant_id = $1 AND status <> 'void'"
	if from != nil {
		invArgs = append(invArgs, *from)
		invWhere += fmt.Sprintf(" AND created_at >= $%d", len(invArgs))
	}
	if to != nil {
		invArgs = append(invArgs, *to)
		invWhere += fmt.Sprintf(" AND created_at <= $%d", len(invArgs))
	}
	var invoiced, outstanding, overdue int64
	var currency *string
	err = s.db.Pool().QueryRow(ctx,
		`SELECT COALESCE(sum(total_amount_minor),0), COALESCE(sum(outstanding_amount_minor),0),
		 COALESCE(sum(CASE WHEN due_date < $2::date THEN outstanding_amount_minor ELSE 0 END),0),
		 max(currency)
		 FROM finance_invoices `+invWhere, invArgs...).Scan(&invoiced, &outstanding, &overdue, &currency)
	if err != nil {
		return ReconciliationSummary{}, err
	}
	payArgs := []any{tenant}
	payWhere := "WHERE tenant_id = $1 AND status <> 'reversed'"
	if from != nil {
		payArgs = append(payArgs, *from)
		payWhere += fmt.Sprintf(" AND created_at >= $%d", len(payArgs))
	}
	if to != nil {
		payArgs = append(payArgs, *to)
		payWhere += fmt.Sprintf(" AND created_at <= $%d", len(payArgs))
	}
	var collected int64
	var unmatched int
	err = s.db.Pool().QueryRow(ctx,
		`SELECT COALESCE(sum(amount_minor),0),
		 COALESCE(sum(CASE WHEN method = 'gateway' AND gateway_reference IS NULL THEN 1 ELSE 0 END),0)
		 FROM finance_payments `+payWhere, payArgs...).Scan(&collected, &unmatched)
	if err != nil {
		return ReconciliationSummary{}, err
	}
	refArgs := []any{tenant}
	refWhere := "WHERE tenant_id = $1 AND status = 'approved'"
	if from != nil {
		refArgs = append(refArgs, *from)
		refWhere += fmt.Sprintf(" AND created_at >= $%d", len(refArgs))
	}
	if to != nil {
		refArgs = append(refArgs, *to)
		refWhere += fmt.Sprintf(" AND created_at <= $%d", len(refArgs))
	}
	var refunded int64
	err = s.db.Pool().QueryRow(ctx,
		`SELECT COALESCE(sum(amount_minor),0) FROM finance_refunds `+refWhere, refArgs...).Scan(&refunded)
	if err != nil {
		return ReconciliationSummary{}, err
	}
	if currency != nil && *currency != "" {
		sum.Currency = *currency
	}
	sum.TotalInvoiced = MinorToMajor(invoiced)
	sum.TotalCollected = MinorToMajor(collected)
	sum.TotalOutstanding = MinorToMajor(outstanding)
	sum.TotalOverdue = MinorToMajor(overdue)
	sum.TotalRefunded = MinorToMajor(refunded)
	sum.UnmatchedGatewayPayments = unmatched
	return sum, nil
}
