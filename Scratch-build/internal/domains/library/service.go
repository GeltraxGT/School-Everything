// Service is the library domain's business logic. Handlers do
// HTTP plumbing only; every rule lives here and is tested through
// the service and through HTTP. Tenant resolution comes from the
// authenticated session, never from a request field (ADR-011):
// every method takes the identity AuthContext and derives the
// tenant from its active membership. Permissions resolve from the
// membership stored server-side.
//
// Persist-then-deliver (ADR-006): every loan issue, return,
// overdue marking, fine, and reservation creation writes its
// outbox record in the same transaction as the business change,
// through TenantTxWithSetting. Catalogue and copy CRUD have no
// event schema in api/events, so they write no event; the five
// library event schemas are item.issued, item.returned,
// item.overdue, fine.recorded, and reservation.created.
//
// One active loan per copy is enforced by the partial unique
// index in migration 0013 and by a copy-status pre-check, which
// turns the conflict into 409 before the insert. One active
// reservation per student per item is enforced the same way.
package library

import (
	"context"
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

// Permissions enforced here, per the OpenAPI contract.
const (
	permCatalogueRead     = "library.catalogue.read"
	permCatalogueManage   = "library.catalogue.manage"
	permCirculationRead   = "library.circulation.read"
	permCirculationManage = "library.circulation.manage"
	permFineRead          = "library.fine.read"
)

// DefaultLoanDays is the loan period used when fulfilling a
// reservation, whose contract request carries no due date.
const DefaultLoanDays = 14

// Service owns library persistence and rules.
type Service struct {
	db     *database.DB
	outbox *database.PostgresOutbox
	auth   *identity.Service
}

// NewService returns a Service bound to db. db must already have
// migrations applied.
func NewService(db *database.DB, auth *identity.Service) *Service {
	return &Service{db: db, outbox: database.NewPostgresOutbox(db), auth: auth}
}

// Auth exposes the identity service the handlers authenticate with.
func (s *Service) Auth() *identity.Service { return s.auth }

func errLib(code string, status int, message string) error {
	return apperrors.New("library", code, status, message)
}

func errForbidden(permission string) error {
	return apperrors.New("identity", "identity.forbidden", 403, "Permission "+permission+" is required.")
}

func errNotFound(what string) error {
	return errLib("library.not_found", 404, what+" was not found.")
}

func errValidation(message string) error {
	return errLib("library.validation_failed", 400, message)
}

func errConflict(code, message string) error {
	return errLib(code, 409, message)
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

func nullableString(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func nullableInt(n *int) any {
	if n == nil {
		return nil
	}
	return *n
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

// paginate builds PaginationMeta: page and page_size as requested
// (page_size already clamped to 1..100 by the handler), total_pages
// rounding up.
func paginate(page, pageSize, total int) identity.PaginationMeta {
	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return identity.PaginationMeta{Page: page, PageSize: pageSize, TotalItems: total, TotalPages: totalPages}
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

// isUniqueViolation reports whether err is a PostgreSQL unique
// violation (SQLSTATE 23505).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return false
}

// ---- shared query helpers ----

func validCategory(c string) bool {
	switch c {
	case CategoryTextbook, CategoryReference, CategoryFiction, CategoryNonFiction,
		CategoryJournal, CategoryMagazine, CategoryDigital, CategoryOther:
		return true
	}
	return false
}

func validCopyCondition(c string) bool {
	switch c {
	case "new", "good", "fair", "poor", "damaged":
		return true
	}
	return false
}

func validCopyStatus(s string) bool {
	switch s {
	case "available", "on_loan", "reserved", "maintenance", "lost":
		return true
	}
	return false
}

func validFineReason(r string) bool {
	switch r {
	case "overdue", "damaged", "lost":
		return true
	}
	return false
}

// existsInTenant reports whether a row with id exists in table
// for this tenant. A missing or cross-tenant id reads as absent,
// so callers answer 404 either way.
func existsInTenant(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, table, tenant, id string) (bool, error) {
	var found int
	err := q.QueryRow(ctx,
		`SELECT count(*) FROM `+table+` WHERE tenant_id = $1 AND id = $2`,
		tenant, id).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("library: check %s: %w", table, err)
	}
	return found > 0, nil
}

const catalogueColumns = `id::text, tenant_id::text, title, author, isbn,
	publisher, language, published_year, category, total_copies,
	available_copies, status, created_at, updated_at`

func scanCatalogue(row pgx.Row) (CatalogueItem, error) {
	var it CatalogueItem
	err := row.Scan(&it.ID, &it.TenantID, &it.Title, &it.Author, &it.ISBN,
		&it.Publisher, &it.Language, &it.PublishedYear, &it.Category,
		&it.TotalCopies, &it.AvailableCopies, &it.Status, &it.CreatedAt, &it.UpdatedAt)
	return it, err
}

const copyColumns = `id::text, tenant_id::text, catalogue_item_id::text,
	barcode, condition, location, status, created_at, updated_at`

func scanCopy(row pgx.Row) (Copy, error) {
	var c Copy
	err := row.Scan(&c.ID, &c.TenantID, &c.CatalogueItemID, &c.Barcode,
		&c.Condition, &c.Location, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

const loanColumns = `id::text, tenant_id::text, copy_id::text,
	student_id::text, issued_at, due_at, returned_at, status,
	renewed_count, created_at, updated_at`

func scanLoan(row pgx.Row) (Loan, error) {
	var l Loan
	err := row.Scan(&l.ID, &l.TenantID, &l.CopyID, &l.StudentID,
		&l.IssuedAt, &l.DueAt, &l.ReturnedAt, &l.Status,
		&l.RenewedCount, &l.CreatedAt, &l.UpdatedAt)
	return l, err
}

const reservationColumns = `id::text, tenant_id::text,
	catalogue_item_id::text, student_id::text, status, queue_position,
	expires_at, created_at, updated_at`

func scanReservation(row pgx.Row) (Reservation, error) {
	var r Reservation
	err := row.Scan(&r.ID, &r.TenantID, &r.CatalogueItemID, &r.StudentID,
		&r.Status, &r.QueuePosition, &r.ExpiresAt, &r.CreatedAt, &r.UpdatedAt)
	return r, err
}

const fineColumns = `id::text, tenant_id::text, student_id::text,
	loan_id::text, amount, currency, reason, status, finance_category,
	finance_invoice_id::text, created_at, updated_at`

func scanFine(row pgx.Row) (Fine, error) {
	var f Fine
	err := row.Scan(&f.ID, &f.TenantID, &f.StudentID, &f.LoanID,
		&f.Amount, &f.Currency, &f.Reason, &f.Status, &f.FinanceCategory,
		&f.FinanceInvoiceID, &f.CreatedAt, &f.UpdatedAt)
	return f, err
}

// countPage runs a count query and returns the total plus the
// LIMIT/OFFSET window for page and pageSize.
func countTotal(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, sql string, args ...any) (int, error) {
	var total int
	if err := q.QueryRow(ctx, sql, args...).Scan(&total); err != nil {
		return 0, err
	}
	return total, nil
}

func listOffset(page, pageSize int) (limit, offset int) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	return pageSize, (page - 1) * pageSize
}

// ---- catalogue ----

// CreateCatalogueItem creates a catalogue entry with zero copies.
// Copies arrive through CreateCopy, which maintains the counts.
func (s *Service) CreateCatalogueItem(ctx context.Context, auth *identity.AuthContext, req CatalogueItemCreateRequest, correlationID string) (*CatalogueItem, error) {
	tenant, err := requirePermission(auth, permCatalogueManage)
	if err != nil {
		return nil, err
	}
	_ = correlationID
	if strings.TrimSpace(req.Title) == "" {
		return nil, errValidation("title is required")
	}
	if len(req.Title) > 256 {
		return nil, errValidation("title is at most 256 characters")
	}
	if strings.TrimSpace(req.Author) == "" {
		return nil, errValidation("author is required")
	}
	if len(req.Author) > 128 {
		return nil, errValidation("author is at most 128 characters")
	}
	if !validCategory(req.Category) {
		return nil, errValidation("category is invalid")
	}
	if req.ISBN != "" && len(req.ISBN) > 32 {
		return nil, errValidation("isbn is at most 32 characters")
	}
	if req.Publisher != "" && len(req.Publisher) > 128 {
		return nil, errValidation("publisher is at most 128 characters")
	}
	if req.Language != "" && len(req.Language) > 64 {
		return nil, errValidation("language is at most 64 characters")
	}
	var item CatalogueItem
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanCatalogue(tx.QueryRow(ctx,
			`INSERT INTO library_catalogue_items
				(tenant_id, title, author, isbn, publisher, language, published_year, category, total_copies, available_copies)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 0, 0)
			 RETURNING `+catalogueColumns,
			tenant, strings.TrimSpace(req.Title), strings.TrimSpace(req.Author),
			nullableString(strPtr(req.ISBN)), nullableString(strPtr(req.Publisher)),
			nullableString(strPtr(req.Language)), nullableInt(req.PublishedYear), req.Category))
		if err != nil {
			return fmt.Errorf("library: create catalogue item: %w", err)
		}
		item = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func strPtr(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	v := strings.TrimSpace(s)
	return &v
}

// ListCatalogueItems lists catalogue entries, newest first. q
// searches title, author, and ISBN; category and status filter.
func (s *Service) ListCatalogueItems(ctx context.Context, auth *identity.AuthContext, q, category, status string, page, pageSize int) (CatalogueItemListResponse, error) {
	tenant, err := requirePermission(auth, permCatalogueRead)
	if err != nil {
		return CatalogueItemListResponse{}, err
	}
	if category != "" && !validCategory(category) {
		return CatalogueItemListResponse{}, errValidation("category is invalid")
	}
	if status != "" && status != "active" && status != "archived" {
		return CatalogueItemListResponse{}, errValidation("status is invalid")
	}
	where := "tenant_id = $1"
	args := []any{tenant}
	if strings.TrimSpace(q) != "" {
		args = append(args, "%"+strings.TrimSpace(q)+"%")
		where += fmt.Sprintf(" AND (title ILIKE $%d OR author ILIKE $%d OR isbn ILIKE $%d)", len(args), len(args), len(args))
	}
	if category != "" {
		args = append(args, category)
		where += fmt.Sprintf(" AND category = $%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM library_catalogue_items WHERE `+where, args...)
	if err != nil {
		return CatalogueItemListResponse{}, fmt.Errorf("library: count catalogue items: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+catalogueColumns+` FROM library_catalogue_items WHERE `+where+`
		 ORDER BY created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2),
		append(append([]any{}, args...), limit, offset)...)
	if err != nil {
		return CatalogueItemListResponse{}, fmt.Errorf("library: list catalogue items: %w", err)
	}
	defer rows.Close()
	items := []CatalogueItem{}
	for rows.Next() {
		it, err := scanCatalogue(rows)
		if err != nil {
			return CatalogueItemListResponse{}, fmt.Errorf("library: scan catalogue item: %w", err)
		}
		items = append(items, it)
	}
	if err := rows.Err(); err != nil {
		return CatalogueItemListResponse{}, fmt.Errorf("library: list catalogue items: %w", err)
	}
	return CatalogueItemListResponse{Data: items, Pagination: paginate(page, pageSize, total)}, nil
}

// GetCatalogueItem returns one catalogue entry, or 404 when it
// belongs to another tenant.
func (s *Service) GetCatalogueItem(ctx context.Context, auth *identity.AuthContext, id string) (*CatalogueItem, error) {
	tenant, err := requirePermission(auth, permCatalogueRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("catalogue item")
	}
	it, err := scanCatalogue(s.db.Pool().QueryRow(ctx,
		`SELECT `+catalogueColumns+` FROM library_catalogue_items WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("catalogue item")
		}
		return nil, fmt.Errorf("library: get catalogue item: %w", err)
	}
	return &it, nil
}

// UpdateCatalogueItem patches a catalogue entry. Counts are
// owned by copies and loans, never by this endpoint.
func (s *Service) UpdateCatalogueItem(ctx context.Context, auth *identity.AuthContext, id string, req CatalogueItemUpdateRequest) (*CatalogueItem, error) {
	tenant, err := requirePermission(auth, permCatalogueManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("catalogue item")
	}
	if req.Category != nil && !validCategory(*req.Category) {
		return nil, errValidation("category is invalid")
	}
	if req.Status != nil && *req.Status != "active" && *req.Status != "archived" {
		return nil, errValidation("status is invalid")
	}
	if req.Author != nil && strings.TrimSpace(*req.Author) == "" {
		return nil, errValidation("author must not be empty")
	}
	var item CatalogueItem
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanCatalogue(tx.QueryRow(ctx,
			`UPDATE library_catalogue_items SET
				author = COALESCE($3, author),
				category = COALESCE($4, category),
				language = COALESCE($5, language),
				published_year = COALESCE($6, published_year),
				publisher = COALESCE($7, publisher),
				status = COALESCE($8, status),
				updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+catalogueColumns,
			tenant, id, nullableString(req.Author), nullableString(req.Category),
			nullableString(req.Language), nullableInt(req.PublishedYear),
			nullableString(req.Publisher), nullableString(req.Status)))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("catalogue item")
			}
			return fmt.Errorf("library: update catalogue item: %w", err)
		}
		item = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// ---- copies ----

// CreateCopy creates a copy and raises the item's total and
// available counts by one: a new copy starts available.
func (s *Service) CreateCopy(ctx context.Context, auth *identity.AuthContext, req CopyCreateRequest, correlationID string) (*Copy, error) {
	tenant, err := requirePermission(auth, permCatalogueManage)
	if err != nil {
		return nil, err
	}
	_ = correlationID
	if !validUUID(req.CatalogueItemID) {
		return nil, errNotFound("catalogue item")
	}
	if strings.TrimSpace(req.Barcode) == "" {
		return nil, errValidation("barcode is required")
	}
	if len(req.Barcode) > 64 {
		return nil, errValidation("barcode is at most 64 characters")
	}
	condition := "good"
	if req.Condition != nil {
		if !validCopyCondition(*req.Condition) {
			return nil, errValidation("condition is invalid")
		}
		condition = *req.Condition
	}
	if req.Location != nil && len(*req.Location) > 128 {
		return nil, errValidation("location is at most 128 characters")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "library_catalogue_items", tenant, req.CatalogueItemID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound("catalogue item")
	}
	var cp Copy
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanCopy(tx.QueryRow(ctx,
			`INSERT INTO library_copies
				(tenant_id, catalogue_item_id, barcode, condition, location)
			 VALUES ($1, $2, $3, $4, $5)
			 RETURNING `+copyColumns,
			tenant, req.CatalogueItemID, strings.TrimSpace(req.Barcode), condition, nullableString(req.Location)))
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("library.copy_exists", "A copy with this barcode already exists.")
			}
			return fmt.Errorf("library: create copy: %w", err)
		}
		cp = row
		if _, err := tx.Exec(ctx,
			`UPDATE library_catalogue_items
			 SET total_copies = total_copies + 1, available_copies = available_copies + 1, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2`,
			tenant, req.CatalogueItemID); err != nil {
			return fmt.Errorf("library: raise copy counts: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &cp, nil
}

// ListCopies lists copies, newest first, optionally for one item.
func (s *Service) ListCopies(ctx context.Context, auth *identity.AuthContext, catalogueItemID string, page, pageSize int) (CopyListResponse, error) {
	tenant, err := requirePermission(auth, permCatalogueRead)
	if err != nil {
		return CopyListResponse{}, err
	}
	where := "tenant_id = $1"
	args := []any{tenant}
	if catalogueItemID != "" {
		if !validUUID(catalogueItemID) {
			return CopyListResponse{}, errNotFound("catalogue item")
		}
		args = append(args, catalogueItemID)
		where += " AND catalogue_item_id = $2"
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM library_copies WHERE `+where, args...)
	if err != nil {
		return CopyListResponse{}, fmt.Errorf("library: count copies: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+copyColumns+` FROM library_copies WHERE `+where+`
		 ORDER BY created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2),
		append(append([]any{}, args...), limit, offset)...)
	if err != nil {
		return CopyListResponse{}, fmt.Errorf("library: list copies: %w", err)
	}
	defer rows.Close()
	copies := []Copy{}
	for rows.Next() {
		cp, err := scanCopy(rows)
		if err != nil {
			return CopyListResponse{}, fmt.Errorf("library: scan copy: %w", err)
		}
		copies = append(copies, cp)
	}
	if err := rows.Err(); err != nil {
		return CopyListResponse{}, fmt.Errorf("library: list copies: %w", err)
	}
	return CopyListResponse{Data: copies, Pagination: paginate(page, pageSize, total)}, nil
}

// GetCopy returns one copy, or 404 when it belongs to another tenant.
func (s *Service) GetCopy(ctx context.Context, auth *identity.AuthContext, id string) (*Copy, error) {
	tenant, err := requirePermission(auth, permCatalogueRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("copy")
	}
	cp, err := scanCopy(s.db.Pool().QueryRow(ctx,
		`SELECT `+copyColumns+` FROM library_copies WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("copy")
		}
		return nil, fmt.Errorf("library: get copy: %w", err)
	}
	return &cp, nil
}

// UpdateCopy patches a copy. Moving a copy out of or into
// available adjusts the item's available count by one.
func (s *Service) UpdateCopy(ctx context.Context, auth *identity.AuthContext, id string, req CopyUpdateRequest) (*Copy, error) {
	tenant, err := requirePermission(auth, permCatalogueManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("copy")
	}
	if req.Condition != nil && !validCopyCondition(*req.Condition) {
		return nil, errValidation("condition is invalid")
	}
	if req.Status != nil && !validCopyStatus(*req.Status) {
		return nil, errValidation("status is invalid")
	}
	if req.Location != nil && len(*req.Location) > 128 {
		return nil, errValidation("location is at most 128 characters")
	}
	var cp Copy
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var prevStatus, itemID string
		if err := tx.QueryRow(ctx,
			`SELECT status, catalogue_item_id::text FROM library_copies WHERE tenant_id = $1 AND id = $2`,
			tenant, id).Scan(&prevStatus, &itemID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("copy")
			}
			return fmt.Errorf("library: read copy: %w", err)
		}
		if req.Status != nil && *req.Status == "on_loan" && prevStatus != "on_loan" {
			return errValidation("a copy becomes on_loan only by issuing a loan")
		}
		row, err := scanCopy(tx.QueryRow(ctx,
			`UPDATE library_copies SET
				condition = COALESCE($3, condition),
				location = COALESCE($4, location),
				status = COALESCE($5, status),
				updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+copyColumns,
			tenant, id, nullableString(req.Condition), nullableString(req.Location), nullableString(req.Status)))
		if err != nil {
			return fmt.Errorf("library: update copy: %w", err)
		}
		cp = row
		if req.Status != nil && *req.Status != prevStatus {
			delta := 0
			if prevStatus == "available" {
				delta = -1
			} else if *req.Status == "available" {
				delta = 1
			}
			if delta != 0 {
				if _, err := tx.Exec(ctx,
					`UPDATE library_catalogue_items
					 SET available_copies = available_copies + $3, updated_at = now()
					 WHERE tenant_id = $1 AND id = $2`,
					tenant, itemID, delta); err != nil {
					return fmt.Errorf("library: adjust available copies: %w", err)
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &cp, nil
}

// ---- loans ----

// issueLoan inserts a loan for an available copy inside tx and
// marks the copy on_loan. The caller owns the transaction and
// appends the issued event.
func issueLoan(ctx context.Context, tx pgx.Tx, tenant, copyID, studentID string, dueAt time.Time) (Loan, error) {
	var loan Loan
	var itemID string
	if err := tx.QueryRow(ctx,
		`SELECT catalogue_item_id::text FROM library_copies WHERE tenant_id = $1 AND id = $2 AND status = 'available'`,
		tenant, copyID).Scan(&itemID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return loan, errConflict("library.copy_unavailable", "The copy is not available to issue.")
		}
		return loan, fmt.Errorf("library: read copy for issue: %w", err)
	}
	row, err := scanLoan(tx.QueryRow(ctx,
		`INSERT INTO library_loans (tenant_id, copy_id, student_id, issued_at, due_at)
		 VALUES ($1, $2, $3, now(), $4)
		 RETURNING `+loanColumns,
		tenant, copyID, studentID, dueAt))
	if err != nil {
		if isUniqueViolation(err) {
			return loan, errConflict("library.loan_exists", "The copy already has an active loan.")
		}
		return loan, fmt.Errorf("library: create loan: %w", err)
	}
	loan = row
	if _, err := tx.Exec(ctx,
		`UPDATE library_copies SET status = 'on_loan', updated_at = now()
		 WHERE tenant_id = $1 AND id = $2`,
		tenant, copyID); err != nil {
		return loan, fmt.Errorf("library: mark copy on loan: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE library_catalogue_items
		 SET available_copies = available_copies - 1, updated_at = now()
		 WHERE tenant_id = $1 AND id = $2`,
		tenant, itemID); err != nil {
		return loan, fmt.Errorf("library: lower available copies: %w", err)
	}
	return loan, nil
}

// CreateLoan issues a copy to a student. The copy must be
// available in this tenant and the student must exist here;
// anything else is 404, and an unavailable copy is 409.
func (s *Service) CreateLoan(ctx context.Context, auth *identity.AuthContext, req LoanCreateRequest, correlationID string) (*Loan, error) {
	tenant, err := requirePermission(auth, permCirculationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.CopyID) {
		return nil, errNotFound("copy")
	}
	if !validUUID(req.StudentID) {
		return nil, errNotFound("student")
	}
	if req.DueAt.IsZero() {
		return nil, errValidation("due_at is required")
	}
	if req.DueAt.Before(time.Now().UTC()) {
		return nil, errValidation("due_at must not be in the past")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "students", tenant, req.StudentID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound("student")
	}
	var loan Loan
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		l, err := issueLoan(ctx, tx, tenant, req.CopyID, req.StudentID, req.DueAt)
		if err != nil {
			return err
		}
		loan = l
		return appendEvent(ctx, s.outbox, tx, "library.item.issued", tenant, correlationID, map[string]any{
			"loan_id": loan.ID, "copy_id": loan.CopyID, "student_id": loan.StudentID,
			"catalogue_item_id": loanCatalogueItemID(ctx, tx, tenant, loan.CopyID),
			"due_at":            loan.DueAt.Format(time.RFC3339),
		})
	})
	if err != nil {
		return nil, err
	}
	return &loan, nil
}

// loanCatalogueItemID reads the item id for a copy inside tx. A
// failure here cannot happen after issueLoan read the same row;
// an empty value is returned instead of failing the issue.
func loanCatalogueItemID(ctx context.Context, tx pgx.Tx, tenant, copyID string) string {
	var itemID string
	_ = tx.QueryRow(ctx,
		`SELECT catalogue_item_id::text FROM library_copies WHERE tenant_id = $1 AND id = $2`,
		tenant, copyID).Scan(&itemID)
	return itemID
}

// ListLoans lists loans, newest first.
func (s *Service) ListLoans(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (LoanListResponse, error) {
	tenant, err := requirePermission(auth, permCirculationRead)
	if err != nil {
		return LoanListResponse{}, err
	}
	return s.listLoansWhere(ctx, tenant, "", nil, page, pageSize)
}

func (s *Service) listLoansWhere(ctx context.Context, tenant, where string, args []any, page, pageSize int) (LoanListResponse, error) {
	base := "tenant_id = $1"
	if where != "" {
		base += " AND " + where
	}
	allArgs := append([]any{tenant}, args...)
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM library_loans WHERE `+base, allArgs...)
	if err != nil {
		return LoanListResponse{}, fmt.Errorf("library: count loans: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+loanColumns+` FROM library_loans WHERE `+base+`
		 ORDER BY created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(allArgs)+1)+` OFFSET $`+fmt.Sprint(len(allArgs)+2),
		append(append([]any{}, allArgs...), limit, offset)...)
	if err != nil {
		return LoanListResponse{}, fmt.Errorf("library: list loans: %w", err)
	}
	defer rows.Close()
	loans := []Loan{}
	for rows.Next() {
		l, err := scanLoan(rows)
		if err != nil {
			return LoanListResponse{}, fmt.Errorf("library: scan loan: %w", err)
		}
		loans = append(loans, l)
	}
	if err := rows.Err(); err != nil {
		return LoanListResponse{}, fmt.Errorf("library: list loans: %w", err)
	}
	return LoanListResponse{Data: loans, Pagination: paginate(page, pageSize, total)}, nil
}

// GetLoan returns one loan, or 404 when it belongs to another tenant.
func (s *Service) GetLoan(ctx context.Context, auth *identity.AuthContext, id string) (*Loan, error) {
	tenant, err := requirePermission(auth, permCirculationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("loan")
	}
	l, err := scanLoan(s.db.Pool().QueryRow(ctx,
		`SELECT `+loanColumns+` FROM library_loans WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("loan")
		}
		return nil, fmt.Errorf("library: get loan: %w", err)
	}
	return &l, nil
}

// RenewLoan extends an active or renewed loan to a new due date.
func (s *Service) RenewLoan(ctx context.Context, auth *identity.AuthContext, id string, req LoanRenewRequest) (*Loan, error) {
	tenant, err := requirePermission(auth, permCirculationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("loan")
	}
	if req.DueAt.IsZero() {
		return nil, errValidation("due_at is required")
	}
	var loan Loan
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanLoan(tx.QueryRow(ctx,
			`UPDATE library_loans SET
				due_at = $3, status = 'renewed', renewed_count = renewed_count + 1, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2 AND status IN ('active', 'renewed')
			 RETURNING `+loanColumns,
			tenant, id, req.DueAt))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errConflict("library.loan_not_renewable", "Only an active loan can be renewed.")
			}
			return fmt.Errorf("library: renew loan: %w", err)
		}
		loan = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &loan, nil
}

// ReturnLoan returns a loan: the loan closes, the copy becomes
// available again, and the item count rises by one.
func (s *Service) ReturnLoan(ctx context.Context, auth *identity.AuthContext, id string, correlationID string) (*Loan, error) {
	tenant, err := requirePermission(auth, permCirculationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("loan")
	}
	var loan Loan
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var copyID, itemID string
		if err := tx.QueryRow(ctx,
			`SELECT copy_id::text FROM library_loans
			 WHERE tenant_id = $1 AND id = $2 AND status IN ('active', 'overdue', 'renewed')`,
			tenant, id).Scan(&copyID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errConflict("library.loan_not_returnable", "Only an active loan can be returned.")
			}
			return fmt.Errorf("library: read loan for return: %w", err)
		}
		if err := tx.QueryRow(ctx,
			`SELECT catalogue_item_id::text FROM library_copies WHERE tenant_id = $1 AND id = $2`,
			tenant, copyID).Scan(&itemID); err != nil {
			return fmt.Errorf("library: read copy for return: %w", err)
		}
		row, err := scanLoan(tx.QueryRow(ctx,
			`UPDATE library_loans SET
				returned_at = now(), status = 'returned', updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+loanColumns,
			tenant, id))
		if err != nil {
			return fmt.Errorf("library: return loan: %w", err)
		}
		loan = row
		if _, err := tx.Exec(ctx,
			`UPDATE library_copies SET status = 'available', updated_at = now()
			 WHERE tenant_id = $1 AND id = $2`,
			tenant, copyID); err != nil {
			return fmt.Errorf("library: free copy: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE library_catalogue_items
			 SET available_copies = available_copies + 1, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2`,
			tenant, itemID); err != nil {
			return fmt.Errorf("library: raise available copies: %w", err)
		}
		return appendEvent(ctx, s.outbox, tx, "library.item.returned", tenant, correlationID, map[string]any{
			"loan_id": loan.ID, "copy_id": copyID, "student_id": loan.StudentID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &loan, nil
}

// ListOverdue lists loans past due as of asOf: active, renewed,
// or already-overdue loans whose due date has passed.
func (s *Service) ListOverdue(ctx context.Context, auth *identity.AuthContext, asOf time.Time, page, pageSize int) (LoanListResponse, error) {
	tenant, err := requirePermission(auth, permCirculationRead)
	if err != nil {
		return LoanListResponse{}, err
	}
	if asOf.IsZero() {
		asOf = time.Now().UTC()
	}
	return s.listLoansWhere(ctx, tenant,
		"status IN ('active', 'overdue', 'renewed') AND due_at < $2",
		[]any{asOf}, page, pageSize)
}

// MarkOverdue flips past-due active loans to overdue and emits
// one library.item.overdue event per loan, in one transaction.
// There is no contract endpoint for this; a scheduled job or an
// operator calls it. It returns the number of loans marked.
func (s *Service) MarkOverdue(ctx context.Context, auth *identity.AuthContext, asOf time.Time, correlationID string) (int, error) {
	tenant, err := requirePermission(auth, permCirculationManage)
	if err != nil {
		return 0, err
	}
	if asOf.IsZero() {
		asOf = time.Now().UTC()
	}
	marked := 0
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`UPDATE library_loans SET status = 'overdue', updated_at = now()
			 WHERE tenant_id = $1 AND status IN ('active', 'renewed') AND due_at < $2
			 RETURNING id::text, copy_id::text, student_id::text, due_at`,
			tenant, asOf)
		if err != nil {
			return fmt.Errorf("library: mark overdue: %w", err)
		}
		type overdueLoan struct {
			id, copyID, studentID string
			dueAt                 time.Time
		}
		var overdue []overdueLoan
		for rows.Next() {
			var l overdueLoan
			if err := rows.Scan(&l.id, &l.copyID, &l.studentID, &l.dueAt); err != nil {
				rows.Close()
				return fmt.Errorf("library: scan overdue loan: %w", err)
			}
			overdue = append(overdue, l)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return fmt.Errorf("library: mark overdue: %w", err)
		}
		rows.Close()
		// The rows must close before the same transaction writes
		// events: pgx refuses a second statement while rows are
		// still open on the connection.
		for _, l := range overdue {
			marked++
			if err := appendEvent(ctx, s.outbox, tx, "library.item.overdue", tenant, correlationID, map[string]any{
				"loan_id": l.id, "copy_id": l.copyID, "student_id": l.studentID,
				"due_at": l.dueAt.Format(time.RFC3339),
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return marked, nil
}

// ---- reservations ----

// CreateReservation queues a student for an item. The queue
// position is one past the highest active position for the item.
func (s *Service) CreateReservation(ctx context.Context, auth *identity.AuthContext, req ReservationCreateRequest, correlationID string) (*Reservation, error) {
	tenant, err := requirePermission(auth, permCirculationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.CatalogueItemID) {
		return nil, errNotFound("catalogue item")
	}
	if !validUUID(req.StudentID) {
		return nil, errNotFound("student")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "library_catalogue_items", tenant, req.CatalogueItemID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound("catalogue item")
	}
	ok, err = existsInTenant(ctx, s.db.Pool(), "students", tenant, req.StudentID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound("student")
	}
	var res Reservation
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var position int
		if err := tx.QueryRow(ctx,
			`SELECT COALESCE(max(queue_position), 0) + 1 FROM library_reservations
			 WHERE tenant_id = $1 AND catalogue_item_id = $2 AND status = 'active'`,
			tenant, req.CatalogueItemID).Scan(&position); err != nil {
			return fmt.Errorf("library: next queue position: %w", err)
		}
		row, err := scanReservation(tx.QueryRow(ctx,
			`INSERT INTO library_reservations
				(tenant_id, catalogue_item_id, student_id, queue_position)
			 VALUES ($1, $2, $3, $4)
			 RETURNING `+reservationColumns,
			tenant, req.CatalogueItemID, req.StudentID, position))
		if err != nil {
			if isUniqueViolation(err) {
				return errConflict("library.reservation_exists", "An active reservation for this student and item already exists.")
			}
			return fmt.Errorf("library: create reservation: %w", err)
		}
		res = row
		return appendEvent(ctx, s.outbox, tx, "library.reservation.created", tenant, correlationID, map[string]any{
			"reservation_id": res.ID, "catalogue_item_id": res.CatalogueItemID,
			"student_id": res.StudentID, "queue_position": res.QueuePosition,
		})
	})
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// ListReservations lists reservations, newest first.
func (s *Service) ListReservations(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (ReservationListResponse, error) {
	tenant, err := requirePermission(auth, permCirculationRead)
	if err != nil {
		return ReservationListResponse{}, err
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM library_reservations WHERE tenant_id = $1`, tenant)
	if err != nil {
		return ReservationListResponse{}, fmt.Errorf("library: count reservations: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+reservationColumns+` FROM library_reservations WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, limit, offset)
	if err != nil {
		return ReservationListResponse{}, fmt.Errorf("library: list reservations: %w", err)
	}
	defer rows.Close()
	reservations := []Reservation{}
	for rows.Next() {
		r, err := scanReservation(rows)
		if err != nil {
			return ReservationListResponse{}, fmt.Errorf("library: scan reservation: %w", err)
		}
		reservations = append(reservations, r)
	}
	if err := rows.Err(); err != nil {
		return ReservationListResponse{}, fmt.Errorf("library: list reservations: %w", err)
	}
	return ReservationListResponse{Data: reservations, Pagination: paginate(page, pageSize, total)}, nil
}

// GetReservation returns one reservation, or 404 cross-tenant.
func (s *Service) GetReservation(ctx context.Context, auth *identity.AuthContext, id string) (*Reservation, error) {
	tenant, err := requirePermission(auth, permCirculationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("reservation")
	}
	r, err := scanReservation(s.db.Pool().QueryRow(ctx,
		`SELECT `+reservationColumns+` FROM library_reservations WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("reservation")
		}
		return nil, fmt.Errorf("library: get reservation: %w", err)
	}
	return &r, nil
}

// CancelReservation cancels an active reservation.
func (s *Service) CancelReservation(ctx context.Context, auth *identity.AuthContext, id string) (*Reservation, error) {
	tenant, err := requirePermission(auth, permCirculationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("reservation")
	}
	var res Reservation
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanReservation(tx.QueryRow(ctx,
			`UPDATE library_reservations SET status = 'cancelled', updated_at = now()
			 WHERE tenant_id = $1 AND id = $2 AND status = 'active'
			 RETURNING `+reservationColumns,
			tenant, id))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errConflict("library.reservation_not_active", "Only an active reservation can be cancelled.")
			}
			return fmt.Errorf("library: cancel reservation: %w", err)
		}
		res = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// FulfilReservation fulfils an active reservation by issuing the
// named copy to the student. The loan runs DefaultLoanDays from
// issue, because the contract fulfil request carries no due date.
func (s *Service) FulfilReservation(ctx context.Context, auth *identity.AuthContext, id string, req ReservationFulfilRequest, correlationID string) (*Reservation, error) {
	tenant, err := requirePermission(auth, permCirculationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("reservation")
	}
	if !validUUID(req.CopyID) {
		return nil, errNotFound("copy")
	}
	var res Reservation
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var studentID, itemID string
		if err := tx.QueryRow(ctx,
			`SELECT student_id::text, catalogue_item_id::text FROM library_reservations
			 WHERE tenant_id = $1 AND id = $2 AND status = 'active'`,
			tenant, id).Scan(&studentID, &itemID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errConflict("library.reservation_not_active", "Only an active reservation can be fulfilled.")
			}
			return fmt.Errorf("library: read reservation: %w", err)
		}
		var copyItemID string
		if err := tx.QueryRow(ctx,
			`SELECT catalogue_item_id::text FROM library_copies WHERE tenant_id = $1 AND id = $2`,
			tenant, req.CopyID).Scan(&copyItemID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("copy")
			}
			return fmt.Errorf("library: read copy for fulfil: %w", err)
		}
		if copyItemID != itemID {
			return errValidation("copy_id does not belong to the reserved catalogue item")
		}
		dueAt := time.Now().UTC().Add(DefaultLoanDays * 24 * time.Hour)
		loan, err := issueLoan(ctx, tx, tenant, req.CopyID, studentID, dueAt)
		if err != nil {
			return err
		}
		row, err := scanReservation(tx.QueryRow(ctx,
			`UPDATE library_reservations SET status = 'fulfilled', updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+reservationColumns,
			tenant, id))
		if err != nil {
			return fmt.Errorf("library: fulfil reservation: %w", err)
		}
		res = row
		return appendEvent(ctx, s.outbox, tx, "library.item.issued", tenant, correlationID, map[string]any{
			"loan_id": loan.ID, "copy_id": loan.CopyID, "student_id": loan.StudentID,
			"catalogue_item_id": itemID, "due_at": loan.DueAt.Format(time.RFC3339),
		})
	})
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// ---- fines ----

// RecordFine records a fine with a null finance invoice id. The
// finance link is a Phase 5 stub only; this domain never creates
// finance rows. There is no POST /fines endpoint in the contract.
func (s *Service) RecordFine(ctx context.Context, auth *identity.AuthContext, req FineCreateRequest, correlationID string) (*Fine, error) {
	tenant, err := requirePermission(auth, permCirculationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.StudentID) {
		return nil, errNotFound("student")
	}
	if req.LoanID != nil && !validUUID(*req.LoanID) {
		return nil, errNotFound("loan")
	}
	if req.Amount < 0 {
		return nil, errValidation("amount must not be negative")
	}
	if len(req.Currency) != 3 {
		return nil, errValidation("currency must be a 3-letter code")
	}
	if !validFineReason(req.Reason) {
		return nil, errValidation("reason is invalid")
	}
	ok, err := existsInTenant(ctx, s.db.Pool(), "students", tenant, req.StudentID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errNotFound("student")
	}
	if req.LoanID != nil {
		ok, err = existsInTenant(ctx, s.db.Pool(), "library_loans", tenant, *req.LoanID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errNotFound("loan")
		}
	}
	var fine Fine
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanFine(tx.QueryRow(ctx,
			`INSERT INTO library_fines
				(tenant_id, student_id, loan_id, amount, currency, reason, finance_category, finance_invoice_id)
			 VALUES ($1, $2, $3, $4, $5, $6, 'library_fines', NULL)
			 RETURNING `+fineColumns,
			tenant, req.StudentID, nullableString(req.LoanID), req.Amount,
			strings.ToUpper(req.Currency), req.Reason))
		if err != nil {
			return fmt.Errorf("library: record fine: %w", err)
		}
		fine = row
		data := map[string]any{
			"fine_id": fine.ID, "student_id": fine.StudentID,
		}
		if fine.LoanID != nil {
			data["loan_id"] = *fine.LoanID
		}
		return appendEvent(ctx, s.outbox, tx, "library.fine.recorded", tenant, correlationID, data)
	})
	if err != nil {
		return nil, err
	}
	return &fine, nil
}

// ListFines lists fines, newest first.
func (s *Service) ListFines(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (FineListResponse, error) {
	tenant, err := requirePermission(auth, permFineRead)
	if err != nil {
		return FineListResponse{}, err
	}
	total, err := countTotal(ctx, s.db.Pool(),
		`SELECT count(*) FROM library_fines WHERE tenant_id = $1`, tenant)
	if err != nil {
		return FineListResponse{}, fmt.Errorf("library: count fines: %w", err)
	}
	limit, offset := listOffset(page, pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+fineColumns+` FROM library_fines WHERE tenant_id = $1
		 ORDER BY created_at DESC, id DESC LIMIT $2 OFFSET $3`,
		tenant, limit, offset)
	if err != nil {
		return FineListResponse{}, fmt.Errorf("library: list fines: %w", err)
	}
	defer rows.Close()
	fines := []Fine{}
	for rows.Next() {
		f, err := scanFine(rows)
		if err != nil {
			return FineListResponse{}, fmt.Errorf("library: scan fine: %w", err)
		}
		fines = append(fines, f)
	}
	if err := rows.Err(); err != nil {
		return FineListResponse{}, fmt.Errorf("library: list fines: %w", err)
	}
	return FineListResponse{Data: fines, Pagination: paginate(page, pageSize, total)}, nil
}

// GetFine returns one fine, or 404 when it belongs to another tenant.
func (s *Service) GetFine(ctx context.Context, auth *identity.AuthContext, id string) (*Fine, error) {
	tenant, err := requirePermission(auth, permFineRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errNotFound("fine")
	}
	f, err := scanFine(s.db.Pool().QueryRow(ctx,
		`SELECT `+fineColumns+` FROM library_fines WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("fine")
		}
		return nil, fmt.Errorf("library: get fine: %w", err)
	}
	return &f, nil
}
