// Service is the assessment domain's business logic. Handlers do
// HTTP plumbing only; every rule lives here and is tested through
// the service and through HTTP. Tenant resolution comes from the
// authenticated session, never from a request field (ADR-011):
// every method takes the identity AuthContext and derives the
// tenant from its active membership. Permissions resolve from the
// membership stored server-side (PRODUCT_SCOPE section 4.3).
// Publication freezes marks: once an assessment is approved or
// published, marks entry is rejected and the only way to change a
// mark is the correction path, which keeps history (ADR-013).
package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// Permissions enforced here, per the OpenAPI contract.
const (
	permMarksEnter        = "assessment.marks.enter"
	permMarksModerate     = "assessment.marks.moderate"
	permResultsPublish    = "assessment.results.publish"
	permProfileRead       = "institution.profile.read"
	permConfigManage      = "institution.config.manage"
	permStudentRecordRead = "students.record.read"
)

// Service owns assessment persistence and rules.
type Service struct {
	db           *database.DB
	outbox       *database.PostgresOutbox
	auth         *identity.Service
	studentScope StudentScope
}

// NewService returns a Service bound to db. auth resolves sessions
// and verifies CSRF tokens for the handlers; db must already have
// migrations applied.
func NewService(db *database.DB, auth *identity.Service) *Service {
	return &Service{db: db, outbox: database.NewPostgresOutbox(db), auth: auth}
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

// Auth exposes the identity service the handlers authenticate with.
func (s *Service) Auth() *identity.Service { return s.auth }

func errAssessment(code string, status int, message string) error {
	return apperrors.New("assessment", code, status, message)
}

func errForbidden(permission string) error {
	return apperrors.New("identity", "identity.forbidden", 403, "Permission "+permission+" is required.")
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

func nullableUUID(s *string) any {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	return *s
}

func nullableFloat(f *float64) any {
	if f == nil {
		return nil
	}
	return *f
}

func nullableString(s *string) any {
	if s == nil {
		return nil
	}
	return *s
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

func parseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func formatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

// gradeFor returns the grade for a percentage under a scheme, or
// nil when the scheme is absent or no boundary covers the
// percentage. Boundaries are checked highest-min first so the
// first match wins.
func gradeFor(scheme *GradingScheme, pct float64) *string {
	if scheme == nil {
		return nil
	}
	for _, b := range scheme.Boundaries {
		if pct >= b.MinPercentage && pct <= b.MaxPercentage {
			g := b.Grade
			return &g
		}
	}
	return nil
}

// validateBoundaries checks a boundary list: non-empty, each
// grade named, each range inside 0..100 with min <= max, and no
// two boundaries overlapping, so a percentage maps to exactly
// one grade.
func validateBoundaries(boundaries []GradeBoundary) error {
	if len(boundaries) == 0 {
		return errAssessment("assessment.validation_failed", 400, "at least one grade boundary is required")
	}
	for _, b := range boundaries {
		if strings.TrimSpace(b.Grade) == "" || len(b.Grade) > 8 {
			return errAssessment("assessment.validation_failed", 400, "every grade boundary needs a grade label of at most 8 characters")
		}
		if b.MinPercentage < 0 || b.MinPercentage > 100 || b.MaxPercentage < 0 || b.MaxPercentage > 100 || b.MinPercentage > b.MaxPercentage {
			return errAssessment("assessment.validation_failed", 400, "grade boundaries must lie within 0..100 with min_percentage <= max_percentage")
		}
	}
	for i := range boundaries {
		for j := i + 1; j < len(boundaries); j++ {
			a, b := boundaries[i], boundaries[j]
			if a.MinPercentage <= b.MaxPercentage && b.MinPercentage <= a.MaxPercentage {
				return errAssessment("assessment.validation_failed", 400, "grade boundaries must not overlap")
			}
		}
	}
	return nil
}

func sortBoundaries(boundaries []GradeBoundary) []GradeBoundary {
	out := append([]GradeBoundary(nil), boundaries...)
	sort.Slice(out, func(i, j int) bool { return out[i].MinPercentage > out[j].MinPercentage })
	return out
}

func scanScheme(row pgx.Row) (GradingScheme, error) {
	var s GradingScheme
	var raw []byte
	var createdAt, updatedAt time.Time
	err := row.Scan(&s.ID, &s.TenantID, &s.Name, &raw, &s.PassPercentage, &s.AcademicYearID, &createdAt, &updatedAt)
	if err != nil {
		return s, err
	}
	s.CreatedAt, s.UpdatedAt = createdAt, updatedAt
	if err := json.Unmarshal(raw, &s.Boundaries); err != nil {
		return s, fmt.Errorf("assessment: parse grading boundaries: %w", err)
	}
	if s.Boundaries == nil {
		s.Boundaries = []GradeBoundary{}
	}
	return s, nil
}

func scanAssessment(row pgx.Row) (Assessment, error) {
	var a Assessment
	var heldOn time.Time
	var termID, schemeID *string
	var weightage *float64
	err := row.Scan(&a.ID, &a.TenantID, &a.Title, &a.Kind, &a.SubjectID, &a.StructureID,
		&termID, &schemeID, &a.MaxMarks, &weightage, &heldOn, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return a, err
	}
	a.TermID, a.GradingSchemeID, a.Weightage = termID, schemeID, weightage
	a.HeldOn = formatDate(heldOn)
	return a, nil
}

const assessmentColumns = `id::text, tenant_id::text, title, kind, subject_id::text,
	structure_id::text, term_id::text, grading_scheme_id::text, max_marks,
	weightage, held_on, status, created_at, updated_at`

// assessmentColumnsA is assessmentColumns qualified with the a
// alias, for queries that join assessments to another table.
const assessmentColumnsA = `a.id::text, a.tenant_id::text, a.title, a.kind, a.subject_id::text,
	a.structure_id::text, a.term_id::text, a.grading_scheme_id::text, a.max_marks,
	a.weightage, a.held_on, a.status, a.created_at, a.updated_at`

const markColumns = `id::text, tenant_id::text, assessment_id::text, student_id::text,
	marks, grade, moderated_by_user_id::text, corrected, created_at, updated_at`

// markColumnsM is markColumns qualified with the m alias, for
// queries that join marks to another table.
const markColumnsM = `m.id::text, m.tenant_id::text, m.assessment_id::text, m.student_id::text,
	m.marks, m.grade, m.moderated_by_user_id::text, m.corrected, m.created_at, m.updated_at`

// CreateScheme creates a grading scheme inside the session tenant.
// Grading is tenant configuration (PRODUCT_SCOPE section 5).
func (s *Service) CreateScheme(ctx context.Context, auth *identity.AuthContext, req GradingSchemeCreateRequest, correlationID string) (*GradingScheme, error) {
	tenant, err := requirePermission(auth, permConfigManage)
	if err != nil {
		return nil, err
	}
	_ = correlationID
	if strings.TrimSpace(req.Name) == "" || len(req.Name) > 128 {
		return nil, errAssessment("assessment.validation_failed", 400, "name is required and at most 128 characters")
	}
	if err := validateBoundaries(req.Boundaries); err != nil {
		return nil, err
	}
	if req.PassPercentage < 0 || req.PassPercentage > 100 {
		return nil, errAssessment("assessment.validation_failed", 400, "pass_percentage must be within 0..100")
	}
	if !validUUID(req.AcademicYearID) {
		return nil, errAssessment("assessment.validation_failed", 400, "academic_year_id is not a valid UUID")
	}
	raw, err := json.Marshal(sortBoundaries(req.Boundaries))
	if err != nil {
		return nil, errAssessment("assessment.validation_failed", 400, "boundaries are invalid")
	}
	scheme, err := scanScheme(s.db.Pool().QueryRow(ctx,
		`INSERT INTO grading_schemes (tenant_id, name, boundaries, pass_percentage, academic_year_id)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id::text, tenant_id::text, name, boundaries, pass_percentage,
			academic_year_id::text, created_at, updated_at`,
		tenant, strings.TrimSpace(req.Name), raw, req.PassPercentage, req.AcademicYearID))
	if err != nil {
		return nil, fmt.Errorf("assessment: create grading scheme: %w", err)
	}
	return &scheme, nil
}

// ListSchemes lists grading schemes of the session tenant,
// optionally filtered by academic year.
func (s *Service) ListSchemes(ctx context.Context, auth *identity.AuthContext, academicYearID string, page, pageSize int) (GradingSchemeListResponse, error) {
	tenant, err := requirePermission(auth, permProfileRead)
	if err != nil {
		return GradingSchemeListResponse{}, err
	}
	if academicYearID != "" && !validUUID(academicYearID) {
		return GradingSchemeListResponse{}, errAssessment("assessment.validation_failed", 400, "academic_year_id is not a valid UUID")
	}
	var total int
	var rows pgx.Rows
	if academicYearID == "" {
		if err := s.db.Pool().QueryRow(ctx,
			`SELECT count(*) FROM grading_schemes WHERE tenant_id = $1`, tenant).Scan(&total); err != nil {
			return GradingSchemeListResponse{}, fmt.Errorf("assessment: count grading schemes: %w", err)
		}
		rows, err = s.db.Pool().Query(ctx,
			`SELECT id::text, tenant_id::text, name, boundaries, pass_percentage,
				academic_year_id::text, created_at, updated_at
			 FROM grading_schemes WHERE tenant_id = $1
			 ORDER BY created_at ASC LIMIT $2 OFFSET $3`,
			tenant, pageSize, (page-1)*pageSize)
	} else {
		if err := s.db.Pool().QueryRow(ctx,
			`SELECT count(*) FROM grading_schemes WHERE tenant_id = $1 AND academic_year_id = $2`,
			tenant, academicYearID).Scan(&total); err != nil {
			return GradingSchemeListResponse{}, fmt.Errorf("assessment: count grading schemes: %w", err)
		}
		rows, err = s.db.Pool().Query(ctx,
			`SELECT id::text, tenant_id::text, name, boundaries, pass_percentage,
				academic_year_id::text, created_at, updated_at
			 FROM grading_schemes WHERE tenant_id = $1 AND academic_year_id = $2
			 ORDER BY created_at ASC LIMIT $3 OFFSET $4`,
			tenant, academicYearID, pageSize, (page-1)*pageSize)
	}
	if err != nil {
		return GradingSchemeListResponse{}, fmt.Errorf("assessment: list grading schemes: %w", err)
	}
	defer rows.Close()
	data := []GradingScheme{}
	for rows.Next() {
		scheme, err := scanScheme(rows)
		if err != nil {
			return GradingSchemeListResponse{}, fmt.Errorf("assessment: scan grading scheme: %w", err)
		}
		data = append(data, scheme)
	}
	if err := rows.Err(); err != nil {
		return GradingSchemeListResponse{}, err
	}
	return GradingSchemeListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// GetScheme reads one grading scheme of the session tenant. A
// scheme in another tenant does not exist from this tenant's
// point of view: 404, never 403.
func (s *Service) GetScheme(ctx context.Context, auth *identity.AuthContext, schemeID string) (*GradingScheme, error) {
	tenant, err := requirePermission(auth, permProfileRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(schemeID) {
		return nil, errAssessment("assessment.validation_failed", 400, "scheme id is not a valid UUID")
	}
	scheme, err := scanScheme(s.db.Pool().QueryRow(ctx,
		`SELECT id::text, tenant_id::text, name, boundaries, pass_percentage,
			academic_year_id::text, created_at, updated_at
		 FROM grading_schemes WHERE tenant_id = $1 AND id = $2`, tenant, schemeID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errAssessment("assessment.scheme_not_found", 404, "grading scheme was not found")
		}
		return nil, fmt.Errorf("assessment: find grading scheme: %w", err)
	}
	return &scheme, nil
}

// schemeByID loads one scheme for a tenant that has already
// passed its permission check. It performs no permission check
// itself, so callers with a different permission (marks entry,
// student record read) can resolve a scheme without needing
// institution.profile.read as well.
func (s *Service) schemeByID(ctx context.Context, tenant, schemeID string) (*GradingScheme, error) {
	scheme, err := scanScheme(s.db.Pool().QueryRow(ctx,
		`SELECT id::text, tenant_id::text, name, boundaries, pass_percentage,
			academic_year_id::text, created_at, updated_at
		 FROM grading_schemes WHERE tenant_id = $1 AND id = $2`, tenant, schemeID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errAssessment("assessment.scheme_not_found", 404, "grading scheme was not found")
		}
		return nil, fmt.Errorf("assessment: find grading scheme: %w", err)
	}
	return &scheme, nil
}

// scheme id means the assessment carries no scheme, so grades
// stay null.
func (s *Service) schemeForTx(ctx context.Context, tx pgx.Tx, tenant string, schemeID *string) (*GradingScheme, error) {
	if schemeID == nil {
		return nil, nil
	}
	scheme, err := scanScheme(tx.QueryRow(ctx,
		`SELECT id::text, tenant_id::text, name, boundaries, pass_percentage,
			academic_year_id::text, created_at, updated_at
		 FROM grading_schemes WHERE tenant_id = $1 AND id = $2`, tenant, *schemeID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errAssessment("assessment.scheme_not_found", 404, "grading scheme was not found")
		}
		return nil, fmt.Errorf("assessment: find grading scheme: %w", err)
	}
	return &scheme, nil
}

// CreateAssessment creates an assessment inside the session
// tenant, starting in draft. kind is a label on the one marks
// model (ADR-012), not a second system.
func (s *Service) CreateAssessment(ctx context.Context, auth *identity.AuthContext, req AssessmentCreateRequest, correlationID string) (*Assessment, error) {
	tenant, err := requirePermission(auth, permMarksEnter)
	if err != nil {
		return nil, err
	}
	_ = correlationID
	if strings.TrimSpace(req.Title) == "" || len(req.Title) > 128 {
		return nil, errAssessment("assessment.validation_failed", 400, "title is required and at most 128 characters")
	}
	switch req.Kind {
	case KindTest, KindExam, KindPractical, KindInternal:
	default:
		return nil, errAssessment("assessment.validation_failed", 400, "kind is invalid")
	}
	if !validUUID(req.SubjectID) || !validUUID(req.StructureID) {
		return nil, errAssessment("assessment.validation_failed", 400, "subject_id and structure_id must be valid UUIDs")
	}
	if req.TermID != nil && !validUUID(*req.TermID) {
		return nil, errAssessment("assessment.validation_failed", 400, "term_id is not a valid UUID")
	}
	if req.GradingSchemeID != nil && !validUUID(*req.GradingSchemeID) {
		return nil, errAssessment("assessment.validation_failed", 400, "grading_scheme_id is not a valid UUID")
	}
	if req.MaxMarks < 0 {
		return nil, errAssessment("assessment.validation_failed", 400, "max_marks must be at least 0")
	}
	if req.Weightage != nil && (*req.Weightage < 0 || *req.Weightage > 100) {
		return nil, errAssessment("assessment.validation_failed", 400, "weightage must be within 0..100")
	}
	if _, err := parseDate(req.HeldOn); err != nil {
		return nil, errAssessment("assessment.validation_failed", 400, "held_on must be a date in YYYY-MM-DD form")
	}
	if req.GradingSchemeID != nil {
		if _, err := s.schemeByID(ctx, tenant, *req.GradingSchemeID); err != nil {
			return nil, err
		}
	}
	a, err := scanAssessment(s.db.Pool().QueryRow(ctx,
		`INSERT INTO assessments (tenant_id, title, kind, subject_id, structure_id,
			term_id, grading_scheme_id, max_marks, weightage, held_on, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'draft')
		 RETURNING `+assessmentColumns,
		tenant, strings.TrimSpace(req.Title), req.Kind, req.SubjectID, req.StructureID,
		nullableUUID(req.TermID), nullableUUID(req.GradingSchemeID), req.MaxMarks,
		nullableFloat(req.Weightage), req.HeldOn))
	if err != nil {
		return nil, fmt.Errorf("assessment: create assessment: %w", err)
	}
	return &a, nil
}

// ListAssessments lists assessments of the session tenant with
// optional subject, structure, and status filters.
func (s *Service) ListAssessments(ctx context.Context, auth *identity.AuthContext, subjectID, structureID, status string, page, pageSize int) (AssessmentListResponse, error) {
	tenant, err := requirePermission(auth, permMarksEnter)
	if err != nil {
		return AssessmentListResponse{}, err
	}
	if subjectID != "" && !validUUID(subjectID) {
		return AssessmentListResponse{}, errAssessment("assessment.validation_failed", 400, "subject_id is not a valid UUID")
	}
	if structureID != "" && !validUUID(structureID) {
		return AssessmentListResponse{}, errAssessment("assessment.validation_failed", 400, "structure_id is not a valid UUID")
	}
	switch status {
	case "", StatusDraft, StatusMarksOpen, StatusModerated, StatusApproved, StatusPublished, StatusCorrected:
	default:
		return AssessmentListResponse{}, errAssessment("assessment.validation_failed", 400, "status is invalid")
	}
	where := "WHERE tenant_id = $1"
	args := []any{tenant}
	if subjectID != "" {
		args = append(args, subjectID)
		where += fmt.Sprintf(" AND subject_id = $%d", len(args))
	}
	if structureID != "" {
		args = append(args, structureID)
		where += fmt.Sprintf(" AND structure_id = $%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		where += fmt.Sprintf(" AND status = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx, `SELECT count(*) FROM assessments `+where, args...).Scan(&total); err != nil {
		return AssessmentListResponse{}, fmt.Errorf("assessment: count assessments: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+assessmentColumns+` FROM assessments `+where+
			` ORDER BY held_on ASC, created_at ASC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return AssessmentListResponse{}, fmt.Errorf("assessment: list assessments: %w", err)
	}
	defer rows.Close()
	data := []Assessment{}
	for rows.Next() {
		a, err := scanAssessment(rows)
		if err != nil {
			return AssessmentListResponse{}, fmt.Errorf("assessment: scan assessment: %w", err)
		}
		data = append(data, a)
	}
	if err := rows.Err(); err != nil {
		return AssessmentListResponse{}, err
	}
	return AssessmentListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// assessmentByIDTx loads one assessment inside tx, tenant-scoped.
// A cross-tenant id is a 404, never a 403.
func assessmentByIDTx(ctx context.Context, tx pgx.Tx, tenant, id string) (Assessment, error) {
	a, err := scanAssessment(tx.QueryRow(ctx,
		`SELECT `+assessmentColumns+` FROM assessments WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return a, errAssessment("assessment.assessment_not_found", 404, "assessment was not found")
		}
		return a, fmt.Errorf("assessment: find assessment: %w", err)
	}
	return a, nil
}

// GetAssessment reads one assessment of the session tenant.
func (s *Service) GetAssessment(ctx context.Context, auth *identity.AuthContext, id string) (*Assessment, error) {
	tenant, err := requirePermission(auth, permMarksEnter)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errAssessment("assessment.validation_failed", 400, "assessment id is not a valid UUID")
	}
	a, err := scanAssessment(s.db.Pool().QueryRow(ctx,
		`SELECT `+assessmentColumns+` FROM assessments WHERE tenant_id = $1 AND id = $2`, tenant, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errAssessment("assessment.assessment_not_found", 404, "assessment was not found")
		}
		return nil, fmt.Errorf("assessment: find assessment: %w", err)
	}
	return &a, nil
}

// UpdateAssessment updates allowlisted fields of an assessment.
// Publication uses the publish endpoint, not this field: a status
// of published or corrected is rejected here. Moving to moderated
// runs moderation (grades, moderator); moving to approved runs
// approval (moderated only, emits the approval event). Any other
// change on an approved, published, or corrected assessment is a
// 409: published results are frozen.
func (s *Service) UpdateAssessment(ctx context.Context, auth *identity.AuthContext, id string, req AssessmentUpdateRequest, correlationID string) (*Assessment, error) {
	tenant, err := requirePermission(auth, permMarksModerate)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errAssessment("assessment.validation_failed", 400, "assessment id is not a valid UUID")
	}
	if req.Title != nil && (strings.TrimSpace(*req.Title) == "" || len(*req.Title) > 128) {
		return nil, errAssessment("assessment.validation_failed", 400, "title must be non-empty and at most 128 characters")
	}
	if req.HeldOn != nil {
		if _, err := parseDate(*req.HeldOn); err != nil {
			return nil, errAssessment("assessment.validation_failed", 400, "held_on must be a date in YYYY-MM-DD form")
		}
	}
	if req.MaxMarks != nil && *req.MaxMarks < 0 {
		return nil, errAssessment("assessment.validation_failed", 400, "max_marks must be at least 0")
	}
	if req.Weightage != nil && (*req.Weightage < 0 || *req.Weightage > 100) {
		return nil, errAssessment("assessment.validation_failed", 400, "weightage must be within 0..100")
	}
	if req.Status != nil {
		switch *req.Status {
		case StatusDraft, StatusMarksOpen, StatusModerated, StatusApproved:
		default:
			return nil, errAssessment("assessment.validation_failed", 400, "status is invalid; publication uses the publish endpoint")
		}
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessment: begin update tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	a, err := assessmentByIDTx(ctx, tx, tenant, id)
	if err != nil {
		return nil, err
	}
	switch a.Status {
	case StatusApproved, StatusPublished, StatusCorrected:
		return nil, errAssessment("assessment.invalid_status", 409, "an approved or published assessment cannot be changed here")
	}
	if req.Status != nil {
		switch *req.Status {
		case StatusModerated:
			if err := s.moderateTx(ctx, tx, tenant, &a, auth.User.ID); err != nil {
				return nil, err
			}
		case StatusApproved:
			if err := s.approveTx(ctx, tx, tenant, &a, auth.User.ID, correlationID); err != nil {
				return nil, err
			}
		}
	}
	sets := []string{}
	args := []any{tenant, id}
	if req.Title != nil {
		args = append(args, strings.TrimSpace(*req.Title))
		sets = append(sets, fmt.Sprintf("title = $%d", len(args)))
	}
	if req.HeldOn != nil {
		args = append(args, *req.HeldOn)
		sets = append(sets, fmt.Sprintf("held_on = $%d", len(args)))
	}
	if req.MaxMarks != nil {
		args = append(args, *req.MaxMarks)
		sets = append(sets, fmt.Sprintf("max_marks = $%d", len(args)))
	}
	if req.Weightage != nil {
		args = append(args, *req.Weightage)
		sets = append(sets, fmt.Sprintf("weightage = $%d", len(args)))
	}
	if req.Status != nil && (*req.Status == StatusDraft || *req.Status == StatusMarksOpen) {
		args = append(args, *req.Status)
		sets = append(sets, fmt.Sprintf("status = $%d", len(args)))
	}
	if len(sets) > 0 {
		// Reverting from moderated clears the per-mark grades.
		if req.Status != nil && (*req.Status == StatusDraft || *req.Status == StatusMarksOpen) && a.Status == StatusModerated {
			if _, err := tx.Exec(ctx,
				`UPDATE marks SET grade = NULL, moderated_by_user_id = NULL
				 WHERE tenant_id = $1 AND assessment_id = $2`, tenant, id); err != nil {
				return nil, fmt.Errorf("assessment: clear moderation on revert: %w", err)
			}
		}
		if _, err := tx.Exec(ctx,
			`UPDATE assessments SET `+strings.Join(sets, ", ")+`, updated_at = now()
			 WHERE tenant_id = $1 AND id = $2`, args...); err != nil {
			return nil, fmt.Errorf("assessment: update assessment: %w", err)
		}
	}
	updated, err := assessmentByIDTx(ctx, tx, tenant, id)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("assessment: commit update tx: %w", err)
	}
	return &updated, nil
}

// validateMarkEntry checks one entry against the assessment's max
// marks: absent entries carry no value, present entries carry a
// value inside 0..max_marks. Absent is never stored as zero.
func validateMarkEntry(e MarkEntry, maxMarks float64) error {
	if !validUUID(e.StudentID) {
		return errAssessment("assessment.validation_failed", 400, "student_id is not a valid UUID")
	}
	if e.Absent {
		if e.Marks != nil {
			return errAssessment("assessment.validation_failed", 400, "an absent mark carries no value")
		}
		return nil
	}
	if e.Marks == nil {
		return errAssessment("assessment.validation_failed", 400, "a present mark needs a value")
	}
	if *e.Marks < 0 || *e.Marks > maxMarks {
		return errAssessment("assessment.validation_failed", 400, "marks must be within 0..max_marks")
	}
	return nil
}

// EnterMarks enters marks for an assessment. Resubmitting replaces
// the marks for the students listed, in one transaction, and emits
// assessment.marks.entered in the same transaction. Marks cannot
// be entered once the assessment is approved or published; the
// correction path is the only way to change a mark after that.
// Entering marks for a moderated assessment reverts it to
// marks_open and clears the moderation, because the moderated
// grades no longer describe the marks.
func (s *Service) EnterMarks(ctx context.Context, auth *identity.AuthContext, assessmentID string, req MarkEntryRequest, correlationID string) (MarkListResponse, error) {
	tenant, err := requirePermission(auth, permMarksEnter)
	if err != nil {
		return MarkListResponse{}, err
	}
	if !validUUID(assessmentID) {
		return MarkListResponse{}, errAssessment("assessment.validation_failed", 400, "assessment id is not a valid UUID")
	}
	if len(req.Marks) == 0 {
		return MarkListResponse{}, errAssessment("assessment.validation_failed", 400, "at least one mark is required")
	}
	seen := map[string]bool{}
	for _, e := range req.Marks {
		if seen[e.StudentID] {
			return MarkListResponse{}, errAssessment("assessment.validation_failed", 400, "one entry per student")
		}
		seen[e.StudentID] = true
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return MarkListResponse{}, fmt.Errorf("assessment: begin marks tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	a, err := assessmentByIDTx(ctx, tx, tenant, assessmentID)
	if err != nil {
		return MarkListResponse{}, err
	}
	switch a.Status {
	case StatusApproved, StatusPublished, StatusCorrected:
		return MarkListResponse{}, errAssessment("assessment.invalid_status", 409, "marks cannot be entered once the assessment is approved or published")
	}
	for _, e := range req.Marks {
		if err := validateMarkEntry(e, a.MaxMarks); err != nil {
			return MarkListResponse{}, err
		}
	}
	for _, e := range req.Marks {
		status := MarkPresent
		if e.Absent {
			status = MarkAbsent
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO marks (tenant_id, assessment_id, student_id, marks, status, grade, moderated_by_user_id, corrected)
			 VALUES ($1, $2, $3, $4, $5, NULL, NULL, false)
			 ON CONFLICT (tenant_id, assessment_id, student_id)
			 DO UPDATE SET marks = EXCLUDED.marks, status = EXCLUDED.status,
				grade = NULL, moderated_by_user_id = NULL, corrected = false, updated_at = now()`,
			tenant, assessmentID, e.StudentID, nullableFloat(e.Marks), status); err != nil {
			return MarkListResponse{}, fmt.Errorf("assessment: enter mark: %w", err)
		}
	}
	if a.Status == StatusModerated {
		if _, err := tx.Exec(ctx,
			`UPDATE assessments SET status = 'marks_open', updated_at = now()
			 WHERE tenant_id = $1 AND id = $2`, tenant, assessmentID); err != nil {
			return MarkListResponse{}, fmt.Errorf("assessment: revert moderation: %w", err)
		}
	} else if a.Status == StatusDraft {
		if _, err := tx.Exec(ctx,
			`UPDATE assessments SET status = 'marks_open', updated_at = now()
			 WHERE tenant_id = $1 AND id = $2`, tenant, assessmentID); err != nil {
			return MarkListResponse{}, fmt.Errorf("assessment: open marks: %w", err)
		}
	}
	if err := s.outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "assessment.marks.entered", EventVersion: 1,
		TenantID: tenant, OccurredAt: time.Now().UTC(), CorrelationID: correlationID,
		Data: map[string]any{
			"assessment_id": assessmentID, "entered_by_user_id": auth.User.ID,
			"student_count": len(req.Marks),
		},
	}); err != nil {
		return MarkListResponse{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return MarkListResponse{}, fmt.Errorf("assessment: commit marks tx: %w", err)
	}
	return s.ListMarks(ctx, auth, assessmentID, 1, len(req.Marks))
}

// ListMarks lists marks of an assessment of the session tenant.
func (s *Service) ListMarks(ctx context.Context, auth *identity.AuthContext, assessmentID string, page, pageSize int) (MarkListResponse, error) {
	tenant, err := requirePermission(auth, permMarksEnter)
	if err != nil {
		return MarkListResponse{}, err
	}
	if !validUUID(assessmentID) {
		return MarkListResponse{}, errAssessment("assessment.validation_failed", 400, "assessment id is not a valid UUID")
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM assessments WHERE tenant_id = $1 AND id = $2`, tenant, assessmentID).Scan(&total); err != nil {
		return MarkListResponse{}, fmt.Errorf("assessment: find assessment: %w", err)
	}
	if total == 0 {
		return MarkListResponse{}, errAssessment("assessment.assessment_not_found", 404, "assessment was not found")
	}
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM marks WHERE tenant_id = $1 AND assessment_id = $2`,
		tenant, assessmentID).Scan(&total); err != nil {
		return MarkListResponse{}, fmt.Errorf("assessment: count marks: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+markColumns+`, status FROM marks
		 WHERE tenant_id = $1 AND assessment_id = $2
		 ORDER BY student_id ASC LIMIT $3 OFFSET $4`,
		tenant, assessmentID, pageSize, (page-1)*pageSize)
	if err != nil {
		return MarkListResponse{}, fmt.Errorf("assessment: list marks: %w", err)
	}
	defer rows.Close()
	data, err := scanMarks(rows)
	if err != nil {
		return MarkListResponse{}, err
	}
	return MarkListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

func scanMarks(rows pgx.Rows) ([]Mark, error) {
	data := []Mark{}
	for rows.Next() {
		var m Mark
		var moderatedBy *string
		var status string
		if err := rows.Scan(&m.ID, &m.TenantID, &m.AssessmentID, &m.StudentID, &m.Marks,
			&m.Grade, &moderatedBy, &m.Corrected, &m.CreatedAt, &m.UpdatedAt, &status); err != nil {
			return nil, fmt.Errorf("assessment: scan mark: %w", err)
		}
		m.ModeratedByUserID = moderatedBy
		m.Absent = status == MarkAbsent
		data = append(data, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return data, nil
}

// marksForTx loads the marks of an assessment inside tx, ordered
// by student, with their stored status.
func marksForTx(ctx context.Context, tx pgx.Tx, tenant, assessmentID string) ([]Mark, []string, error) {
	rows, err := tx.Query(ctx,
		`SELECT `+markColumns+`, status FROM marks
		 WHERE tenant_id = $1 AND assessment_id = $2 ORDER BY student_id ASC`,
		tenant, assessmentID)
	if err != nil {
		return nil, nil, fmt.Errorf("assessment: list marks: %w", err)
	}
	defer rows.Close()
	var marks []Mark
	var statuses []string
	for rows.Next() {
		var m Mark
		var moderatedBy *string
		var status string
		if err := rows.Scan(&m.ID, &m.TenantID, &m.AssessmentID, &m.StudentID, &m.Marks,
			&m.Grade, &moderatedBy, &m.Corrected, &m.CreatedAt, &m.UpdatedAt, &status); err != nil {
			return nil, nil, fmt.Errorf("assessment: scan mark: %w", err)
		}
		m.ModeratedByUserID = moderatedBy
		m.Absent = status == MarkAbsent
		marks = append(marks, m)
		statuses = append(statuses, status)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return marks, statuses, nil
}

// moderateTx moderates the marks of an assessment inside tx: every
// present mark gets a grade from the assessment's grading scheme
// (when one is set) and the moderator is recorded. The assessment
// must be in draft or marks_open and hold at least one mark.
func (s *Service) moderateTx(ctx context.Context, tx pgx.Tx, tenant string, a *Assessment, moderatorID string) error {
	if a.Status != StatusDraft && a.Status != StatusMarksOpen {
		return errAssessment("assessment.invalid_status", 409, "only assessments with entered marks may be moderated")
	}
	marks, statuses, err := marksForTx(ctx, tx, tenant, a.ID)
	if err != nil {
		return err
	}
	if len(marks) == 0 {
		return errAssessment("assessment.invalid_status", 409, "only assessments with entered marks may be moderated")
	}
	scheme, err := s.schemeForTx(ctx, tx, tenant, a.GradingSchemeID)
	if err != nil {
		return err
	}
	for i, m := range marks {
		var grade *string
		if statuses[i] == MarkPresent && m.Marks != nil && a.MaxMarks > 0 {
			grade = gradeFor(scheme, *m.Marks/a.MaxMarks*100)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE marks SET grade = $1, moderated_by_user_id = $2, updated_at = now()
			 WHERE tenant_id = $3 AND id = $4`,
			nullableString(grade), moderatorID, tenant, m.ID); err != nil {
			return fmt.Errorf("assessment: moderate mark: %w", err)
		}
	}
	if _, err := tx.Exec(ctx,
		`UPDATE assessments SET status = 'moderated', updated_at = now()
		 WHERE tenant_id = $1 AND id = $2`, tenant, a.ID); err != nil {
		return fmt.Errorf("assessment: moderate assessment: %w", err)
	}
	a.Status = StatusModerated
	return nil
}

// Moderate moderates the marks of an assessment and records the
// moderator. No event is contracted for moderation.
func (s *Service) Moderate(ctx context.Context, auth *identity.AuthContext, id string, correlationID string) (*Assessment, error) {
	tenant, err := requirePermission(auth, permMarksModerate)
	if err != nil {
		return nil, err
	}
	_ = correlationID
	if !validUUID(id) {
		return nil, errAssessment("assessment.validation_failed", 400, "assessment id is not a valid UUID")
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessment: begin moderate tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	a, err := assessmentByIDTx(ctx, tx, tenant, id)
	if err != nil {
		return nil, err
	}
	if err := s.moderateTx(ctx, tx, tenant, &a, auth.User.ID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("assessment: commit moderate tx: %w", err)
	}
	return &a, nil
}

// approveTx approves moderated marks inside tx and emits
// assessment.marks.approved in the same transaction.
func (s *Service) approveTx(ctx context.Context, tx pgx.Tx, tenant string, a *Assessment, approverID, correlationID string) error {
	if a.Status != StatusModerated {
		return errAssessment("assessment.invalid_status", 409, "only moderated assessments may be approved")
	}
	if _, err := tx.Exec(ctx,
		`UPDATE assessments SET status = 'approved', updated_at = now()
		 WHERE tenant_id = $1 AND id = $2`, tenant, a.ID); err != nil {
		return fmt.Errorf("assessment: approve assessment: %w", err)
	}
	a.Status = StatusApproved
	return s.outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "assessment.marks.approved", EventVersion: 1,
		TenantID: tenant, OccurredAt: time.Now().UTC(), CorrelationID: correlationID,
		Data: map[string]any{
			"assessment_id": a.ID, "approved_by_user_id": approverID,
		},
	})
}

// Approve approves the moderated marks of an assessment, readying
// it for publication.
func (s *Service) Approve(ctx context.Context, auth *identity.AuthContext, id string, correlationID string) (*Assessment, error) {
	tenant, err := requirePermission(auth, permMarksModerate)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errAssessment("assessment.validation_failed", 400, "assessment id is not a valid UUID")
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessment: begin approve tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	a, err := assessmentByIDTx(ctx, tx, tenant, id)
	if err != nil {
		return nil, err
	}
	if err := s.approveTx(ctx, tx, tenant, &a, auth.User.ID, correlationID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("assessment: commit approve tx: %w", err)
	}
	return &a, nil
}

// Publish publishes the results of an approved assessment, making
// them visible to students and parents, and emits
// assessment.results.published in the same transaction.
// Publication freezes marks: entry is rejected from here on.
func (s *Service) Publish(ctx context.Context, auth *identity.AuthContext, id string, correlationID string) (*Assessment, error) {
	tenant, err := requirePermission(auth, permResultsPublish)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errAssessment("assessment.validation_failed", 400, "assessment id is not a valid UUID")
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessment: begin publish tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	a, err := assessmentByIDTx(ctx, tx, tenant, id)
	if err != nil {
		return nil, err
	}
	if a.Status != StatusApproved {
		return nil, errAssessment("assessment.invalid_status", 409, "only approved assessments may be published")
	}
	if _, err := tx.Exec(ctx,
		`UPDATE assessments SET status = 'published', updated_at = now()
		 WHERE tenant_id = $1 AND id = $2`, tenant, a.ID); err != nil {
		return nil, fmt.Errorf("assessment: publish assessment: %w", err)
	}
	a.Status = StatusPublished
	if err := s.outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "assessment.results.published", EventVersion: 1,
		TenantID: tenant, OccurredAt: time.Now().UTC(), CorrelationID: correlationID,
		Data: map[string]any{
			"assessment_id": a.ID, "structure_id": a.StructureID,
			"published_by_user_id": auth.User.ID,
		},
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("assessment: commit publish tx: %w", err)
	}
	return &a, nil
}

// CorrectMark corrects a mark after publication. The previous
// value stays in mark_corrections, the mark is flagged corrected,
// its grade is recomputed, and the assessment moves to corrected.
// The correction and the assessment.marks.corrected event land in
// the same transaction. Marks on an unpublished assessment are
// corrected by re-entering them, not here.
func (s *Service) CorrectMark(ctx context.Context, auth *identity.AuthContext, markID string, req MarkCorrectRequest, correlationID string) (*Mark, error) {
	tenant, err := requirePermission(auth, permMarksModerate)
	if err != nil {
		return nil, err
	}
	if !validUUID(markID) {
		return nil, errAssessment("assessment.validation_failed", 400, "mark id is not a valid UUID")
	}
	if strings.TrimSpace(req.Reason) == "" || len(req.Reason) > 1000 {
		return nil, errAssessment("assessment.validation_failed", 400, "reason is required and at most 1000 characters")
	}
	if req.Absent && req.Marks != nil {
		return nil, errAssessment("assessment.validation_failed", 400, "an absent correction carries no value")
	}
	if !req.Absent && req.Marks == nil {
		return nil, errAssessment("assessment.validation_failed", 400, "a present correction needs a value")
	}
	if req.Marks != nil && *req.Marks < 0 {
		return nil, errAssessment("assessment.validation_failed", 400, "marks must be at least 0")
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("assessment: begin correction tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var m Mark
	var status string
	if err := tx.QueryRow(ctx,
		`SELECT `+markColumns+`, status FROM marks WHERE tenant_id = $1 AND id = $2`,
		tenant, markID).Scan(&m.ID, &m.TenantID, &m.AssessmentID, &m.StudentID, &m.Marks,
		&m.Grade, &m.ModeratedByUserID, &m.Corrected, &m.CreatedAt, &m.UpdatedAt, &status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errAssessment("assessment.mark_not_found", 404, "mark was not found")
		}
		return nil, fmt.Errorf("assessment: find mark: %w", err)
	}
	a, err := assessmentByIDTx(ctx, tx, tenant, m.AssessmentID)
	if err != nil {
		return nil, err
	}
	if a.Status != StatusPublished && a.Status != StatusCorrected {
		return nil, errAssessment("assessment.invalid_status", 409, "marks may be corrected only after publication")
	}
	if req.Marks != nil && *req.Marks > a.MaxMarks {
		return nil, errAssessment("assessment.validation_failed", 400, "marks must be within 0..max_marks")
	}
	newStatus := MarkPresent
	if req.Absent {
		newStatus = MarkAbsent
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO mark_corrections (tenant_id, mark_id, assessment_id, student_id,
			previous_marks, previous_status, new_marks, new_status, reason, corrected_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		tenant, markID, m.AssessmentID, m.StudentID, nullableFloat(m.Marks), status,
		nullableFloat(req.Marks), newStatus, strings.TrimSpace(req.Reason), auth.User.ID); err != nil {
		return nil, fmt.Errorf("assessment: record correction: %w", err)
	}
	scheme, err := s.schemeForTx(ctx, tx, tenant, a.GradingSchemeID)
	if err != nil {
		return nil, err
	}
	var grade *string
	if newStatus == MarkPresent && req.Marks != nil && a.MaxMarks > 0 {
		grade = gradeFor(scheme, *req.Marks/a.MaxMarks*100)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE marks SET marks = $1, status = $2, grade = $3, corrected = true, updated_at = now()
		 WHERE tenant_id = $4 AND id = $5`,
		nullableFloat(req.Marks), newStatus, nullableString(grade), tenant, markID); err != nil {
		return nil, fmt.Errorf("assessment: apply correction: %w", err)
	}
	if _, err := tx.Exec(ctx,
		`UPDATE assessments SET status = 'corrected', updated_at = now()
		 WHERE tenant_id = $1 AND id = $2`, tenant, a.ID); err != nil {
		return nil, fmt.Errorf("assessment: mark assessment corrected: %w", err)
	}
	if err := s.outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "assessment.marks.corrected", EventVersion: 1,
		TenantID: tenant, OccurredAt: time.Now().UTC(), CorrelationID: correlationID,
		Data: map[string]any{
			"mark_id": markID, "assessment_id": m.AssessmentID,
			"student_id": m.StudentID, "corrected_by_user_id": auth.User.ID,
		},
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("assessment: commit correction tx: %w", err)
	}
	// Re-read the corrected mark so the response carries the stored row.
	updated, err := s.markByID(ctx, auth, markID)
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *Service) markByID(ctx context.Context, auth *identity.AuthContext, markID string) (*Mark, error) {
	tenant, err := requirePermission(auth, permMarksModerate)
	if err != nil {
		return nil, err
	}
	var m Mark
	var status string
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT `+markColumns+`, status FROM marks WHERE tenant_id = $1 AND id = $2`,
		tenant, markID).Scan(&m.ID, &m.TenantID, &m.AssessmentID, &m.StudentID, &m.Marks,
		&m.Grade, &m.ModeratedByUserID, &m.Corrected, &m.CreatedAt, &m.UpdatedAt, &status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errAssessment("assessment.mark_not_found", 404, "mark was not found")
		}
		return nil, fmt.Errorf("assessment: find mark: %w", err)
	}
	m.Absent = status == MarkAbsent
	return &m, nil
}

// CorrectionHistory returns the correction rows for one mark,
// oldest first. It is a read helper for tests and for a future
// correction-history endpoint; the contract has no such endpoint
// yet, so it is not wired to HTTP.
func (s *Service) CorrectionHistory(ctx context.Context, auth *identity.AuthContext, markID string) ([]MarkCorrection, error) {
	tenant, err := requirePermission(auth, permMarksModerate)
	if err != nil {
		return nil, err
	}
	if !validUUID(markID) {
		return nil, errAssessment("assessment.validation_failed", 400, "mark id is not a valid UUID")
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT id::text, tenant_id::text, mark_id::text, assessment_id::text, student_id::text,
			previous_marks, previous_status, new_marks, new_status, reason,
			corrected_by_user_id::text, created_at
		 FROM mark_corrections WHERE tenant_id = $1 AND mark_id = $2 ORDER BY created_at ASC`,
		tenant, markID)
	if err != nil {
		return nil, fmt.Errorf("assessment: list corrections: %w", err)
	}
	defer rows.Close()
	out := []MarkCorrection{}
	for rows.Next() {
		var c MarkCorrection
		if err := rows.Scan(&c.ID, &c.TenantID, &c.MarkID, &c.AssessmentID, &c.StudentID,
			&c.PreviousMarks, &c.PreviousStatus, &c.NewMarks, &c.NewStatus, &c.Reason,
			&c.CorrectedByUserID, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("assessment: scan correction: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// weightedPercentage is the weightage-weighted mean percentage of
// present marks. Absent and excused marks are excluded, never
// counted as zero. Weightage defaults to 1 when unset.
func weightedPercentage(entries []struct {
	Pct    float64
	Weight float64
}) *float64 {
	var num, den float64
	for _, e := range entries {
		w := e.Weight
		if w <= 0 {
			w = 1
		}
		num += e.Pct * w
		den += w
	}
	if den == 0 {
		return nil
	}
	pct := num / den
	return &pct
}

// publishedMarksForStudent loads a student's marks on published or
// corrected assessments in the tenant, with the assessment row
// attached, optionally restricted to one term.
func (s *Service) publishedMarksForStudent(ctx context.Context, tenant, studentID string, termID *string) ([]Mark, []Assessment, error) {
	where := `WHERE m.tenant_id = $1 AND m.student_id = $2
		AND a.status IN ('published', 'corrected')`
	args := []any{tenant, studentID}
	if termID != nil {
		args = append(args, *termID)
		where += fmt.Sprintf(" AND a.term_id = $%d", len(args))
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+markColumnsM+`, m.status,
			`+assessmentColumnsA+`
		 FROM marks m JOIN assessments a ON a.id = m.assessment_id AND a.tenant_id = m.tenant_id
		 `+where+` ORDER BY a.held_on ASC, a.created_at ASC`,
		args...)
	if err != nil {
		return nil, nil, fmt.Errorf("assessment: list published marks: %w", err)
	}
	defer rows.Close()
	var marks []Mark
	var assessments []Assessment
	for rows.Next() {
		var m Mark
		var moderatedBy *string
		var mStatus string
		var a Assessment
		var heldOn time.Time
		var termIDVal, schemeID *string
		var weightage *float64
		if err := rows.Scan(&m.ID, &m.TenantID, &m.AssessmentID, &m.StudentID, &m.Marks,
			&m.Grade, &moderatedBy, &m.Corrected, &m.CreatedAt, &m.UpdatedAt, &mStatus,
			&a.ID, &a.TenantID, &a.Title, &a.Kind, &a.SubjectID, &a.StructureID,
			&termIDVal, &schemeID, &a.MaxMarks, &weightage, &heldOn, &a.Status, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, nil, fmt.Errorf("assessment: scan published mark: %w", err)
		}
		m.ModeratedByUserID = moderatedBy
		m.Absent = mStatus == MarkAbsent
		a.TermID, a.GradingSchemeID, a.Weightage = termIDVal, schemeID, weightage
		a.HeldOn = formatDate(heldOn)
		marks = append(marks, m)
		assessments = append(assessments, a)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return marks, assessments, nil
}

// ReportCards reads report cards for one student in one term.
// Only published assessments appear. Rank is the competition
// rank of the student's weighted total within the structure for
// the term: ties share a rank, the next rank skips. Rank is null
// when the student's term assessments span more than one
// structure, because a rank across structures is meaningless, or
// when the student has no present marks to rank.
func (s *Service) ReportCards(ctx context.Context, auth *identity.AuthContext, studentID, termID string, page, pageSize int) (ReportCardListResponse, error) {
	tenant, err := requirePermission(auth, permStudentRecordRead)
	if err != nil {
		return ReportCardListResponse{}, err
	}
	if !validUUID(studentID) || !validUUID(termID) {
		return ReportCardListResponse{}, errAssessment("assessment.validation_failed", 400, "student_id and term_id are required and must be valid UUIDs")
	}
	visible, err := s.studentVisible(ctx, tenant, auth, studentID)
	if err != nil {
		return ReportCardListResponse{}, err
	}
	if !visible {
		return ReportCardListResponse{}, errAssessment("assessment.not_found", 404, "Student was not found.")
	}
	marks, assessments, err := s.publishedMarksForStudent(ctx, tenant, studentID, &termID)
	if err != nil {
		return ReportCardListResponse{}, err
	}
	if marks == nil {
		marks = []Mark{}
	}
	card := ReportCard{StudentID: studentID, TermID: termID, Assessments: marks}
	var entries []struct {
		Pct    float64
		Weight float64
	}
	var schemeID *string
	for i, m := range marks {
		a := assessments[i]
		if schemeID == nil && a.GradingSchemeID != nil {
			schemeID = a.GradingSchemeID
		}
		if m.Marks != nil && a.MaxMarks > 0 {
			w := 1.0
			if a.Weightage != nil {
				w = *a.Weightage
			}
			entries = append(entries, struct {
				Pct    float64
				Weight float64
			}{Pct: *m.Marks / a.MaxMarks * 100, Weight: w})
		}
	}
	card.OverallPercentage = weightedPercentage(entries)
	if card.OverallPercentage != nil && schemeID != nil {
		scheme, err := s.schemeByID(ctx, tenant, *schemeID)
		if err == nil {
			card.OverallGrade = gradeFor(scheme, *card.OverallPercentage)
		}
	}
	structures := map[string]bool{}
	for _, a := range assessments {
		structures[a.StructureID] = true
	}
	if len(structures) == 1 && card.OverallPercentage != nil {
		var structureID string
		for id := range structures {
			structureID = id
		}
		rank, err := s.competitionRank(ctx, tenant, structureID, termID, studentID, *card.OverallPercentage)
		if err != nil {
			return ReportCardListResponse{}, err
		}
		card.Rank = rank
	}
	return ReportCardListResponse{
		Data:       []ReportCard{card},
		Pagination: paginate(page, pageSize, 1),
	}, nil
}

// competitionRank returns the competition rank (1 + the number of
// students with a strictly higher weighted total) of a student
// within one structure and term, considering only published
// assessments with present marks.
func (s *Service) competitionRank(ctx context.Context, tenant, structureID, termID, studentID string, studentPct float64) (*int, error) {
	rows, err := s.db.Pool().Query(ctx,
		`SELECT m.student_id::text, m.marks, a.max_marks, a.weightage
		 FROM marks m JOIN assessments a ON a.id = m.assessment_id AND a.tenant_id = m.tenant_id
		 WHERE m.tenant_id = $1 AND a.structure_id = $2 AND a.term_id = $3
			AND a.status IN ('published', 'corrected') AND m.status = 'present' AND m.marks IS NOT NULL`,
		tenant, structureID, termID)
	if err != nil {
		return nil, fmt.Errorf("assessment: rank query: %w", err)
	}
	defer rows.Close()
	totals := map[string][]struct {
		Pct    float64
		Weight float64
	}{}
	for rows.Next() {
		var sid string
		var marksVal, maxMarks float64
		var weightage *float64
		if err := rows.Scan(&sid, &marksVal, &maxMarks, &weightage); err != nil {
			return nil, fmt.Errorf("assessment: scan rank row: %w", err)
		}
		if maxMarks <= 0 {
			continue
		}
		w := 1.0
		if weightage != nil {
			w = *weightage
		}
		totals[sid] = append(totals[sid], struct {
			Pct    float64
			Weight float64
		}{Pct: marksVal / maxMarks * 100, Weight: w})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if _, ok := totals[studentID]; !ok {
		return nil, nil
	}
	rank := 1
	for sid, entries := range totals {
		if sid == studentID {
			continue
		}
		if pct := weightedPercentage(entries); pct != nil && *pct > studentPct {
			rank++
		}
	}
	return &rank, nil
}

// Transcript reads a transcript for one student in one academic
// year. Only published assessments appear. The academic year is
// resolved through the assessment's grading scheme: an assessment
// with a scheme counts when the scheme's academic year matches,
// and an assessment without a scheme counts because no year can
// be attributed to it. This is a documented limitation until the
// institution academic-calendar tables exist (no terms or
// academic-year table in this branch yet). An own-scope caller
// (parent/student) asking for another family's child gets 404;
// other callers still get an empty transcript for an unknown
// student id.
func (s *Service) Transcript(ctx context.Context, auth *identity.AuthContext, studentID, academicYearID string) (*Transcript, error) {
	tenant, err := requirePermission(auth, permStudentRecordRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(studentID) {
		return nil, errAssessment("assessment.validation_failed", 400, "student id is not a valid UUID")
	}
	if !validUUID(academicYearID) {
		return nil, errAssessment("assessment.validation_failed", 400, "academic_year_id is required and must be a valid UUID")
	}
	visible, err := s.studentVisible(ctx, tenant, auth, studentID)
	if err != nil {
		return nil, err
	}
	if !visible {
		return nil, errAssessment("assessment.not_found", 404, "Student was not found.")
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT m.assessment_id::text, a.subject_id::text, a.title, a.max_marks,
			m.marks, m.grade, m.status,
			`+assessmentColumnsA+`
		 FROM marks m JOIN assessments a ON a.id = m.assessment_id AND a.tenant_id = m.tenant_id
		 LEFT JOIN grading_schemes gs ON gs.id = a.grading_scheme_id AND gs.tenant_id = a.tenant_id
		 WHERE m.tenant_id = $1 AND m.student_id = $2
			AND a.status IN ('published', 'corrected')
			AND (gs.id IS NULL OR gs.academic_year_id = $3)
		 ORDER BY a.held_on ASC, a.created_at ASC`,
		tenant, studentID, academicYearID)
	if err != nil {
		return nil, fmt.Errorf("assessment: transcript query: %w", err)
	}
	defer rows.Close()
	t := &Transcript{StudentID: studentID, AcademicYearID: academicYearID, Assessments: []TranscriptAssessment{}}
	var entries []struct {
		Pct    float64
		Weight float64
	}
	var schemeID *string
	for rows.Next() {
		var ta TranscriptAssessment
		var mStatus string
		var a Assessment
		var heldOn time.Time
		var termIDVal, aSchemeID *string
		var weightage *float64
		if err := rows.Scan(&ta.AssessmentID, &ta.SubjectID, &ta.Title, &ta.MaxMarks,
			&ta.Marks, &ta.Grade, &mStatus,
			&a.ID, &a.TenantID, &a.Title, &a.Kind, &a.SubjectID, &a.StructureID,
			&termIDVal, &aSchemeID, &a.MaxMarks, &weightage, &heldOn, &a.Status, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, fmt.Errorf("assessment: scan transcript row: %w", err)
		}
		ta.Absent = mStatus == MarkAbsent
		t.Assessments = append(t.Assessments, ta)
		if schemeID == nil && aSchemeID != nil {
			schemeID = aSchemeID
		}
		if ta.Marks != nil && ta.MaxMarks > 0 {
			w := 1.0
			if weightage != nil {
				w = *weightage
			}
			entries = append(entries, struct {
				Pct    float64
				Weight float64
			}{Pct: *ta.Marks / ta.MaxMarks * 100, Weight: w})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	t.OverallPercentage = weightedPercentage(entries)
	if t.OverallPercentage != nil && schemeID != nil {
		scheme, err := s.schemeByID(ctx, tenant, *schemeID)
		if err == nil {
			t.OverallGrade = gradeFor(scheme, *t.OverallPercentage)
		}
	}
	return t, nil
}
