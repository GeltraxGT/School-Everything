// Consent and guardian operations for the students domain.
// Consent rows are upserted per (student, consent_type): the
// contract's PATCH is the only write, and GET lists the records.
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
)

const consentColumns = `id::text, tenant_id::text, student_id::text, consent_type,
	granted, granted_at, granted_by_guardian_id::text, created_at, updated_at`

func scanConsent(row pgx.Row) (StudentConsent, error) {
	var c StudentConsent
	err := row.Scan(&c.ID, &c.TenantID, &c.StudentID, &c.ConsentType,
		&c.Granted, &c.GrantedAt, &c.GrantedByGuardianID, &c.CreatedAt, &c.UpdatedAt)
	return c, err
}

var validConsentTypes = map[string]bool{
	"photo_use": true, "data_processing": true, "field_trip": true,
	"medical_care": true, "communication": true,
}

// ListConsent returns the consent records for a student the caller
// may see, newest first.
func (s *Service) ListConsent(ctx context.Context, auth *identity.AuthContext, studentID string, page, pageSize int) (StudentConsentListResponse, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return StudentConsentListResponse{}, err
	}
	if err := requireRead(auth); err != nil {
		return StudentConsentListResponse{}, err
	}
	if !validUUID(studentID) {
		return StudentConsentListResponse{}, errStudents("students.not_found", 404, "Student was not found.")
	}
	if _, err := s.findStudent(ctx, tenant, studentID); err != nil {
		return StudentConsentListResponse{}, err
	}
	visible, err := s.studentVisible(ctx, tenant, auth, studentID)
	if err != nil {
		return StudentConsentListResponse{}, err
	}
	if !visible {
		return StudentConsentListResponse{}, errStudents("students.not_found", 404, "Student was not found.")
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM student_consents WHERE tenant_id = $1 AND student_id = $2`,
		tenant, studentID).Scan(&total); err != nil {
		return StudentConsentListResponse{}, fmt.Errorf("students: count consents: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+consentColumns+` FROM student_consents
		 WHERE tenant_id = $1 AND student_id = $2
		 ORDER BY consent_type ASC LIMIT $3 OFFSET $4`,
		tenant, studentID, pageSize, (page-1)*pageSize)
	if err != nil {
		return StudentConsentListResponse{}, fmt.Errorf("students: list consents: %w", err)
	}
	defer rows.Close()
	data := []StudentConsent{}
	for rows.Next() {
		c, err := scanConsent(rows)
		if err != nil {
			return StudentConsentListResponse{}, fmt.Errorf("students: scan consent: %w", err)
		}
		data = append(data, c)
	}
	if err := rows.Err(); err != nil {
		return StudentConsentListResponse{}, err
	}
	return StudentConsentListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// UpdateConsent grants or withdraws one consent type for a student,
// upserting the record, and emits students.consent.changed in the
// same transaction. A guardian granting consent must be linked to
// the student; without a guardian the consent is the student's own.
func (s *Service) UpdateConsent(ctx context.Context, auth *identity.AuthContext, studentID string, req StudentConsentUpdateRequest, correlationID string) (*StudentConsent, error) {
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
	if !validConsentTypes[req.ConsentType] {
		return nil, errStudents("students.validation_failed", 400, "consent_type is invalid")
	}
	if req.Granted == nil {
		return nil, errStudents("students.validation_failed", 400, "granted is required")
	}
	if req.GuardianID != nil && strings.TrimSpace(*req.GuardianID) != "" && !validUUID(*req.GuardianID) {
		return nil, errStudents("students.validation_failed", 400, "guardian_id must be a UUID")
	}
	if _, err := s.findStudent(ctx, tenant, studentID); err != nil {
		return nil, err
	}
	if req.GuardianID != nil && strings.TrimSpace(*req.GuardianID) != "" {
		var linked bool
		err := s.db.Pool().QueryRow(ctx,
			`SELECT true FROM guardian_relationships WHERE tenant_id = $1 AND student_id = $2 AND guardian_id = $3`,
			tenant, studentID, *req.GuardianID).Scan(&linked)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, errStudents("students.validation_failed", 400, "guardian is not linked to this student")
			}
			return nil, fmt.Errorf("students: check guardian link: %w", err)
		}
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("students: begin consent tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	now := time.Now().UTC()
	var c StudentConsent
	err = tx.QueryRow(ctx,
		`INSERT INTO student_consents (tenant_id, student_id, consent_type, granted,
			granted_at, granted_by_guardian_id, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
		 ON CONFLICT (tenant_id, student_id, consent_type)
		 DO UPDATE SET granted = EXCLUDED.granted, granted_at = EXCLUDED.granted_at,
			granted_by_guardian_id = EXCLUDED.granted_by_guardian_id,
			updated_at = now(), updated_by_user_id = EXCLUDED.updated_by_user_id
		 RETURNING `+consentColumns,
		tenant, studentID, req.ConsentType, *req.Granted, now,
		nullableUUID(req.GuardianID), auth.User.ID).Scan(
		&c.ID, &c.TenantID, &c.StudentID, &c.ConsentType,
		&c.Granted, &c.GrantedAt, &c.GrantedByGuardianID, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("students: upsert consent: %w", err)
	}
	data := map[string]any{
		"student_id": studentID, "consent_type": req.ConsentType,
		"granted": *req.Granted, "actor_user_id": auth.User.ID,
	}
	if req.GuardianID != nil && strings.TrimSpace(*req.GuardianID) != "" {
		data["guardian_id"] = *req.GuardianID
	}
	if err := s.appendEvent(ctx, tx, "students.consent.changed", tenant, correlationID, data); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("students: commit consent tx: %w", err)
	}
	return &c, nil
}

const guardianColumns = `id::text, tenant_id::text, user_id::text, first_name,
	last_name, email, phone, emergency_priority, created_at, updated_at`

func scanGuardian(row pgx.Row) (Guardian, error) {
	var g Guardian
	err := row.Scan(&g.ID, &g.TenantID, &g.UserID, &g.FirstName, &g.LastName,
		&g.Email, &g.Phone, &g.EmergencyPriority, &g.CreatedAt, &g.UpdatedAt)
	return g, err
}

func (s *Service) findGuardian(ctx context.Context, tenant, guardianID string) (Guardian, error) {
	g, err := scanGuardian(s.db.Pool().QueryRow(ctx,
		`SELECT `+guardianColumns+` FROM guardians WHERE tenant_id = $1 AND id = $2`, tenant, guardianID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return g, errGuardians("guardians.not_found", 404, "Guardian was not found.")
		}
		return g, fmt.Errorf("guardians: find guardian: %w", err)
	}
	return g, nil
}

func validateGuardianNames(first, last string) error {
	if strings.TrimSpace(first) == "" || utf8.RuneCountInString(first) > 64 {
		return errGuardians("guardians.validation_failed", 400, "first_name is required and must be at most 64 characters")
	}
	if strings.TrimSpace(last) == "" || utf8.RuneCountInString(last) > 64 {
		return errGuardians("guardians.validation_failed", 400, "last_name is required and must be at most 64 characters")
	}
	return nil
}

func validateGuardianContact(email, phone *string, priority *int) error {
	if email != nil && strings.TrimSpace(*email) != "" && !validEmail(*email) {
		return errGuardians("guardians.validation_failed", 400, "email is invalid")
	}
	if phone != nil && utf8.RuneCountInString(*phone) > 32 {
		return errGuardians("guardians.validation_failed", 400, "phone must be at most 32 characters")
	}
	if priority != nil && (*priority < 1 || *priority > 5) {
		return errGuardians("guardians.validation_failed", 400, "emergency_priority must be between 1 and 5")
	}
	return nil
}

// CreateGuardian creates a guardian profile in the session tenant.
func (s *Service) CreateGuardian(ctx context.Context, auth *identity.AuthContext, req GuardianCreateRequest) (*Guardian, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireManage(auth); err != nil {
		return nil, err
	}
	if err := validateGuardianNames(req.FirstName, req.LastName); err != nil {
		return nil, err
	}
	if err := validateGuardianContact(req.Email, req.Phone, req.EmergencyPriority); err != nil {
		return nil, err
	}
	if req.UserID != nil && strings.TrimSpace(*req.UserID) != "" && !validUUID(*req.UserID) {
		return nil, errGuardians("guardians.validation_failed", 400, "user_id must be a UUID")
	}
	var g Guardian
	err = s.db.Pool().QueryRow(ctx,
		`INSERT INTO guardians (tenant_id, user_id, first_name, last_name, email, phone,
			emergency_priority, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $8)
		 RETURNING `+guardianColumns,
		tenant, nullableUUID(req.UserID), req.FirstName, req.LastName,
		nullableText(req.Email), nullableText(req.Phone), req.EmergencyPriority, auth.User.ID).Scan(
		&g.ID, &g.TenantID, &g.UserID, &g.FirstName, &g.LastName,
		&g.Email, &g.Phone, &g.EmergencyPriority, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "violates foreign key") {
			return nil, errGuardians("guardians.validation_failed", 400, "user_id does not reference a user")
		}
		return nil, fmt.Errorf("guardians: create guardian: %w", err)
	}
	return &g, nil
}

// visibleGuardianIDs returns the guardian ids a read-only caller
// may see, and whether the caller is narrowed at all. A caller
// with students.record.manage is unrestricted. A caller who is a
// guardian sees their own profile; a caller who is a student sees
// the guardians of their own record. A parent or student caller
// is narrowed even when that set is empty: an own-scope caller
// with no linked profile sees nothing, never the whole tenant.
// Other readers with students.record.read read tenant-wide.
func (s *Service) visibleGuardianIDs(ctx context.Context, tenant string, auth *identity.AuthContext) ([]string, bool, error) {
	if canManage(auth) {
		return nil, false, nil
	}
	if students, limited, err := s.hostelStudentIDs(ctx, tenant, auth); err != nil {
		return nil, false, err
	} else if limited {
		rows, err := s.db.Pool().Query(ctx, `
			SELECT DISTINCT guardian_id::text FROM guardian_relationships WHERE tenant_id = $1 AND student_id::text = ANY($2)`, tenant, students)
		if err != nil {
			return nil, false, fmt.Errorf("guardians: guardians of hostel students: %w", err)
		}
		ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
		return ids, true, err
	}
	if auth == nil || auth.ActiveMembership == nil || !identity.MembershipIsOwnScoped(*auth.ActiveMembership) {
		return nil, false, nil
	}
	ids := map[string]bool{}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT id::text FROM guardians WHERE tenant_id = $1 AND user_id = $2`, tenant, auth.User.ID)
	if err != nil {
		return nil, false, fmt.Errorf("guardians: own guardian records: %w", err)
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, false, fmt.Errorf("guardians: scan own guardian: %w", err)
		}
		ids[id] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, false, err
	}
	rows, err = s.db.Pool().Query(ctx,
		`SELECT gr.guardian_id::text FROM guardian_relationships gr
		 JOIN students st ON st.id = gr.student_id
		 WHERE gr.tenant_id = $1 AND st.tenant_id = $1 AND st.user_id = $2`,
		tenant, auth.User.ID)
	if err != nil {
		return nil, false, fmt.Errorf("guardians: guardians of own record: %w", err)
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, false, fmt.Errorf("guardians: scan guardian of own record: %w", err)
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

func (s *Service) guardianVisible(ctx context.Context, tenant string, auth *identity.AuthContext, guardianID string) (bool, error) {
	ids, narrowed, err := s.visibleGuardianIDs(ctx, tenant, auth)
	if err != nil {
		return false, err
	}
	if !narrowed {
		return true, nil
	}
	for _, id := range ids {
		if id == guardianID {
			return true, nil
		}
	}
	return false, nil
}

// GetGuardian returns one guardian the caller may see.
func (s *Service) GetGuardian(ctx context.Context, auth *identity.AuthContext, guardianID string) (*Guardian, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireRead(auth); err != nil {
		return nil, err
	}
	if !validUUID(guardianID) {
		return nil, errGuardians("guardians.not_found", 404, "Guardian was not found.")
	}
	g, err := s.findGuardian(ctx, tenant, guardianID)
	if err != nil {
		return nil, err
	}
	visible, err := s.guardianVisible(ctx, tenant, auth, guardianID)
	if err != nil {
		return nil, err
	}
	if !visible {
		return nil, errGuardians("guardians.not_found", 404, "Guardian was not found.")
	}
	return &g, nil
}

// ListGuardians returns the guardians the caller may see.
func (s *Service) ListGuardians(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (GuardianListResponse, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return GuardianListResponse{}, err
	}
	if err := requireRead(auth); err != nil {
		return GuardianListResponse{}, err
	}
	ids, narrowed, err := s.visibleGuardianIDs(ctx, tenant, auth)
	if err != nil {
		return GuardianListResponse{}, err
	}
	if narrowed && len(ids) == 0 {
		return GuardianListResponse{Data: []Guardian{}, Pagination: paginate(page, pageSize, 0)}, nil
	}
	where := "tenant_id = $1"
	args := []any{tenant}
	if narrowed {
		args = append(args, ids)
		where += fmt.Sprintf(" AND id = ANY($%d)", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM guardians WHERE `+where, args...).Scan(&total); err != nil {
		return GuardianListResponse{}, fmt.Errorf("guardians: count guardians: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+guardianColumns+` FROM guardians WHERE `+where+
			` ORDER BY created_at ASC, id ASC LIMIT $`+fmt.Sprint(len(args)+1)+` OFFSET $`+fmt.Sprint(len(args)+2),
		append(append([]any{}, args...), pageSize, (page-1)*pageSize)...)
	if err != nil {
		return GuardianListResponse{}, fmt.Errorf("guardians: list guardians: %w", err)
	}
	defer rows.Close()
	data := []Guardian{}
	for rows.Next() {
		g, err := scanGuardian(rows)
		if err != nil {
			return GuardianListResponse{}, fmt.Errorf("guardians: scan guardian: %w", err)
		}
		data = append(data, g)
	}
	if err := rows.Err(); err != nil {
		return GuardianListResponse{}, err
	}
	return GuardianListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// UpdateGuardian applies the allowlisted fields.
func (s *Service) UpdateGuardian(ctx context.Context, auth *identity.AuthContext, guardianID string, req GuardianUpdateRequest) (*Guardian, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireManage(auth); err != nil {
		return nil, err
	}
	if !validUUID(guardianID) {
		return nil, errGuardians("guardians.not_found", 404, "Guardian was not found.")
	}
	if req.FirstName != nil {
		if strings.TrimSpace(*req.FirstName) == "" || utf8.RuneCountInString(*req.FirstName) > 64 {
			return nil, errGuardians("guardians.validation_failed", 400, "first_name must be at most 64 characters")
		}
	}
	if req.LastName != nil {
		if strings.TrimSpace(*req.LastName) == "" || utf8.RuneCountInString(*req.LastName) > 64 {
			return nil, errGuardians("guardians.validation_failed", 400, "last_name must be at most 64 characters")
		}
	}
	if err := validateGuardianContact(req.Email, req.Phone, req.EmergencyPriority); err != nil {
		return nil, err
	}
	if _, err := s.findGuardian(ctx, tenant, guardianID); err != nil {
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
	if req.Email != nil {
		args = append(args, nullableText(req.Email))
		sets = append(sets, fmt.Sprintf("email = $%d", len(args)))
	}
	if req.Phone != nil {
		args = append(args, nullableText(req.Phone))
		sets = append(sets, fmt.Sprintf("phone = $%d", len(args)))
	}
	if req.EmergencyPriority != nil {
		args = append(args, *req.EmergencyPriority)
		sets = append(sets, fmt.Sprintf("emergency_priority = $%d", len(args)))
	}
	var g Guardian
	err = s.db.Pool().QueryRow(ctx,
		`UPDATE guardians SET `+strings.Join(sets, ", ")+
			` WHERE tenant_id = $1 AND id = $`+fmt.Sprint(len(args)+1)+
			` RETURNING `+guardianColumns,
		append(append([]any{}, args...), guardianID)...).Scan(
		&g.ID, &g.TenantID, &g.UserID, &g.FirstName, &g.LastName,
		&g.Email, &g.Phone, &g.EmergencyPriority, &g.CreatedAt, &g.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errGuardians("guardians.not_found", 404, "Guardian was not found.")
		}
		return nil, fmt.Errorf("guardians: update guardian: %w", err)
	}
	return &g, nil
}

const relationshipColumns = `id::text, tenant_id::text, guardian_id::text, student_id::text,
	relationship_type, verified, verified_at, verified_by_user_id::text, created_at, updated_at`

func scanRelationship(row pgx.Row) (GuardianRelationship, error) {
	var r GuardianRelationship
	err := row.Scan(&r.ID, &r.TenantID, &r.GuardianID, &r.StudentID,
		&r.RelationshipType, &r.Verified, &r.VerifiedAt, &r.VerifiedByUserID,
		&r.CreatedAt, &r.UpdatedAt)
	return r, err
}

// relationshipWithGuardianColumns is the relationship row joined
// to its guardian profile, so the student-guardians list embeds
// the guardian's name and contact in the same query. The
// guardian columns are qualified because guardians shares id,
// tenant_id, created_at, and updated_at with the relationship
// row. The join is inner: guardian_id is NOT NULL with a foreign
// key to guardians, so every relationship has its guardian.
const relationshipWithGuardianColumns = `gr.id::text, gr.tenant_id::text, gr.guardian_id::text, gr.student_id::text,
	gr.relationship_type, gr.verified, gr.verified_at, gr.verified_by_user_id::text,
	gr.created_at, gr.updated_at, g.first_name, g.last_name, g.email, g.phone`

func scanRelationshipWithGuardian(row pgx.Row) (GuardianRelationship, error) {
	var r GuardianRelationship
	err := row.Scan(&r.ID, &r.TenantID, &r.GuardianID, &r.StudentID,
		&r.RelationshipType, &r.Verified, &r.VerifiedAt, &r.VerifiedByUserID,
		&r.CreatedAt, &r.UpdatedAt, &r.FirstName, &r.LastName, &r.Email, &r.Phone)
	return r, err
}

var validRelationshipTypes = map[string]bool{
	"father": true, "mother": true, "guardian": true, "other": true,
}

// CreateRelationship links a guardian to a student. The link
// starts unverified, and emits guardians.relationship.created.
func (s *Service) CreateRelationship(ctx context.Context, auth *identity.AuthContext, guardianID string, req GuardianRelationshipCreateRequest, correlationID string) (*GuardianRelationship, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireManage(auth); err != nil {
		return nil, err
	}
	if !validUUID(guardianID) {
		return nil, errGuardians("guardians.not_found", 404, "Guardian was not found.")
	}
	if !validUUID(req.StudentID) {
		return nil, errStudents("students.not_found", 404, "Student was not found.")
	}
	if !validRelationshipTypes[req.RelationshipType] {
		return nil, errGuardians("guardians.validation_failed", 400, "relationship_type is invalid")
	}
	if _, err := s.findGuardian(ctx, tenant, guardianID); err != nil {
		return nil, err
	}
	if _, err := s.findStudent(ctx, tenant, req.StudentID); err != nil {
		return nil, err
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("guardians: begin relationship tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := s.LinkGuardianTx(ctx, tx, tenant, guardianID, req.StudentID, req.RelationshipType, auth.User.ID, correlationID); err != nil {
		return nil, err
	}
	var rel GuardianRelationship
	err = tx.QueryRow(ctx,
		`SELECT `+relationshipColumns+` FROM guardian_relationships
		 WHERE tenant_id = $1 AND guardian_id = $2 AND student_id = $3`,
		tenant, guardianID, req.StudentID).Scan(
		&rel.ID, &rel.TenantID, &rel.GuardianID, &rel.StudentID,
		&rel.RelationshipType, &rel.Verified, &rel.VerifiedAt, &rel.VerifiedByUserID,
		&rel.CreatedAt, &rel.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("guardians: read created relationship: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("guardians: commit relationship tx: %w", err)
	}
	return &rel, nil
}

// ListStudentGuardians returns the guardian relationships of one
// student the caller may see.
func (s *Service) ListStudentGuardians(ctx context.Context, auth *identity.AuthContext, studentID string, page, pageSize int) (GuardianRelationshipListResponse, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return GuardianRelationshipListResponse{}, err
	}
	if err := requireRead(auth); err != nil {
		return GuardianRelationshipListResponse{}, err
	}
	if !validUUID(studentID) {
		return GuardianRelationshipListResponse{}, errStudents("students.not_found", 404, "Student was not found.")
	}
	if _, err := s.findStudent(ctx, tenant, studentID); err != nil {
		return GuardianRelationshipListResponse{}, err
	}
	visible, err := s.studentVisible(ctx, tenant, auth, studentID)
	if err != nil {
		return GuardianRelationshipListResponse{}, err
	}
	if !visible {
		return GuardianRelationshipListResponse{}, errStudents("students.not_found", 404, "Student was not found.")
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM guardian_relationships WHERE tenant_id = $1 AND student_id = $2`,
		tenant, studentID).Scan(&total); err != nil {
		return GuardianRelationshipListResponse{}, fmt.Errorf("guardians: count relationships: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+relationshipWithGuardianColumns+` FROM guardian_relationships gr
		 JOIN guardians g ON g.id = gr.guardian_id AND g.tenant_id = gr.tenant_id
		 WHERE gr.tenant_id = $1 AND gr.student_id = $2
		 ORDER BY gr.created_at ASC, gr.id ASC LIMIT $3 OFFSET $4`,
		tenant, studentID, pageSize, (page-1)*pageSize)
	if err != nil {
		return GuardianRelationshipListResponse{}, fmt.Errorf("guardians: list relationships: %w", err)
	}
	defer rows.Close()
	data := []GuardianRelationship{}
	for rows.Next() {
		rel, err := scanRelationshipWithGuardian(rows)
		if err != nil {
			return GuardianRelationshipListResponse{}, fmt.Errorf("guardians: scan relationship: %w", err)
		}
		data = append(data, rel)
	}
	if err := rows.Err(); err != nil {
		return GuardianRelationshipListResponse{}, err
	}
	return GuardianRelationshipListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// VerifyRelationship marks a relationship verified or unverified
// and emits guardians.relationship.verified in the same
// transaction. Verifying an already-verified relationship with the
// same value is a no-op write that still returns the record.
func (s *Service) VerifyRelationship(ctx context.Context, auth *identity.AuthContext, relationshipID string, req GuardianRelationshipVerifyRequest, correlationID string) (*GuardianRelationship, error) {
	tenant, err := activeTenant(auth)
	if err != nil {
		return nil, err
	}
	if err := requireManage(auth); err != nil {
		return nil, err
	}
	if !validUUID(relationshipID) {
		return nil, errGuardians("guardians.not_found", 404, "Relationship was not found.")
	}
	if req.Verified == nil {
		return nil, errGuardians("guardians.validation_failed", 400, "verified is required")
	}
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("guardians: begin verify tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var rel GuardianRelationship
	err = tx.QueryRow(ctx,
		`SELECT `+relationshipColumns+` FROM guardian_relationships
		 WHERE tenant_id = $1 AND id = $2`, tenant, relationshipID).Scan(
		&rel.ID, &rel.TenantID, &rel.GuardianID, &rel.StudentID,
		&rel.RelationshipType, &rel.Verified, &rel.VerifiedAt, &rel.VerifiedByUserID,
		&rel.CreatedAt, &rel.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errGuardians("guardians.not_found", 404, "Relationship was not found.")
		}
		return nil, fmt.Errorf("guardians: find relationship: %w", err)
	}
	now := time.Now().UTC()
	var verifiedAt any
	var verifiedBy any
	if *req.Verified {
		verifiedAt = now
		verifiedBy = auth.User.ID
	}
	err = tx.QueryRow(ctx,
		`UPDATE guardian_relationships
		 SET verified = $1, verified_at = $2, verified_by_user_id = $3,
			updated_at = now(), updated_by_user_id = $4
		 WHERE tenant_id = $5 AND id = $6
		 RETURNING `+relationshipColumns,
		*req.Verified, verifiedAt, verifiedBy, auth.User.ID, tenant, relationshipID).Scan(
		&rel.ID, &rel.TenantID, &rel.GuardianID, &rel.StudentID,
		&rel.RelationshipType, &rel.Verified, &rel.VerifiedAt, &rel.VerifiedByUserID,
		&rel.CreatedAt, &rel.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("guardians: verify relationship: %w", err)
	}
	data := map[string]any{
		"relationship_id": rel.ID, "guardian_id": rel.GuardianID,
		"student_id": rel.StudentID, "verified": *req.Verified,
		"verified_by_user_id": auth.User.ID,
	}
	if err := s.appendEvent(ctx, tx, "guardians.relationship.verified", tenant, correlationID, data); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("guardians: commit verify tx: %w", err)
	}
	return &rel, nil
}
