// Service is the admissions domain's business logic. Handlers do
// HTTP plumbing only; every rule lives here and is tested through
// the service and through HTTP.
//
// Tenant resolution comes from the authenticated session, never
// from a request parameter (ADR-011). Tenant-owned reads filter on
// tenant_id at the query boundary; the session's active tenant is
// the only tenant a request may touch. A record in another tenant
// does not exist from this tenant's point of view: reads return
// 404, never 403, so tenant membership cannot be probed.
//
// Enrollment creates the student record through the students
// domain interface (students.Service), in the same transaction as
// the application update and both domains' events. This service
// never writes to students or guardians tables directly.
package admissions

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/students"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// Permissions from PRODUCT_SCOPE section 4.3, as the contract's
// 403 examples name them.
const (
	permApplicationReview = "admissions.application.review"
	permApplicationCreate = "admissions.application.create"
	permStudentManage     = "students.record.manage"
)

// Service owns admissions persistence and rules.
type Service struct {
	db       *database.DB
	outbox   *database.PostgresOutbox
	students *students.Service
}

// NewService returns a Service bound to db. db must already have
// migrations applied; the server runs them at startup.
func NewService(db *database.DB) *Service {
	return NewServiceWithStudents(db, students.NewService(db))
}

// NewServiceWithStudents returns a Service bound to db that
// enrolls through studentsSvc. Tests use this to inject a shared
// students service.
func NewServiceWithStudents(db *database.DB, studentsSvc *students.Service) *Service {
	return &Service{db: db, outbox: database.NewPostgresOutbox(db), students: studentsSvc}
}

// Students returns the students service this service enrolls
// through. Tests use it to seed students in the same tenant.
func (s *Service) Students() *students.Service { return s.students }

func errAdmissions(code string, status int, message string) error {
	return apperrors.New("admissions", code, status, message)
}

func errForbidden(message string) error {
	return apperrors.New("identity", "identity.forbidden", 403, message)
}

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

// canReview covers the review paths: admissions.application.review,
// or the broader students.record.manage.
func canReview(auth *identity.AuthContext) bool {
	return hasPermission(auth, permApplicationReview) || hasPermission(auth, permStudentManage)
}

// canCreate covers submission: admissions.application.create, or
// the broader review or manage permissions. No preset role carries
// admissions.application.create yet (PRODUCT_SCOPE names it only
// for the review roles), so review and manage imply it until the
// role presets catch up; a caller with none of the three is
// refused. This is recorded as a decision for the coordinator.
func canCreate(auth *identity.AuthContext) bool {
	return hasPermission(auth, permApplicationCreate) || canReview(auth)
}

func requireReview(auth *identity.AuthContext) error {
	if !canReview(auth) {
		return errForbidden("Permission " + permApplicationReview + " is required.")
	}
	return nil
}

func requireCreate(auth *identity.AuthContext) error {
	if !canCreate(auth) {
		return errForbidden("Permission " + permApplicationCreate + " is required.")
	}
	return nil
}

func requireManage(auth *identity.AuthContext) error {
	if !hasPermission(auth, permStudentManage) {
		return errForbidden("Permission " + permStudentManage + " is required.")
	}
	return nil
}

func (s *Service) appendEvent(ctx context.Context, tx pgx.Tx, eventType, tenant, correlationID string, data map[string]any) error {
	return s.outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: eventType, EventVersion: 1,
		TenantID: tenant, OccurredAt: time.Now().UTC(), CorrelationID: correlationID,
		Data: data,
	})
}

const applicationColumns = `id::text, tenant_id::text, enquiry_id::text,
	applicant_first_name, applicant_last_name, date_of_birth,
	applying_for_structure_id::text, academic_year_id::text, status,
	review_notes, decided_at, decided_by_user_id::text, student_id::text,
	created_at, updated_at`

func scanApplication(row pgx.Row) (Application, error) {
	var a Application
	var dob time.Time
	err := row.Scan(&a.ID, &a.TenantID, &a.EnquiryID,
		&a.ApplicantFirstName, &a.ApplicantLastName, &dob,
		&a.ApplyingForStructureID, &a.AcademicYearID, &a.Status,
		&a.ReviewNotes, &a.DecidedAt, &a.DecidedByUserID, &a.StudentID,
		&a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return a, err
	}
	a.DateOfBirth = dob.Format("2006-01-02")
	return a, nil
}

func (s *Service) findApplication(ctx context.Context, tenant, applicationID string) (Application, error) {
	a, err := scanApplication(s.db.Pool().QueryRow(ctx,
		`SELECT `+applicationColumns+` FROM admissions_applications WHERE tenant_id = $1 AND id = $2`, tenant, applicationID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return a, errAdmissions("admissions.not_found", 404, "Application was not found.")
		}
		return a, fmt.Errorf("admissions: find application: %w", err)
	}
	return a, nil
}

const enquiryColumns = `id::text, tenant_id::text, enquirer_name, enquirer_phone,
	applying_for_structure_id::text, academic_year_id::text, notes, status,
	created_at, updated_at`

func scanEnquiry(row pgx.Row) (Enquiry, error) {
	var e Enquiry
	err := row.Scan(&e.ID, &e.TenantID, &e.EnquirerName, &e.EnquirerPhone,
		&e.ApplyingForStructureID, &e.AcademicYearID, &e.Notes, &e.Status,
		&e.CreatedAt, &e.UpdatedAt)
	return e, err
}

func (s *Service) findEnquiry(ctx context.Context, tenant, enquiryID string) (Enquiry, error) {
	e, err := scanEnquiry(s.db.Pool().QueryRow(ctx,
		`SELECT `+enquiryColumns+` FROM admissions_enquiries WHERE tenant_id = $1 AND id = $2`, tenant, enquiryID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return e, errAdmissions("admissions.not_found", 404, "Enquiry was not found.")
		}
		return e, fmt.Errorf("admissions: find enquiry: %w", err)
	}
	return e, nil
}

// CreateApplication submits an application in the session tenant.
// Guardians named here are recorded on the application and linked
// as relationships only when the applicant enrolls. An application
// submitted from an enquiry marks that enquiry converted, in the
// same transaction, and emits admissions.application.submitted.
func (s *Service) CreateApplication(ctx context.Context, auth *identity.AuthContext, req ApplicationCreateRequest, correlationID string) (*Application, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireCreate(auth); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.ApplicantFirstName) == "" || utf8.RuneCountInString(req.ApplicantFirstName) > 64 {
		return nil, errAdmissions("admissions.validation_failed", 400, "applicant_first_name is required and must be at most 64 characters")
	}
	if strings.TrimSpace(req.ApplicantLastName) == "" || utf8.RuneCountInString(req.ApplicantLastName) > 64 {
		return nil, errAdmissions("admissions.validation_failed", 400, "applicant_last_name is required and must be at most 64 characters")
	}
	if _, ok := parseDate(req.DateOfBirth); !ok {
		return nil, errAdmissions("admissions.validation_failed", 400, "date_of_birth must be a date")
	}
	if !validUUID(req.ApplyingForStructureID) || !validUUID(req.AcademicYearID) {
		return nil, errAdmissions("admissions.validation_failed", 400, "applying_for_structure_id and academic_year_id must be UUIDs")
	}
	if req.EnquiryID != nil && strings.TrimSpace(*req.EnquiryID) != "" && !validUUID(*req.EnquiryID) {
		return nil, errAdmissions("admissions.validation_failed", 400, "enquiry_id must be a UUID")
	}
	for _, g := range req.GuardianIDs {
		if !validUUID(g) {
			return nil, errAdmissions("admissions.validation_failed", 400, "guardian_ids must be UUIDs")
		}
	}
	if req.EnquiryID != nil && strings.TrimSpace(*req.EnquiryID) != "" {
		if _, err := s.findEnquiry(ctx, tenant, *req.EnquiryID); err != nil {
			return nil, err
		}
	}
	if len(req.GuardianIDs) > 0 {
		if err := s.students.GuardiansExist(ctx, tenant, req.GuardianIDs); err != nil {
			return nil, err
		}
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("admissions: begin application tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	dob, _ := parseDate(req.DateOfBirth)
	var a Application
	err = tx.QueryRow(ctx,
		`INSERT INTO admissions_applications (tenant_id, enquiry_id,
			applicant_first_name, applicant_last_name, date_of_birth,
			applying_for_structure_id, academic_year_id, status,
			created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, 'submitted', $8, $8)
		 RETURNING `+applicationColumns,
		tenant, nullableUUID(req.EnquiryID), req.ApplicantFirstName, req.ApplicantLastName,
		dob, req.ApplyingForStructureID, req.AcademicYearID, auth.User.ID).Scan(
		&a.ID, &a.TenantID, &a.EnquiryID,
		&a.ApplicantFirstName, &a.ApplicantLastName, &dob,
		&a.ApplyingForStructureID, &a.AcademicYearID, &a.Status,
		&a.ReviewNotes, &a.DecidedAt, &a.DecidedByUserID, &a.StudentID,
		&a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("admissions: create application: %w", err)
	}
	a.DateOfBirth = dob.Format("2006-01-02")
	seen := map[string]bool{}
	for _, guardianID := range req.GuardianIDs {
		if seen[guardianID] {
			continue
		}
		seen[guardianID] = true
		if _, err := tx.Exec(ctx,
			`INSERT INTO application_guardians (tenant_id, application_id, guardian_id)
			 VALUES ($1, $2, $3)`, tenant, a.ID, guardianID); err != nil {
			return nil, fmt.Errorf("admissions: link application guardian: %w", err)
		}
	}
	if req.EnquiryID != nil && strings.TrimSpace(*req.EnquiryID) != "" {
		if _, err := tx.Exec(ctx,
			`UPDATE admissions_enquiries SET status = 'converted', updated_at = now()
			 WHERE tenant_id = $1 AND id = $2 AND status = 'open'`,
			tenant, *req.EnquiryID); err != nil {
			return nil, fmt.Errorf("admissions: convert enquiry: %w", err)
		}
	}
	data := map[string]any{
		"application_id": a.ID, "academic_year_id": a.AcademicYearID,
		"applying_for_structure_id": a.ApplyingForStructureID, "actor_user_id": auth.User.ID,
	}
	if req.EnquiryID != nil && strings.TrimSpace(*req.EnquiryID) != "" {
		data["enquiry_id"] = *req.EnquiryID
	}
	if err := s.appendEvent(ctx, tx, "admissions.application.submitted", tenant, correlationID, data); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("admissions: commit application tx: %w", err)
	}
	return &a, nil
}

// GetApplication returns one application in the session tenant.
func (s *Service) GetApplication(ctx context.Context, auth *identity.AuthContext, applicationID string) (*Application, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireReview(auth); err != nil {
		return nil, err
	}
	if !validUUID(applicationID) {
		return nil, errAdmissions("admissions.not_found", 404, "Application was not found.")
	}
	a, err := s.findApplication(ctx, tenant, applicationID)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ListApplications returns the applications of the session tenant,
// filtered by status and academic year.
func (s *Service) ListApplications(ctx context.Context, auth *identity.AuthContext, status, academicYearID string, page, pageSize int) (ApplicationListResponse, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return ApplicationListResponse{}, err
	}
	if err := requireReview(auth); err != nil {
		return ApplicationListResponse{}, err
	}
	switch status {
	case "", "submitted", "under_review", "accepted", "rejected", "enrolled", "withdrawn":
	default:
		return ApplicationListResponse{}, errAdmissions("admissions.validation_failed", 400, "status is invalid")
	}
	if academicYearID != "" && !validUUID(academicYearID) {
		return ApplicationListResponse{}, errAdmissions("admissions.validation_failed", 400, "academic_year_id must be a UUID")
	}
	conds := []string{"tenant_id = $1"}
	args := []any{tenant}
	if status != "" {
		args = append(args, status)
		conds = append(conds, fmt.Sprintf("status = $%d", len(args)))
	}
	if academicYearID != "" {
		args = append(args, academicYearID)
		conds = append(conds, fmt.Sprintf("academic_year_id = $%d", len(args)))
	}
	where := strings.Join(conds, " AND ")
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM admissions_applications WHERE `+where, args...).Scan(&total); err != nil {
		return ApplicationListResponse{}, fmt.Errorf("admissions: count applications: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+applicationColumns+` FROM admissions_applications WHERE `+where+
			` ORDER BY created_at ASC, id ASC LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2),
		append(append([]any{}, args...), pageSize, (page-1)*pageSize)...)
	if err != nil {
		return ApplicationListResponse{}, fmt.Errorf("admissions: list applications: %w", err)
	}
	defer rows.Close()
	data := []Application{}
	for rows.Next() {
		a, err := scanApplication(rows)
		if err != nil {
			return ApplicationListResponse{}, fmt.Errorf("admissions: scan application: %w", err)
		}
		data = append(data, a)
	}
	if err := rows.Err(); err != nil {
		return ApplicationListResponse{}, err
	}
	return ApplicationListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// ReviewApplication moves a submitted application to under_review
// with reviewer notes. Only submitted applications may move.
func (s *Service) ReviewApplication(ctx context.Context, auth *identity.AuthContext, applicationID string, req ApplicationReviewRequest) (*Application, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireReview(auth); err != nil {
		return nil, err
	}
	if !validUUID(applicationID) {
		return nil, errAdmissions("admissions.not_found", 404, "Application was not found.")
	}
	if req.Notes != nil && utf8.RuneCountInString(*req.Notes) > 2000 {
		return nil, errAdmissions("admissions.validation_failed", 400, "notes must be at most 2000 characters")
	}
	a, err := s.findApplication(ctx, tenant, applicationID)
	if err != nil {
		return nil, err
	}
	if a.Status != "submitted" {
		return nil, errAdmissions("admissions.application_wrong_state", 409, "Only submitted applications may move to review.")
	}
	var updated Application
	var dob time.Time
	notes := a.ReviewNotes
	if req.Notes != nil && strings.TrimSpace(*req.Notes) != "" {
		notes = req.Notes
	}
	err = s.db.Pool().QueryRow(ctx,
		`UPDATE admissions_applications SET status = 'under_review', review_notes = $1,
			updated_at = now(), updated_by_user_id = $2
		 WHERE tenant_id = $3 AND id = $4 RETURNING `+applicationColumns,
		nullableText(notes), auth.User.ID, tenant, applicationID).Scan(
		&updated.ID, &updated.TenantID, &updated.EnquiryID,
		&updated.ApplicantFirstName, &updated.ApplicantLastName, &dob,
		&updated.ApplyingForStructureID, &updated.AcademicYearID, &updated.Status,
		&updated.ReviewNotes, &updated.DecidedAt, &updated.DecidedByUserID, &updated.StudentID,
		&updated.CreatedAt, &updated.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("admissions: review application: %w", err)
	}
	updated.DateOfBirth = dob.Format("2006-01-02")
	return &updated, nil
}

// DecideApplication accepts or rejects a submitted or under_review
// application, records who decided and when, and emits
// admissions.application.decided in the same transaction.
func (s *Service) DecideApplication(ctx context.Context, auth *identity.AuthContext, applicationID string, req ApplicationDecideRequest, correlationID string) (*Application, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireReview(auth); err != nil {
		return nil, err
	}
	if !validUUID(applicationID) {
		return nil, errAdmissions("admissions.not_found", 404, "Application was not found.")
	}
	if req.Decision != "accepted" && req.Decision != "rejected" {
		return nil, errAdmissions("admissions.validation_failed", 400, "decision must be accepted or rejected")
	}
	if req.Notes != nil && utf8.RuneCountInString(*req.Notes) > 2000 {
		return nil, errAdmissions("admissions.validation_failed", 400, "notes must be at most 2000 characters")
	}
	a, err := s.findApplication(ctx, tenant, applicationID)
	if err != nil {
		return nil, err
	}
	if a.Status != "submitted" && a.Status != "under_review" {
		return nil, errAdmissions("admissions.application_wrong_state", 409, "Only submitted or under_review applications may be decided.")
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("admissions: begin decide tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	now := time.Now().UTC()
	notes := a.ReviewNotes
	if req.Notes != nil && strings.TrimSpace(*req.Notes) != "" {
		notes = req.Notes
	}
	var updated Application
	var dob time.Time
	err = tx.QueryRow(ctx,
		`UPDATE admissions_applications SET status = $1, review_notes = $2,
			decided_at = $3, decided_by_user_id = $4,
			updated_at = now(), updated_by_user_id = $4
		 WHERE tenant_id = $5 AND id = $6 RETURNING `+applicationColumns,
		req.Decision, nullableText(notes), now, auth.User.ID, tenant, applicationID).Scan(
		&updated.ID, &updated.TenantID, &updated.EnquiryID,
		&updated.ApplicantFirstName, &updated.ApplicantLastName, &dob,
		&updated.ApplyingForStructureID, &updated.AcademicYearID, &updated.Status,
		&updated.ReviewNotes, &updated.DecidedAt, &updated.DecidedByUserID, &updated.StudentID,
		&updated.CreatedAt, &updated.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("admissions: decide application: %w", err)
	}
	updated.DateOfBirth = dob.Format("2006-01-02")
	if err := s.appendEvent(ctx, tx, "admissions.application.decided", tenant, correlationID, map[string]any{
		"application_id": a.ID, "decision": req.Decision, "decided_by_user_id": auth.User.ID,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("admissions: commit decide tx: %w", err)
	}
	return &updated, nil
}

// EnrollApplication enrolls an accepted applicant. With no
// student_id it creates the student record from the application in
// the same transaction as the application update, the guardian
// links, and both domains' events; with one it links that existing
// student record instead. Only accepted applications may enroll.
func (s *Service) EnrollApplication(ctx context.Context, auth *identity.AuthContext, applicationID string, req ApplicationEnrollRequest, correlationID string) (*students.Student, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireManage(auth); err != nil {
		return nil, err
	}
	if !validUUID(applicationID) {
		return nil, errAdmissions("admissions.not_found", 404, "Application was not found.")
	}
	if req.StudentID != nil && strings.TrimSpace(*req.StudentID) != "" && !validUUID(*req.StudentID) {
		return nil, errAdmissions("admissions.validation_failed", 400, "student_id must be a UUID")
	}
	for _, g := range req.GuardianIDs {
		if !validUUID(g) {
			return nil, errAdmissions("admissions.validation_failed", 400, "guardian_ids must be UUIDs")
		}
	}
	a, err := s.findApplication(ctx, tenant, applicationID)
	if err != nil {
		return nil, err
	}
	if a.Status != "accepted" {
		return nil, errAdmissions("admissions.application_not_accepted", 409, "Only accepted applications may be enrolled.")
	}
	var studentID string
	if req.StudentID != nil && strings.TrimSpace(*req.StudentID) != "" {
		if _, err := s.students.FindStudentInTenant(ctx, tenant, *req.StudentID); err != nil {
			return nil, err
		}
		studentID = *req.StudentID
	}
	if len(req.GuardianIDs) > 0 {
		if err := s.students.GuardiansExist(ctx, tenant, req.GuardianIDs); err != nil {
			return nil, err
		}
	}
	appGuardianIDs := []string{}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT guardian_id::text FROM application_guardians WHERE tenant_id = $1 AND application_id = $2`,
		tenant, applicationID)
	if err != nil {
		return nil, fmt.Errorf("admissions: list application guardians: %w", err)
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, fmt.Errorf("admissions: scan application guardian: %w", err)
		}
		appGuardianIDs = append(appGuardianIDs, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("admissions: begin enroll tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if studentID == "" {
		st, err := s.students.CreateStudentTx(ctx, tx, auth, students.StudentCreateRequest{
			FirstName:      a.ApplicantFirstName,
			LastName:       a.ApplicantLastName,
			DateOfBirth:    a.DateOfBirth,
			StructureID:    a.ApplyingForStructureID,
			AcademicYearID: a.AcademicYearID,
			ApplicationID:  &applicationID,
		}, correlationID)
		if err != nil {
			return nil, err
		}
		studentID = st.ID
	}
	tag, err := tx.Exec(ctx,
		`UPDATE admissions_applications SET status = 'enrolled', student_id = $1,
			updated_at = now(), updated_by_user_id = $2
		 WHERE tenant_id = $3 AND id = $4 AND status = 'accepted'`,
		studentID, auth.User.ID, tenant, applicationID)
	if err != nil {
		return nil, fmt.Errorf("admissions: mark application enrolled: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return nil, errAdmissions("admissions.application_not_accepted", 409, "Only accepted applications may be enrolled.")
	}
	seen := map[string]bool{}
	for _, guardianID := range append(append([]string{}, appGuardianIDs...), req.GuardianIDs...) {
		if seen[guardianID] {
			continue
		}
		seen[guardianID] = true
		err := s.students.LinkGuardianTx(ctx, tx, tenant, guardianID, studentID, "guardian", auth.User.ID, correlationID)
		if err != nil {
			var appErr *apperrors.AppError
			if errors.As(err, &appErr) && appErr.Code == "guardians.relationship_exists" {
				continue
			}
			return nil, err
		}
	}
	if err := s.appendEvent(ctx, tx, "admissions.student.enrolled", tenant, correlationID, map[string]any{
		"application_id": a.ID, "student_id": studentID,
		"academic_year_id": a.AcademicYearID, "structure_id": a.ApplyingForStructureID,
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("admissions: commit enroll tx: %w", err)
	}
	st, err := s.students.FindStudentInTenant(ctx, tenant, studentID)
	if err != nil {
		return nil, err
	}
	return &st, nil
}

// CreateEnquiry records an enquiry in the session tenant.
func (s *Service) CreateEnquiry(ctx context.Context, auth *identity.AuthContext, req EnquiryCreateRequest) (*Enquiry, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireCreate(auth); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.EnquirerName) == "" || utf8.RuneCountInString(req.EnquirerName) > 128 {
		return nil, errAdmissions("admissions.validation_failed", 400, "enquirer_name is required and must be at most 128 characters")
	}
	if req.EnquirerPhone != nil && utf8.RuneCountInString(*req.EnquirerPhone) > 32 {
		return nil, errAdmissions("admissions.validation_failed", 400, "enquirer_phone must be at most 32 characters")
	}
	if req.Notes != nil && utf8.RuneCountInString(*req.Notes) > 2000 {
		return nil, errAdmissions("admissions.validation_failed", 400, "notes must be at most 2000 characters")
	}
	if !validUUID(req.ApplyingForStructureID) || !validUUID(req.AcademicYearID) {
		return nil, errAdmissions("admissions.validation_failed", 400, "applying_for_structure_id and academic_year_id must be UUIDs")
	}
	var e Enquiry
	err = s.db.Pool().QueryRow(ctx,
		`INSERT INTO admissions_enquiries (tenant_id, enquirer_name, enquirer_phone,
			applying_for_structure_id, academic_year_id, notes, status,
			created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, 'open', $7, $7)
		 RETURNING `+enquiryColumns,
		tenant, req.EnquirerName, nullableText(req.EnquirerPhone),
		req.ApplyingForStructureID, req.AcademicYearID, nullableText(req.Notes), auth.User.ID).Scan(
		&e.ID, &e.TenantID, &e.EnquirerName, &e.EnquirerPhone,
		&e.ApplyingForStructureID, &e.AcademicYearID, &e.Notes, &e.Status,
		&e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("admissions: create enquiry: %w", err)
	}
	return &e, nil
}

// GetEnquiry returns one enquiry in the session tenant.
func (s *Service) GetEnquiry(ctx context.Context, auth *identity.AuthContext, enquiryID string) (*Enquiry, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireReview(auth); err != nil {
		return nil, err
	}
	if !validUUID(enquiryID) {
		return nil, errAdmissions("admissions.not_found", 404, "Enquiry was not found.")
	}
	e, err := s.findEnquiry(ctx, tenant, enquiryID)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// ListEnquiries returns the enquiries of the session tenant,
// filtered by status.
func (s *Service) ListEnquiries(ctx context.Context, auth *identity.AuthContext, status string, page, pageSize int) (EnquiryListResponse, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return EnquiryListResponse{}, err
	}
	if err := requireReview(auth); err != nil {
		return EnquiryListResponse{}, err
	}
	switch status {
	case "", "open", "converted", "closed":
	default:
		return EnquiryListResponse{}, errAdmissions("admissions.validation_failed", 400, "status is invalid")
	}
	conds := []string{"tenant_id = $1"}
	args := []any{tenant}
	if status != "" {
		args = append(args, status)
		conds = append(conds, fmt.Sprintf("status = $%d", len(args)))
	}
	where := strings.Join(conds, " AND ")
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM admissions_enquiries WHERE `+where, args...).Scan(&total); err != nil {
		return EnquiryListResponse{}, fmt.Errorf("admissions: count enquiries: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+enquiryColumns+` FROM admissions_enquiries WHERE `+where+
			` ORDER BY created_at ASC, id ASC LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2),
		append(append([]any{}, args...), pageSize, (page-1)*pageSize)...)
	if err != nil {
		return EnquiryListResponse{}, fmt.Errorf("admissions: list enquiries: %w", err)
	}
	defer rows.Close()
	data := []Enquiry{}
	for rows.Next() {
		e, err := scanEnquiry(rows)
		if err != nil {
			return EnquiryListResponse{}, fmt.Errorf("admissions: scan enquiry: %w", err)
		}
		data = append(data, e)
	}
	if err := rows.Err(); err != nil {
		return EnquiryListResponse{}, err
	}
	return EnquiryListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}
