// Service is the academics domain's business logic. Handlers do
// HTTP plumbing only; every rule lives here and is tested through
// the service and through HTTP. Tenant resolution comes from the
// session only (ADR-011): the tenant is the active membership on
// the AuthContext the handler resolved, never a request field.
// Every query filters on tenant_id at this boundary, so a record
// in another tenant reads as not found, never as forbidden, and
// tenant membership cannot be probed.
//
// The service works on the shared *pgxpool.Pool the module is
// given (ModuleWithDB takes the pool, per the Phase 2 brief). Its
// outbox append is the same INSERT the platform PostgresOutbox
// performs, in the same transaction as the change; the service
// cannot use PostgresOutbox itself because that store needs a
// *database.DB and no constructor from a bare pool exists. If the
// platform adds one, this helper should delegate to it.
package academics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// Permissions the contract requires. academics.structure.read is
// the contract's read permission; academics.structure.manage
// implies read, because the identity role presets grant manage
// without a separate read (PRODUCT_SCOPE lists only manage, and
// the presets follow it). The roster read takes
// students.record.read, with manage as the admin path in. If the
// identity presets gain academics.structure.read, the manage
// fallback stays harmless.
const (
	permStructureRead   = "academics.structure.read"
	permStructureManage = "academics.structure.manage"
	permStudentRead     = "students.record.read"
)

// Authenticator resolves a session to an AuthContext. It is the
// identity domain's published interface: identity.Service
// satisfies it without modification, and the academics module
// never reads identity tables itself.
type Authenticator interface {
	LoadSession(ctx context.Context, rawToken string) (*identity.AuthContext, error)
	VerifyCSRF(auth *identity.AuthContext, rawToken string) bool
}

// Service owns academics persistence and rules.
type Service struct {
	pool *pgxpool.Pool
	auth Authenticator
}

// NewService returns a Service bound to pool and auth. pool must
// already have migrations applied; the server runs them at
// startup. auth may be nil for service-level tests that pass an
// AuthContext directly; handlers refuse to authenticate when it
// is nil and report 503 instead of a placeholder success.
func NewService(pool *pgxpool.Pool, auth Authenticator) *Service {
	return &Service{pool: pool, auth: auth}
}

// Auth returns the session authenticator, or nil when none was wired.
func (s *Service) Auth() Authenticator { return s.auth }

func errAcademics(code string, status int, message string) error {
	return apperrors.New("academics", code, status, message)
}

func errForbidden(message string) error {
	return apperrors.New("identity", "identity.forbidden", 403, message)
}

func errValidation(message string) error {
	return errAcademics("academics.validation_failed", 400, message)
}

func errNotFound(message string) error {
	return errAcademics("academics.not_found", 404, message)
}

// uuidString formats a 128-bit hex id as a UUID string, for record
// ids and event ids, which the contracts type as uuid.
func uuidString() string {
	h := ids.New()
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func isUUID(s string) bool {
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

func validKind(kind string) bool {
	for _, k := range ValidKinds {
		if k == kind {
			return true
		}
	}
	return false
}

func validAssignmentRole(role string) bool {
	for _, r := range ValidAssignmentRoles {
		if r == role {
			return true
		}
	}
	return false
}

func validStatus(status string) bool {
	return status == "active" || status == "inactive"
}

// requireTenant returns the session tenant, or 403 when the
// session has no active tenant.
func requireTenant(auth *identity.AuthContext) (string, error) {
	if auth == nil || auth.ActiveMembership == nil || strings.TrimSpace(auth.ActiveTenantID()) == "" {
		return "", errForbidden("no active tenant for this session")
	}
	return auth.ActiveTenantID(), nil
}

// requirePermission returns the session tenant when the active
// membership grants any of perms, or 403 naming the first one.
func requirePermission(auth *identity.AuthContext, perms ...string) (string, error) {
	tenant, err := requireTenant(auth)
	if err != nil {
		return "", err
	}
	for _, p := range perms {
		if identity.HasPermission(*auth.ActiveMembership, p) {
			return tenant, nil
		}
	}
	return "", errForbidden("Permission " + perms[0] + " is required.")
}

// paginate builds PaginationMeta: page and page_size as requested
// (page_size already clamped to 1..100 by the handler), total_pages
// rounding up.
func paginate(page, pageSize, total int) PaginationMeta {
	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return PaginationMeta{Page: page, PageSize: pageSize, TotalItems: total, TotalPages: totalPages}
}

// appendOutboxTx writes one event inside tx, in the same
// transaction as the business change it describes. The payload
// carries exactly the fields the event schema declares, and
// identifiers only.
func appendOutboxTx(ctx context.Context, tx pgx.Tx, e events.Event) error {
	if tx == nil {
		return errors.New("academics: transaction is nil")
	}
	if strings.TrimSpace(e.TenantID) == "" {
		return errors.New("academics: event tenant_id is empty")
	}
	if e.EventID == "" || e.EventType == "" {
		return errors.New("academics: event_id and event_type are required")
	}
	payload, err := json.Marshal(e.Data)
	if err != nil {
		return fmt.Errorf("academics: marshal event data: %w", err)
	}
	occurredAt := e.OccurredAt
	if occurredAt.IsZero() {
		occurredAt = time.Now().UTC()
	}
	const sql = `INSERT INTO outbox_events
		(event_id, event_type, event_version, tenant_id, occurred_at,
		 correlation_id, payload, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, 'pending')`
	if _, err := tx.Exec(ctx, sql,
		e.EventID, e.EventType, e.EventVersion, e.TenantID,
		occurredAt, e.CorrelationID, payload); err != nil {
		return fmt.Errorf("academics: append outbox event: %w", err)
	}
	return nil
}

func structureEvent(tenant, structureID, kind, change, actorID, correlationID string) events.Event {
	return events.Event{
		EventID: uuidString(), EventType: "academics.structure.changed", EventVersion: 1,
		TenantID: tenant, OccurredAt: time.Now().UTC(), CorrelationID: correlationID,
		Data: map[string]any{
			"structure_id": structureID, "kind": kind, "change": change,
			"actor_user_id": actorID,
		},
	}
}

func scanStructure(row pgx.Row) (AcademicStructure, error) {
	var st AcademicStructure
	err := row.Scan(&st.ID, &st.TenantID, &st.Kind, &st.Name, &st.Code,
		&st.AcademicYearID, &st.ParentID, &st.CampusID, &st.Status, &st.CreatedAt, &st.UpdatedAt)
	if err != nil {
		return st, err
	}
	return st, nil
}

const structureColumns = `id::text, tenant_id::text, kind, name, code,
	academic_year_id::text, parent_id::text, campus_id::text, status, created_at, updated_at`

// structureByIDTx reads one structure of this tenant inside tx.
// A structure in another tenant does not exist here: ErrNoRows.
func structureByIDTx(ctx context.Context, tx pgx.Tx, tenant, id string) (AcademicStructure, error) {
	st, err := scanStructure(tx.QueryRow(ctx,
		`SELECT `+structureColumns+` FROM academic_structures WHERE tenant_id = $1 AND id = $2`,
		tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return st, pgx.ErrNoRows
		}
		return st, fmt.Errorf("academics: find structure: %w", err)
	}
	return st, nil
}

// ListStructures lists structures of the session tenant, filtered
// by kind, academic year, and parent when given.
func (s *Service) ListStructures(ctx context.Context, auth *identity.AuthContext, kind, academicYearID, parentID string, page, pageSize int) (AcademicStructureListResponse, error) {
	// Whoever may read a student may read the name of their class.
	tenant, err := requirePermission(auth, permStructureRead, permStructureManage, "students.record.read")
	if err != nil {
		return AcademicStructureListResponse{}, err
	}
	if kind != "" && !validKind(kind) {
		return AcademicStructureListResponse{}, errValidation("kind is invalid")
	}
	if academicYearID != "" && !isUUID(academicYearID) {
		return AcademicStructureListResponse{}, errValidation("academic_year_id is invalid")
	}
	if parentID != "" && !isUUID(parentID) {
		return AcademicStructureListResponse{}, errValidation("parent_id is invalid")
	}
	where := "tenant_id = $1"
	args := []any{tenant}
	if kind != "" {
		args = append(args, kind)
		where += fmt.Sprintf(" AND kind = $%d", len(args))
	}
	if academicYearID != "" {
		args = append(args, academicYearID)
		where += fmt.Sprintf(" AND academic_year_id = $%d", len(args))
	}
	if parentID != "" {
		args = append(args, parentID)
		where += fmt.Sprintf(" AND parent_id = $%d", len(args))
	}
	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM academic_structures WHERE `+where, args...).Scan(&total); err != nil {
		return AcademicStructureListResponse{}, fmt.Errorf("academics: count structures: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.pool.Query(ctx,
		`SELECT `+structureColumns+` FROM academic_structures WHERE `+where+`
		 ORDER BY created_at ASC, id ASC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return AcademicStructureListResponse{}, fmt.Errorf("academics: list structures: %w", err)
	}
	defer rows.Close()
	data := []AcademicStructure{}
	for rows.Next() {
		st, err := scanStructure(rows)
		if err != nil {
			return AcademicStructureListResponse{}, fmt.Errorf("academics: scan structure: %w", err)
		}
		data = append(data, st)
	}
	if err := rows.Err(); err != nil {
		return AcademicStructureListResponse{}, err
	}
	return AcademicStructureListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// CreateStructure creates an academic structure in the session
// tenant and emits academics.structure.changed in the same
// transaction. The parent, when given, must be a structure of the
// same tenant.
func (s *Service) CreateStructure(ctx context.Context, auth *identity.AuthContext, req AcademicStructureCreateRequest, correlationID string) (*AcademicStructure, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !validKind(req.Kind) {
		return nil, errValidation("kind is invalid")
	}
	if strings.TrimSpace(req.Name) == "" || len(req.Name) > 128 {
		return nil, errValidation("name is required and must be at most 128 characters")
	}
	if strings.TrimSpace(req.Code) == "" || len(req.Code) > 32 {
		return nil, errValidation("code is required and must be at most 32 characters")
	}
	if !isUUID(req.AcademicYearID) {
		return nil, errValidation("academic_year_id is invalid")
	}
	if req.ParentID != nil && !isUUID(*req.ParentID) {
		return nil, errValidation("parent_id is invalid")
	}
	if req.CampusID != nil && !isUUID(*req.CampusID) {
		return nil, errValidation("campus_id is invalid")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("academics: begin create structure tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if req.ParentID != nil {
		if _, err := structureByIDTx(ctx, tx, tenant, *req.ParentID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, errNotFound("Academic structure was not found.")
			}
			return nil, err
		}
	}
	var st AcademicStructure
	err = tx.QueryRow(ctx,
		`INSERT INTO academic_structures
			(tenant_id, kind, name, code, academic_year_id, parent_id, campus_id, status, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, 'active', $8, $8)
		 RETURNING `+structureColumns,
		tenant, req.Kind, req.Name, req.Code, req.AcademicYearID, req.ParentID, req.CampusID, auth.User.ID).
		Scan(&st.ID, &st.TenantID, &st.Kind, &st.Name, &st.Code,
			&st.AcademicYearID, &st.ParentID, &st.CampusID, &st.Status, &st.CreatedAt, &st.UpdatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "academic_structures_tenant_id_code_key") || strings.Contains(err.Error(), "duplicate key") {
			return nil, errAcademics("academics.structure_code_in_use", 409, "A structure with this code already exists in the tenant.")
		}
		return nil, fmt.Errorf("academics: create structure: %w", err)
	}
	if err := appendOutboxTx(ctx, tx, structureEvent(tenant, st.ID, st.Kind, "created", auth.User.ID, correlationID)); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("academics: commit create structure tx: %w", err)
	}
	return &st, nil
}

// GetStructure reads one structure of the session tenant.
func (s *Service) GetStructure(ctx context.Context, auth *identity.AuthContext, id string) (*AcademicStructure, error) {
	tenant, err := requirePermission(auth, permStructureRead, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !isUUID(id) {
		return nil, errNotFound("Academic structure was not found.")
	}
	st, err := scanStructure(s.pool.QueryRow(ctx,
		`SELECT `+structureColumns+` FROM academic_structures WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Academic structure was not found.")
		}
		return nil, fmt.Errorf("academics: find structure: %w", err)
	}
	return &st, nil
}

// UpdateStructure updates the allowlisted fields of a structure:
// name, code, and status only. kind, parent_id, tenant_id, and id
// are never updatable here. An update with no allowlisted field
// returns the current record and emits no event.
func (s *Service) UpdateStructure(ctx context.Context, auth *identity.AuthContext, id string, req AcademicStructureUpdateRequest, correlationID string) (*AcademicStructure, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !isUUID(id) {
		return nil, errNotFound("Academic structure was not found.")
	}
	if req.Name != nil && (strings.TrimSpace(*req.Name) == "" || len(*req.Name) > 128) {
		return nil, errValidation("name must be at most 128 characters")
	}
	if req.Code != nil && (strings.TrimSpace(*req.Code) == "" || len(*req.Code) > 32) {
		return nil, errValidation("code must be at most 32 characters")
	}
	if req.Status != nil && !validStatus(*req.Status) {
		return nil, errValidation("status is invalid")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("academics: begin update structure tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	st, err := structureByIDTx(ctx, tx, tenant, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Academic structure was not found.")
		}
		return nil, err
	}
	if req.Name == nil && req.Code == nil && req.Status == nil {
		if err := tx.Commit(ctx); err != nil {
			return nil, fmt.Errorf("academics: commit update structure tx: %w", err)
		}
		return &st, nil
	}
	name, code, status := st.Name, st.Code, st.Status
	if req.Name != nil {
		name = *req.Name
	}
	if req.Code != nil {
		code = *req.Code
	}
	if req.Status != nil {
		status = *req.Status
	}
	err = tx.QueryRow(ctx,
		`UPDATE academic_structures
		 SET name = $1, code = $2, status = $3, updated_at = now(), updated_by_user_id = $4
		 WHERE tenant_id = $5 AND id = $6
		 RETURNING `+structureColumns,
		name, code, status, auth.User.ID, tenant, id).
		Scan(&st.ID, &st.TenantID, &st.Kind, &st.Name, &st.Code,
			&st.AcademicYearID, &st.ParentID, &st.CampusID, &st.Status, &st.CreatedAt, &st.UpdatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "academic_structures_tenant_id_code_key") || strings.Contains(err.Error(), "duplicate key") {
			return nil, errAcademics("academics.structure_code_in_use", 409, "A structure with this code already exists in the tenant.")
		}
		return nil, fmt.Errorf("academics: update structure: %w", err)
	}
	if err := appendOutboxTx(ctx, tx, structureEvent(tenant, st.ID, st.Kind, "updated", auth.User.ID, correlationID)); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("academics: commit update structure tx: %w", err)
	}
	return &st, nil
}

func scanSubject(row pgx.Row) (Subject, error) {
	var sub Subject
	var credits *int
	err := row.Scan(&sub.ID, &sub.TenantID, &sub.Name, &sub.Code,
		&credits, &sub.StructureID, &sub.Status, &sub.CreatedAt, &sub.UpdatedAt)
	if err != nil {
		return sub, err
	}
	sub.Credits = credits
	return sub, nil
}

const subjectColumns = `id::text, tenant_id::text, name, code, credits,
	structure_id::text, status, created_at, updated_at`

// ListSubjects lists subjects of the session tenant, optionally
// for one structure.
func (s *Service) ListSubjects(ctx context.Context, auth *identity.AuthContext, structureID string, page, pageSize int) (SubjectListResponse, error) {
	tenant, err := requirePermission(auth, permStructureRead, permStructureManage)
	if err != nil {
		return SubjectListResponse{}, err
	}
	if structureID != "" && !isUUID(structureID) {
		return SubjectListResponse{}, errValidation("structure_id is invalid")
	}
	where := "tenant_id = $1"
	args := []any{tenant}
	if structureID != "" {
		args = append(args, structureID)
		where += " AND structure_id = $2"
	}
	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM subjects WHERE `+where, args...).Scan(&total); err != nil {
		return SubjectListResponse{}, fmt.Errorf("academics: count subjects: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.pool.Query(ctx,
		`SELECT `+subjectColumns+` FROM subjects WHERE `+where+`
		 ORDER BY created_at ASC, id ASC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return SubjectListResponse{}, fmt.Errorf("academics: list subjects: %w", err)
	}
	defer rows.Close()
	data := []Subject{}
	for rows.Next() {
		sub, err := scanSubject(rows)
		if err != nil {
			return SubjectListResponse{}, fmt.Errorf("academics: scan subject: %w", err)
		}
		data = append(data, sub)
	}
	if err := rows.Err(); err != nil {
		return SubjectListResponse{}, err
	}
	return SubjectListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// CreateSubject creates a subject or course in the catalogue of
// the session tenant. A structure, when given, must belong to the
// same tenant. No domain event is defined for subject creation.
func (s *Service) CreateSubject(ctx context.Context, auth *identity.AuthContext, req SubjectCreateRequest) (*Subject, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.Name) == "" || len(req.Name) > 128 {
		return nil, errValidation("name is required and must be at most 128 characters")
	}
	if strings.TrimSpace(req.Code) == "" || len(req.Code) > 32 {
		return nil, errValidation("code is required and must be at most 32 characters")
	}
	if req.Credits != nil && (*req.Credits < 0 || *req.Credits > 30) {
		return nil, errValidation("credits must be between 0 and 30")
	}
	if req.StructureID != nil && !isUUID(*req.StructureID) {
		return nil, errValidation("structure_id is invalid")
	}
	if req.StructureID != nil {
		if _, err := s.GetStructure(ctx, auth, *req.StructureID); err != nil {
			return nil, err
		}
	}
	var sub Subject
	err = s.pool.QueryRow(ctx,
		`INSERT INTO subjects
			(tenant_id, name, code, credits, structure_id, status, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, 'active', $6, $6)
		 RETURNING `+subjectColumns,
		tenant, req.Name, req.Code, req.Credits, req.StructureID, auth.User.ID).
		Scan(&sub.ID, &sub.TenantID, &sub.Name, &sub.Code,
			&sub.Credits, &sub.StructureID, &sub.Status, &sub.CreatedAt, &sub.UpdatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "subjects_tenant_id_code_key") || strings.Contains(err.Error(), "duplicate key") {
			return nil, errAcademics("academics.subject_code_in_use", 409, "A subject with this code already exists in the tenant.")
		}
		return nil, fmt.Errorf("academics: create subject: %w", err)
	}
	return &sub, nil
}

// GetSubject reads one subject of the session tenant.
func (s *Service) GetSubject(ctx context.Context, auth *identity.AuthContext, id string) (*Subject, error) {
	tenant, err := requirePermission(auth, permStructureRead, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !isUUID(id) {
		return nil, errNotFound("Subject was not found.")
	}
	sub, err := scanSubject(s.pool.QueryRow(ctx,
		`SELECT `+subjectColumns+` FROM subjects WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Subject was not found.")
		}
		return nil, fmt.Errorf("academics: find subject: %w", err)
	}
	return &sub, nil
}

func scanAssignment(row pgx.Row) (FacultyAssignment, error) {
	var a FacultyAssignment
	err := row.Scan(&a.ID, &a.TenantID, &a.StaffUserID, &a.StructureID,
		&a.SubjectID, &a.Role, &a.AcademicYearID, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return a, err
	}
	return a, nil
}

const assignmentColumns = `id::text, tenant_id::text, staff_user_id::text, structure_id::text,
	subject_id::text, role, academic_year_id::text, status, created_at, updated_at`

// ListAssignments lists faculty assignments of the session tenant,
// filtered by structure and staff member when given.
func (s *Service) ListAssignments(ctx context.Context, auth *identity.AuthContext, structureID, staffUserID string, page, pageSize int) (FacultyAssignmentListResponse, error) {
	tenant, err := requirePermission(auth, permStructureRead, permStructureManage)
	if err != nil {
		return FacultyAssignmentListResponse{}, err
	}
	if structureID != "" && !isUUID(structureID) {
		return FacultyAssignmentListResponse{}, errValidation("structure_id is invalid")
	}
	if staffUserID != "" && !isUUID(staffUserID) {
		return FacultyAssignmentListResponse{}, errValidation("staff_user_id is invalid")
	}
	where := "tenant_id = $1"
	args := []any{tenant}
	if structureID != "" {
		args = append(args, structureID)
		where += fmt.Sprintf(" AND structure_id = $%d", len(args))
	}
	if staffUserID != "" {
		args = append(args, staffUserID)
		where += fmt.Sprintf(" AND staff_user_id = $%d", len(args))
	}
	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM faculty_assignments WHERE `+where, args...).Scan(&total); err != nil {
		return FacultyAssignmentListResponse{}, fmt.Errorf("academics: count assignments: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.pool.Query(ctx,
		`SELECT `+assignmentColumns+` FROM faculty_assignments WHERE `+where+`
		 ORDER BY created_at ASC, id ASC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return FacultyAssignmentListResponse{}, fmt.Errorf("academics: list assignments: %w", err)
	}
	defer rows.Close()
	data := []FacultyAssignment{}
	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			return FacultyAssignmentListResponse{}, fmt.Errorf("academics: scan assignment: %w", err)
		}
		data = append(data, a)
	}
	if err := rows.Err(); err != nil {
		return FacultyAssignmentListResponse{}, err
	}
	return FacultyAssignmentListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// CreateAssignment assigns a staff member to a structure and
// optionally one subject, in the session tenant, and emits
// academics.assignment.created in the same transaction. The
// structure and subject must belong to the same tenant. The staff
// account must exist: the staff_user_id foreign key to users
// enforces that without this domain reading identity tables. An
// already-active identical assignment is a conflict.
func (s *Service) CreateAssignment(ctx context.Context, auth *identity.AuthContext, req FacultyAssignmentCreateRequest, correlationID string) (*FacultyAssignment, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return nil, err
	}
	if !isUUID(req.StaffUserID) {
		return nil, errValidation("staff_user_id is invalid")
	}
	if !isUUID(req.StructureID) {
		return nil, errValidation("structure_id is invalid")
	}
	if req.SubjectID != nil && !isUUID(*req.SubjectID) {
		return nil, errValidation("subject_id is invalid")
	}
	if !validAssignmentRole(req.Role) {
		return nil, errValidation("role is invalid")
	}
	if !isUUID(req.AcademicYearID) {
		return nil, errValidation("academic_year_id is invalid")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("academics: begin create assignment tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := structureByIDTx(ctx, tx, tenant, req.StructureID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Academic structure was not found.")
		}
		return nil, err
	}
	if req.SubjectID != nil {
		var exists bool
		if err := tx.QueryRow(ctx,
			`SELECT EXISTS(SELECT 1 FROM subjects WHERE tenant_id = $1 AND id = $2)`,
			tenant, *req.SubjectID).Scan(&exists); err != nil {
			return nil, fmt.Errorf("academics: find subject: %w", err)
		}
		if !exists {
			return nil, errNotFound("Subject was not found.")
		}
	}
	var a FacultyAssignment
	err = tx.QueryRow(ctx,
		`INSERT INTO faculty_assignments
			(tenant_id, staff_user_id, structure_id, subject_id, role, academic_year_id, status, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, 'active', $7, $7)
		 RETURNING `+assignmentColumns,
		tenant, req.StaffUserID, req.StructureID, req.SubjectID, req.Role, req.AcademicYearID, auth.User.ID).
		Scan(&a.ID, &a.TenantID, &a.StaffUserID, &a.StructureID,
			&a.SubjectID, &a.Role, &a.AcademicYearID, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "idx_assignments_active_unique") || strings.Contains(err.Error(), "duplicate key") {
			return nil, errAcademics("academics.assignment_exists", 409, "An active assignment for this staff member, structure, subject, and academic year already exists.")
		}
		if strings.Contains(err.Error(), "faculty_assignments_staff_user_id_fkey") || strings.Contains(err.Error(), "violates foreign key") {
			return nil, errValidation("staff_user_id does not reference a user")
		}
		return nil, fmt.Errorf("academics: create assignment: %w", err)
	}
	data := map[string]any{
		"assignment_id": a.ID, "staff_user_id": a.StaffUserID,
		"structure_id": a.StructureID, "academic_year_id": a.AcademicYearID,
	}
	if a.SubjectID != nil {
		data["subject_id"] = *a.SubjectID
	}
	if err := appendOutboxTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "academics.assignment.created", EventVersion: 1,
		TenantID: tenant, OccurredAt: time.Now().UTC(), CorrelationID: correlationID,
		Data: data,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("academics: commit create assignment tx: %w", err)
	}
	return &a, nil
}

func scanRoster(row pgx.Row) (RosterEntry, error) {
	var r RosterEntry
	err := row.Scan(&r.ID, &r.TenantID, &r.StructureID, &r.StudentID,
		&r.AcademicYearID, &r.Status, &r.CreatedAt, &r.UpdatedAt)
	if err != nil {
		return r, err
	}
	return r, nil
}

const rosterColumns = `id::text, tenant_id::text, structure_id::text, student_id::text,
	academic_year_id::text, status, created_at, updated_at`

// ListRoster lists roster entries of a structure of the session
// tenant. The structure must belong to the tenant.
func (s *Service) ListRoster(ctx context.Context, auth *identity.AuthContext, structureID string, page, pageSize int) (RosterListResponse, error) {
	tenant, err := requirePermission(auth, permStudentRead, permStructureManage)
	if err != nil {
		return RosterListResponse{}, err
	}
	if !isUUID(structureID) {
		return RosterListResponse{}, errNotFound("Academic structure was not found.")
	}
	var structureExists bool
	if err := s.pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM academic_structures WHERE tenant_id = $1 AND id = $2)`,
		tenant, structureID).Scan(&structureExists); err != nil {
		return RosterListResponse{}, fmt.Errorf("academics: find structure: %w", err)
	}
	if !structureExists {
		return RosterListResponse{}, errNotFound("Academic structure was not found.")
	}
	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM roster_memberships WHERE tenant_id = $1 AND structure_id = $2 AND status = 'active'`,
		tenant, structureID).Scan(&total); err != nil {
		return RosterListResponse{}, fmt.Errorf("academics: count roster: %w", err)
	}
	rows, err := s.pool.Query(ctx,
		`SELECT `+rosterColumns+` FROM roster_memberships
		 WHERE tenant_id = $1 AND structure_id = $2 AND status = 'active'
		 ORDER BY created_at ASC, id ASC LIMIT $3 OFFSET $4`,
		tenant, structureID, pageSize, (page-1)*pageSize)
	if err != nil {
		return RosterListResponse{}, fmt.Errorf("academics: list roster: %w", err)
	}
	defer rows.Close()
	data := []RosterEntry{}
	for rows.Next() {
		r, err := scanRoster(rows)
		if err != nil {
			return RosterListResponse{}, fmt.Errorf("academics: scan roster: %w", err)
		}
		data = append(data, r)
	}
	if err := rows.Err(); err != nil {
		return RosterListResponse{}, err
	}
	return RosterListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// AddRoster adds students to a structure roster in the session
// tenant and emits academics.roster.changed in the same
// transaction. The academic year is inherited from the structure:
// the request carries no year of its own. Adding a student who
// is already active is a no-op for that student; re-adding a
// removed student reactivates the membership. The response lists
// the entries for every requested student, active after the call.
func (s *Service) AddRoster(ctx context.Context, auth *identity.AuthContext, structureID string, req RosterAddRequest, correlationID string) (RosterListResponse, error) {
	tenant, err := requirePermission(auth, permStructureManage)
	if err != nil {
		return RosterListResponse{}, err
	}
	if !isUUID(structureID) {
		return RosterListResponse{}, errNotFound("Academic structure was not found.")
	}
	if len(req.StudentIDs) == 0 {
		return RosterListResponse{}, errValidation("student_ids must not be empty")
	}
	seen := map[string]bool{}
	studentIDs := make([]string, 0, len(req.StudentIDs))
	for _, id := range req.StudentIDs {
		if !isUUID(id) {
			return RosterListResponse{}, errValidation("student_ids must be uuids")
		}
		if !seen[id] {
			seen[id] = true
			studentIDs = append(studentIDs, id)
		}
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return RosterListResponse{}, fmt.Errorf("academics: begin add roster tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	st, err := structureByIDTx(ctx, tx, tenant, structureID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return RosterListResponse{}, errNotFound("Academic structure was not found.")
		}
		return RosterListResponse{}, err
	}
	previouslyActive := map[string]bool{}
	rows, err := tx.Query(ctx,
		`SELECT student_id::text FROM roster_memberships
		 WHERE tenant_id = $1 AND structure_id = $2 AND academic_year_id = $3 AND status = 'active'`,
		tenant, structureID, st.AcademicYearID)
	if err != nil {
		return RosterListResponse{}, fmt.Errorf("academics: read roster: %w", err)
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return RosterListResponse{}, fmt.Errorf("academics: scan roster: %w", err)
		}
		previouslyActive[id] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return RosterListResponse{}, err
	}
	added := []string{}
	entries := []RosterEntry{}
	for _, studentID := range studentIDs {
		var r RosterEntry
		err := tx.QueryRow(ctx,
			`INSERT INTO roster_memberships
				(tenant_id, structure_id, student_id, academic_year_id, status, created_by_user_id, updated_by_user_id)
			 VALUES ($1, $2, $3, $4, 'active', $5, $5)
			 ON CONFLICT (tenant_id, structure_id, student_id, academic_year_id)
			 DO UPDATE SET status = 'active', updated_at = now(), updated_by_user_id = EXCLUDED.updated_by_user_id
			 RETURNING `+rosterColumns,
			tenant, structureID, studentID, st.AcademicYearID, auth.User.ID).
			Scan(&r.ID, &r.TenantID, &r.StructureID, &r.StudentID,
				&r.AcademicYearID, &r.Status, &r.CreatedAt, &r.UpdatedAt)
		if err != nil {
			return RosterListResponse{}, fmt.Errorf("academics: add roster entry: %w", err)
		}
		entries = append(entries, r)
		if !previouslyActive[studentID] {
			added = append(added, studentID)
		}
	}
	if len(added) > 0 {
		if err := appendOutboxTx(ctx, tx, events.Event{
			EventID: uuidString(), EventType: "academics.roster.changed", EventVersion: 1,
			TenantID: tenant, OccurredAt: time.Now().UTC(), CorrelationID: correlationID,
			Data: map[string]any{
				"structure_id": structureID, "student_ids": added,
				"change": "added", "academic_year_id": st.AcademicYearID,
			},
		}); err != nil {
			return RosterListResponse{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return RosterListResponse{}, fmt.Errorf("academics: commit add roster tx: %w", err)
	}
	return RosterListResponse{
		Data: entries,
		Pagination: PaginationMeta{
			Page: 1, PageSize: len(entries), TotalItems: len(entries), TotalPages: 1,
		},
	}, nil
}
