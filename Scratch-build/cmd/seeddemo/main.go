// Command seeddemo layers the APP.md demo on top of `go run ./cmd/seed`:
// a platform owner, a gate guard, hostellers vs day scholars with rooms,
// out-passes and gate history in the K-12 school, and a second tenant
// that is a college (programme -> semester, lecturer, warden, parent).
//
// Every row after the bootstrap goes through the real HTTP handlers in
// process, logged in as the demo users, so it passes the same validation
// and permission checks as production traffic. Test data only; the
// password is SEED_PASSWORD or "smoke-test-only". Safe to re-run.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/academics"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/hostel"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/institution"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/students"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/httpserver"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
)

const (
	schoolSlug  = "smoke-demo" // created by cmd/seed
	collegeSlug = "sunrise-college"
)

type app struct {
	ctx      context.Context
	db       *database.DB
	ident    *identity.Service
	h        http.Handler
	password string
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "seeddemo: DATABASE_URL is required (run `go run ./cmd/seed` first)")
		os.Exit(2)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	db, err := database.NewFromDSN(ctx, dsn)
	if err != nil {
		log.Error("seeddemo.database_unavailable", "error", err) // never log the DSN
		os.Exit(1)
	}
	defer db.Close()
	a := &app{ctx: ctx, db: db, ident: identity.NewService(db), password: os.Getenv("SEED_PASSWORD")}
	if a.password == "" {
		a.password = "smoke-test-only"
	}
	a.h = a.handler(log)
	if err := a.run(); err != nil {
		log.Error("seeddemo.failed", "error", err)
		os.Exit(1)
	}
	log.Info("seeddemo.done", "logins", "owner@smoke.test guard@smoke.test warden@smoke.test parent@smoke.test college-admin@smoke.test lecturer@smoke.test college-warden@smoke.test college-parent@smoke.test")
}

func (a *app) handler(log *slog.Logger) http.Handler {
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(a.ident))
	reg.Register(institution.ModuleWithService(institution.NewService(a.db, a.ident)))
	stu := students.NewService(a.db)
	reg.Register(students.ModuleWithService(stu, a.ident))
	reg.Register(academics.ModuleWithService(academics.NewService(a.db.Pool(), a.ident)))
	reg.Register(hostel.ModuleWithService(hostel.NewService(a.db, a.ident).WithStudentScope(stu)))
	return httpserver.New(log, reg, nil)
}

func (a *app) run() error {
	var school string
	if err := a.db.Pool().QueryRow(a.ctx, `SELECT id::text FROM tenants WHERE short_name = $1`, schoolSlug).Scan(&school); err != nil {
		return fmt.Errorf("school tenant %q not found, run `go run ./cmd/seed` first: %w", schoolSlug, err)
	}
	if err := a.member(school, "owner@smoke.test", "Omkar Owner", "platform_owner"); err != nil {
		return err
	}
	if err := a.member(school, "guard@smoke.test", "Gita Guard", "gate_guard"); err != nil {
		return err
	}
	if err := a.schoolHostel(); err != nil {
		return fmt.Errorf("school hostel: %w", err)
	}
	return a.college()
}

// ---- bootstrap (no HTTP route can create these) ----

func (a *app) user(email, name string) (string, error) {
	var id string
	err := a.db.Pool().QueryRow(a.ctx, `SELECT id::text FROM users WHERE lower(email) = lower($1)`, email).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		u, cerr := a.ident.CreateUser(a.ctx, email, a.password, name)
		if cerr != nil {
			return "", fmt.Errorf("create user %s: %w", email, cerr)
		}
		return u.ID, nil
	}
	return id, err
}

// member ensures a user with tenant-scope preset roles. Platform roles are
// granted only here, never through an invitation (see identity/invitations.go).
func (a *app) member(tenant, email, name string, roles ...string) error {
	id, err := a.user(email, name)
	if err != nil {
		return err
	}
	var ras []identity.RoleAssignment
	for _, r := range roles {
		ras = append(ras, identity.RoleAssignment{Role: r, ScopeType: "tenant", ScopeID: tenant})
	}
	if _, err := a.ident.CreateMembership(a.ctx, id, tenant, ras, id); err != nil {
		var ae *apperrors.AppError
		if errors.As(err, &ae) && ae.Code == "identity.membership_exists" {
			return nil
		}
		return fmt.Errorf("membership %s: %w", email, err)
	}
	return nil
}

// ---- in-process HTTP client ----

type session struct {
	a      *app
	cookie *http.Cookie
	csrf   string
}

func (a *app) login(email string) (*session, error) {
	s := &session{a: a}
	var out struct {
		CSRFToken string `json:"csrf_token"`
	}
	res, err := s.call(http.MethodPost, "/api/v1/identity/auth/login", map[string]string{"identifier": email, "password": a.password}, &out)
	if err != nil {
		return nil, fmt.Errorf("login %s: %w", email, err)
	}
	for _, c := range res.Result().Cookies() {
		if c.Name == identity.CookieName {
			s.cookie = c
		}
	}
	s.csrf = out.CSRFToken
	return s, nil
}

func (s *session) call(method, path string, body, out any) (*httptest.ResponseRecorder, error) {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf).WithContext(s.a.ctx)
	req.Header.Set("Content-Type", "application/json")
	if s.cookie != nil {
		req.AddCookie(s.cookie)
		req.Header.Set(identity.CSRFHeader, s.csrf)
	}
	res := httptest.NewRecorder()
	s.a.h.ServeHTTP(res, req)
	if res.Code >= 300 {
		return res, fmt.Errorf("%s %s: %d %s", method, path, res.Code, bytes.TrimSpace(res.Body.Bytes()))
	}
	if out != nil {
		if err := json.Unmarshal(res.Body.Bytes(), out); err != nil {
			return res, fmt.Errorf("%s %s: decode: %w", method, path, err)
		}
	}
	return res, nil
}

type idOnly struct {
	ID string `json:"id"`
}

func (s *session) create(path string, body any) (string, error) {
	var out idOnly
	_, err := s.call(http.MethodPost, path, body, &out)
	return out.ID, err
}

type studentRow struct {
	ID              string `json:"id"`
	AdmissionNumber string `json:"admission_number"`
	FirstName       string `json:"first_name"`
	Residency       string `json:"residency"`
}

func (s *session) students() ([]studentRow, error) {
	var out struct {
		Data []studentRow `json:"data"`
	}
	_, err := s.call(http.MethodGet, "/api/v1/students?page_size=100", nil, &out)
	return out.Data, err
}

func (s *session) firstID(path string) (string, error) {
	var out struct {
		Data []idOnly `json:"data"`
	}
	if _, err := s.call(http.MethodGet, path, nil, &out); err != nil {
		return "", err
	}
	if len(out.Data) == 0 {
		return "", nil
	}
	return out.Data[0].ID, nil
}

// ---- hostel ----

// buildHostel creates building -> block -> floor -> room -> beds and
// returns the bed ids, or nil when the tenant already has a building.
func (s *session) buildHostel(name, kind string, beds int) ([]string, error) {
	if id, err := s.firstID("/api/v1/hostel/buildings"); err != nil || id != "" {
		return nil, err
	}
	b, err := s.create("/api/v1/hostel/buildings", map[string]any{"name": name, "building_type": kind})
	if err != nil {
		return nil, err
	}
	bl, err := s.create("/api/v1/hostel/buildings/"+b+"/blocks", map[string]any{"building_id": b, "name": "Block A"})
	if err != nil {
		return nil, err
	}
	fl, err := s.create("/api/v1/hostel/blocks/"+bl+"/floors", map[string]any{"block_id": bl, "floor_number": 1})
	if err != nil {
		return nil, err
	}
	rm, err := s.create("/api/v1/hostel/floors/"+fl+"/rooms", map[string]any{"floor_id": fl, "room_number": "101", "room_type": "dormitory", "capacity": beds})
	if err != nil {
		return nil, err
	}
	var ids []string
	for i := 1; i <= beds; i++ {
		id, err := s.create("/api/v1/hostel/rooms/"+rm+"/beds", map[string]any{"room_id": rm, "bed_number": fmt.Sprintf("B%d", i)})
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// allocate marks a student a hosteller and gives them a bed; returns the allocation id.
func (s *session) allocate(studentID, bedID, yearID string) (string, error) {
	if _, err := s.call(http.MethodPatch, "/api/v1/students/"+studentID, map[string]any{"residency": "hosteller"}, nil); err != nil {
		return "", err
	}
	app, err := s.create("/api/v1/hostel/applications", map[string]any{"student_id": studentID, "academic_year_id": yearID})
	if err != nil {
		return "", err
	}
	if _, err := s.call(http.MethodPost, "/api/v1/hostel/applications/"+app+"/approve", map[string]any{}, nil); err != nil {
		return "", err
	}
	return s.create("/api/v1/hostel/allocations", map[string]any{"student_id": studentID, "bed_id": bedID, "academic_year_id": yearID})
}

func (s *session) outPass(studentID, allocationID, reason string, leave, back time.Time) (string, error) {
	id, err := s.create("/api/v1/hostel/out-passes", map[string]any{"student_id": studentID, "allocation_id": allocationID,
		"reason": reason, "leave_at": leave.Format(time.RFC3339), "expected_return_at": back.Format(time.RFC3339)})
	if err != nil {
		return "", err
	}
	_, err = s.call(http.MethodPost, "/api/v1/hostel/out-passes/"+id+"/approve", map[string]any{"guardian_approved": true}, nil)
	return id, err
}

func (s *session) gate(studentID, dir, clientID string) error {
	_, err := s.call(http.MethodPost, "/api/v1/hostel/gate-movements",
		map[string]any{"student_id": studentID, "direction": dir, "client_movement_id": clientID}, nil)
	return err
}

// hostelStory gives the first n students beds, sends one out on an
// out-pass (currently OUT), brings one back on time, and walks a day
// scholar through the gate, so every screen has something to show.
func (a *app) hostelStory(admin *session, guardEmail, prefix, building, kind string, sts []studentRow, n int) error {
	beds, err := admin.buildHostel(building, kind, n)
	if err != nil || beds == nil {
		return err // nil beds: already seeded
	}
	yearID, err := admin.firstID("/api/v1/institution/academic-years")
	if err != nil {
		return err
	}
	if len(sts) <= n {
		return fmt.Errorf("need more than %d students, have %d", n, len(sts))
	}
	alloc := make([]string, n)
	for i := 0; i < n; i++ {
		if alloc[i], err = admin.allocate(sts[i].ID, beds[i], yearID); err != nil {
			return err
		}
	}
	guard, err := a.login(guardEmail)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if _, err := admin.outPass(sts[0].ID, alloc[0], "Weekend at home", now.Add(-time.Hour), now.Add(30*time.Hour)); err != nil {
		return err
	}
	if _, err := admin.outPass(sts[1].ID, alloc[1], "Dentist appointment", now.Add(-2*time.Hour), now.Add(4*time.Hour)); err != nil {
		return err
	}
	day := sts[n] // first non-hosteller: a day scholar
	for _, step := range []struct{ id, dir, cid string }{
		{sts[0].ID, "out", prefix + "-1"},
		{sts[1].ID, "out", prefix + "-2"},
		{sts[1].ID, "in", prefix + "-3"},
		{day.ID, "in", prefix + "-4"},
		{day.ID, "out", prefix + "-5"},
	} {
		if err := guard.gate(step.id, step.dir, step.cid); err != nil {
			return err
		}
	}
	return nil
}

func (a *app) schoolHostel() error {
	admin, err := a.login("admin@smoke.test")
	if err != nil {
		return err
	}
	sts, err := admin.students()
	if err != nil {
		return err
	}
	return a.hostelStory(admin, "guard@smoke.test", "school-demo", "Tagore House", "boys", sts, 4)
}

// ---- college tenant ----

func (a *app) college() error {
	var tenant string
	err := a.db.Pool().QueryRow(a.ctx, `SELECT id::text FROM tenants WHERE short_name = $1`, collegeSlug).Scan(&tenant)
	if errors.Is(err, pgx.ErrNoRows) {
		// no service: CreateTenant is platform-owner only and needs a
		// session; mirror cmd/seed's bootstrap (tenant + v1 config).
		err = pgx.BeginFunc(a.ctx, a.db.Pool(), func(tx pgx.Tx) error {
			if err := tx.QueryRow(a.ctx, `INSERT INTO tenants (legal_name, short_name, type, status, contact_email)
				VALUES ('Sunrise College of Engineering', $1, 'college', 'active', 'college-admin@smoke.test') RETURNING id::text`,
				collegeSlug).Scan(&tenant); err != nil {
				return err
			}
			_, err := tx.Exec(a.ctx, `INSERT INTO tenant_configs (tenant_id, config_version, sections) VALUES ($1, 1, '{}'::jsonb)`, tenant)
			return err
		})
	}
	if err != nil {
		return fmt.Errorf("college tenant: %w", err)
	}
	for _, m := range [][]string{
		{"college-admin@smoke.test", "Chitra Dean", "institution_administrator"},
		{"lecturer@smoke.test", "Leela Lecturer", "teacher"},
		{"college-warden@smoke.test", "Kabir Warden", "hostel_warden"},
		{"college-guard@smoke.test", "Ganesh Guard", "gate_guard"},
		{"college-parent@smoke.test", "Meera Iyer", "parent"},
	} {
		if err := a.member(tenant, m[0], m[1], m[2]); err != nil {
			return err
		}
	}
	admin, err := a.login("college-admin@smoke.test")
	if err != nil {
		return err
	}
	sts, err := admin.students()
	if err != nil || len(sts) > 0 {
		return err // already seeded
	}
	campus, err := admin.create("/api/v1/institution/campuses", map[string]any{"name": "North Campus", "code": "NORTH", "timezone": "Asia/Kolkata", "address": "Hinjewadi, Pune"})
	if err != nil {
		return err
	}
	year, err := admin.create("/api/v1/institution/academic-years", map[string]any{"name": "2026-27", "campus_id": campus, "starts_on": "2026-07-15", "ends_on": "2027-05-31"})
	if err != nil {
		return err
	}
	prog, err := admin.create("/api/v1/academics/structures", map[string]any{"kind": "programme", "name": "B.Tech Computer Science", "code": "BTECH-CSE", "academic_year_id": year, "campus_id": campus})
	if err != nil {
		return err
	}
	sem, err := admin.create("/api/v1/academics/structures", map[string]any{"kind": "semester", "name": "B.Tech CSE Semester 1", "code": "CSE-S1", "parent_id": prog, "academic_year_id": year, "campus_id": campus})
	if err != nil {
		return err
	}
	people := []struct{ first, last, dob string }{
		{"Ananya", "Iyer", "2007-05-14"}, {"Rohan", "Mehta", "2007-01-22"}, {"Fatima", "Khan", "2006-11-03"},
		{"Vikram", "Rao", "2007-08-30"}, {"Sneha", "Patil", "2007-02-11"}, {"Arjun", "Nair", "2006-12-19"},
	}
	var created []studentRow
	for i, p := range people {
		id, err := admin.create("/api/v1/students", map[string]any{"first_name": p.first, "last_name": p.last, "date_of_birth": p.dob,
			"admission_number": fmt.Sprintf("SRC-26%03d", i+1), "structure_id": sem, "academic_year_id": year, "campus_id": campus})
		if err != nil {
			return err
		}
		created = append(created, studentRow{ID: id, FirstName: p.first})
	}
	// Ananya's mother signs in as college-parent@smoke.test and sees only her.
	parentID, err := a.user("college-parent@smoke.test", "Meera Iyer")
	if err != nil {
		return err
	}
	email, phone := "college-parent@smoke.test", "+919800000101"
	g, err := admin.create("/api/v1/guardians", map[string]any{"first_name": "Meera", "last_name": "Iyer", "phone": phone, "email": email, "user_id": parentID})
	if err != nil {
		return err
	}
	rel, err := admin.create("/api/v1/guardians/"+g+"/relationships", map[string]any{"student_id": created[0].ID, "relationship_type": "mother"})
	if err != nil {
		return err
	}
	if _, err := admin.call(http.MethodPost, "/api/v1/guardians/relationships/"+rel+"/verify", map[string]any{"verified": true}, nil); err != nil {
		return err
	}
	return a.hostelStory(admin, "college-guard@smoke.test", "college-demo", "Kaveri Girls Hostel", "girls", created, 4)
}
