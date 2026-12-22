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

// ---- fee heads ----

var feeHeadCategories = map[string]bool{
	"tuition": true, "hostel": true, "transport": true,
	"examination": true, "library": true, "other": true,
}

const feeHeadColumns = `id::text, tenant_id::text, category, code, name, description, is_active, created_at, updated_at`

func scanFeeHead(row pgx.Row) (FeeHead, error) {
	var h FeeHead
	err := row.Scan(&h.ID, &h.TenantID, &h.Category, &h.Code, &h.Name, &h.Description, &h.IsActive, &h.CreatedAt, &h.UpdatedAt)
	return h, err
}

// CreateFeeHead creates a fee head inside the session tenant.
func (s *Service) CreateFeeHead(ctx context.Context, auth *identity.AuthContext, req FeeHeadCreateRequest) (FeeHead, error) {
	tenant, err := requirePermission(auth, permFeeConfigure)
	if err != nil {
		return FeeHead{}, err
	}
	if !feeHeadCategories[req.Category] {
		return FeeHead{}, errValidation("category is invalid")
	}
	if strings.TrimSpace(req.Code) == "" || len(req.Code) > 64 {
		return FeeHead{}, errValidation("code is required and at most 64 characters")
	}
	if strings.TrimSpace(req.Name) == "" || len(req.Name) > 128 {
		return FeeHead{}, errValidation("name is required and at most 128 characters")
	}
	if req.Description != nil && len(*req.Description) > 512 {
		return FeeHead{}, errValidation("description is at most 512 characters")
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	var created FeeHead
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`INSERT INTO finance_fee_heads (tenant_id, category, code, name, description, is_active)
			 VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+feeHeadColumns,
			tenant, req.Category, req.Code, req.Name, nullableString(req.Description), isActive).Scan(
			&created.ID, &created.TenantID, &created.Category, &created.Code, &created.Name,
			&created.Description, &created.IsActive, &created.CreatedAt, &created.UpdatedAt)
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("finance.conflict", "a fee head with this code already exists")
			}
			return err
		}
		return nil
	})
	if err != nil {
		return FeeHead{}, err
	}
	return created, nil
}

// ListFeeHeads lists fee heads of the session tenant.
func (s *Service) ListFeeHeads(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (FeeHeadListResponse, error) {
	tenant, err := requirePermission(auth, permFeeRead)
	if err != nil {
		return FeeHeadListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_fee_heads WHERE tenant_id = $1`, tenant).Scan(&total); err != nil {
		return FeeHeadListResponse{}, fmt.Errorf("finance: count fee heads: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+feeHeadColumns+` FROM finance_fee_heads WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, pageSize, (page-1)*pageSize)
	if err != nil {
		return FeeHeadListResponse{}, fmt.Errorf("finance: list fee heads: %w", err)
	}
	defer rows.Close()
	out := FeeHeadListResponse{Data: []FeeHead{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		h, err := scanFeeHead(rows)
		if err != nil {
			return FeeHeadListResponse{}, fmt.Errorf("finance: scan fee head: %w", err)
		}
		out.Data = append(out.Data, h)
	}
	return out, rows.Err()
}

// GetFeeHead reads one fee head of the session tenant.
func (s *Service) GetFeeHead(ctx context.Context, auth *identity.AuthContext, feeHeadID string) (FeeHead, error) {
	tenant, err := requirePermission(auth, permFeeRead)
	if err != nil {
		return FeeHead{}, err
	}
	if !validUUID(feeHeadID) {
		return FeeHead{}, errValidation("feeHeadId is not a valid UUID")
	}
	h, err := scanFeeHead(s.db.Pool().QueryRow(ctx,
		`SELECT `+feeHeadColumns+` FROM finance_fee_heads WHERE tenant_id = $1 AND id = $2`, tenant, feeHeadID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return FeeHead{}, errNotFound("Fee head")
		}
		return FeeHead{}, err
	}
	return h, nil
}

// UpdateFeeHead updates only the allowlisted fields of a fee head.
func (s *Service) UpdateFeeHead(ctx context.Context, auth *identity.AuthContext, feeHeadID string, req FeeHeadUpdateRequest) (FeeHead, error) {
	tenant, err := requirePermission(auth, permFeeConfigure)
	if err != nil {
		return FeeHead{}, err
	}
	if !validUUID(feeHeadID) {
		return FeeHead{}, errValidation("feeHeadId is not a valid UUID")
	}
	if req.Name != nil && (strings.TrimSpace(*req.Name) == "" || len(*req.Name) > 128) {
		return FeeHead{}, errValidation("name is at most 128 characters")
	}
	if req.Description != nil && len(*req.Description) > 512 {
		return FeeHead{}, errValidation("description is at most 512 characters")
	}
	var updated FeeHead
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx,
			`UPDATE finance_fee_heads SET
			 name = COALESCE($3, name), description = COALESCE($4, description),
			 is_active = COALESCE($5, is_active), updated_at = now()
			 WHERE tenant_id = $1 AND id = $2 RETURNING `+feeHeadColumns,
			tenant, feeHeadID, nullableString(req.Name), nullableString(req.Description), req.IsActive).Scan(
			&updated.ID, &updated.TenantID, &updated.Category, &updated.Code, &updated.Name,
			&updated.Description, &updated.IsActive, &updated.CreatedAt, &updated.UpdatedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Fee head")
			}
			return err
		}
		return nil
	})
	if err != nil {
		return FeeHead{}, err
	}
	return updated, nil
}

// ---- fee plans ----

const feePlanColumns = `id::text, tenant_id::text, fee_head_id::text, academic_year_id::text,
	name, amount_minor, currency, instalment_count, is_active, created_at, updated_at`

func scanFeePlan(row pgx.Row) (FeePlan, error) {
	var p FeePlan
	var minor int64
	err := row.Scan(&p.ID, &p.TenantID, &p.FeeHeadID, &p.AcademicYearID, &p.Name,
		&minor, &p.Currency, &p.InstalmentCount, &p.IsActive, &p.CreatedAt, &p.UpdatedAt)
	if err == nil {
		p.Amount = MinorToMajor(minor)
	}
	return p, err
}

// CreateFeePlan creates a fee plan inside the session tenant.
func (s *Service) CreateFeePlan(ctx context.Context, auth *identity.AuthContext, req FeePlanCreateRequest) (FeePlan, error) {
	tenant, err := requirePermission(auth, permFeeConfigure)
	if err != nil {
		return FeePlan{}, err
	}
	if !validUUID(req.FeeHeadID) || !validUUID(req.AcademicYearID) {
		return FeePlan{}, errValidation("fee_head_id and academic_year_id must be valid UUIDs")
	}
	if strings.TrimSpace(req.Name) == "" || len(req.Name) > 128 {
		return FeePlan{}, errValidation("name is required and at most 128 characters")
	}
	minor, err := MajorToMinor(req.Amount)
	if err != nil {
		return FeePlan{}, err
	}
	currency := normalizeCurrency(req.Currency)
	if !validCurrency(currency) {
		return FeePlan{}, errValidation("currency must be a 3-letter ISO 4217 code")
	}
	count := 1
	if req.InstalmentCount != nil {
		count = *req.InstalmentCount
	}
	if count < 1 {
		return FeePlan{}, errValidation("instalment_count must be at least 1")
	}
	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	var created FeePlan
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := existsRow(ctx, tx,
			`SELECT count(*) FROM finance_fee_heads WHERE tenant_id = $1 AND id = $2`, tenant, req.FeeHeadID)
		if err != nil {
			return err
		}
		if !ok {
			return errNotFound("Fee head")
		}
		ok, err = academicYearExists(ctx, tx, tenant, req.AcademicYearID)
		if err != nil {
			return err
		}
		if !ok {
			return errNotFound("Academic year")
		}
		err = tx.QueryRow(ctx,
			`INSERT INTO finance_fee_plans
			 (tenant_id, fee_head_id, academic_year_id, name, amount_minor, currency, instalment_count, is_active)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING `+feePlanColumns,
			tenant, req.FeeHeadID, req.AcademicYearID, req.Name, minor, currency, count, isActive).Scan(
			&created.ID, &created.TenantID, &created.FeeHeadID, &created.AcademicYearID, &created.Name,
			&minor, &created.Currency, &created.InstalmentCount, &created.IsActive, &created.CreatedAt, &created.UpdatedAt)
		if err != nil {
			return err
		}
		created.Amount = MinorToMajor(minor)
		return nil
	})
	if err != nil {
		return FeePlan{}, err
	}
	return created, nil
}

// ListFeePlans lists fee plans of the session tenant.
func (s *Service) ListFeePlans(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (FeePlanListResponse, error) {
	tenant, err := requirePermission(auth, permFeeRead)
	if err != nil {
		return FeePlanListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_fee_plans WHERE tenant_id = $1`, tenant).Scan(&total); err != nil {
		return FeePlanListResponse{}, fmt.Errorf("finance: count fee plans: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+feePlanColumns+` FROM finance_fee_plans WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, pageSize, (page-1)*pageSize)
	if err != nil {
		return FeePlanListResponse{}, fmt.Errorf("finance: list fee plans: %w", err)
	}
	defer rows.Close()
	out := FeePlanListResponse{Data: []FeePlan{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		p, err := scanFeePlan(rows)
		if err != nil {
			return FeePlanListResponse{}, fmt.Errorf("finance: scan fee plan: %w", err)
		}
		out.Data = append(out.Data, p)
	}
	return out, rows.Err()
}

// GetFeePlan reads one fee plan of the session tenant.
func (s *Service) GetFeePlan(ctx context.Context, auth *identity.AuthContext, feePlanID string) (FeePlan, error) {
	tenant, err := requirePermission(auth, permFeeRead)
	if err != nil {
		return FeePlan{}, err
	}
	if !validUUID(feePlanID) {
		return FeePlan{}, errValidation("feePlanId is not a valid UUID")
	}
	p, err := scanFeePlan(s.db.Pool().QueryRow(ctx,
		`SELECT `+feePlanColumns+` FROM finance_fee_plans WHERE tenant_id = $1 AND id = $2`, tenant, feePlanID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return FeePlan{}, errNotFound("Fee plan")
		}
		return FeePlan{}, err
	}
	return p, nil
}

// UpdateFeePlan updates only the allowlisted fields of a fee plan.
func (s *Service) UpdateFeePlan(ctx context.Context, auth *identity.AuthContext, feePlanID string, req FeePlanUpdateRequest) (FeePlan, error) {
	tenant, err := requirePermission(auth, permFeeConfigure)
	if err != nil {
		return FeePlan{}, err
	}
	if !validUUID(feePlanID) {
		return FeePlan{}, errValidation("feePlanId is not a valid UUID")
	}
	if req.Name != nil && (strings.TrimSpace(*req.Name) == "" || len(*req.Name) > 128) {
		return FeePlan{}, errValidation("name is at most 128 characters")
	}
	var minorPtr *int64
	if req.Amount != nil {
		minor, err := MajorToMinor(*req.Amount)
		if err != nil {
			return FeePlan{}, err
		}
		minorPtr = &minor
	}
	var updated FeePlan
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var minor int64
		err := tx.QueryRow(ctx,
			`UPDATE finance_fee_plans SET
			 name = COALESCE($3, name), amount_minor = COALESCE($4, amount_minor),
			 is_active = COALESCE($5, is_active), updated_at = now()
			 WHERE tenant_id = $1 AND id = $2 RETURNING `+feePlanColumns,
			tenant, feePlanID, nullableString(req.Name), minorPtr, req.IsActive).Scan(
			&updated.ID, &updated.TenantID, &updated.FeeHeadID, &updated.AcademicYearID, &updated.Name,
			&minor, &updated.Currency, &updated.InstalmentCount, &updated.IsActive, &updated.CreatedAt, &updated.UpdatedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Fee plan")
			}
			return err
		}
		updated.Amount = MinorToMajor(minor)
		return nil
	})
	if err != nil {
		return FeePlan{}, err
	}
	return updated, nil
}

// ---- fee schedules ----

const feeScheduleColumns = `id::text, tenant_id::text, fee_plan_id::text, name, amount_minor,
	currency, due_date::text, sequence, is_active, created_at, updated_at`

func scanFeeSchedule(row pgx.Row) (FeeSchedule, error) {
	var sc FeeSchedule
	var minor int64
	err := row.Scan(&sc.ID, &sc.TenantID, &sc.FeePlanID, &sc.Name, &minor,
		&sc.Currency, &sc.DueDate, &sc.Sequence, &sc.IsActive, &sc.CreatedAt, &sc.UpdatedAt)
	if err == nil {
		sc.Amount = MinorToMajor(minor)
	}
	return sc, err
}

// CreateFeeSchedule creates a fee schedule inside the session tenant.
func (s *Service) CreateFeeSchedule(ctx context.Context, auth *identity.AuthContext, req FeeScheduleCreateRequest) (FeeSchedule, error) {
	tenant, err := requirePermission(auth, permFeeConfigure)
	if err != nil {
		return FeeSchedule{}, err
	}
	if !validUUID(req.FeePlanID) {
		return FeeSchedule{}, errValidation("fee_plan_id must be a valid UUID")
	}
	if strings.TrimSpace(req.Name) == "" || len(req.Name) > 128 {
		return FeeSchedule{}, errValidation("name is required and at most 128 characters")
	}
	minor, err := MajorToMinor(req.Amount)
	if err != nil {
		return FeeSchedule{}, err
	}
	currency := normalizeCurrency(req.Currency)
	if !validCurrency(currency) {
		return FeeSchedule{}, errValidation("currency must be a 3-letter ISO 4217 code")
	}
	if !validDate(req.DueDate) {
		return FeeSchedule{}, errValidation("due_date must be a YYYY-MM-DD date")
	}
	sequence := 1
	if req.Sequence != nil {
		sequence = *req.Sequence
	}
	if sequence < 1 {
		return FeeSchedule{}, errValidation("sequence must be at least 1")
	}
	var created FeeSchedule
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		ok, err := existsRow(ctx, tx,
			`SELECT count(*) FROM finance_fee_plans WHERE tenant_id = $1 AND id = $2`, tenant, req.FeePlanID)
		if err != nil {
			return err
		}
		if !ok {
			return errNotFound("Fee plan")
		}
		err = tx.QueryRow(ctx,
			`INSERT INTO finance_fee_schedules
			 (tenant_id, fee_plan_id, name, amount_minor, currency, due_date, sequence)
			 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+feeScheduleColumns,
			tenant, req.FeePlanID, req.Name, minor, currency, req.DueDate, sequence).Scan(
			&created.ID, &created.TenantID, &created.FeePlanID, &created.Name, &minor,
			&created.Currency, &created.DueDate, &created.Sequence, &created.IsActive,
			&created.CreatedAt, &created.UpdatedAt)
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("finance.conflict", "a schedule with this sequence already exists for the fee plan")
			}
			return err
		}
		created.Amount = MinorToMajor(minor)
		return nil
	})
	if err != nil {
		return FeeSchedule{}, err
	}
	return created, nil
}

// ListFeeSchedules lists fee schedules of the session tenant.
func (s *Service) ListFeeSchedules(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (FeeScheduleListResponse, error) {
	tenant, err := requirePermission(auth, permFeeRead)
	if err != nil {
		return FeeScheduleListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_fee_schedules WHERE tenant_id = $1`, tenant).Scan(&total); err != nil {
		return FeeScheduleListResponse{}, fmt.Errorf("finance: count fee schedules: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+feeScheduleColumns+` FROM finance_fee_schedules WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, pageSize, (page-1)*pageSize)
	if err != nil {
		return FeeScheduleListResponse{}, fmt.Errorf("finance: list fee schedules: %w", err)
	}
	defer rows.Close()
	out := FeeScheduleListResponse{Data: []FeeSchedule{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		sc, err := scanFeeSchedule(rows)
		if err != nil {
			return FeeScheduleListResponse{}, fmt.Errorf("finance: scan fee schedule: %w", err)
		}
		out.Data = append(out.Data, sc)
	}
	return out, rows.Err()
}

// GetFeeSchedule reads one fee schedule of the session tenant.
func (s *Service) GetFeeSchedule(ctx context.Context, auth *identity.AuthContext, feeScheduleID string) (FeeSchedule, error) {
	tenant, err := requirePermission(auth, permFeeRead)
	if err != nil {
		return FeeSchedule{}, err
	}
	if !validUUID(feeScheduleID) {
		return FeeSchedule{}, errValidation("feeScheduleId is not a valid UUID")
	}
	sc, err := scanFeeSchedule(s.db.Pool().QueryRow(ctx,
		`SELECT `+feeScheduleColumns+` FROM finance_fee_schedules WHERE tenant_id = $1 AND id = $2`, tenant, feeScheduleID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return FeeSchedule{}, errNotFound("Fee schedule")
		}
		return FeeSchedule{}, err
	}
	return sc, nil
}

// UpdateFeeSchedule updates only the allowlisted fields of a fee schedule.
func (s *Service) UpdateFeeSchedule(ctx context.Context, auth *identity.AuthContext, feeScheduleID string, req FeeScheduleUpdateRequest) (FeeSchedule, error) {
	tenant, err := requirePermission(auth, permFeeConfigure)
	if err != nil {
		return FeeSchedule{}, err
	}
	if !validUUID(feeScheduleID) {
		return FeeSchedule{}, errValidation("feeScheduleId is not a valid UUID")
	}
	if req.Name != nil && (strings.TrimSpace(*req.Name) == "" || len(*req.Name) > 128) {
		return FeeSchedule{}, errValidation("name is at most 128 characters")
	}
	if req.DueDate != nil && !validDate(*req.DueDate) {
		return FeeSchedule{}, errValidation("due_date must be a YYYY-MM-DD date")
	}
	var minorPtr *int64
	if req.Amount != nil {
		minor, err := MajorToMinor(*req.Amount)
		if err != nil {
			return FeeSchedule{}, err
		}
		minorPtr = &minor
	}
	var updated FeeSchedule
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var minor int64
		err := tx.QueryRow(ctx,
			`UPDATE finance_fee_schedules SET
			 name = COALESCE($3, name), amount_minor = COALESCE($4, amount_minor),
			 due_date = COALESCE($5, due_date), is_active = COALESCE($6, is_active),
			 updated_at = now()
			 WHERE tenant_id = $1 AND id = $2 RETURNING `+feeScheduleColumns,
			tenant, feeScheduleID, nullableString(req.Name), minorPtr, nullableString(req.DueDate), req.IsActive).Scan(
			&updated.ID, &updated.TenantID, &updated.FeePlanID, &updated.Name, &minor,
			&updated.Currency, &updated.DueDate, &updated.Sequence, &updated.IsActive,
			&updated.CreatedAt, &updated.UpdatedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Fee schedule")
			}
			return err
		}
		updated.Amount = MinorToMajor(minor)
		return nil
	})
	if err != nil {
		return FeeSchedule{}, err
	}
	return updated, nil
}

// ---- invoices ----

var invoiceLineSourceTypes = map[string]bool{
	"fee_head": true, "fee_plan": true, "library_fine": true, "hostel_charge": true,
	"transport_charge": true, "examination_fee": true, "other": true,
}

// invoiceCreateFingerprint is the canonical replay comparison for
// an invoice create: the stored row plus its lines.
type invoiceCreateFingerprint struct {
	StudentID      string
	AcademicYearID *string
	FeePlanID      *string
	DueDate        string
	Lines          []InvoiceLine
}

// CreateInvoice creates an invoice on the single fee ledger. The
// Idempotency-Key header is required: a missing key is a 400, a
// replay with the same key and the same request returns the
// original invoice with replayed=true, and a replay with a
// different request is a 409. The invoice, its lines, its ledger
// entry and its outbox event commit in one transaction. A library
// fine line links the fine record back through finance_invoice_id;
// a hostel charge line carries source_type hostel_charge and the
// allocation id as source_id.
func (s *Service) CreateInvoice(ctx context.Context, auth *identity.AuthContext, req InvoiceCreateRequest, idempotencyKey, correlationID string) (Invoice, bool, error) {
	tenant, err := requirePermission(auth, permInvoiceManage)
	if err != nil {
		return Invoice{}, false, err
	}
	if strings.TrimSpace(idempotencyKey) == "" {
		return Invoice{}, false, errValidation("Idempotency-Key header is required")
	}
	if !validUUID(req.StudentID) {
		return Invoice{}, false, errValidation("student_id must be a valid UUID")
	}
	if !validDate(req.DueDate) {
		return Invoice{}, false, errValidation("due_date must be a YYYY-MM-DD date")
	}
	if req.AcademicYearID != nil && !validUUID(*req.AcademicYearID) {
		return Invoice{}, false, errValidation("academic_year_id must be a valid UUID")
	}
	if req.FeePlanID != nil && !validUUID(*req.FeePlanID) {
		return Invoice{}, false, errValidation("fee_plan_id must be a valid UUID")
	}
	// Validate and convert lines up front so no partial row lands.
	type lineMinor struct {
		amountMinor int64
		currency    string
		description string
		sourceType  string
		sourceID    *string
	}
	lines := make([]lineMinor, 0, len(req.Lines))
	var currency string
	for _, l := range req.Lines {
		if !invoiceLineSourceTypes[l.SourceType] {
			return Invoice{}, false, errValidation("line source_type is invalid")
		}
		if strings.TrimSpace(l.Description) == "" || len(l.Description) > 256 {
			return Invoice{}, false, errValidation("line description is required and at most 256 characters")
		}
		if l.SourceID != nil && !validUUID(*l.SourceID) {
			return Invoice{}, false, errValidation("line source_id must be a valid UUID")
		}
		minor, err := MajorToMinor(l.Amount)
		if err != nil {
			return Invoice{}, false, err
		}
		if minor <= 0 {
			return Invoice{}, false, errValidation("line amount must be positive")
		}
		cur := normalizeCurrency(l.Currency)
		if !validCurrency(cur) {
			return Invoice{}, false, errValidation("line currency must be a 3-letter ISO 4217 code")
		}
		if currency == "" {
			currency = cur
		} else if cur != currency {
			return Invoice{}, false, errValidation("all invoice lines must share one currency")
		}
		lines = append(lines, lineMinor{amountMinor: minor, currency: cur, description: l.Description, sourceType: l.SourceType, sourceID: l.SourceID})
	}
	var created Invoice
	var replayed bool
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		// Idempotency replay check first, inside the transaction.
		var existing invoiceRow
		err := tx.QueryRow(ctx,
			`SELECT `+invoiceColumns+` FROM finance_invoices WHERE tenant_id = $1 AND idempotency_key = $2`,
			tenant, idempotencyKey).Scan(&existing.ID, &existing.TenantID, &existing.StudentID,
			&existing.AcademicYearID, &existing.FeePlanID, &existing.InvoiceNumber, &existing.Status,
			&existing.TotalMinor, &existing.PaidMinor, &existing.OutstandingMinor, &existing.Currency,
			&existing.DueDate, &existing.IssuedAt, &existing.CreatedAt, &existing.UpdatedAt)
		if err == nil {
			storedLines, err := loadInvoiceLines(ctx, tx, tenant, existing.ID)
			if err != nil {
				return err
			}
			want := fingerprint(invoiceCreateFingerprint{StudentID: req.StudentID, AcademicYearID: req.AcademicYearID, FeePlanID: req.FeePlanID, DueDate: req.DueDate, Lines: req.Lines})
			got := fingerprint(invoiceCreateFingerprint{StudentID: existing.StudentID, AcademicYearID: existing.AcademicYearID, FeePlanID: existing.FeePlanID, DueDate: existing.DueDate, Lines: storedLines})
			if want != got {
				return errIdempotencyConflict()
			}
			created = invoiceToContract(existing, storedLines)
			replayed = true
			return nil
		}
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		ok, err := studentExists(ctx, tx, tenant, req.StudentID)
		if err != nil {
			return err
		}
		if !ok {
			return errNotFound("Student")
		}
		if req.AcademicYearID != nil {
			ok, err = academicYearExists(ctx, tx, tenant, *req.AcademicYearID)
			if err != nil {
				return err
			}
			if !ok {
				return errNotFound("Academic year")
			}
		}
		var planMinor int64
		var planCurrency, planName string
		if req.FeePlanID != nil {
			err := tx.QueryRow(ctx,
				`SELECT amount_minor, currency, name FROM finance_fee_plans WHERE tenant_id = $1 AND id = $2`,
				tenant, *req.FeePlanID).Scan(&planMinor, &planCurrency, &planName)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return errNotFound("Fee plan")
				}
				return err
			}
		}
		if len(lines) == 0 {
			if req.FeePlanID == nil {
				return errValidation("invoice needs at least one line or a fee plan")
			}
			lines = append(lines, lineMinor{amountMinor: planMinor, currency: planCurrency, description: planName, sourceType: "fee_plan", sourceID: req.FeePlanID})
			currency = planCurrency
		}
		if currency == "" {
			return errValidation("invoice currency could not be determined")
		}
		var total int64
		for _, l := range lines {
			total += l.amountMinor
		}
		if total <= 0 {
			return errValidation("invoice total must be positive")
		}
		number, err := nextNumber(ctx, tx, tenant, "finance_invoices", "invoice_number", "INV-")
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		var row invoiceRow
		err = tx.QueryRow(ctx,
			`INSERT INTO finance_invoices
			 (tenant_id, student_id, academic_year_id, fee_plan_id, invoice_number, status,
			  total_amount_minor, paid_amount_minor, outstanding_amount_minor, currency,
			  due_date, issued_at, idempotency_key)
			 VALUES ($1, $2, $3, $4, $5, 'issued', $6, 0, $6, $7, $8, $9, $10)
			 RETURNING `+invoiceColumns,
			tenant, req.StudentID, nullableUUID(req.AcademicYearID), nullableUUID(req.FeePlanID),
			number, total, currency, req.DueDate, now, idempotencyKey).Scan(
			&row.ID, &row.TenantID, &row.StudentID, &row.AcademicYearID, &row.FeePlanID,
			&row.InvoiceNumber, &row.Status, &row.TotalMinor, &row.PaidMinor, &row.OutstandingMinor,
			&row.Currency, &row.DueDate, &row.IssuedAt, &row.CreatedAt, &row.UpdatedAt)
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("finance.conflict", "an invoice with this number or idempotency key already exists")
			}
			return err
		}
		for _, l := range lines {
			if _, err := tx.Exec(ctx,
				`INSERT INTO finance_invoice_lines
				 (tenant_id, invoice_id, amount_minor, currency, description, source_type, source_id)
				 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				tenant, row.ID, l.amountMinor, l.currency, l.description, l.sourceType, nullableUUID(l.sourceID)); err != nil {
				return err
			}
			if l.sourceType == "library_fine" && l.sourceID != nil {
				if _, err := tx.Exec(ctx,
					`UPDATE library_fines SET finance_invoice_id = $3, updated_at = now()
					 WHERE tenant_id = $1 AND id = $2 AND finance_invoice_id IS NULL`,
					tenant, *l.sourceID, row.ID); err != nil {
					return err
				}
			}
		}
		if err := appendLedgerEntry(ctx, tx, tenant, &row.ID, &row.StudentID, &row.ID,
			"invoice_issued", total, 0, currency, "Invoice "+number+" issued"); err != nil {
			return err
		}
		if err := appendEvent(ctx, s.outbox, tx, eventInvoiceIssued, tenant, correlationID, map[string]any{
			"invoice_id": row.ID, "student_id": row.StudentID,
			"total_amount": MinorToMajor(total), "currency": currency, "due_date": req.DueDate,
		}); err != nil {
			return err
		}
		storedLines, err := loadInvoiceLines(ctx, tx, tenant, row.ID)
		if err != nil {
			return err
		}
		created = invoiceToContract(row, storedLines)
		return nil
	})
	if err != nil {
		return Invoice{}, false, err
	}
	return created, replayed, nil
}

// ListInvoices lists invoices of the session tenant.
func (s *Service) ListInvoices(ctx context.Context, auth *identity.AuthContext, page, pageSize int, studentID, status, academicYearID string) (InvoiceListResponse, error) {
	tenant, err := requirePermission(auth, permInvoiceRead)
	if err != nil {
		return InvoiceListResponse{}, err
	}
	if studentID != "" && !validUUID(studentID) {
		return InvoiceListResponse{}, errValidation("student_id must be a valid UUID")
	}
	if academicYearID != "" && !validUUID(academicYearID) {
		return InvoiceListResponse{}, errValidation("academic_year_id must be a valid UUID")
	}
	ids, narrowed, err := s.visibleStudentIDs(ctx, tenant, auth)
	if err != nil {
		return InvoiceListResponse{}, err
	}
	if narrowed && len(ids) == 0 {
		return InvoiceListResponse{Data: []Invoice{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	if narrowed && studentID != "" && !containsID(ids, studentID) {
		return InvoiceListResponse{Data: []Invoice{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	where := "WHERE tenant_id = $1"
	args := []any{tenant}
	if studentID != "" {
		args = append(args, studentID)
		where += fmt.Sprintf(" AND student_id = $%d", len(args))
	}
	if status != "" {
		// Filter on the derived status so "overdue" matches past-due
		// issued and partially paid invoices, as the list displays them.
		today := time.Now().UTC().Format("2006-01-02")
		args = append(args, status, today)
		where += fmt.Sprintf(" AND (CASE WHEN status IN ('issued','partially_paid') AND outstanding_amount_minor > 0"+
			" AND due_date < $%d::date THEN 'overdue' ELSE status END) = $%d", len(args), len(args)-1)
	}
	if academicYearID != "" {
		args = append(args, academicYearID)
		where += fmt.Sprintf(" AND academic_year_id = $%d", len(args))
	}
	if narrowed {
		args = append(args, ids)
		where += fmt.Sprintf(" AND student_id = ANY($%d)", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_invoices `+where, args...).Scan(&total); err != nil {
		return InvoiceListResponse{}, fmt.Errorf("finance: count invoices: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+invoiceColumns+` FROM finance_invoices `+where+
			fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args)),
		args...)
	if err != nil {
		return InvoiceListResponse{}, fmt.Errorf("finance: list invoices: %w", err)
	}
	defer rows.Close()
	out := InvoiceListResponse{Data: []Invoice{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		r, err := scanInvoiceRow(rows)
		if err != nil {
			return InvoiceListResponse{}, fmt.Errorf("finance: scan invoice: %w", err)
		}
		lines, err := loadInvoiceLines(ctx, s.db.Pool(), tenant, r.ID)
		if err != nil {
			return InvoiceListResponse{}, err
		}
		out.Data = append(out.Data, invoiceToContract(r, lines))
	}
	return out, rows.Err()
}

// GetInvoice reads one invoice of the session tenant, with its lines.
// An own-scope caller (parent/student) asking for another family's
// invoice gets 404, never the invoice.
func (s *Service) GetInvoice(ctx context.Context, auth *identity.AuthContext, invoiceID string) (Invoice, error) {
	tenant, err := requirePermission(auth, permInvoiceRead)
	if err != nil {
		return Invoice{}, err
	}
	if !validUUID(invoiceID) {
		return Invoice{}, errValidation("invoiceId is not a valid UUID")
	}
	r, err := scanInvoiceRow(s.db.Pool().QueryRow(ctx,
		`SELECT `+invoiceColumns+` FROM finance_invoices WHERE tenant_id = $1 AND id = $2`, tenant, invoiceID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Invoice{}, errNotFound("Invoice")
		}
		return Invoice{}, err
	}
	visible, err := s.studentVisible(ctx, tenant, auth, r.StudentID)
	if err != nil {
		return Invoice{}, err
	}
	if !visible {
		return Invoice{}, errNotFound("Invoice")
	}
	lines, err := loadInvoiceLines(ctx, s.db.Pool(), tenant, r.ID)
	if err != nil {
		return Invoice{}, err
	}
	return invoiceToContract(r, lines), nil
}

// VoidInvoice voids an invoice. A paid invoice cannot be voided;
// refund it instead. A voided invoice keeps its lines and ledger
// history; there is no event schema for a void, so no outbox row
// is written.
func (s *Service) VoidInvoice(ctx context.Context, auth *identity.AuthContext, invoiceID string, req InvoiceVoidRequest) (Invoice, error) {
	tenant, err := requirePermission(auth, permInvoiceManage)
	if err != nil {
		return Invoice{}, err
	}
	if !validUUID(invoiceID) {
		return Invoice{}, errValidation("invoiceId is not a valid UUID")
	}
	if strings.TrimSpace(req.Reason) == "" {
		return Invoice{}, errValidation("reason is required")
	}
	var updated Invoice
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var r invoiceRow
		err := tx.QueryRow(ctx,
			`SELECT `+invoiceColumns+` FROM finance_invoices WHERE tenant_id = $1 AND id = $2 FOR UPDATE`,
			tenant, invoiceID).Scan(&r.ID, &r.TenantID, &r.StudentID, &r.AcademicYearID, &r.FeePlanID,
			&r.InvoiceNumber, &r.Status, &r.TotalMinor, &r.PaidMinor, &r.OutstandingMinor,
			&r.Currency, &r.DueDate, &r.IssuedAt, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Invoice")
			}
			return err
		}
		if r.Status == "paid" || r.PaidMinor > 0 {
			return errConflict("finance.invoice_already_paid", "This invoice is already paid; refund it instead.")
		}
		if r.Status == "void" {
			return errConflict("finance.invoice_already_void", "This invoice is already void.")
		}
		_, err = tx.Exec(ctx,
			`UPDATE finance_invoices SET status = 'void', outstanding_amount_minor = 0, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2`, tenant, invoiceID)
		if err != nil {
			return err
		}
		r.Status = "void"
		r.OutstandingMinor = 0
		lines, err := loadInvoiceLines(ctx, tx, tenant, r.ID)
		if err != nil {
			return err
		}
		updated = invoiceToContract(r, lines)
		return nil
	})
	if err != nil {
		return Invoice{}, err
	}
	return updated, nil
}

// ---- instalments ----

const instalmentColumns = `id::text, tenant_id::text, invoice_id::text, student_id::text,
	amount_minor, currency, due_date::text, sequence, status, paid_at, created_at, updated_at`

func scanInstalment(row pgx.Row) (Instalment, error) {
	var in Instalment
	var minor int64
	err := row.Scan(&in.ID, &in.TenantID, &in.InvoiceID, &in.StudentID, &minor,
		&in.Currency, &in.DueDate, &in.Sequence, &in.Status, &in.PaidAt, &in.CreatedAt, &in.UpdatedAt)
	if err == nil {
		in.Amount = MinorToMajor(minor)
	}
	return in, err
}

// CreateInstalment splits one invoice into an instalment.
// Instalments are created in sequence order and their amounts
// must sum to the invoice total; exceeding the total is a 400.
func (s *Service) CreateInstalment(ctx context.Context, auth *identity.AuthContext, invoiceID string, req InstalmentCreateRequest) (Instalment, error) {
	tenant, err := requirePermission(auth, permInvoiceManage)
	if err != nil {
		return Instalment{}, err
	}
	if !validUUID(invoiceID) {
		return Instalment{}, errValidation("invoiceId is not a valid UUID")
	}
	minor, err := MajorToMinor(req.Amount)
	if err != nil {
		return Instalment{}, err
	}
	if minor <= 0 {
		return Instalment{}, errValidation("amount must be positive")
	}
	currency := normalizeCurrency(req.Currency)
	if !validCurrency(currency) {
		return Instalment{}, errValidation("currency must be a 3-letter ISO 4217 code")
	}
	if !validDate(req.DueDate) {
		return Instalment{}, errValidation("due_date must be a YYYY-MM-DD date")
	}
	if req.Sequence < 1 {
		return Instalment{}, errValidation("sequence must be at least 1")
	}
	var created Instalment
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var inv invoiceRow
		err := tx.QueryRow(ctx,
			`SELECT `+invoiceColumns+` FROM finance_invoices WHERE tenant_id = $1 AND id = $2 FOR UPDATE`,
			tenant, invoiceID).Scan(&inv.ID, &inv.TenantID, &inv.StudentID, &inv.AcademicYearID, &inv.FeePlanID,
			&inv.InvoiceNumber, &inv.Status, &inv.TotalMinor, &inv.PaidMinor, &inv.OutstandingMinor,
			&inv.Currency, &inv.DueDate, &inv.IssuedAt, &inv.CreatedAt, &inv.UpdatedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Invoice")
			}
			return err
		}
		if inv.Status == "void" {
			return errValidation("cannot add an instalment to a void invoice")
		}
		if currency != inv.Currency {
			return errValidation("instalment currency must match the invoice currency")
		}
		var existing int64
		if err := tx.QueryRow(ctx,
			`SELECT COALESCE(sum(amount_minor),0) FROM finance_instalments WHERE tenant_id = $1 AND invoice_id = $2`,
			tenant, invoiceID).Scan(&existing); err != nil {
			return err
		}
		if existing+minor > inv.TotalMinor {
			return errValidation("instalment amounts must sum to the invoice total")
		}
		err = tx.QueryRow(ctx,
			`INSERT INTO finance_instalments
			 (tenant_id, invoice_id, student_id, amount_minor, currency, due_date, sequence)
			 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING `+instalmentColumns,
			tenant, invoiceID, inv.StudentID, minor, currency, req.DueDate, req.Sequence).Scan(
			&created.ID, &created.TenantID, &created.InvoiceID, &created.StudentID, &minor,
			&created.Currency, &created.DueDate, &created.Sequence, &created.Status,
			&created.PaidAt, &created.CreatedAt, &created.UpdatedAt)
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("finance.conflict", "an instalment with this sequence already exists for the invoice")
			}
			return err
		}
		created.Amount = MinorToMajor(minor)
		return nil
	})
	if err != nil {
		return Instalment{}, err
	}
	return created, nil
}

// ListInstalments lists the instalments of one invoice, in
// sequence order. An own-scope caller (parent/student) asking
// for another family's invoice gets 404, never the instalments.
func (s *Service) ListInstalments(ctx context.Context, auth *identity.AuthContext, invoiceID string, page, pageSize int) (InstalmentListResponse, error) {
	tenant, err := requirePermission(auth, permInvoiceRead)
	if err != nil {
		return InstalmentListResponse{}, err
	}
	if !validUUID(invoiceID) {
		return InstalmentListResponse{}, errValidation("invoiceId is not a valid UUID")
	}
	var invStudentID string
	err = s.db.Pool().QueryRow(ctx,
		`SELECT student_id::text FROM finance_invoices WHERE tenant_id = $1 AND id = $2`, tenant, invoiceID).Scan(&invStudentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return InstalmentListResponse{}, errNotFound("Invoice")
		}
		return InstalmentListResponse{}, err
	}
	visible, err := s.studentVisible(ctx, tenant, auth, invStudentID)
	if err != nil {
		return InstalmentListResponse{}, err
	}
	if !visible {
		return InstalmentListResponse{}, errNotFound("Invoice")
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM finance_instalments WHERE tenant_id = $1 AND invoice_id = $2`, tenant, invoiceID).Scan(&total); err != nil {
		return InstalmentListResponse{}, fmt.Errorf("finance: count instalments: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+instalmentColumns+` FROM finance_instalments WHERE tenant_id = $1 AND invoice_id = $2
		 ORDER BY sequence ASC LIMIT $3 OFFSET $4`,
		tenant, invoiceID, pageSize, (page-1)*pageSize)
	if err != nil {
		return InstalmentListResponse{}, fmt.Errorf("finance: list instalments: %w", err)
	}
	defer rows.Close()
	out := InstalmentListResponse{Data: []Instalment{}, Pagination: paginate(page, pageSize, total)}
	for rows.Next() {
		in, err := scanInstalment(rows)
		if err != nil {
			return InstalmentListResponse{}, fmt.Errorf("finance: scan instalment: %w", err)
		}
		out.Data = append(out.Data, in)
	}
	return out, rows.Err()
}

// GetInstalment reads one instalment of the session tenant.
func (s *Service) GetInstalment(ctx context.Context, auth *identity.AuthContext, instalmentID string) (Instalment, error) {
	tenant, err := requirePermission(auth, permInvoiceRead)
	if err != nil {
		return Instalment{}, err
	}
	if !validUUID(instalmentID) {
		return Instalment{}, errValidation("instalmentId is not a valid UUID")
	}
	in, err := scanInstalment(s.db.Pool().QueryRow(ctx,
		`SELECT `+instalmentColumns+` FROM finance_instalments WHERE tenant_id = $1 AND id = $2`, tenant, instalmentID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Instalment{}, errNotFound("Instalment")
		}
		return Instalment{}, err
	}
	visible, err := s.studentVisible(ctx, tenant, auth, in.StudentID)
	if err != nil {
		return Instalment{}, err
	}
	if !visible {
		return Instalment{}, errNotFound("Instalment")
	}
	return in, nil
}
