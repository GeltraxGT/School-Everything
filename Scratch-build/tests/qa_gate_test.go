// QA gate tests for Phase 2 (U9). End-to-end school and college
// workflows plus cross-domain tenant isolation, all against a real
// PostgreSQL database and the full 8-module registry wired exactly
// as cmd/server/main.go wires it: one shared identity service on
// one pool. Skipped, never faked, when TEST_DATABASE_URL is not set.
// Every test truncates the whole schema first, so tests are
// independent of each other within this package. Run serially
// (-p 1) with the other packages: parallel `go test ./...` against
// one shared database is a known flake (see TESTING.md).
package tests_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/academics"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/admissions"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/assessment"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/attendance"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/institution"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/students"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/timetable"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/httpserver"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

func testUUID() string {
	h := ids.New()
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func testDB(t *testing.T) *database.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("BLOCKED: TEST_DATABASE_URL is not set; no test PostgreSQL is provisioned (see docs/database/POSTGRES_SETUP.md)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Schema isolation (U9 flake fix): this package runs its test
	// database in its own schema, following the assessment
	// package's precedent. Other packages TRUNCATE the shared
	// identity tables at every test setup, so sharing the public
	// schema makes parallel `go test ./...` delete this package's
	// seeded users and outbox rows mid-test. A dedicated schema
	// removes the shared tables entirely: migrations, seeds,
	// truncates, and outbox rows all live in qa_gate_test, and nothing
	// here touches public. The service itself is unchanged:
	// unqualified table names resolve through the pool's
	// search_path.
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		{
			t.Fatalf("connect to test PostgreSQL: %v", err)
		}
	}
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS qa_gate_test"); err != nil {
		{
			raw.Close()
			t.Fatalf("create qa_gate_test schema: %v", err)
		}
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		{
			sep = "&"
		}
	}
	scopedDSN := dsn + sep + "search_path=qa_gate_test"
	db, err := database.NewFromDSN(ctx, scopedDSN)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	t.Cleanup(db.Close)
	mig, err := database.NewMigrator(db, os.DirFS(".."), "migrations")
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	var migrateErr error
	for attempt := 0; attempt < 5; attempt++ {
		_, migrateErr = mig.Migrate(ctx)
		if migrateErr == nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if migrateErr != nil {
		t.Fatalf("Migrate: %v", migrateErr)
	}
	if _, err := db.Pool().Exec(ctx,
		`TRUNCATE academic_structures, subjects, faculty_assignments, roster_memberships,
			admissions_applications, admissions_enquiries, application_guardians,
			students, guardians, guardian_relationships, student_consents, student_status_changes,
			timetable_slots, timetable_substitutions,
			attendance_sessions, attendance_records, attendance_corrections,
			assessments, marks, mark_corrections, grading_schemes,
			tenants, tenant_configs, config_history, campuses, academic_years, terms, holidays,
			refresh_tokens, sessions, invitations, user_tenant_memberships, users,
			outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate qa tables: %v", err)
	}
	return db
}

// allPerms is the explicit grant for the test administrator: every
// Phase 2 permission the end-to-end flows need, so the flows test
// the domains, not the identity role presets.
func allPerms() []string {
	return []string{
		"institution.profile.read", "institution.profile.manage",
		"institution.config.manage", "institution.campus.manage",
		"students.record.read", "students.record.manage",
		"admissions.application.create", "admissions.application.review",
		"academics.structure.read", "academics.structure.manage",
		"academics.timetable.manage",
		"attendance.mark", "attendance.correct",
		"assessment.marks.enter", "assessment.marks.moderate",
		"assessment.results.publish",
		"identity.user.invite", "identity.user.read",
	}
}

func teacherPerms() []string {
	// Attendance session creation requires
	// academics.timetable.manage (the attendance domain's own
	// tests grant the same four explicitly).
	return []string{
		"students.record.read", "academics.structure.read",
		"attendance.mark", "academics.timetable.manage",
		"assessment.marks.enter",
	}
}

type client struct {
	session *http.Cookie
	csrf    string
}

type testEnv struct {
	db        *database.DB
	handler   http.Handler
	ident     *identity.Service
	tenantA   string
	tenantB   string
	teacherID string
	adminA    *client
	teacher   *client
	parentA   *client
	adminB    *client
}

func ensureTenant(t *testing.T, db *database.DB, tenant, typ string) {
	t.Helper()
	if _, err := db.Pool().Exec(context.Background(),
		`INSERT INTO tenants (id, legal_name, type, status) VALUES ($1::uuid, 'Test Tenant', $2, 'active') ON CONFLICT (id) DO NOTHING`, tenant, typ); err != nil {
		t.Fatalf("seed tenant %s: %v", tenant, err)
	}
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	db := testDB(t)
	ident := identity.NewService(db)
	stuSvc := students.NewService(db)
	attSvc := attendance.NewService(db.Pool()).WithSlotReader(timetable.NewService(db.Pool()))
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(ident))
	reg.Register(institution.ModuleWithService(institution.NewService(db, ident)))
	reg.Register(students.ModuleWithService(stuSvc, ident))
	reg.Register(admissions.ModuleWithService(admissions.NewServiceWithStudents(db, stuSvc), ident))
	reg.Register(academics.ModuleWithService(academics.NewService(db.Pool(), ident)))
	reg.Register(timetable.ModuleWithService(timetable.NewService(db.Pool()), ident))
	reg.Register(attendance.ModuleWithService(attSvc, ident))
	reg.Register(assessment.ModuleWithService(assessment.NewService(db, ident)))
	// The real server shell: health endpoints, /api/v1/modules,
	// correlation IDs. Without it /modules 404s in tests while
	// the live server serves it.
	env := &testEnv{db: db, handler: httpserver.New(slog.New(slog.NewTextHandler(io.Discard, nil)), reg, db.Health), ident: ident,
		tenantA: testUUID(), tenantB: testUUID()}
	ensureTenant(t, db, env.tenantA, "school")
	ensureTenant(t, db, env.tenantB, "college")
	seed := func(email, tenant string, role string, perms []string) (*client, string) {
		ctx := context.Background()
		u, err := ident.CreateUser(ctx, email, "test-only-password", "Test User")
		if err != nil {
			t.Fatalf("seed user %s: %v", email, err)
		}
		roles := []identity.RoleAssignment{{Role: role, ScopeType: "tenant", ScopeID: tenant, Permissions: perms}}
		if _, err := ident.CreateMembership(ctx, u.ID, tenant, roles, u.ID); err != nil {
			t.Fatalf("seed membership %s: %v", email, err)
		}
		return env.login(t, email), u.ID
	}
	env.adminA, _ = seed("admin-a@example.test", env.tenantA, "institution_administrator", allPerms())
	env.teacher, env.teacherID = seed("teacher-a@example.test", env.tenantA, "teacher", teacherPerms())
	env.parentA, _ = seed("parent-a@example.test", env.tenantA, "parent", nil)
	env.adminB, _ = seed("admin-b@example.test", env.tenantB, "institution_administrator", allPerms())
	return env
}

func (env *testEnv) do(t *testing.T, method, path string, body any, c *client, csrf bool) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rdr = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c != nil {
		if c.session != nil {
			req.AddCookie(c.session)
		}
		if csrf {
			req.Header.Set(identity.CSRFHeader, c.csrf)
		}
	}
	res := httptest.NewRecorder()
	env.handler.ServeHTTP(res, req)
	return res
}

func (env *testEnv) login(t *testing.T, email string) *client {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/identity/auth/login",
		map[string]any{"identifier": email, "password": "test-only-password", "device_label": "test-device"}, nil, false)
	if res.Code != http.StatusOK {
		t.Fatalf("login %s: status %d, body %s", email, res.Code, res.Body.String())
	}
	var lr identity.LoginResponse
	if err := json.Unmarshal(res.Body.Bytes(), &lr); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	c := &client{csrf: lr.CSRFToken}
	for _, ck := range res.Result().Cookies() {
		if ck.Name == identity.CookieName {
			c.session = ck
		}
	}
	if c.session == nil || c.session.Value == "" {
		t.Fatal("login set no session cookie")
	}
	return c
}

func decodeError(t *testing.T, res *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		return res.Body.String()
	}
	if e, ok := body["error"].(map[string]any); ok {
		if code, ok := e["code"].(string); ok {
			return code
		}
	}
	return res.Body.String()
}

func mustStatus(t *testing.T, res *httptest.ResponseRecorder, want int, what string) {
	t.Helper()
	if res.Code != want {
		t.Fatalf("%s = %d, want %d: %s", what, res.Code, want, res.Body.String())
	}
}

func decodeInto[T any](t *testing.T, res *httptest.ResponseRecorder, what string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(res.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %s: %v (body %s)", what, err, res.Body.String())
	}
	return v
}

// mustYearTerm creates an academic year and one term inside it.
func (env *testEnv) mustYearTerm(t *testing.T, c *client, yearName string) (institution.AcademicYear, institution.Term) {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/institution/academic-years",
		map[string]any{"name": yearName, "starts_on": "2026-04-01", "ends_on": "2027-03-31"}, c, true)
	mustStatus(t, res, http.StatusCreated, "create academic year")
	year := decodeInto[institution.AcademicYear](t, res, "academic year")
	res = env.do(t, http.MethodPost, "/api/v1/institution/academic-years/"+year.ID+"/terms",
		map[string]any{"name": "Term 1", "starts_on": "2026-04-01", "ends_on": "2026-09-30"}, c, true)
	mustStatus(t, res, http.StatusCreated, "create term")
	term := decodeInto[institution.Term](t, res, "term")
	return year, term
}

func (env *testEnv) mustStructure(t *testing.T, c *client, kind, name, code, yearID string, parentID *string) academics.AcademicStructure {
	t.Helper()
	body := map[string]any{"kind": kind, "name": name, "code": code, "academic_year_id": yearID}
	if parentID != nil {
		body["parent_id"] = *parentID
	}
	res := env.do(t, http.MethodPost, "/api/v1/academics/structures", body, c, true)
	mustStatus(t, res, http.StatusCreated, "create structure "+code)
	return decodeInto[academics.AcademicStructure](t, res, "structure")
}

func (env *testEnv) mustSubject(t *testing.T, c *client, name, code string, credits *int, structureID *string) academics.Subject {
	t.Helper()
	body := map[string]any{"name": name, "code": code}
	if credits != nil {
		body["credits"] = *credits
	}
	if structureID != nil {
		body["structure_id"] = *structureID
	}
	res := env.do(t, http.MethodPost, "/api/v1/academics/subjects", body, c, true)
	mustStatus(t, res, http.StatusCreated, "create subject "+code)
	return decodeInto[academics.Subject](t, res, "subject")
}

// mustEnrolledStudent runs application -> review -> decide -> enroll.
func (env *testEnv) mustEnrolledStudent(t *testing.T, c *client, structureID, yearID string) students.Student {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/admissions/applications",
		map[string]any{
			"applicant_first_name": "Asha", "applicant_last_name": "Singh",
			"date_of_birth": "2015-04-02", "applying_for_structure_id": structureID,
			"academic_year_id": yearID,
		}, c, true)
	mustStatus(t, res, http.StatusCreated, "create application")
	app := decodeInto[admissions.Application](t, res, "application")
	if app.Status != "submitted" {
		t.Fatalf("application status = %q, want submitted", app.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+app.ID+"/review",
		map[string]any{"notes": "Documents verified"}, c, true)
	mustStatus(t, res, http.StatusOK, "review application")
	if got := decodeInto[admissions.Application](t, res, "reviewed application"); got.Status != "under_review" {
		t.Fatalf("reviewed status = %q, want under_review", got.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+app.ID+"/decide",
		map[string]any{"decision": "accepted", "notes": "Meets criteria"}, c, true)
	mustStatus(t, res, http.StatusOK, "decide application")
	if got := decodeInto[admissions.Application](t, res, "decided application"); got.Status != "accepted" {
		t.Fatalf("decided status = %q, want accepted", got.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+app.ID+"/enroll",
		map[string]any{}, c, true)
	mustStatus(t, res, http.StatusCreated, "enroll application")
	st := decodeInto[students.Student](t, res, "enrolled student")
	if st.FirstName != "Asha" || st.AdmissionNumber == "" || st.StructureID != structureID {
		t.Fatalf("enrolled student = %+v, want Asha in structure %s with an admission number", st, structureID)
	}
	return st
}

func (env *testEnv) mustScheme(t *testing.T, c *client, yearID string) assessment.GradingScheme {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/assessment/grading-schemes",
		map[string]any{
			"name": "CBSE 10-point", "pass_percentage": 33, "academic_year_id": yearID,
			"boundaries": []map[string]any{
				{"grade": "A", "min_percentage": 90, "max_percentage": 100},
				{"grade": "B", "min_percentage": 75, "max_percentage": 89.99},
				{"grade": "C", "min_percentage": 60, "max_percentage": 74.99},
				{"grade": "D", "min_percentage": 33, "max_percentage": 59.99},
				{"grade": "F", "min_percentage": 0, "max_percentage": 32.99},
			},
		}, c, true)
	mustStatus(t, res, http.StatusCreated, "create grading scheme")
	return decodeInto[assessment.GradingScheme](t, res, "grading scheme")
}

func (env *testEnv) mustPublish(t *testing.T, c *client, assessmentID string) {
	t.Helper()
	for _, step := range []string{"moderate", "approve", "publish"} {
		res := env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+assessmentID+"/"+step, nil, c, true)
		mustStatus(t, res, http.StatusOK, step+" assessment")
	}
}

// TestSchoolEndToEnd is the school workflow: year -> term -> grade
// structure -> subject -> application -> review -> decide -> enroll
// -> slot -> session -> mark -> scheme -> exam -> marks -> moderate
// -> approve -> publish -> report card. Final published result is
// asserted: 78 marks, grade B.
func TestSchoolEndToEnd(t *testing.T) {
	env := newTestEnv(t)
	admin := env.adminA
	teacher := env.teacher

	year, term := env.mustYearTerm(t, admin, "2026-27")
	grade := env.mustStructure(t, admin, "grade", "Grade 8", "G8", year.ID, nil)
	subject := env.mustSubject(t, admin, "Mathematics", "MATH-8", nil, &grade.ID)
	student := env.mustEnrolledStudent(t, admin, grade.ID, year.ID)

	res := env.do(t, http.MethodPost, "/api/v1/academics/structures/"+grade.ID+"/roster",
		map[string]any{"student_ids": []string{student.ID}}, admin, true)
	mustStatus(t, res, http.StatusCreated, "add student to roster")

	teacherID := env.teacherID
	res = env.do(t, http.MethodPost, "/api/v1/timetable/slots",
		map[string]any{
			"structure_id": grade.ID, "subject_id": subject.ID, "staff_user_id": teacherID,
			"day_of_week": 1, "starts_at": "09:00", "ends_at": "10:00", "room": "Room 12",
			"academic_year_id": year.ID,
		}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create timetable slot")
	slot := decodeInto[timetable.TimetableSlot](t, res, "slot")
	if slot.Status != "scheduled" || slot.TenantID != env.tenantA {
		t.Fatalf("slot = %+v, want scheduled in tenant A", slot)
	}

	res = env.do(t, http.MethodPost, "/api/v1/attendance/sessions",
		map[string]any{"structure_id": grade.ID, "date": "2026-12-07", "starts_at": "09:00", "timetable_slot_id": slot.ID}, teacher, true)
	mustStatus(t, res, http.StatusCreated, "create attendance session")
	sess := decodeInto[attendance.AttendanceSession](t, res, "attendance session")
	res = env.do(t, http.MethodPost, "/api/v1/attendance/sessions/"+sess.ID+"/mark",
		map[string]any{"records": []map[string]any{{"student_id": student.ID, "status": "present"}}}, teacher, true)
	mustStatus(t, res, http.StatusOK, "mark attendance")
	marks := decodeInto[attendance.AttendanceRecordListResponse](t, res, "attendance records")
	if len(marks.Data) != 1 || marks.Data[0].Status != "present" {
		t.Fatalf("attendance records = %+v, want 1 present", marks.Data)
	}

	scheme := env.mustScheme(t, admin, year.ID)
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments",
		map[string]any{
			"title": "Half Yearly Mathematics", "kind": "exam",
			"subject_id": subject.ID, "structure_id": grade.ID, "term_id": term.ID,
			"grading_scheme_id": scheme.ID, "max_marks": 100, "held_on": "2026-12-10",
		}, teacher, true)
	mustStatus(t, res, http.StatusCreated, "create exam")
	exam := decodeInto[assessment.Assessment](t, res, "exam")
	if exam.Status != "draft" {
		t.Fatalf("exam status = %q, want draft", exam.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+exam.ID+"/marks",
		map[string]any{"marks": []map[string]any{{"student_id": student.ID, "marks": 78}}}, teacher, true)
	mustStatus(t, res, http.StatusOK, "enter marks")
	entered := decodeInto[assessment.MarkListResponse](t, res, "entered marks")
	if len(entered.Data) != 1 || entered.Data[0].Marks == nil || *entered.Data[0].Marks != 78 {
		t.Fatalf("entered marks = %+v, want one mark of 78", entered.Data)
	}
	env.mustPublish(t, admin, exam.ID)

	res = env.do(t, http.MethodGet,
		"/api/v1/assessment/report-cards?student_id="+student.ID+"&term_id="+term.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "read report card")
	cards := decodeInto[assessment.ReportCardListResponse](t, res, "report cards")
	if len(cards.Data) != 1 {
		t.Fatalf("report cards = %d, want 1", len(cards.Data))
	}
	card := cards.Data[0]
	if len(card.Assessments) != 1 || card.Assessments[0].Marks == nil || *card.Assessments[0].Marks != 78 {
		t.Fatalf("report card assessments = %+v, want one mark of 78", card.Assessments)
	}
	if card.Assessments[0].Grade == nil || *card.Assessments[0].Grade != "B" {
		t.Fatalf("report card grade = %v, want B (78 in 75-89.99)", card.Assessments[0].Grade)
	}
	if card.OverallPercentage == nil || *card.OverallPercentage != 78 {
		t.Fatalf("report card overall = %v, want 78", card.OverallPercentage)
	}
	if card.OverallGrade == nil || *card.OverallGrade != "B" {
		t.Fatalf("report card overall grade = %v, want B", card.OverallGrade)
	}
}

// TestCollegeEndToEnd is the college variant: programme structure,
// 4-credit course subject, internal assessment with weightage 40,
// marks entry, moderation, approval, publication. Credits and
// weightage must survive the flow to the published read.
func TestCollegeEndToEnd(t *testing.T) {
	env := newTestEnv(t)
	admin := env.adminB

	year, term := env.mustYearTerm(t, admin, "2026-27")
	programme := env.mustStructure(t, admin, "programme", "BSc Computer Science", "BSC-CS", year.ID, nil)
	credits := 4
	course := env.mustSubject(t, admin, "Data Structures", "CS-201", &credits, &programme.ID)
	if course.Credits == nil || *course.Credits != 4 {
		t.Fatalf("course credits = %v, want 4", course.Credits)
	}
	student := env.mustEnrolledStudent(t, admin, programme.ID, year.ID)
	scheme := env.mustScheme(t, admin, year.ID)

	weightage := 40.0
	res := env.do(t, http.MethodPost, "/api/v1/assessment/assessments",
		map[string]any{
			"title": "Internal Assessment 1", "kind": "internal",
			"subject_id": course.ID, "structure_id": programme.ID, "term_id": term.ID,
			"grading_scheme_id": scheme.ID, "max_marks": 100, "weightage": weightage,
			"held_on": "2026-12-10",
		}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create internal assessment")
	ia := decodeInto[assessment.Assessment](t, res, "internal assessment")
	if ia.Weightage == nil || *ia.Weightage != 40 {
		t.Fatalf("internal assessment weightage = %v, want 40", ia.Weightage)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+ia.ID+"/marks",
		map[string]any{"marks": []map[string]any{{"student_id": student.ID, "marks": 85}}}, admin, true)
	mustStatus(t, res, http.StatusOK, "enter internal marks")
	env.mustPublish(t, admin, ia.ID)

	res = env.do(t, http.MethodGet, "/api/v1/assessment/assessments/"+ia.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "read published internal assessment")
	published := decodeInto[assessment.Assessment](t, res, "published assessment")
	if published.Status != "published" {
		t.Fatalf("published status = %q, want published", published.Status)
	}
	if published.Weightage == nil || *published.Weightage != 40 {
		t.Fatalf("published weightage = %v, want 40", published.Weightage)
	}
	res = env.do(t, http.MethodGet, "/api/v1/academics/subjects/"+course.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "read course subject")
	if got := decodeInto[academics.Subject](t, res, "course subject"); got.Credits == nil || *got.Credits != 4 {
		t.Fatalf("course credits after flow = %v, want 4", got.Credits)
	}
	res = env.do(t, http.MethodGet,
		"/api/v1/assessment/transcripts/"+student.ID+"?academic_year_id="+year.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "read transcript")
	var transcript assessment.Transcript
	if err := json.Unmarshal(res.Body.Bytes(), &transcript); err != nil {
		t.Fatalf("decode transcript: %v (body %s)", err, res.Body.String())
	}
	if len(transcript.Assessments) != 1 || transcript.Assessments[0].Marks == nil || *transcript.Assessments[0].Marks != 85 {
		t.Fatalf("transcript assessments = %+v, want one mark of 85", transcript.Assessments)
	}
	if transcript.Assessments[0].Grade == nil || *transcript.Assessments[0].Grade != "B" {
		t.Fatalf("transcript grade = %v, want B (85 in 75-89.99)", transcript.Assessments[0].Grade)
	}
}

// expect404 asserts a cross-tenant access returns 404, never 403
// or 200 (ADR-011: the tenant comes from the session, so another
// tenant's row must look absent, not forbidden).
func expect404(t *testing.T, res *httptest.ResponseRecorder, what string) {
	t.Helper()
	if res.Code != http.StatusNotFound {
		t.Fatalf("%s = %d, want 404: %s", what, res.Code, res.Body.String())
	}
}

func expect401(t *testing.T, res *httptest.ResponseRecorder, what string) {
	t.Helper()
	if res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.unauthenticated" {
		t.Fatalf("%s = %d %s, want 401 identity.unauthenticated", what, res.Code, res.Body.String())
	}
}

func expect403(t *testing.T, res *httptest.ResponseRecorder, what string) {
	t.Helper()
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" {
		t.Fatalf("%s = %d %s, want 403 identity.forbidden", what, res.Code, res.Body.String())
	}
}

// TestTenantIsolationAllDomains covers at least one read and one
// write per new Phase 2 domain, plus the unauthenticated and
// wrong-permission cases for each.
func TestTenantIsolationAllDomains(t *testing.T) {
	env := newTestEnv(t)
	admin := env.adminA
	adminB := env.adminB
	parent := env.parentA
	teacher := env.teacher

	year, term := env.mustYearTerm(t, admin, "2026-27")
	grade := env.mustStructure(t, admin, "grade", "Grade 8", "G8", year.ID, nil)
	subject := env.mustSubject(t, admin, "Mathematics", "MATH-8", nil, &grade.ID)
	student := env.mustEnrolledStudent(t, admin, grade.ID, year.ID)
	scheme := env.mustScheme(t, admin, year.ID)

	t.Run("institution", func(t *testing.T) {
		res := env.do(t, http.MethodGet, "/api/v1/institution/academic-years/"+year.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant academic year read")
		res = env.do(t, http.MethodPatch, "/api/v1/institution/academic-years/"+year.ID,
			map[string]any{"name": "Hijack"}, adminB, true)
		expect404(t, res, "cross-tenant academic year write")
		res = env.do(t, http.MethodGet, "/api/v1/institution/terms/"+term.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant term read")
		res = env.do(t, http.MethodGet, "/api/v1/institution/academic-years/"+year.ID, nil, nil, false)
		expect401(t, res, "unauthenticated academic year read")
		res = env.do(t, http.MethodPost, "/api/v1/institution/academic-years",
			map[string]any{"name": "Nope", "starts_on": "2028-04-01", "ends_on": "2029-03-31"}, parent, true)
		expect403(t, res, "parent creating academic year")
		res = env.do(t, http.MethodPost, "/api/v1/institution/campuses",
			map[string]any{"name": "Main Campus", "code": "MAIN"}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create campus")
		var campus map[string]any
		if err := json.Unmarshal(res.Body.Bytes(), &campus); err != nil {
			t.Fatalf("decode campus: %v", err)
		}
		res = env.do(t, http.MethodGet, "/api/v1/institution/campuses/"+campus["id"].(string), nil, adminB, false)
		expect404(t, res, "cross-tenant campus read")
	})

	t.Run("students", func(t *testing.T) {
		res := env.do(t, http.MethodGet, "/api/v1/students/"+student.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant student read")
		res = env.do(t, http.MethodPatch, "/api/v1/students/"+student.ID,
			map[string]any{"last_name": "Hijack"}, adminB, true)
		expect404(t, res, "cross-tenant student write")
		res = env.do(t, http.MethodGet, "/api/v1/students/"+student.ID, nil, nil, false)
		expect401(t, res, "unauthenticated student read")
		res = env.do(t, http.MethodGet, "/api/v1/students", nil, adminB, false)
		mustStatus(t, res, http.StatusOK, "tenant-b student list")
		var list students.StudentListResponse
		if err := json.Unmarshal(res.Body.Bytes(), &list); err != nil {
			t.Fatalf("decode student list: %v", err)
		}
		if len(list.Data) != 0 {
			t.Fatalf("tenant-b student list = %d, want 0", len(list.Data))
		}
		res = env.do(t, http.MethodPost, "/api/v1/students",
			map[string]any{"first_name": "No", "last_name": "Perm", "date_of_birth": "2015-04-02",
				"admission_number": "ADM-X", "structure_id": grade.ID, "academic_year_id": year.ID}, parent, true)
		expect403(t, res, "parent creating student")
	})

	t.Run("admissions", func(t *testing.T) {
		res := env.do(t, http.MethodPost, "/api/v1/admissions/enquiries",
			map[string]any{"enquirer_name": "Priya", "enquirer_phone": "+91-90000-00001",
				"applying_for_structure_id": grade.ID, "academic_year_id": year.ID}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create enquiry")
		enquiry := decodeInto[admissions.Enquiry](t, res, "enquiry")
		res = env.do(t, http.MethodGet, "/api/v1/admissions/enquiries/"+enquiry.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant enquiry read")
		res = env.do(t, http.MethodGet, "/api/v1/admissions/enquiries/"+enquiry.ID, nil, nil, false)
		expect401(t, res, "unauthenticated enquiry read")
		res = env.do(t, http.MethodPost, "/api/v1/admissions/applications",
			map[string]any{"applicant_first_name": "X", "applicant_last_name": "Y",
				"date_of_birth": "2015-04-02", "applying_for_structure_id": grade.ID,
				"academic_year_id": year.ID}, parent, true)
		if res.Code != http.StatusCreated {
			t.Fatalf("parent creating application = %d, want 201 (parent preset holds admissions.application.create): %s", res.Code, res.Body.String())
		}
		// A parent may create, but may not review: that is the
		// wrong-permission write for this domain.
		app := decodeInto[admissions.Application](t, res, "parent application")
		res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+app.ID+"/review",
			map[string]any{"notes": "no"}, parent, true)
		expect403(t, res, "parent reviewing application")
		res = env.do(t, http.MethodGet, "/api/v1/admissions/applications/"+app.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant application read")
	})

	t.Run("academics", func(t *testing.T) {
		res := env.do(t, http.MethodGet, "/api/v1/academics/structures/"+grade.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant structure read")
		res = env.do(t, http.MethodPatch, "/api/v1/academics/structures/"+grade.ID,
			map[string]any{"name": "Hijack"}, adminB, true)
		expect404(t, res, "cross-tenant structure write")
		res = env.do(t, http.MethodGet, "/api/v1/academics/subjects/"+subject.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant subject read")
		res = env.do(t, http.MethodGet, "/api/v1/academics/structures/"+grade.ID, nil, nil, false)
		expect401(t, res, "unauthenticated structure read")
		res = env.do(t, http.MethodPost, "/api/v1/academics/structures",
			map[string]any{"kind": "grade", "name": "Nope", "code": "G9", "academic_year_id": year.ID}, parent, true)
		expect403(t, res, "parent creating structure")
		// U5 proposal (a), still open: a duplicate faculty
		// assignment POST returns 409 academics.assignment_exists,
		// which the contract does not list. Record the behaviour
		// here rather than asserting the contract's silence.
		teacherID := env.teacherID
		assignBody := map[string]any{"staff_user_id": teacherID, "structure_id": grade.ID,
			"subject_id": subject.ID, "role": "teacher", "academic_year_id": year.ID}
		res = env.do(t, http.MethodPost, "/api/v1/academics/assignments", assignBody, admin, true)
		mustStatus(t, res, http.StatusCreated, "create faculty assignment")
		res = env.do(t, http.MethodPost, "/api/v1/academics/assignments", assignBody, admin, true)
		if res.Code != http.StatusConflict || decodeError(t, res) != "academics.assignment_exists" {
			t.Fatalf("duplicate assignment = %d %s, want 409 academics.assignment_exists (U5 open item)", res.Code, res.Body.String())
		}
	})

	t.Run("timetable", func(t *testing.T) {
		teacherID := env.teacherID
		res := env.do(t, http.MethodPost, "/api/v1/timetable/slots",
			map[string]any{"structure_id": grade.ID, "subject_id": subject.ID, "staff_user_id": teacherID,
				"day_of_week": 2, "starts_at": "09:00", "ends_at": "10:00", "room": "Room 12",
				"academic_year_id": year.ID}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create slot")
		slot := decodeInto[timetable.TimetableSlot](t, res, "slot")
		res = env.do(t, http.MethodGet, "/api/v1/timetable/slots/"+slot.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant slot read")
		res = env.do(t, http.MethodPatch, "/api/v1/timetable/slots/"+slot.ID,
			map[string]any{"room": "Room 99"}, adminB, true)
		expect404(t, res, "cross-tenant slot write")
		res = env.do(t, http.MethodGet, "/api/v1/timetable/slots/"+slot.ID, nil, nil, false)
		expect401(t, res, "unauthenticated slot read")
		res = env.do(t, http.MethodPost, "/api/v1/timetable/slots",
			map[string]any{"structure_id": grade.ID, "subject_id": subject.ID, "staff_user_id": teacherID,
				"day_of_week": 3, "starts_at": "09:00", "ends_at": "10:00", "room": "Room 13",
				"academic_year_id": year.ID}, parent, true)
		expect403(t, res, "parent creating slot")
	})

	t.Run("attendance", func(t *testing.T) {
		teacherID := env.teacherID
		res := env.do(t, http.MethodPost, "/api/v1/timetable/slots",
			map[string]any{"structure_id": grade.ID, "subject_id": subject.ID, "staff_user_id": teacherID,
				"day_of_week": 1, "starts_at": "09:00", "ends_at": "10:00", "room": "Room 12",
				"academic_year_id": year.ID}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create slot for session")
		slot := decodeInto[timetable.TimetableSlot](t, res, "slot")
		res = env.do(t, http.MethodPost, "/api/v1/attendance/sessions",
			map[string]any{"structure_id": grade.ID, "date": "2026-12-07", "starts_at": "09:00",
				"timetable_slot_id": slot.ID}, teacher, true)
		mustStatus(t, res, http.StatusCreated, "create session")
		sess := decodeInto[attendance.AttendanceSession](t, res, "session")
		res = env.do(t, http.MethodGet, "/api/v1/attendance/sessions/"+sess.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant session read")
		res = env.do(t, http.MethodPost, "/api/v1/attendance/sessions/"+sess.ID+"/mark",
			map[string]any{"records": []map[string]any{{"student_id": student.ID, "status": "present"}}}, adminB, true)
		expect404(t, res, "cross-tenant session mark")
		res = env.do(t, http.MethodGet, "/api/v1/attendance/sessions/"+sess.ID, nil, nil, false)
		expect401(t, res, "unauthenticated session read")
		res = env.do(t, http.MethodPost, "/api/v1/attendance/sessions",
			map[string]any{"structure_id": grade.ID, "date": "2026-12-08", "starts_at": "09:00"}, parent, true)
		expect403(t, res, "parent creating session")
	})

	t.Run("assessment", func(t *testing.T) {
		res := env.do(t, http.MethodPost, "/api/v1/assessment/assessments",
			map[string]any{"title": "Quiz", "kind": "exam", "subject_id": subject.ID,
				"structure_id": grade.ID, "term_id": term.ID, "grading_scheme_id": scheme.ID,
				"max_marks": 100, "held_on": "2026-12-10"}, teacher, true)
		mustStatus(t, res, http.StatusCreated, "create assessment")
		exam := decodeInto[assessment.Assessment](t, res, "assessment")
		res = env.do(t, http.MethodGet, "/api/v1/assessment/grading-schemes/"+scheme.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant scheme read")
		res = env.do(t, http.MethodGet, "/api/v1/assessment/assessments/"+exam.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant assessment read")
		res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+exam.ID+"/marks",
			map[string]any{"marks": []map[string]any{{"student_id": student.ID, "marks": 50}}}, adminB, true)
		expect404(t, res, "cross-tenant marks write")
		res = env.do(t, http.MethodGet, "/api/v1/assessment/assessments/"+exam.ID, nil, nil, false)
		expect401(t, res, "unauthenticated assessment read")
		res = env.do(t, http.MethodPost, "/api/v1/assessment/grading-schemes",
			map[string]any{"name": "X", "pass_percentage": 33, "academic_year_id": year.ID,
				"boundaries": []map[string]any{{"grade": "A", "min_percentage": 0, "max_percentage": 100}}}, teacher, true)
		expect403(t, res, "teacher creating grading scheme")
		res = env.do(t, http.MethodGet,
			"/api/v1/assessment/report-cards?student_id="+student.ID+"&term_id="+term.ID, nil, adminB, false)
		mustStatus(t, res, http.StatusOK, "cross-tenant report card read")
		var cards assessment.ReportCardListResponse
		if err := json.Unmarshal(res.Body.Bytes(), &cards); err != nil {
			t.Fatalf("decode cross-tenant report cards: %v", err)
		}
		if len(cards.Data) != 1 || len(cards.Data[0].Assessments) != 0 || cards.Data[0].OverallPercentage != nil {
			t.Fatalf("cross-tenant report card = %+v, want an empty shell with no tenant-A marks", cards.Data)
		}
	})
}

// TestContractNoPlaceholder checks that unknown paths and wrong
// methods never return a placeholder success (ADR-013).
func TestContractNoPlaceholder(t *testing.T) {
	env := newTestEnv(t)
	admin := env.adminA

	res := env.do(t, http.MethodGet, "/api/v1/definitely-not-a-route", nil, admin, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("unknown path = %d, want 404: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodDelete, "/api/v1/students", nil, admin, true)
	if res.Code == http.StatusOK || res.Code == http.StatusCreated {
		t.Fatalf("wrong method DELETE /students = %d, must not be a success: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/modules", nil, nil, false)
	mustStatus(t, res, http.StatusOK, "list modules")
	var modulesDoc struct {
		Modules []string `json:"modules"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &modulesDoc); err != nil {
		t.Fatalf("decode modules: %v", err)
	}
	modules := modulesDoc.Modules
	for _, want := range []string{"identity", "institution", "students", "admissions", "academics", "timetable", "attendance", "assessment"} {
		found := false
		for _, m := range modules {
			if m == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("modules = %v, missing %s", modules, want)
		}
	}
	// Every domain list endpoint, unauthenticated, must be 401,
	// never an empty-list success.
	for _, path := range []string{
		"/api/v1/institution/academic-years",
		"/api/v1/students",
		"/api/v1/admissions/applications",
		"/api/v1/academics/structures",
		"/api/v1/timetable",
		"/api/v1/attendance/sessions",
		"/api/v1/assessment/assessments",
		"/api/v1/assessment/grading-schemes",
	} {
		res := env.do(t, http.MethodGet, path, nil, nil, false)
		expect401(t, res, "unauthenticated GET "+path)
	}
}
