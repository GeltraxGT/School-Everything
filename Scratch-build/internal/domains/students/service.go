// Service is the students domain's business logic, and also the
// guardians logic in this slice: guardians live with the students
// they link to, and the brief gives this unit the students and
// admissions paths only. Handlers do HTTP plumbing only; every rule
// lives here and is tested through the service and through HTTP.
//
// Tenant resolution comes from the authenticated session, never
// from a request parameter (ADR-011). Tenant-owned reads filter on
// tenant_id at the query boundary; the session's active tenant is
// the only tenant a request may touch. A record in another tenant
// does not exist from this tenant's point of view: reads return
// 404, never 403, so tenant membership cannot be probed.
package students

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// Permissions from PRODUCT_SCOPE section 4.3, as the contract's
// 403 examples name them.
const (
	permStudentRead   = "students.record.read"
	permStudentManage = "students.record.manage"
)

// Service owns students and guardians persistence and rules.
type Service struct {
	db     *database.DB
	outbox *database.PostgresOutbox
}

// NewService returns a Service bound to db. db must already have
// migrations applied; the server runs them at startup.
func NewService(db *database.DB) *Service {
	return &Service{db: db, outbox: database.NewPostgresOutbox(db)}
}

func errStudents(code string, status int, message string) error {
	return apperrors.New("students", code, status, message)
}

func errGuardians(code string, status int, message string) error {
	return apperrors.New("guardians", code, status, message)
}

func errForbidden(message string) error {
	return apperrors.New("identity", "identity.forbidden", 403, message)
}

// uuidString formats a 128-bit random hex id as a UUID string, for
// event ids, which the event schemas type as uuid.
func uuidString() string {
	h := ids.New()
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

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

func parseDate(s string) (time.Time, bool) {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func validEmail(email string) bool {
	email = strings.TrimSpace(email)
	if len(email) < 3 || len(email) > 128 {
		return false
	}
	at := strings.Index(email, "@")
	return at > 0 && at < len(email)-1 && !strings.Contains(email, " ")
}

func nullableUUID(s *string) any {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return v
}

func nullableText(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func paginate(page, pageSize, total int) PaginationMeta {
	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return PaginationMeta{Page: page, PageSize: pageSize, TotalItems: total, TotalPages: totalPages}
}

// activeTenant returns the session tenant, or a 403 when the
// session has no active tenant.
func activeTenant(auth *identity.AuthContext) (string, error) {
	if auth == nil || auth.ActiveMembership == nil {
		return "", errForbidden("no active tenant for this session")
	}
	if tenant := auth.ActiveTenantID(); tenant != "" {
		return tenant, nil
	}
	return "", errForbidden("no active tenant for this session")
}

func hasPermission(auth *identity.AuthContext, permission string) bool {
	if auth == nil || auth.ActiveMembership == nil {
		return false
	}
	return identity.HasPermission(*auth.ActiveMembership, permission)
}

func canRead(auth *identity.AuthContext) bool {
	return hasPermission(auth, permStudentRead) || hasPermission(auth, permStudentManage)
}

func canManage(auth *identity.AuthContext) bool {
	return hasPermission(auth, permStudentManage)
}

func requireRead(auth *identity.AuthContext) error {
	if !canRead(auth) {
		return errForbidden("Permission " + permStudentRead + " is required.")
	}
	return nil
}

func requireManage(auth *identity.AuthContext) error {
	if !canManage(auth) {
		return errForbidden("Permission " + permStudentManage + " is required.")
	}
	return nil
}

// visibleStudentIDs returns the student ids a read-only caller may
// see, and whether the caller is narrowed at all. A caller with
// students.record.manage is unrestricted. A caller who is a
// guardian or a student is narrowed to linked children or their
// own record (PRODUCT_SCOPE section 4.3 ownership rules), and is
// narrowed even when that set is empty: an own-scope caller with
// no linked children sees nothing, never the whole tenant. Any
// other reader, such as a teacher or accountant holding
// students.record.read with no linked record, reads tenant-wide:
// class-scope narrowing needs the academics assignments that do
// not exist yet in Phase 2, and is recorded as a limitation.
func (s *Service) visibleStudentIDs(ctx context.Context, tenant string, auth *identity.AuthContext) ([]string, bool, error) {
	if canManage(auth) {
		return nil, false, nil
	}
	if ids, limited, err := s.hostelStudentIDs(ctx, tenant, auth); err != nil || limited {
		return ids, limited, err
	}
	if auth == nil || auth.ActiveMembership == nil || !identity.MembershipIsOwnScoped(*auth.ActiveMembership) {
		return nil, false, nil
	}
	ids := map[string]bool{}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT id::text FROM students WHERE tenant_id = $1 AND user_id = $2`, tenant, auth.User.ID)
	if err != nil {
		return nil, false, fmt.Errorf("students: own student records: %w", err)
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, false, fmt.Errorf("students: scan own student: %w", err)
		}
		ids[id] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	rows, err = s.db.Pool().Query(ctx,
		`SELECT gr.student_id::text FROM guardian_relationships gr
		 JOIN guardians g ON g.id = gr.guardian_id
		 WHERE gr.tenant_id = $1 AND g.tenant_id = $1 AND g.user_id = $2`,
		tenant, auth.User.ID)
	if err != nil {
		return nil, false, fmt.Errorf("students: linked children: %w", err)
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, false, fmt.Errorf("students: scan linked child: %w", err)
		}
		ids[id] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	out := make([]string, 0, len(ids))
	for id := range ids {
		out = append(out, id)
	}
	return out, true, nil
}

// hostelStudentIDs narrows a warden of named hostels to the students of
// those hostels: whoever last had a bed there, and whoever is asking
// for one. limited is false when another role reads students widely.
// A warden who is also a parent keeps their own children.
func (s *Service) hostelStudentIDs(ctx context.Context, tenant string, auth *identity.AuthContext) ([]string, bool, error) {
	if auth == nil || auth.ActiveMembership == nil {
		return nil, false, nil
	}
	buildings, warden := []string{}, false
	for _, role := range auth.ActiveMembership.Roles {
		if role.ScopeType == "hostel_building" {
			warden = true
			buildings = append(buildings, role.ScopeID)
			continue
		}
		if identity.MembershipIsOwnScoped(identity.Membership{Roles: []identity.RoleAssignment{role}}) {
			continue
		}
		for _, p := range identity.PermissionsFor(role) {
			if p == permStudentRead {
				return nil, false, nil
			}
		}
	}
	if !warden {
		return nil, false, nil
	}
	rows, err := s.db.Pool().Query(ctx, `
		SELECT student_id::text FROM (
			SELECT DISTINCT ON (student_id) student_id, building_id FROM hostel_allocations
			WHERE tenant_id = $1 ORDER BY student_id, (status = 'active') DESC, created_at DESC) latest
		WHERE building_id::text = ANY($2)
		UNION
		SELECT p.student_id::text FROM hostel_applications p
		WHERE p.tenant_id = $1 AND p.building_id::text = ANY($2) AND p.status IN ('submitted', 'under_review', 'approved', 'waitlisted')
		  AND NOT EXISTS (SELECT 1 FROM hostel_allocations a WHERE a.tenant_id = $1 AND a.student_id = p.student_id AND a.status = 'active')
		UNION
		SELECT id::text FROM students WHERE tenant_id = $1 AND user_id = $3
		UNION
		SELECT gr.student_id::text FROM guardian_relationships gr JOIN guardians g ON g.id = gr.guardian_id
		WHERE gr.tenant_id = $1 AND g.tenant_id = $1 AND g.user_id = $3`, tenant, buildings, auth.User.ID)
	if err != nil {
		return nil, false, fmt.Errorf("students: hostel students: %w", err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, false, fmt.Errorf("students: hostel student rows: %w", err)
	}
	return ids, true, nil
}

// VisibleStudentIDs returns the student ids the caller may see,
// and whether the caller is narrowed at all. It is the published
// students-domain interface other domains narrow through
// (ARCHITECTURE rules 3-4): attendance, assessment, and finance
// ask here instead of reading students tables. A caller with
// students.record.manage, and any staff reader, is unrestricted
// (narrowed=false). A parent or student caller is narrowed to
// their own record and linked children, even when that set is
// empty.
func (s *Service) VisibleStudentIDs(ctx context.Context, tenant string, auth *identity.AuthContext) ([]string, bool, error) {
	return s.visibleStudentIDs(ctx, tenant, auth)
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

const studentColumns = `id::text, tenant_id::text, user_id::text, application_id::text,
	admission_number, first_name, last_name, date_of_birth,
	structure_id::text, academic_year_id::text, campus_id::text,
	roll_number, enrollment_status, created_at, updated_at, residency`

func scanStudent(row pgx.Row) (Student, error) {
	var st Student
	var dob time.Time
	var userID, applicationID, campusID, rollNumber *string
	err := row.Scan(&st.ID, &st.TenantID, &userID, &applicationID,
		&st.AdmissionNumber, &st.FirstName, &st.LastName, &dob,
		&st.StructureID, &st.AcademicYearID, &campusID, &rollNumber,
		&st.EnrollmentStatus, &st.CreatedAt, &st.UpdatedAt, &st.Residency)
	if err != nil {
		return st, err
	}
	st.UserID = userID
	st.ApplicationID = applicationID
	st.CampusID = campusID
	st.RollNumber = rollNumber
	st.DateOfBirth = dob.Format("2006-01-02")
	return st, nil
}

// findStudentTx loads a student in the tenant, or 404 when it is
// absent or belongs to another tenant.
func findStudentTx(ctx context.Context, tx pgx.Tx, tenant, studentID string) (Student, error) {
	st, err := scanStudent(tx.QueryRow(ctx,
		`SELECT `+studentColumns+` FROM students WHERE tenant_id = $1 AND id = $2`, tenant, studentID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return st, errStudents("students.not_found", 404, "Student was not found.")
		}
		return st, fmt.Errorf("students: find student: %w", err)
	}
	return st, nil
}

// FindStudentInTenant loads a student in the tenant, or 404. It
// is exported so the admissions domain can resolve the student an
// enroll request names through the students interface instead of
// reading students tables (DOMAIN_MAP section 3.3).
func (s *Service) FindStudentInTenant(ctx context.Context, tenant, studentID string) (Student, error) {
	return s.findStudent(ctx, tenant, studentID)
}

// GuardiansExist reports 404 when any named guardian is absent
// from the tenant. It is exported so the admissions domain can
// validate guardian references through the students interface
// instead of reading guardians tables.
func (s *Service) GuardiansExist(ctx context.Context, tenant string, guardianIDs []string) error {
	for _, id := range guardianIDs {
		var exists bool
		err := s.db.Pool().QueryRow(ctx,
			`SELECT true FROM guardians WHERE tenant_id = $1 AND id = $2`, tenant, id).Scan(&exists)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errGuardians("guardians.not_found", 404, "Guardian was not found.")
			}
			return fmt.Errorf("students: find guardian: %w", err)
		}
	}
	return nil
}

func (s *Service) findStudent(ctx context.Context, tenant, studentID string) (Student, error) {
	st, err := scanStudent(s.db.Pool().QueryRow(ctx,
		`SELECT `+studentColumns+` FROM students WHERE tenant_id = $1 AND id = $2`, tenant, studentID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return st, errStudents("students.not_found", 404, "Student was not found.")
		}
		return st, fmt.Errorf("students: find student: %w", err)
	}
	return st, nil
}

// appendEvent writes one domain event in the caller's transaction.
func (s *Service) appendEvent(ctx context.Context, tx pgx.Tx, eventType, tenant, correlationID string, data map[string]any) error {
	return s.outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: eventType, EventVersion: 1,
		TenantID: tenant, OccurredAt: time.Now().UTC(), CorrelationID: correlationID,
		Data: data,
	})
}

func validateStudentNames(first, last string) error {
	if strings.TrimSpace(first) == "" || utf8.RuneCountInString(first) > 64 {
		return errStudents("students.validation_failed", 400, "first_name is required and must be at most 64 characters")
	}
	if strings.TrimSpace(last) == "" || utf8.RuneCountInString(last) > 64 {
		return errStudents("students.validation_failed", 400, "last_name is required and must be at most 64 characters")
	}
	return nil
}

func validateStudentRefs(req StudentCreateRequest) error {
	if !validUUID(req.StructureID) || !validUUID(req.AcademicYearID) {
		return errStudents("students.validation_failed", 400, "structure_id and academic_year_id must be UUIDs")
	}
	if req.CampusID != nil && strings.TrimSpace(*req.CampusID) != "" && !validUUID(*req.CampusID) {
		return errStudents("students.validation_failed", 400, "campus_id must be a UUID")
	}
	if req.UserID != nil && strings.TrimSpace(*req.UserID) != "" && !validUUID(*req.UserID) {
		return errStudents("students.validation_failed", 400, "user_id must be a UUID")
	}
	if req.ApplicationID != nil && strings.TrimSpace(*req.ApplicationID) != "" && !validUUID(*req.ApplicationID) {
		return errStudents("students.validation_failed", 400, "application_id must be a UUID")
	}
	for _, g := range req.GuardianIDs {
		if !validUUID(g) {
			return errStudents("students.validation_failed", 400, "guardian_ids must be UUIDs")
		}
	}
	if _, ok := parseDate(req.DateOfBirth); !ok {
		return errStudents("students.validation_failed", 400, "date_of_birth must be a date")
	}
	return nil
}

// LinkGuardianTx creates one guardian relationship row and its
// event in the caller's transaction. The guardian must already
// exist in the tenant. It is exported so the admissions domain can
// link guardians at enrollment through the students interface
// instead of writing to students tables (DOMAIN_MAP section 3.3).
func (s *Service) LinkGuardianTx(ctx context.Context, tx pgx.Tx, tenant, guardianID, studentID, relType, actorID, correlationID string) error {
	var exists bool
	if err := tx.QueryRow(ctx,
		`SELECT true FROM guardians WHERE tenant_id = $1 AND id = $2`, tenant, guardianID).Scan(&exists); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errGuardians("guardians.not_found", 404, "Guardian was not found.")
		}
		return fmt.Errorf("students: find guardian to link: %w", err)
	}
	relID := uuidString()
	_, err := tx.Exec(ctx,
		`INSERT INTO guardian_relationships (id, tenant_id, guardian_id, student_id, relationship_type, verified, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, false, $6, $6)`,
		relID, tenant, guardianID, studentID, relType, nullableUUID(&actorID))
	if err != nil {
		if strings.Contains(err.Error(), "uq_") || strings.Contains(err.Error(), "duplicate key") {
			return errGuardians("guardians.relationship_exists", 409, "This guardian is already linked to this student.")
		}
		return fmt.Errorf("students: link guardian: %w", err)
	}
	return s.appendEvent(ctx, tx, "guardians.relationship.created", tenant, correlationID, map[string]any{
		"relationship_id": relID, "guardian_id": guardianID,
		"student_id": studentID, "relationship_type": relType,
	})
}

// CreateStudentTx creates a student inside tx, links any named
// guardians, and appends students.student.created in the same
// transaction. An empty admission number is generated: the enroll
// path uses this, since an application carries no admission number
// and the contract gives the enroll request no such field.
func (s *Service) CreateStudentTx(ctx context.Context, tx pgx.Tx, auth *identity.AuthContext, req StudentCreateRequest, correlationID string) (*Student, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireManage(auth); err != nil {
		return nil, err
	}
	if err := validateStudentNames(req.FirstName, req.LastName); err != nil {
		return nil, err
	}
	if err := validateStudentRefs(req); err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(req.AdmissionNumber) > 32 {
		return nil, errStudents("students.validation_failed", 400, "admission_number must be at most 32 characters")
	}
	admissionNumber := strings.TrimSpace(req.AdmissionNumber)
	residency := "day_scholar"
	if req.Residency != nil {
		if !validResidency(*req.Residency) {
			return nil, errStudents("students.validation_failed", 400, "residency must be day_scholar or hosteller")
		}
		residency = *req.Residency
	}
	studentID := uuidString()
	if admissionNumber == "" {
		admissionNumber = "ADM-" + strings.ToUpper(studentID[:8])
	}
	dob, _ := parseDate(req.DateOfBirth)
	var st Student
	err = tx.QueryRow(ctx,
		`INSERT INTO students (id, tenant_id, user_id, application_id, admission_number,
			first_name, last_name, date_of_birth, structure_id, academic_year_id, campus_id,
			enrollment_status, created_by_user_id, updated_by_user_id, residency)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, 'enrolled', $12, $12, $13)
		 RETURNING `+studentColumns,
		studentID, tenant, nullableUUID(req.UserID), nullableUUID(req.ApplicationID),
		admissionNumber, req.FirstName, req.LastName, dob,
		req.StructureID, req.AcademicYearID, nullableUUID(req.CampusID), auth.User.ID, residency).Scan(
		&st.ID, &st.TenantID, &st.UserID, &st.ApplicationID,
		&st.AdmissionNumber, &st.FirstName, &st.LastName, &dob,
		&st.StructureID, &st.AcademicYearID, &st.CampusID, &st.RollNumber,
		&st.EnrollmentStatus, &st.CreatedAt, &st.UpdatedAt, &st.Residency)
	if err != nil {
		if strings.Contains(err.Error(), "uq_students_tenant_admission_number") || strings.Contains(err.Error(), "duplicate key") {
			return nil, errStudents("students.admission_number_in_use", 409, "A student with this admission number already exists in the tenant.")
		}
		if strings.Contains(err.Error(), "fk_students_application_id") {
			return nil, errStudents("students.validation_failed", 400, "application_id does not reference an application")
		}
		if strings.Contains(err.Error(), "violates foreign key") {
			return nil, errStudents("students.validation_failed", 400, "a referenced record does not exist")
		}
		return nil, fmt.Errorf("students: create student: %w", err)
	}
	st.DateOfBirth = dob.Format("2006-01-02")
	data := map[string]any{
		"student_id": st.ID, "structure_id": st.StructureID,
		"academic_year_id": st.AcademicYearID, "actor_user_id": auth.User.ID,
	}
	if req.ApplicationID != nil && strings.TrimSpace(*req.ApplicationID) != "" {
		data["application_id"] = *req.ApplicationID
	}
	if err := s.appendEvent(ctx, tx, "students.student.created", tenant, correlationID, data); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, guardianID := range req.GuardianIDs {
		if seen[guardianID] {
			continue
		}
		seen[guardianID] = true
		if err := s.LinkGuardianTx(ctx, tx, tenant, guardianID, st.ID, "guardian", auth.User.ID, correlationID); err != nil {
			return nil, err
		}
	}
	return &st, nil
}

// CreateStudent creates a student. The admission number is
// required on this path; the enroll path generates one instead.
func (s *Service) CreateStudent(ctx context.Context, auth *identity.AuthContext, req StudentCreateRequest, correlationID string) (*Student, error) {
	if strings.TrimSpace(req.AdmissionNumber) == "" {
		return nil, errStudents("students.validation_failed", 400, "admission_number is required")
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("students: begin create tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	st, err := s.CreateStudentTx(ctx, tx, auth, req, correlationID)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("students: commit create tx: %w", err)
	}
	return st, nil
}

// GetStudent returns one student the caller may see.
func (s *Service) GetStudent(ctx context.Context, auth *identity.AuthContext, studentID string) (*Student, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireRead(auth); err != nil {
		return nil, err
	}
	if !validUUID(studentID) {
		return nil, errStudents("students.not_found", 404, "Student was not found.")
	}
	st, err := s.findStudent(ctx, tenant, studentID)
	if err != nil {
		return nil, err
	}
	visible, err := s.studentVisible(ctx, tenant, auth, studentID)
	if err != nil {
		return nil, err
	}
	if !visible {
		return nil, errStudents("students.not_found", 404, "Student was not found.")
	}
	return &st, nil
}

// ListStudents returns the students the caller may see, filtered
// by structure, academic year, and enrollment status.
func (s *Service) ListStudents(ctx context.Context, auth *identity.AuthContext, structureID, academicYearID, enrollmentStatus string, page, pageSize int) (StudentListResponse, error) {
	return s.ListStudentsFiltered(ctx, auth, StudentFilter{StructureID: structureID, AcademicYearID: academicYearID, EnrollmentStatus: enrollmentStatus}, page, pageSize)
}

// validResidency reports whether v is a known residency value.
func validResidency(v string) bool { return v == "day_scholar" || v == "hosteller" }

// ListStudentsFiltered is ListStudents with every filter, including
// residency (day_scholar | hosteller).
func (s *Service) ListStudentsFiltered(ctx context.Context, auth *identity.AuthContext, f StudentFilter, page, pageSize int) (StudentListResponse, error) {
	structureID, academicYearID, enrollmentStatus := f.StructureID, f.AcademicYearID, f.EnrollmentStatus
	if f.Residency != "" && !validResidency(f.Residency) {
		return StudentListResponse{}, errStudents("students.validation_failed", 400, "residency must be day_scholar or hosteller")
	}
	tenant, err := activeTenant(auth)
	if err != nil {
		return StudentListResponse{}, err
	}
	if err := requireRead(auth); err != nil {
		return StudentListResponse{}, err
	}
	switch enrollmentStatus {
	case "", "enrolled", "transferred", "promoted", "withdrawn", "alumni":
	default:
		return StudentListResponse{}, errStudents("students.validation_failed", 400, "enrollment_status is invalid")
	}
	if structureID != "" && !validUUID(structureID) {
		return StudentListResponse{}, errStudents("students.validation_failed", 400, "structure_id must be a UUID")
	}
	if academicYearID != "" && !validUUID(academicYearID) {
		return StudentListResponse{}, errStudents("students.validation_failed", 400, "academic_year_id must be a UUID")
	}
	ids, narrowed, err := s.visibleStudentIDs(ctx, tenant, auth)
	if err != nil {
		return StudentListResponse{}, err
	}
	if narrowed && len(ids) == 0 {
		return StudentListResponse{Data: []Student{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	conds := []string{"tenant_id = $1"}
	args := []any{tenant}
	if structureID != "" {
		args = append(args, structureID)
		conds = append(conds, fmt.Sprintf("structure_id = $%d", len(args)))
	}
	if academicYearID != "" {
		args = append(args, academicYearID)
		conds = append(conds, fmt.Sprintf("academic_year_id = $%d", len(args)))
	}
	if enrollmentStatus != "" {
		args = append(args, enrollmentStatus)
		conds = append(conds, fmt.Sprintf("enrollment_status = $%d", len(args)))
	}
	if f.Residency != "" {
		args = append(args, f.Residency)
		conds = append(conds, fmt.Sprintf("residency = $%d", len(args)))
	}
	if narrowed {
		args = append(args, ids)
		conds = append(conds, fmt.Sprintf("id = ANY($%d)", len(args)))
	}
	where := strings.Join(conds, " AND ")
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM students WHERE `+where, args...).Scan(&total); err != nil {
		return StudentListResponse{}, fmt.Errorf("students: count students: %w", err)
	}
	limitArg := len(args) + 1
	offsetArg := len(args) + 2
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+studentColumns+` FROM students WHERE `+where+
			` ORDER BY created_at ASC, id ASC LIMIT $`+fmt.Sprint(limitArg)+` OFFSET $`+fmt.Sprint(offsetArg),
		append(append([]any{}, args...), pageSize, (page-1)*pageSize)...)
	if err != nil {
		return StudentListResponse{}, fmt.Errorf("students: list students: %w", err)
	}
	defer rows.Close()
	data := []Student{}
	for rows.Next() {
		st, err := scanStudent(rows)
		if err != nil {
			return StudentListResponse{}, fmt.Errorf("students: scan student: %w", err)
		}
		data = append(data, st)
	}
	if err := rows.Err(); err != nil {
		return StudentListResponse{}, err
	}
	return StudentListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// UpdateStudent applies the allowlisted fields. enrollment_status
// and admission_number move only through the lifecycle endpoints.
func (s *Service) UpdateStudent(ctx context.Context, auth *identity.AuthContext, studentID string, req StudentUpdateRequest, correlationID string) (*Student, error) {
	_ = correlationID
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireManage(auth); err != nil {
		return nil, err
	}
	if !validUUID(studentID) {
		return nil, errStudents("students.not_found", 404, "Student was not found.")
	}
	if req.FirstName != nil {
		if strings.TrimSpace(*req.FirstName) == "" || utf8.RuneCountInString(*req.FirstName) > 64 {
			return nil, errStudents("students.validation_failed", 400, "first_name must be at most 64 characters")
		}
	}
	if req.LastName != nil {
		if strings.TrimSpace(*req.LastName) == "" || utf8.RuneCountInString(*req.LastName) > 64 {
			return nil, errStudents("students.validation_failed", 400, "last_name must be at most 64 characters")
		}
	}
	if req.RollNumber != nil && utf8.RuneCountInString(*req.RollNumber) > 32 {
		return nil, errStudents("students.validation_failed", 400, "roll_number must be at most 32 characters")
	}
	if req.StructureID != nil && strings.TrimSpace(*req.StructureID) != "" && !validUUID(*req.StructureID) {
		return nil, errStudents("students.validation_failed", 400, "structure_id must be a UUID")
	}
	if req.CampusID != nil && strings.TrimSpace(*req.CampusID) != "" && !validUUID(*req.CampusID) {
		return nil, errStudents("students.validation_failed", 400, "campus_id must be a UUID")
	}
	if req.Residency != nil && !validResidency(*req.Residency) {
		return nil, errStudents("students.validation_failed", 400, "residency must be day_scholar or hosteller")
	}
	if _, err := s.findStudent(ctx, tenant, studentID); err != nil {
		return nil, err
	}
	sets := []string{"updated_at = now()", "updated_by_user_id = $2"}
	args := []any{tenant, auth.User.ID}
	if req.FirstName != nil {
		args = append(args, *req.FirstName)
		sets = append(sets, fmt.Sprintf("first_name = $%d", len(args)))
	}
	if req.LastName != nil {
		args = append(args, *req.LastName)
		sets = append(sets, fmt.Sprintf("last_name = $%d", len(args)))
	}
	if req.CampusID != nil {
		args = append(args, nullableUUID(req.CampusID))
		sets = append(sets, fmt.Sprintf("campus_id = $%d", len(args)))
	}
	if req.RollNumber != nil {
		args = append(args, nullableText(req.RollNumber))
		sets = append(sets, fmt.Sprintf("roll_number = $%d", len(args)))
	}
	if req.StructureID != nil {
		args = append(args, *req.StructureID)
		sets = append(sets, fmt.Sprintf("structure_id = $%d", len(args)))
	}
	if req.Residency != nil {
		args = append(args, *req.Residency)
		sets = append(sets, fmt.Sprintf("residency = $%d", len(args)))
	}
	var st Student
	var dob time.Time
	err = s.db.Pool().QueryRow(ctx,
		`UPDATE students SET `+strings.Join(sets, ", ")+
			` WHERE tenant_id = $1 AND id = $`+fmt.Sprint(len(args)+1)+
			` RETURNING `+studentColumns,
		append(append([]any{}, args...), studentID)...).Scan(
		&st.ID, &st.TenantID, &st.UserID, &st.ApplicationID,
		&st.AdmissionNumber, &st.FirstName, &st.LastName, &dob,
		&st.StructureID, &st.AcademicYearID, &st.CampusID, &st.RollNumber,
		&st.EnrollmentStatus, &st.CreatedAt, &st.UpdatedAt, &st.Residency)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errStudents("students.not_found", 404, "Student was not found.")
		}
		return nil, fmt.Errorf("students: update student: %w", err)
	}
	st.DateOfBirth = dob.Format("2006-01-02")
	return &st, nil
}

// recordLifecycleTx inserts one audit row for a promote, transfer,
// or withdraw move in the caller's transaction.
func (s *Service) recordLifecycleTx(ctx context.Context, tx pgx.Tx, tenant, studentID, changeType string, fromStructure, toStructure, toYear *string, effectiveOn time.Time, reason, actorID string) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO student_status_changes (tenant_id, student_id, change_type,
			from_structure_id, to_structure_id, to_academic_year_id, effective_on, reason, created_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		tenant, studentID, changeType,
		nullableUUID(fromStructure), nullableUUID(toStructure), nullableUUID(toYear),
		effectiveOn, nullableText(&reason), nullableUUID(&actorID))
	return err
}

// Promote moves a student to the next structure and academic year.
// Only enrolled or promoted students may be promoted. Promotion
// has no domain event in the contract event set.
func (s *Service) Promote(ctx context.Context, auth *identity.AuthContext, studentID string, req StudentPromoteRequest, correlationID string) (*Student, error) {
	_ = correlationID
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireManage(auth); err != nil {
		return nil, err
	}
	if !validUUID(studentID) || !validUUID(req.ToStructureID) || !validUUID(req.ToAcademicYearID) {
		if !validUUID(studentID) {
			return nil, errStudents("students.not_found", 404, "Student was not found.")
		}
		return nil, errStudents("students.validation_failed", 400, "to_structure_id and to_academic_year_id must be UUIDs")
	}
	effective, ok := parseDate(req.EffectiveOn)
	if !ok {
		return nil, errStudents("students.validation_failed", 400, "effective_on must be a date")
	}
	st, err := s.findStudent(ctx, tenant, studentID)
	if err != nil {
		return nil, err
	}
	if st.EnrollmentStatus != "enrolled" && st.EnrollmentStatus != "promoted" {
		return nil, errStudents("students.student_wrong_state", 409, "Only enrolled or promoted students may be promoted.")
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("students: begin promote tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	from := st.StructureID
	var updated Student
	var dob time.Time
	err = tx.QueryRow(ctx,
		`UPDATE students SET structure_id = $1, academic_year_id = $2,
			enrollment_status = 'promoted', updated_at = now(), updated_by_user_id = $3
		 WHERE tenant_id = $4 AND id = $5 RETURNING `+studentColumns,
		req.ToStructureID, req.ToAcademicYearID, auth.User.ID, tenant, studentID).Scan(
		&updated.ID, &updated.TenantID, &updated.UserID, &updated.ApplicationID,
		&updated.AdmissionNumber, &updated.FirstName, &updated.LastName, &dob,
		&updated.StructureID, &updated.AcademicYearID, &updated.CampusID, &updated.RollNumber,
		&updated.EnrollmentStatus, &updated.CreatedAt, &updated.UpdatedAt, &updated.Residency)
	if err != nil {
		return nil, fmt.Errorf("students: promote student: %w", err)
	}
	updated.DateOfBirth = dob.Format("2006-01-02")
	if err := s.recordLifecycleTx(ctx, tx, tenant, studentID, "promoted", &from, &req.ToStructureID, &req.ToAcademicYearID, effective, "", auth.User.ID); err != nil {
		return nil, fmt.Errorf("students: record promotion: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("students: commit promote tx: %w", err)
	}
	return &updated, nil
}

// Transfer moves a student to another structure, keeping the same
// admission number and record, and emits
// students.student.transferred.
func (s *Service) Transfer(ctx context.Context, auth *identity.AuthContext, studentID string, req StudentTransferRequest, correlationID string) (*Student, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireManage(auth); err != nil {
		return nil, err
	}
	if !validUUID(studentID) {
		return nil, errStudents("students.not_found", 404, "Student was not found.")
	}
	if !validUUID(req.ToStructureID) {
		return nil, errStudents("students.validation_failed", 400, "to_structure_id must be a UUID")
	}
	if req.ToCampusID != nil && strings.TrimSpace(*req.ToCampusID) != "" && !validUUID(*req.ToCampusID) {
		return nil, errStudents("students.validation_failed", 400, "to_campus_id must be a UUID")
	}
	if strings.TrimSpace(req.Reason) == "" || utf8.RuneCountInString(req.Reason) > 1000 {
		return nil, errStudents("students.validation_failed", 400, "reason is required and must be at most 1000 characters")
	}
	effective, ok := parseDate(req.EffectiveOn)
	if !ok {
		return nil, errStudents("students.validation_failed", 400, "effective_on must be a date")
	}
	st, err := s.findStudent(ctx, tenant, studentID)
	if err != nil {
		return nil, err
	}
	if st.EnrollmentStatus != "enrolled" && st.EnrollmentStatus != "promoted" {
		return nil, errStudents("students.student_wrong_state", 409, "Only enrolled or promoted students may be transferred.")
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("students: begin transfer tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	from := st.StructureID
	var updated Student
	var dob time.Time
	var campus any
	switch {
	case req.ToCampusID != nil:
		campus = nullableUUID(req.ToCampusID)
	case st.CampusID != nil:
		campus = *st.CampusID
	default:
		campus = nil
	}
	err = tx.QueryRow(ctx,
		`UPDATE students SET structure_id = $1, campus_id = $2,
			enrollment_status = 'transferred', updated_at = now(), updated_by_user_id = $3
		 WHERE tenant_id = $4 AND id = $5 RETURNING `+studentColumns,
		req.ToStructureID, campus, auth.User.ID, tenant, studentID).Scan(
		&updated.ID, &updated.TenantID, &updated.UserID, &updated.ApplicationID,
		&updated.AdmissionNumber, &updated.FirstName, &updated.LastName, &dob,
		&updated.StructureID, &updated.AcademicYearID, &updated.CampusID, &updated.RollNumber,
		&updated.EnrollmentStatus, &updated.CreatedAt, &updated.UpdatedAt, &updated.Residency)
	if err != nil {
		return nil, fmt.Errorf("students: transfer student: %w", err)
	}
	updated.DateOfBirth = dob.Format("2006-01-02")
	if err := s.recordLifecycleTx(ctx, tx, tenant, studentID, "transferred", &from, &req.ToStructureID, nil, effective, req.Reason, auth.User.ID); err != nil {
		return nil, fmt.Errorf("students: record transfer: %w", err)
	}
	if err := s.appendEvent(ctx, tx, "students.student.transferred", tenant, correlationID, map[string]any{
		"student_id": st.ID, "from_structure_id": from, "to_structure_id": req.ToStructureID,
		"effective_on": req.EffectiveOn, "actor_user_id": auth.User.ID,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("students: commit transfer tx: %w", err)
	}
	return &updated, nil
}

// Withdraw marks a student withdrawn. The record is retained for
// audit and retention rules; it is never deleted. Emits
// students.student.withdrawn.
func (s *Service) Withdraw(ctx context.Context, auth *identity.AuthContext, studentID string, req StudentWithdrawRequest, correlationID string) (*Student, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireManage(auth); err != nil {
		return nil, err
	}
	if !validUUID(studentID) {
		return nil, errStudents("students.not_found", 404, "Student was not found.")
	}
	if strings.TrimSpace(req.Reason) == "" || utf8.RuneCountInString(req.Reason) > 1000 {
		return nil, errStudents("students.validation_failed", 400, "reason is required and must be at most 1000 characters")
	}
	effective, ok := parseDate(req.EffectiveOn)
	if !ok {
		return nil, errStudents("students.validation_failed", 400, "effective_on must be a date")
	}
	st, err := s.findStudent(ctx, tenant, studentID)
	if err != nil {
		return nil, err
	}
	if st.EnrollmentStatus != "enrolled" && st.EnrollmentStatus != "promoted" && st.EnrollmentStatus != "transferred" {
		return nil, errStudents("students.student_wrong_state", 409, "Only enrolled, promoted, or transferred students may be withdrawn.")
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("students: begin withdraw tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var updated Student
	var dob time.Time
	err = tx.QueryRow(ctx,
		`UPDATE students SET enrollment_status = 'withdrawn', updated_at = now(), updated_by_user_id = $1
		 WHERE tenant_id = $2 AND id = $3 RETURNING `+studentColumns,
		auth.User.ID, tenant, studentID).Scan(
		&updated.ID, &updated.TenantID, &updated.UserID, &updated.ApplicationID,
		&updated.AdmissionNumber, &updated.FirstName, &updated.LastName, &dob,
		&updated.StructureID, &updated.AcademicYearID, &updated.CampusID, &updated.RollNumber,
		&updated.EnrollmentStatus, &updated.CreatedAt, &updated.UpdatedAt, &updated.Residency)
	if err != nil {
		return nil, fmt.Errorf("students: withdraw student: %w", err)
	}
	updated.DateOfBirth = dob.Format("2006-01-02")
	from := st.StructureID
	if err := s.recordLifecycleTx(ctx, tx, tenant, studentID, "withdrawn", &from, nil, nil, effective, req.Reason, auth.User.ID); err != nil {
		return nil, fmt.Errorf("students: record withdrawal: %w", err)
	}
	if err := s.appendEvent(ctx, tx, "students.student.withdrawn", tenant, correlationID, map[string]any{
		"student_id": st.ID, "effective_on": req.EffectiveOn, "actor_user_id": auth.User.ID,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("students: commit withdraw tx: %w", err)
	}
	return &updated, nil
}
