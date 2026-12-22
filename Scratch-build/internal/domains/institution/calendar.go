// Campuses, academic years, terms, and holidays: the tenant-owned
// calendar records. Every method takes the session tenant from the
// AuthContext (ADR-011) and filters on tenant_id at the query
// boundary. A record in another tenant is a 404, never a 403.
package institution

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
)

// campusExists reports whether a campus id belongs to the tenant.
func (s *Service) campusExists(ctx context.Context, tenant, campusID string) (bool, error) {
	var n int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM campuses WHERE tenant_id = $1 AND id = $2`, tenant, campusID).Scan(&n); err != nil {
		return false, fmt.Errorf("institution: check campus: %w", err)
	}
	return n > 0, nil
}

// ListCampuses lists campuses of the session tenant, oldest first.
func (s *Service) ListCampuses(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (CampusListResponse, error) {
	tenant, err := requireSessionTenant(auth, "institution.profile.read")
	if err != nil {
		return CampusListResponse{}, err
	}
	q, err := database.NewTenantQuerier(s.db, tenant)
	if err != nil {
		return CampusListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM campuses WHERE tenant_id = $1`, tenant).Scan(&total); err != nil {
		return CampusListResponse{}, fmt.Errorf("institution: count campuses: %w", err)
	}
	rows, err := q.Query(ctx,
		`SELECT id::text, tenant_id::text, name, code, timezone, address, status, created_at, updated_at
		 FROM campuses WHERE tenant_id = $1
		 ORDER BY created_at ASC LIMIT $2 OFFSET $3`,
		pageSize, (page-1)*pageSize)
	if err != nil {
		return CampusListResponse{}, fmt.Errorf("institution: list campuses: %w", err)
	}
	defer rows.Close()
	data := []Campus{}
	for rows.Next() {
		c, err := scanCampus(rows)
		if err != nil {
			return CampusListResponse{}, fmt.Errorf("institution: scan campus: %w", err)
		}
		data = append(data, c)
	}
	if err := rows.Err(); err != nil {
		return CampusListResponse{}, err
	}
	return CampusListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// CreateCampus creates a campus inside the session tenant. The
// code must be unique within the tenant, and the campus is created
// active. institution.campus.created is appended to the outbox in
// the same transaction as the campus row.
func (s *Service) CreateCampus(ctx context.Context, auth *identity.AuthContext, req CampusCreateRequest, correlationID string) (*Campus, error) {
	tenant, err := requireSessionTenant(auth, "institution.campus.manage")
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 128 {
		return nil, errValidation("name is required and must be at most 128 characters")
	}
	code := strings.TrimSpace(req.Code)
	if code == "" || len(code) > 32 {
		return nil, errValidation("code is required and must be at most 32 characters")
	}
	timezone := req.Timezone
	if timezone == "" {
		timezone = "Asia/Kolkata"
	}
	if _, err := time.LoadLocation(timezone); err != nil {
		return nil, errValidation("timezone must be a valid IANA timezone")
	}
	now := time.Now().UTC()
	tx, err := s.db.Pool().Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("institution: begin create campus tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var c Campus
	err = tx.QueryRow(ctx,
		`INSERT INTO campuses (tenant_id, name, code, timezone, address, status, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, 'active', $6, $6)
		 RETURNING id::text, tenant_id::text, name, code, timezone, address, status, created_at, updated_at`,
		tenant, name, code, timezone, req.Address, auth.User.ID).Scan(
		&c.ID, &c.TenantID, &c.Name, &c.Code, &c.Timezone, &c.Address, &c.Status, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, errInst("institution.campus_code_in_use", 409, "A campus with this code already exists in the tenant.")
		}
		return nil, fmt.Errorf("institution: create campus: %w", err)
	}
	if err := s.outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: "institution.campus.created", EventVersion: 1,
		TenantID: tenant, OccurredAt: now, CorrelationID: correlationID,
		Data: map[string]any{
			"campus_id": c.ID, "tenant_id": tenant,
			"code": c.Code, "created_by_user_id": auth.User.ID,
		},
	}); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("institution: commit create campus tx: %w", err)
	}
	return &c, nil
}

// campusByID reads one campus of the session tenant.
func (s *Service) campusByID(ctx context.Context, tenant, campusID string) (Campus, error) {
	c, err := scanCampus(s.db.Pool().QueryRow(ctx,
		`SELECT id::text, tenant_id::text, name, code, timezone, address, status, created_at, updated_at
		 FROM campuses WHERE tenant_id = $1 AND id = $2`, tenant, campusID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c, errInst("institution.campus_not_found", 404, "No campus with this id exists in the session tenant.")
		}
		return c, fmt.Errorf("institution: find campus: %w", err)
	}
	return c, nil
}

// GetCampus reads one campus of the session tenant.
func (s *Service) GetCampus(ctx context.Context, auth *identity.AuthContext, campusID string) (*Campus, error) {
	tenant, err := requireSessionTenant(auth, "institution.profile.read")
	if err != nil {
		return nil, err
	}
	c, err := s.campusByID(ctx, tenant, campusID)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// UpdateCampus updates the allowlisted fields of a campus of the
// session tenant. Code is never updatable here: it is the campus
// identity within the tenant.
func (s *Service) UpdateCampus(ctx context.Context, auth *identity.AuthContext, campusID string, req CampusUpdateRequest) (*Campus, error) {
	tenant, err := requireSessionTenant(auth, "institution.campus.manage")
	if err != nil {
		return nil, err
	}
	if req.Name == nil && req.Address == nil && req.Timezone == nil && req.Status == nil {
		return nil, errValidation("at least one updatable field is required")
	}
	c, err := s.campusByID(ctx, tenant, campusID)
	if err != nil {
		return nil, err
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" || len(name) > 128 {
			return nil, errValidation("name must be non-empty and at most 128 characters")
		}
		c.Name = name
	}
	if req.Address != nil {
		c.Address = *req.Address
	}
	if req.Timezone != nil {
		if _, err := time.LoadLocation(*req.Timezone); err != nil {
			return nil, errValidation("timezone must be a valid IANA timezone")
		}
		c.Timezone = *req.Timezone
	}
	if req.Status != nil {
		if *req.Status != "active" && *req.Status != "inactive" {
			return nil, errValidation("status must be active or inactive")
		}
		c.Status = *req.Status
	}
	if err := s.db.Pool().QueryRow(ctx,
		`UPDATE campuses SET name = $1, address = $2, timezone = $3, status = $4, updated_at = now(), updated_by_user_id = $5
		 WHERE id = $6 AND tenant_id = $7
		 RETURNING id::text, tenant_id::text, name, code, timezone, address, status, created_at, updated_at`,
		c.Name, c.Address, c.Timezone, c.Status, auth.User.ID, campusID, tenant).Scan(
		&c.ID, &c.TenantID, &c.Name, &c.Code, &c.Timezone, &c.Address, &c.Status, &c.CreatedAt, &c.UpdatedAt); err != nil {
		return nil, fmt.Errorf("institution: update campus: %w", err)
	}
	return &c, nil
}

// yearOverlaps reports whether another academic year of the tenant
// covers any of the given dates for the same campus scope. A NULL
// campus_id means all campuses, so it overlaps every scope.
func (s *Service) yearOverlaps(ctx context.Context, tenant string, excludeID *string, campusID *string, starts, ends Date) (bool, error) {
	var n int
	err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM academic_years
		 WHERE tenant_id = $1 AND ($2::uuid IS NULL OR id <> $2)
		   AND starts_on <= $4 AND ends_on >= $3
		   AND (campus_id IS NULL OR $5::uuid IS NULL OR campus_id = $5)`,
		tenant, excludeID, starts.String(), ends.String(), campusID).Scan(&n)
	if err != nil {
		return false, fmt.Errorf("institution: check year overlap: %w", err)
	}
	return n > 0, nil
}

// ListAcademicYears lists academic years of the session tenant,
// oldest first.
func (s *Service) ListAcademicYears(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (AcademicYearListResponse, error) {
	tenant, err := requireSessionTenant(auth, "institution.profile.read")
	if err != nil {
		return AcademicYearListResponse{}, err
	}
	q, err := database.NewTenantQuerier(s.db, tenant)
	if err != nil {
		return AcademicYearListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM academic_years WHERE tenant_id = $1`, tenant).Scan(&total); err != nil {
		return AcademicYearListResponse{}, fmt.Errorf("institution: count academic years: %w", err)
	}
	rows, err := q.Query(ctx,
		`SELECT id::text, tenant_id::text, campus_id::text, name, starts_on, ends_on, status, created_at, updated_at
		 FROM academic_years WHERE tenant_id = $1
		 ORDER BY starts_on ASC LIMIT $2 OFFSET $3`,
		pageSize, (page-1)*pageSize)
	if err != nil {
		return AcademicYearListResponse{}, fmt.Errorf("institution: list academic years: %w", err)
	}
	defer rows.Close()
	data := []AcademicYear{}
	for rows.Next() {
		y, err := scanYear(rows)
		if err != nil {
			return AcademicYearListResponse{}, fmt.Errorf("institution: scan academic year: %w", err)
		}
		data = append(data, y)
	}
	if err := rows.Err(); err != nil {
		return AcademicYearListResponse{}, err
	}
	return AcademicYearListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// CreateAcademicYear creates an academic year inside the session
// tenant. Overlapping years for the same campus scope conflict.
func (s *Service) CreateAcademicYear(ctx context.Context, auth *identity.AuthContext, req AcademicYearCreateRequest) (*AcademicYear, error) {
	tenant, err := requireSessionTenant(auth, "institution.config.manage")
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 64 {
		return nil, errValidation("name is required and must be at most 64 characters")
	}
	if req.StartsOn.IsZero() || req.EndsOn.IsZero() {
		return nil, errValidation("starts_on and ends_on are required")
	}
	if req.EndsOn.Before(req.StartsOn.Time) {
		return nil, errValidation("ends_on must not be before starts_on")
	}
	if req.CampusID != nil {
		ok, err := s.campusExists(ctx, tenant, *req.CampusID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errValidation("campus_id does not name a campus in the session tenant")
		}
	}
	overlaps, err := s.yearOverlaps(ctx, tenant, nil, req.CampusID, req.StartsOn, req.EndsOn)
	if err != nil {
		return nil, err
	}
	if overlaps {
		return nil, errInst("institution.academic_year_overlap", 409, "An academic year already covers these dates for this campus.")
	}
	var y AcademicYear
	err = s.db.Pool().QueryRow(ctx,
		`INSERT INTO academic_years (tenant_id, campus_id, name, starts_on, ends_on, status, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, 'draft', $6, $6)
		 RETURNING id::text, tenant_id::text, campus_id::text, name, starts_on, ends_on, status, created_at, updated_at`,
		tenant, req.CampusID, name, req.StartsOn.String(), req.EndsOn.String(), auth.User.ID).Scan(
		&y.ID, &y.TenantID, &y.CampusID, &y.Name, &y.StartsOn.Time, &y.EndsOn.Time, &y.Status, &y.CreatedAt, &y.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("institution: create academic year: %w", err)
	}
	y.StartsOn = Date{y.StartsOn.Time}
	y.EndsOn = Date{y.EndsOn.Time}
	return &y, nil
}

// yearByID reads one academic year of the session tenant.
func (s *Service) yearByID(ctx context.Context, tenant, yearID string) (AcademicYear, error) {
	y, err := scanYear(s.db.Pool().QueryRow(ctx,
		`SELECT id::text, tenant_id::text, campus_id::text, name, starts_on, ends_on, status, created_at, updated_at
		 FROM academic_years WHERE tenant_id = $1 AND id = $2`, tenant, yearID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return y, errInst("institution.not_found", 404, "Academic year was not found.")
		}
		return y, fmt.Errorf("institution: find academic year: %w", err)
	}
	return y, nil
}

// GetAcademicYear reads one academic year of the session tenant.
func (s *Service) GetAcademicYear(ctx context.Context, auth *identity.AuthContext, yearID string) (*AcademicYear, error) {
	tenant, err := requireSessionTenant(auth, "institution.profile.read")
	if err != nil {
		return nil, err
	}
	y, err := s.yearByID(ctx, tenant, yearID)
	if err != nil {
		return nil, err
	}
	return &y, nil
}

// UpdateAcademicYear updates the allowlisted fields of an academic
// year. Only draft years may become active; closed years are
// read-only. A date change must not create an overlap.
func (s *Service) UpdateAcademicYear(ctx context.Context, auth *identity.AuthContext, yearID string, req AcademicYearUpdateRequest) (*AcademicYear, error) {
	tenant, err := requireSessionTenant(auth, "institution.config.manage")
	if err != nil {
		return nil, err
	}
	if req.Name == nil && req.StartsOn == nil && req.EndsOn == nil && req.Status == nil {
		return nil, errValidation("at least one updatable field is required")
	}
	y, err := s.yearByID(ctx, tenant, yearID)
	if err != nil {
		return nil, err
	}
	if y.Status == "closed" {
		return nil, errValidation("a closed academic year is read-only")
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" || len(name) > 64 {
			return nil, errValidation("name must be non-empty and at most 64 characters")
		}
		y.Name = name
	}
	starts, ends := y.StartsOn, y.EndsOn
	if req.StartsOn != nil {
		starts = *req.StartsOn
	}
	if req.EndsOn != nil {
		ends = *req.EndsOn
	}
	if ends.Before(starts.Time) {
		return nil, errValidation("ends_on must not be before starts_on")
	}
	if req.Status != nil {
		if !validStatusTransition(y.Status, *req.Status) {
			return nil, errValidation("status cannot move from " + y.Status + " to " + *req.Status)
		}
		y.Status = *req.Status
	}
	if req.StartsOn != nil || req.EndsOn != nil {
		overlaps, err := s.yearOverlaps(ctx, tenant, &yearID, y.CampusID, starts, ends)
		if err != nil {
			return nil, err
		}
		if overlaps {
			return nil, errInst("institution.academic_year_overlap", 409, "An academic year already covers these dates for this campus.")
		}
	}
	y.StartsOn, y.EndsOn = starts, ends
	if err := s.db.Pool().QueryRow(ctx,
		`UPDATE academic_years SET name = $1, starts_on = $2, ends_on = $3, status = $4, updated_at = now(), updated_by_user_id = $5
		 WHERE id = $6 AND tenant_id = $7
		 RETURNING id::text, tenant_id::text, campus_id::text, name, starts_on, ends_on, status, created_at, updated_at`,
		y.Name, y.StartsOn.String(), y.EndsOn.String(), y.Status, auth.User.ID, yearID, tenant).Scan(
		&y.ID, &y.TenantID, &y.CampusID, &y.Name, &y.StartsOn.Time, &y.EndsOn.Time, &y.Status, &y.CreatedAt, &y.UpdatedAt); err != nil {
		return nil, fmt.Errorf("institution: update academic year: %w", err)
	}
	y.StartsOn = Date{y.StartsOn.Time}
	y.EndsOn = Date{y.EndsOn.Time}
	return &y, nil
}

// requireTermReader lets families and staff who can read a student
// also read term names and dates: a report card is chosen by term.
func requireTermReader(auth *identity.AuthContext) (string, error) {
	if tenant, err := requireSessionTenant(auth, "institution.profile.read"); err == nil {
		return tenant, nil
	}
	return requireSessionTenant(auth, "students.record.read")
}

// ListTerms lists terms of an academic year of the session tenant.
func (s *Service) ListTerms(ctx context.Context, auth *identity.AuthContext, yearID string, page, pageSize int) (TermListResponse, error) {
	tenant, err := requireTermReader(auth)
	if err != nil {
		return TermListResponse{}, err
	}
	if _, err := s.yearByID(ctx, tenant, yearID); err != nil {
		return TermListResponse{}, err
	}
	q, err := database.NewTenantQuerier(s.db, tenant)
	if err != nil {
		return TermListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM terms WHERE tenant_id = $1 AND academic_year_id = $2`, tenant, yearID).Scan(&total); err != nil {
		return TermListResponse{}, fmt.Errorf("institution: count terms: %w", err)
	}
	rows, err := q.Query(ctx,
		`SELECT id::text, tenant_id::text, academic_year_id::text, name, starts_on, ends_on, status, created_at, updated_at
		 FROM terms WHERE tenant_id = $1 AND academic_year_id = $2
		 ORDER BY starts_on ASC LIMIT $3 OFFSET $4`,
		yearID, pageSize, (page-1)*pageSize)
	if err != nil {
		return TermListResponse{}, fmt.Errorf("institution: list terms: %w", err)
	}
	defer rows.Close()
	data := []Term{}
	for rows.Next() {
		t, err := scanTerm(rows)
		if err != nil {
			return TermListResponse{}, fmt.Errorf("institution: scan term: %w", err)
		}
		data = append(data, t)
	}
	if err := rows.Err(); err != nil {
		return TermListResponse{}, err
	}
	return TermListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// CreateTerm creates a term inside an academic year of the session
// tenant. Term dates must fall inside the year.
func (s *Service) CreateTerm(ctx context.Context, auth *identity.AuthContext, yearID string, req TermCreateRequest) (*Term, error) {
	tenant, err := requireSessionTenant(auth, "institution.config.manage")
	if err != nil {
		return nil, err
	}
	year, err := s.yearByID(ctx, tenant, yearID)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 64 {
		return nil, errValidation("name is required and must be at most 64 characters")
	}
	if req.StartsOn.IsZero() || req.EndsOn.IsZero() {
		return nil, errValidation("starts_on and ends_on are required")
	}
	if req.EndsOn.Before(req.StartsOn.Time) {
		return nil, errValidation("ends_on must not be before starts_on")
	}
	if req.StartsOn.Before(year.StartsOn.Time) || req.EndsOn.After(year.EndsOn.Time) {
		return nil, errValidation("term dates must fall inside the academic year")
	}
	var t Term
	err = s.db.Pool().QueryRow(ctx,
		`INSERT INTO terms (tenant_id, academic_year_id, name, starts_on, ends_on, status, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, 'draft', $6, $6)
		 RETURNING id::text, tenant_id::text, academic_year_id::text, name, starts_on, ends_on, status, created_at, updated_at`,
		tenant, yearID, name, req.StartsOn.String(), req.EndsOn.String(), auth.User.ID).Scan(
		&t.ID, &t.TenantID, &t.AcademicYearID, &t.Name, &t.StartsOn.Time, &t.EndsOn.Time, &t.Status, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("institution: create term: %w", err)
	}
	t.StartsOn = Date{t.StartsOn.Time}
	t.EndsOn = Date{t.EndsOn.Time}
	return &t, nil
}

// termByID reads one term of the session tenant.
func (s *Service) termByID(ctx context.Context, tenant, termID string) (Term, error) {
	t, err := scanTerm(s.db.Pool().QueryRow(ctx,
		`SELECT id::text, tenant_id::text, academic_year_id::text, name, starts_on, ends_on, status, created_at, updated_at
		 FROM terms WHERE tenant_id = $1 AND id = $2`, tenant, termID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return t, errInst("institution.not_found", 404, "Term was not found.")
		}
		return t, fmt.Errorf("institution: find term: %w", err)
	}
	return t, nil
}

// GetTerm reads one term of the session tenant.
func (s *Service) GetTerm(ctx context.Context, auth *identity.AuthContext, termID string) (*Term, error) {
	tenant, err := requireTermReader(auth)
	if err != nil {
		return nil, err
	}
	t, err := s.termByID(ctx, tenant, termID)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// UpdateTerm updates the allowlisted fields of a term. Closed terms
// are read-only. A date change must stay inside the academic year.
func (s *Service) UpdateTerm(ctx context.Context, auth *identity.AuthContext, termID string, req TermUpdateRequest) (*Term, error) {
	tenant, err := requireSessionTenant(auth, "institution.config.manage")
	if err != nil {
		return nil, err
	}
	if req.Name == nil && req.StartsOn == nil && req.EndsOn == nil && req.Status == nil {
		return nil, errValidation("at least one updatable field is required")
	}
	t, err := s.termByID(ctx, tenant, termID)
	if err != nil {
		return nil, err
	}
	if t.Status == "closed" {
		return nil, errValidation("a closed term is read-only")
	}
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if name == "" || len(name) > 64 {
			return nil, errValidation("name must be non-empty and at most 64 characters")
		}
		t.Name = name
	}
	starts, ends := t.StartsOn, t.EndsOn
	if req.StartsOn != nil {
		starts = *req.StartsOn
	}
	if req.EndsOn != nil {
		ends = *req.EndsOn
	}
	if ends.Before(starts.Time) {
		return nil, errValidation("ends_on must not be before starts_on")
	}
	if req.StartsOn != nil || req.EndsOn != nil {
		year, err := s.yearByID(ctx, tenant, t.AcademicYearID)
		if err != nil {
			return nil, err
		}
		if starts.Before(year.StartsOn.Time) || ends.After(year.EndsOn.Time) {
			return nil, errValidation("term dates must fall inside the academic year")
		}
	}
	if req.Status != nil {
		if !validStatusTransition(t.Status, *req.Status) {
			return nil, errValidation("status cannot move from " + t.Status + " to " + *req.Status)
		}
		t.Status = *req.Status
	}
	t.StartsOn, t.EndsOn = starts, ends
	if err := s.db.Pool().QueryRow(ctx,
		`UPDATE terms SET name = $1, starts_on = $2, ends_on = $3, status = $4, updated_at = now(), updated_by_user_id = $5
		 WHERE id = $6 AND tenant_id = $7
		 RETURNING id::text, tenant_id::text, academic_year_id::text, name, starts_on, ends_on, status, created_at, updated_at`,
		t.Name, t.StartsOn.String(), t.EndsOn.String(), t.Status, auth.User.ID, termID, tenant).Scan(
		&t.ID, &t.TenantID, &t.AcademicYearID, &t.Name, &t.StartsOn.Time, &t.EndsOn.Time, &t.Status, &t.CreatedAt, &t.UpdatedAt); err != nil {
		return nil, fmt.Errorf("institution: update term: %w", err)
	}
	t.StartsOn = Date{t.StartsOn.Time}
	t.EndsOn = Date{t.EndsOn.Time}
	return &t, nil
}

// ListHolidays lists holidays of the session tenant, optionally
// for one academic year. A filter naming a year outside the tenant
// matches nothing: the list is empty, never another tenant's data.
func (s *Service) ListHolidays(ctx context.Context, auth *identity.AuthContext, yearID string, page, pageSize int) (HolidayListResponse, error) {
	tenant, err := requireSessionTenant(auth, "institution.profile.read")
	if err != nil {
		return HolidayListResponse{}, err
	}
	q, err := database.NewTenantQuerier(s.db, tenant)
	if err != nil {
		return HolidayListResponse{}, err
	}
	var total int
	var rows pgx.Rows
	if yearID == "" {
		if err := s.db.Pool().QueryRow(ctx,
			`SELECT count(*) FROM holidays WHERE tenant_id = $1`, tenant).Scan(&total); err != nil {
			return HolidayListResponse{}, fmt.Errorf("institution: count holidays: %w", err)
		}
		rows, err = q.Query(ctx,
			`SELECT id::text, tenant_id::text, academic_year_id::text, campus_id::text, name, starts_on, ends_on, created_at, updated_at
			 FROM holidays WHERE tenant_id = $1
			 ORDER BY starts_on ASC LIMIT $2 OFFSET $3`,
			pageSize, (page-1)*pageSize)
	} else {
		if err := s.db.Pool().QueryRow(ctx,
			`SELECT count(*) FROM holidays WHERE tenant_id = $1 AND academic_year_id = $2`, tenant, yearID).Scan(&total); err != nil {
			return HolidayListResponse{}, fmt.Errorf("institution: count holidays: %w", err)
		}
		rows, err = q.Query(ctx,
			`SELECT id::text, tenant_id::text, academic_year_id::text, campus_id::text, name, starts_on, ends_on, created_at, updated_at
			 FROM holidays WHERE tenant_id = $1 AND academic_year_id = $2
			 ORDER BY starts_on ASC LIMIT $3 OFFSET $4`,
			yearID, pageSize, (page-1)*pageSize)
	}
	if err != nil {
		return HolidayListResponse{}, fmt.Errorf("institution: list holidays: %w", err)
	}
	defer rows.Close()
	data := []Holiday{}
	for rows.Next() {
		h, err := scanHoliday(rows)
		if err != nil {
			return HolidayListResponse{}, fmt.Errorf("institution: scan holiday: %w", err)
		}
		data = append(data, h)
	}
	if err := rows.Err(); err != nil {
		return HolidayListResponse{}, err
	}
	return HolidayListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// CreateHoliday creates a holiday inside the session tenant.
// Holiday dates must fall inside the named academic year.
func (s *Service) CreateHoliday(ctx context.Context, auth *identity.AuthContext, req HolidayCreateRequest) (*Holiday, error) {
	tenant, err := requireSessionTenant(auth, "institution.config.manage")
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 128 {
		return nil, errValidation("name is required and must be at most 128 characters")
	}
	if req.StartsOn.IsZero() || req.EndsOn.IsZero() {
		return nil, errValidation("starts_on and ends_on are required")
	}
	if req.EndsOn.Before(req.StartsOn.Time) {
		return nil, errValidation("ends_on must not be before starts_on")
	}
	year, err := s.yearByID(ctx, tenant, req.AcademicYearID)
	if err != nil {
		if appErr, ok := err.(*apperrors.AppError); ok && appErr.Code == "institution.not_found" {
			return nil, errValidation("academic_year_id does not name an academic year in the session tenant")
		}
		return nil, err
	}
	if req.StartsOn.Before(year.StartsOn.Time) || req.EndsOn.After(year.EndsOn.Time) {
		return nil, errValidation("holiday dates must fall inside the academic year")
	}
	if req.CampusID != nil {
		ok, err := s.campusExists(ctx, tenant, *req.CampusID)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errValidation("campus_id does not name a campus in the session tenant")
		}
	}
	var h Holiday
	err = s.db.Pool().QueryRow(ctx,
		`INSERT INTO holidays (tenant_id, academic_year_id, campus_id, name, starts_on, ends_on, created_by_user_id, updated_by_user_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
		 RETURNING id::text, tenant_id::text, academic_year_id::text, campus_id::text, name, starts_on, ends_on, created_at, updated_at`,
		tenant, req.AcademicYearID, req.CampusID, name, req.StartsOn.String(), req.EndsOn.String(), auth.User.ID).Scan(
		&h.ID, &h.TenantID, &h.AcademicYearID, &h.CampusID, &h.Name, &h.StartsOn.Time, &h.EndsOn.Time, &h.CreatedAt, &h.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("institution: create holiday: %w", err)
	}
	h.StartsOn = Date{h.StartsOn.Time}
	h.EndsOn = Date{h.EndsOn.Time}
	return &h, nil
}

// holidayByID reads one holiday of the session tenant.
func (s *Service) holidayByID(ctx context.Context, tenant, holidayID string) (Holiday, error) {
	h, err := scanHoliday(s.db.Pool().QueryRow(ctx,
		`SELECT id::text, tenant_id::text, academic_year_id::text, campus_id::text, name, starts_on, ends_on, created_at, updated_at
		 FROM holidays WHERE tenant_id = $1 AND id = $2`, tenant, holidayID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return h, errInst("institution.not_found", 404, "Holiday was not found.")
		}
		return h, fmt.Errorf("institution: find holiday: %w", err)
	}
	return h, nil
}

// GetHoliday reads one holiday of the session tenant.
func (s *Service) GetHoliday(ctx context.Context, auth *identity.AuthContext, holidayID string) (*Holiday, error) {
	tenant, err := requireSessionTenant(auth, "institution.profile.read")
	if err != nil {
		return nil, err
	}
	h, err := s.holidayByID(ctx, tenant, holidayID)
	if err != nil {
		return nil, err
	}
	return &h, nil
}

// DeleteHoliday deletes a holiday of the session tenant and returns
// the deleted record.
func (s *Service) DeleteHoliday(ctx context.Context, auth *identity.AuthContext, holidayID string) (*Holiday, error) {
	tenant, err := requireSessionTenant(auth, "institution.config.manage")
	if err != nil {
		return nil, err
	}
	h, err := s.holidayByID(ctx, tenant, holidayID)
	if err != nil {
		return nil, err
	}
	if _, err := s.db.Pool().Exec(ctx,
		`DELETE FROM holidays WHERE id = $1 AND tenant_id = $2`, holidayID, tenant); err != nil {
		return nil, fmt.Errorf("institution: delete holiday: %w", err)
	}
	return &h, nil
}
