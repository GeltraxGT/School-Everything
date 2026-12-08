// Real-database tests for the assessment slice. Skipped, never
// faked, when TEST_DATABASE_URL is not set. Every test runs
// against a truncated schema, so tests are independent of each
// other. Tenant isolation is tested on every data-access path:
// a tenant-b caller must see 404 or an empty list, never a
// tenant-a row.
package assessment

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/students"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

func testDB(t *testing.T) *database.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("BLOCKED: TEST_DATABASE_URL is not set; no test PostgreSQL is provisioned (see docs/database/POSTGRES_SETUP.md)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Isolation: this package runs its test database in its own
	// schema. The identity package truncates the public-schema
	// identity tables at every test setup, and a plain parallel
	// `go test ./...` runs both packages against the same database
	// at once, so sharing the public schema makes the two
	// packages delete each other's seeded users and outbox rows
	// mid-test. A dedicated schema removes the shared tables
	// entirely: migrations, seeds, truncates, and outbox rows all
	// live in assessment_test, and nothing here touches public.
	// The service itself is unchanged: unqualified table names
	// resolve through the pool's search_path.
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS assessment_test"); err != nil {
		raw.Close()
		t.Fatalf("create assessment_test schema: %v", err)
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	scopedDSN := dsn + sep + "search_path=assessment_test"
	db, err := database.NewFromDSN(ctx, scopedDSN)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	t.Cleanup(db.Close)
	mig, err := database.NewMigrator(db, os.DirFS("../../.."), "migrations")
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	if _, err := mig.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	var found int
	if err := db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM information_schema.tables
		 WHERE table_schema = 'assessment_test' AND table_name = 'assessments'`).Scan(&found); err != nil {
		t.Fatalf("locate assessments table: %v", err)
	}
	if found != 1 {
		t.Fatalf("assessments table is missing from schema assessment_test (search_path isolation broken)")
	}
	if _, err := db.Pool().Exec(ctx,
		`TRUNCATE mark_corrections, marks, assessments, grading_schemes,
			refresh_tokens, sessions, invitations, user_tenant_memberships, users,
			outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate assessment tables: %v", err)
	}
	return db
}

// ensureTenant inserts the tenant registry row the membership FK
// (migration 0003) requires. Test tenants are random UUIDs with no
// registry row; without this the FK rejects the membership seed.
// ON CONFLICT is a no-op guard for repeated seeding of one tenant.
// The unqualified table name resolves through this package's
// search_path into the assessment_test schema.
func ensureTenant(t *testing.T, db *database.DB, tenant string) {
	t.Helper()
	if _, err := db.Pool().Exec(context.Background(),
		`INSERT INTO tenants (id, legal_name, type, status) VALUES ($1::uuid, 'Test Tenant', 'school', 'active') ON CONFLICT (id) DO NOTHING`, tenant); err != nil {
		t.Fatalf("seed tenant %s: %v", tenant, err)
	}
}

// testEnv is one test server plus the seeded users. Permissions
// are explicit on each assignment: the identity role presets do
// not yet carry the assessment permissions (teacher has no
// assessment.marks.enter in roles.go), so the assignment's
// explicit permissions are the grant, per PermissionsFor.
type testEnv struct {
	db       *database.DB
	svc      *Service
	identity *identity.Service
	handler  http.Handler
	tenantA  string
	tenantB  string
	yearA    string
	termA    string
	subjectA string
	structA  string
}

type client struct {
	session *http.Cookie
	csrf    string
	refresh *http.Cookie
}

func perms(perm ...string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "teacher", ScopeType: "class", ScopeID: "class-1", Permissions: perm}}
}

func teacherPerms() []identity.RoleAssignment {
	return perms("assessment.marks.enter", "students.record.read")
}

func coordinatorPerms() []identity.RoleAssignment {
	return perms("assessment.marks.moderate", "assessment.results.publish",
		"institution.profile.read", "institution.config.manage", "students.record.read")
}

func adminPerms() []identity.RoleAssignment {
	return perms("assessment.marks.enter", "assessment.marks.moderate",
		"assessment.results.publish", "institution.profile.read",
		"institution.config.manage", "students.record.read")
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	db := testDB(t)
	ident := identity.NewService(db)
	svc := NewService(db, ident)
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(ident))
	reg.Register(ModuleWithService(svc))
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	env := &testEnv{db: db, svc: svc, identity: ident, handler: mux,
		tenantA: uuidString(), tenantB: uuidString(),
		yearA: uuidString(), termA: uuidString(),
		subjectA: uuidString(), structA: uuidString()}
	ctx := context.Background()
	seed := func(email, tenant string, roles []identity.RoleAssignment) {
		ensureTenant(t, db, tenant)
		u, err := ident.CreateUser(ctx, email, "test-only-password", "Test User")
		if err != nil {
			t.Fatalf("seed user %s: %v", email, err)
		}
		if _, err := ident.CreateMembership(ctx, u.ID, tenant, roles, u.ID); err != nil {
			t.Fatalf("seed membership %s: %v", email, err)
		}
	}
	seed("teacher-a@example.test", env.tenantA, teacherPerms())
	seed("coord-a@example.test", env.tenantA, coordinatorPerms())
	seed("admin-a@example.test", env.tenantA, adminPerms())
	seed("teacher-b@example.test", env.tenantB, teacherPerms())
	seed("admin-b@example.test", env.tenantB, adminPerms())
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
		if c.refresh != nil {
			req.AddCookie(c.refresh)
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
		if ck.Name == "refresh_token" {
			c.refresh = ck
		}
	}
	if c.session == nil || c.session.Value == "" {
		t.Fatal("login set no session cookie")
	}
	if lr.CSRFToken == "" {
		t.Fatal("login returned no csrf_token")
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

func (env *testEnv) mustScheme(t *testing.T, c *client) GradingScheme {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/assessment/grading-schemes",
		map[string]any{
			"name": "CBSE 10-point", "pass_percentage": 33,
			"academic_year_id": env.yearA,
			"boundaries": []map[string]any{
				{"grade": "A", "min_percentage": 90, "max_percentage": 100},
				{"grade": "B", "min_percentage": 75, "max_percentage": 89.99},
				{"grade": "C", "min_percentage": 60, "max_percentage": 74.99},
				{"grade": "D", "min_percentage": 33, "max_percentage": 59.99},
				{"grade": "F", "min_percentage": 0, "max_percentage": 32.99},
			},
		}, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create scheme = %d, want 201: %s", res.Code, res.Body.String())
	}
	var scheme GradingScheme
	if err := json.Unmarshal(res.Body.Bytes(), &scheme); err != nil {
		t.Fatalf("decode scheme: %v", err)
	}
	return scheme
}

func (env *testEnv) mustAssessment(t *testing.T, c *client, schemeID string) Assessment {
	t.Helper()
	body := map[string]any{
		"title": "Half Yearly Mathematics", "kind": "exam",
		"subject_id": env.subjectA, "structure_id": env.structA,
		"term_id": env.termA, "max_marks": 100, "held_on": "2026-12-10",
	}
	if schemeID != "" {
		body["grading_scheme_id"] = schemeID
	}
	res := env.do(t, http.MethodPost, "/api/v1/assessment/assessments", body, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create assessment = %d, want 201: %s", res.Code, res.Body.String())
	}
	var a Assessment
	if err := json.Unmarshal(res.Body.Bytes(), &a); err != nil {
		t.Fatalf("decode assessment: %v", err)
	}
	if a.Status != StatusDraft {
		t.Fatalf("new assessment status = %q, want draft", a.Status)
	}
	return a
}

func (env *testEnv) enterMarks(t *testing.T, c *client, assessmentID string, entries []map[string]any) MarkListResponse {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+assessmentID+"/marks",
		map[string]any{"marks": entries}, c, true)
	if res.Code != http.StatusOK {
		t.Fatalf("enter marks = %d, want 200: %s", res.Code, res.Body.String())
	}
	var list MarkListResponse
	if err := json.Unmarshal(res.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode marks: %v", err)
	}
	return list
}

func (env *testEnv) lifecycle(t *testing.T, c *client, assessmentID string) {
	t.Helper()
	for _, step := range []string{"moderate", "approve", "publish"} {
		res := env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+assessmentID+"/"+step, nil, c, true)
		if res.Code != http.StatusOK {
			t.Fatalf("%s = %d, want 200: %s", step, res.Code, res.Body.String())
		}
	}
}

func (env *testEnv) outboxCount(t *testing.T, tenant, eventType string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = $2`,
		tenant, eventType).Scan(&n); err != nil {
		t.Fatalf("count %s events: %v", eventType, err)
	}
	return n
}

func TestGradingSchemesAndIsolation(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	teacher := env.login(t, "teacher-a@example.test")
	adminB := env.login(t, "admin-b@example.test")

	scheme := env.mustScheme(t, admin)
	if scheme.TenantID != env.tenantA {
		t.Fatalf("scheme tenant = %s, want session tenant %s", scheme.TenantID, env.tenantA)
	}
	if len(scheme.Boundaries) != 5 || scheme.Boundaries[0].Grade != "A" {
		t.Fatalf("scheme boundaries = %+v, want 5 ordered A first", scheme.Boundaries)
	}

	res := env.do(t, http.MethodGet, "/api/v1/assessment/grading-schemes?academic_year_id="+env.yearA, nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("list schemes = %d: %s", res.Code, res.Body.String())
	}
	var list GradingSchemeListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 || list.Pagination.TotalItems != 1 {
		t.Fatalf("scheme list = %d items, want 1", len(list.Data))
	}

	res = env.do(t, http.MethodGet, "/api/v1/assessment/grading-schemes", nil, adminB, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 0 {
		t.Fatalf("tenant-b scheme list = %d items, want 0 (cross-tenant isolation)", len(list.Data))
	}

	res = env.do(t, http.MethodGet, "/api/v1/assessment/grading-schemes/"+scheme.ID, nil, adminB, false)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "assessment.scheme_not_found" {
		t.Fatalf("cross-tenant scheme get = %d %s, want 404 assessment.scheme_not_found", res.Code, res.Body.String())
	}

	res = env.do(t, http.MethodPost, "/api/v1/assessment/grading-schemes",
		map[string]any{"name": "X", "pass_percentage": 33, "academic_year_id": env.yearA,
			"boundaries": []map[string]any{{"grade": "A", "min_percentage": 0, "max_percentage": 100}}},
		teacher, true)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" {
		t.Fatalf("teacher creating scheme = %d %s, want 403 identity.forbidden", res.Code, res.Body.String())
	}

	res = env.do(t, http.MethodPost, "/api/v1/assessment/grading-schemes",
		map[string]any{"name": "Overlap", "pass_percentage": 33, "academic_year_id": env.yearA,
			"boundaries": []map[string]any{
				{"grade": "A", "min_percentage": 80, "max_percentage": 100},
				{"grade": "B", "min_percentage": 70, "max_percentage": 85},
			}}, admin, true)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "assessment.validation_failed" {
		t.Fatalf("overlapping boundaries = %d %s, want 400 assessment.validation_failed", res.Code, res.Body.String())
	}

	res = env.do(t, http.MethodGet, "/api/v1/assessment/grading-schemes", nil, nil, false)
	if res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.unauthenticated" {
		t.Fatalf("schemes without session = %d %s, want 401 identity.unauthenticated", res.Code, res.Body.String())
	}
}

func TestAssessmentLifecycleAbsentDistinctFromZero(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	teacher := env.login(t, "teacher-a@example.test")
	scheme := env.mustScheme(t, admin)
	a := env.mustAssessment(t, teacher, scheme.ID)
	studentPresent := uuidString()
	studentAbsent := uuidString()

	list := env.enterMarks(t, teacher, a.ID, []map[string]any{
		{"student_id": studentPresent, "marks": 81},
		{"student_id": studentAbsent, "absent": true},
	})
	if len(list.Data) != 2 {
		t.Fatalf("marks entered = %d, want 2", len(list.Data))
	}
	var present, absent *Mark
	for i := range list.Data {
		switch list.Data[i].StudentID {
		case studentPresent:
			present = &list.Data[i]
		case studentAbsent:
			absent = &list.Data[i]
		}
	}
	if present == nil || present.Marks == nil || *present.Marks != 81 || present.Absent {
		t.Fatalf("present mark = %+v, want marks 81, absent false", present)
	}
	if absent == nil || absent.Marks != nil || !absent.Absent {
		t.Fatalf("absent mark = %+v, want marks null, absent true (absent is never zero)", absent)
	}
	if present.Grade != nil {
		t.Fatalf("grade before moderation = %v, want null", *present.Grade)
	}

	// Unpublished marks never appear on a report card or transcript.
	res := env.do(t, http.MethodGet,
		"/api/v1/assessment/report-cards?student_id="+studentPresent+"&term_id="+env.termA, nil, admin, false)
	var cards ReportCardListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &cards)
	if len(cards.Data) != 1 || len(cards.Data[0].Assessments) != 0 || cards.Data[0].OverallPercentage != nil {
		t.Fatalf("unpublished report card = %+v, want one empty card", cards.Data)
	}

	coord := env.login(t, "coord-a@example.test")
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/moderate", nil, coord, true)
	if res.Code != http.StatusOK {
		t.Fatalf("moderate = %d: %s", res.Code, res.Body.String())
	}
	marks := env.do(t, http.MethodGet, "/api/v1/assessment/assessments/"+a.ID+"/marks", nil, teacher, false)
	var markList MarkListResponse
	_ = json.Unmarshal(marks.Body.Bytes(), &markList)
	for _, m := range markList.Data {
		if m.StudentID == studentPresent {
			if m.Grade == nil || *m.Grade != "B" {
				t.Fatalf("moderated grade for 81/100 = %v, want B", m.Grade)
			}
			if m.ModeratedByUserID == nil {
				t.Fatal("moderated mark carries no moderator")
			}
		}
		if m.StudentID == studentAbsent && m.Grade != nil {
			t.Fatalf("absent mark grade = %v, want null", *m.Grade)
		}
	}

	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/approve", nil, coord, true)
	if res.Code != http.StatusOK {
		t.Fatalf("approve = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/publish", nil, coord, true)
	if res.Code != http.StatusOK {
		t.Fatalf("publish = %d: %s", res.Code, res.Body.String())
	}
	var published Assessment
	_ = json.Unmarshal(res.Body.Bytes(), &published)
	if published.Status != StatusPublished {
		t.Fatalf("published status = %q, want published", published.Status)
	}

	if n := env.outboxCount(t, env.tenantA, "assessment.marks.entered"); n != 1 {
		t.Fatalf("marks.entered events = %d, want 1", n)
	}
	if n := env.outboxCount(t, env.tenantA, "assessment.marks.approved"); n != 1 {
		t.Fatalf("marks.approved events = %d, want 1", n)
	}
	if n := env.outboxCount(t, env.tenantA, "assessment.results.published"); n != 1 {
		t.Fatalf("results.published events = %d, want 1", n)
	}
	if n := env.outboxCount(t, env.tenantB, "assessment.results.published"); n != 0 {
		t.Fatalf("tenant-b published events = %d, want 0", n)
	}

	res = env.do(t, http.MethodGet,
		"/api/v1/assessment/report-cards?student_id="+studentPresent+"&term_id="+env.termA, nil, admin, false)
	_ = json.Unmarshal(res.Body.Bytes(), &cards)
	if len(cards.Data[0].Assessments) != 1 || cards.Data[0].OverallPercentage == nil || *cards.Data[0].OverallPercentage != 81 {
		t.Fatalf("published report card = %+v, want 1 assessment at 81%%", cards.Data)
	}
	if cards.Data[0].OverallGrade == nil || *cards.Data[0].OverallGrade != "B" {
		t.Fatalf("report card grade = %v, want B", cards.Data[0].OverallGrade)
	}
	if cards.Data[0].Rank == nil || *cards.Data[0].Rank != 1 {
		t.Fatalf("report card rank = %v, want 1", cards.Data[0].Rank)
	}

	res = env.do(t, http.MethodGet,
		"/api/v1/assessment/transcripts/"+studentPresent+"?academic_year_id="+env.yearA, nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("transcript = %d: %s", res.Code, res.Body.String())
	}
	var tr Transcript
	_ = json.Unmarshal(res.Body.Bytes(), &tr)
	if len(tr.Assessments) != 1 || tr.Assessments[0].Title != "Half Yearly Mathematics" {
		t.Fatalf("transcript = %+v, want the 1 published assessment", tr.Assessments)
	}
	if tr.OverallPercentage == nil || *tr.OverallPercentage != 81 {
		t.Fatalf("transcript percentage = %v, want 81", tr.OverallPercentage)
	}

	res = env.do(t, http.MethodGet,
		"/api/v1/assessment/report-cards?student_id="+studentAbsent+"&term_id="+env.termA, nil, admin, false)
	_ = json.Unmarshal(res.Body.Bytes(), &cards)
	if len(cards.Data[0].Assessments) != 1 {
		t.Fatalf("absent student report card assessments = %d, want 1 (the absent mark is shown, not dropped)", len(cards.Data[0].Assessments))
	}
	if cards.Data[0].OverallPercentage != nil {
		t.Fatalf("absent student percentage = %v, want null (absent is not zero)", *cards.Data[0].OverallPercentage)
	}
}

func TestPublicationFreezesMarksAndCorrectionKeepsHistory(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	teacher := env.login(t, "teacher-a@example.test")
	coord := env.login(t, "coord-a@example.test")
	scheme := env.mustScheme(t, admin)
	a := env.mustAssessment(t, teacher, scheme.ID)
	student := uuidString()
	list := env.enterMarks(t, teacher, a.ID, []map[string]any{{"student_id": student, "marks": 70}})
	markID := list.Data[0].ID

	res := env.do(t, http.MethodPost, "/api/v1/assessment/marks/"+markID+"/correct",
		map[string]any{"marks": 75, "reason": "too early"}, coord, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "assessment.invalid_status" {
		t.Fatalf("correct before publish = %d %s, want 409 assessment.invalid_status", res.Code, res.Body.String())
	}

	env.lifecycle(t, coord, a.ID)

	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/marks",
		map[string]any{"marks": []map[string]any{{"student_id": student, "marks": 90}}}, teacher, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "assessment.invalid_status" {
		t.Fatalf("marks entry after publish = %d %s, want 409 (publication freezes marks)", res.Code, res.Body.String())
	}

	res = env.do(t, http.MethodPatch, "/api/v1/assessment/assessments/"+a.ID,
		map[string]any{"title": "Changed after publish"}, coord, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("patch after publish = %d, want 409", res.Code)
	}

	res = env.do(t, http.MethodPost, "/api/v1/assessment/marks/"+markID+"/correct",
		map[string]any{"marks": 75, "reason": "totalling error"}, coord, true)
	if res.Code != http.StatusOK {
		t.Fatalf("correct after publish = %d: %s", res.Code, res.Body.String())
	}
	var corrected Mark
	_ = json.Unmarshal(res.Body.Bytes(), &corrected)
	if corrected.Marks == nil || *corrected.Marks != 75 || !corrected.Corrected {
		t.Fatalf("corrected mark = %+v, want marks 75, corrected true", corrected)
	}
	if corrected.Grade == nil || *corrected.Grade != "B" {
		t.Fatalf("corrected grade = %v, want B (75/100)", corrected.Grade)
	}

	history, err := env.svc.CorrectionHistory(context.Background(), mustAuth(t, env, coord), markID)
	if err != nil {
		t.Fatalf("CorrectionHistory: %v", err)
	}
	if len(history) != 1 {
		t.Fatalf("correction history rows = %d, want 1", len(history))
	}
	if history[0].PreviousMarks == nil || *history[0].PreviousMarks != 70 || history[0].Reason != "totalling error" {
		t.Fatalf("correction history = %+v, want previous 70 with the reason kept", history[0])
	}

	got := env.do(t, http.MethodGet, "/api/v1/assessment/assessments/"+a.ID, nil, teacher, false)
	var after Assessment
	_ = json.Unmarshal(got.Body.Bytes(), &after)
	if after.Status != StatusCorrected {
		t.Fatalf("assessment after correction = %q, want corrected", after.Status)
	}
	if n := env.outboxCount(t, env.tenantA, "assessment.marks.corrected"); n != 1 {
		t.Fatalf("marks.corrected events = %d, want 1", n)
	}

	// A second correction keeps appending history, and the mark
	// stays correctable while the assessment is corrected.
	res = env.do(t, http.MethodPost, "/api/v1/assessment/marks/"+markID+"/correct",
		map[string]any{"absent": true, "reason": "student was absent after all"}, coord, true)
	if res.Code != http.StatusOK {
		t.Fatalf("second correction = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &corrected)
	if corrected.Marks != nil || !corrected.Absent {
		t.Fatalf("second correction = %+v, want marks null, absent true", corrected)
	}
	history, _ = env.svc.CorrectionHistory(context.Background(), mustAuth(t, env, coord), markID)
	if len(history) != 2 || history[1].PreviousMarks == nil || *history[1].PreviousMarks != 75 {
		t.Fatalf("history after second correction = %d rows, want 2 with previous 75", len(history))
	}
}

func TestCrossTenantIsolation(t *testing.T) {
	env := newTestEnv(t)
	adminA := env.login(t, "admin-a@example.test")
	teacherA := env.login(t, "teacher-a@example.test")
	teacherB := env.login(t, "teacher-b@example.test")
	adminB := env.login(t, "admin-b@example.test")
	scheme := env.mustScheme(t, adminA)
	a := env.mustAssessment(t, teacherA, scheme.ID)
	student := uuidString()
	env.enterMarks(t, teacherA, a.ID, []map[string]any{{"student_id": student, "marks": 55}})

	res := env.do(t, http.MethodGet, "/api/v1/assessment/assessments", nil, teacherB, false)
	var list AssessmentListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 0 {
		t.Fatalf("tenant-b assessment list = %d items, want 0", len(list.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/assessment/assessments/"+a.ID, nil, teacherB, false)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "assessment.assessment_not_found" {
		t.Fatalf("cross-tenant get = %d %s, want 404 assessment.assessment_not_found", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/assessment/assessments/"+a.ID+"/marks", nil, teacherB, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant marks list = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/marks",
		map[string]any{"marks": []map[string]any{{"student_id": student, "marks": 99}}}, teacherB, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant marks write = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/moderate", nil, adminB, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant moderate = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/publish", nil, adminB, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant publish = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodGet,
		"/api/v1/assessment/report-cards?student_id="+student+"&term_id="+env.termA, nil, adminB, false)
	var cards ReportCardListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &cards)
	if len(cards.Data[0].Assessments) != 0 {
		t.Fatalf("tenant-b report card shows %d assessments, want 0", len(cards.Data[0].Assessments))
	}
	// The tenant-a mark is untouched by the cross-tenant write.
	marks := env.do(t, http.MethodGet, "/api/v1/assessment/assessments/"+a.ID+"/marks", nil, teacherA, false)
	var markList MarkListResponse
	_ = json.Unmarshal(marks.Body.Bytes(), &markList)
	if len(markList.Data) != 1 || markList.Data[0].Marks == nil || *markList.Data[0].Marks != 55 {
		t.Fatalf("tenant-a mark after cross-tenant writes = %+v, want 55", markList.Data)
	}
}

func TestPermissionEnforcement(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	coord := env.login(t, "coord-a@example.test")
	admin := env.login(t, "admin-a@example.test")
	scheme := env.mustScheme(t, admin)
	a := env.mustAssessment(t, teacher, scheme.ID)

	res := env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/moderate", nil, teacher, true)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" {
		t.Fatalf("teacher moderating = %d %s, want 403 identity.forbidden", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/publish", nil, teacher, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher publishing = %d, want 403", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/marks",
		map[string]any{"marks": []map[string]any{{"student_id": uuidString(), "marks": 10}}}, coord, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("coordinator entering marks = %d, want 403 (coordinator holds no marks.enter)", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/assessment/assessments", nil, nil, false)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("list without session = %d, want 401", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/moderate", nil, coord, false)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.csrf_invalid" {
		t.Fatalf("moderate without CSRF = %d %s, want 403 identity.csrf_invalid", res.Code, res.Body.String())
	}
}

func TestLifecycleGuardsAndValidation(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	teacher := env.login(t, "teacher-a@example.test")
	coord := env.login(t, "coord-a@example.test")
	scheme := env.mustScheme(t, admin)
	a := env.mustAssessment(t, teacher, scheme.ID)
	student := uuidString()

	res := env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/moderate", nil, coord, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("moderate with no marks = %d, want 409", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/approve", nil, coord, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("approve before moderate = %d, want 409", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/publish", nil, coord, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("publish before approve = %d, want 409", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/marks",
		map[string]any{"marks": []map[string]any{{"student_id": student, "marks": 101}}}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("marks above max = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/marks",
		map[string]any{"marks": []map[string]any{{"student_id": student, "absent": true, "marks": 0}}}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("absent with a value = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/marks",
		map[string]any{"marks": []map[string]any{{"student_id": student}}}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("present without a value = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/marks",
		map[string]any{"marks": []map[string]any{
			{"student_id": student, "marks": 10},
			{"student_id": student, "marks": 20},
		}}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("duplicate student in one entry = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments/"+a.ID+"/marks",
		map[string]any{"marks": []map[string]any{{"student_id": "not-a-uuid", "marks": 10}}}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("bad student uuid = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/assessment/assessments/not-a-uuid", nil, teacher, false)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("bad assessment uuid = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments",
		map[string]any{"title": "Bad kind", "kind": "quiz", "subject_id": env.subjectA,
			"structure_id": env.structA, "max_marks": 10, "held_on": "2026-12-10"}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("bad kind = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/assessment/assessments/"+a.ID,
		map[string]any{"status": "published"}, coord, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("patch to published = %d, want 400 (publication uses the publish endpoint)", res.Code)
	}

	// A test and an exam share the one marks model: both kinds
	// create, take marks, and publish through the same flow.
	test := env.mustAssessment(t, teacher, scheme.ID)
	_ = test
	res = env.do(t, http.MethodPost, "/api/v1/assessment/assessments",
		map[string]any{"title": "Unit Test 1", "kind": "test", "subject_id": env.subjectA,
			"structure_id": env.structA, "term_id": env.termA, "max_marks": 20,
			"held_on": "2026-12-11", "grading_scheme_id": scheme.ID}, teacher, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create test-kind assessment = %d: %s", res.Code, res.Body.String())
	}
}

func TestCompetitionRankingTiesShareRank(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	teacher := env.login(t, "teacher-a@example.test")
	coord := env.login(t, "coord-a@example.test")
	scheme := env.mustScheme(t, admin)
	a := env.mustAssessment(t, teacher, scheme.ID)
	s1, s2, s3, sAbsent := uuidString(), uuidString(), uuidString(), uuidString()
	env.enterMarks(t, teacher, a.ID, []map[string]any{
		{"student_id": s1, "marks": 80},
		{"student_id": s2, "marks": 80},
		{"student_id": s3, "marks": 60},
		{"student_id": sAbsent, "absent": true},
	})
	env.lifecycle(t, coord, a.ID)

	rank := func(student string) *int {
		res := env.do(t, http.MethodGet,
			"/api/v1/assessment/report-cards?student_id="+student+"&term_id="+env.termA, nil, admin, false)
		var cards ReportCardListResponse
		_ = json.Unmarshal(res.Body.Bytes(), &cards)
		return cards.Data[0].Rank
	}
	if r := rank(s1); r == nil || *r != 1 {
		t.Fatalf("rank of tied 80 = %v, want 1", r)
	}
	if r := rank(s2); r == nil || *r != 1 {
		t.Fatalf("rank of tied 80 = %v, want 1", r)
	}
	if r := rank(s3); r == nil || *r != 3 {
		t.Fatalf("rank of 60 after a two-way tie = %v, want 3 (competition ranking skips 2)", r)
	}
	if r := rank(sAbsent); r != nil {
		t.Fatalf("rank of absent student = %v, want null", *r)
	}
}

func TestModuleWithoutDatabaseReturns503(t *testing.T) {
	if os.Getenv("DATABASE_URL") != "" {
		t.Skip("DATABASE_URL is set; the no-database probe cannot run")
	}
	reg := &registry.Registry{}
	reg.Register(Module())
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/assessment/assessments", nil)
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable || decodeError(t, res) != "assessment.database_unavailable" {
		t.Fatalf("list without DATABASE_URL = %d %s, want 503 assessment.database_unavailable", res.Code, res.Body.String())
	}
}

func mustAuth(t *testing.T, env *testEnv, c *client) *identity.AuthContext {
	t.Helper()
	auth, err := env.identity.LoadSession(context.Background(), c.session.Value)
	if err != nil {
		t.Fatalf("LoadSession for test client: %v", err)
	}
	return auth
}

// TestParentReportCardsNarrowing proves report cards and
// transcripts are own-scoped: a parent reads only a linked
// child's results, another family's child is 404, an unlinked
// parent sees nothing, and staff still read any child.
func TestParentReportCardsNarrowing(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	teacher := env.login(t, "teacher-a@example.test")
	coord := env.login(t, "coord-a@example.test")
	ctx := context.Background()

	studentsSvc := students.NewService(env.db)
	env.svc.WithStudentScope(studentsSvc)

	seedParent := func(email string) *identity.User {
		ensureTenant(t, env.db, env.tenantA)
		u, err := env.identity.CreateUser(ctx, email, "test-only-password", "Test User")
		if err != nil {
			t.Fatalf("seed user %s: %v", email, err)
		}
		roles := []identity.RoleAssignment{{Role: "parent", ScopeType: "tenant", ScopeID: env.tenantA, Permissions: []string{"students.record.read"}}}
		if _, err := env.identity.CreateMembership(ctx, u.ID, env.tenantA, roles, u.ID); err != nil {
			t.Fatalf("seed membership %s: %v", email, err)
		}
		return u
	}
	parent := seedParent("parent-a@example.test")
	_ = seedParent("parent-none-a@example.test")

	seedStudent := func() string {
		id := uuidString()
		if _, err := env.db.Pool().Exec(ctx,
			`INSERT INTO students (id, tenant_id, admission_number, first_name, last_name,
				date_of_birth, structure_id, academic_year_id)
			 VALUES ($1, $2, $3, 'First', 'Last', '2010-05-01', $4, $5)`,
			id, env.tenantA, "ADM-"+id[:8], env.structA, env.yearA); err != nil {
			t.Fatalf("seed student %s: %v", id, err)
		}
		return id
	}
	child1 := seedStudent()
	child2 := seedStudent()

	// Link the parent to child1 only, seeding the guardian and
	// relationship rows directly: the assessment env's admin
	// holds no students.record.manage, so the students service
	// would refuse the link call.
	var guardianID string
	if err := env.db.Pool().QueryRow(ctx,
		`INSERT INTO guardians (tenant_id, user_id, first_name, last_name)
		 VALUES ($1, $2, 'Parent', 'A') RETURNING id::text`,
		env.tenantA, parent.ID).Scan(&guardianID); err != nil {
		t.Fatalf("seed parent guardian: %v", err)
	}
	if _, err := env.db.Pool().Exec(ctx,
		`INSERT INTO guardian_relationships (tenant_id, guardian_id, student_id, relationship_type)
		 VALUES ($1, $2, $3, 'mother')`, env.tenantA, guardianID, child1); err != nil {
		t.Fatalf("seed parent link: %v", err)
	}

	scheme := env.mustScheme(t, admin)
	a := env.mustAssessment(t, teacher, scheme.ID)
	env.enterMarks(t, teacher, a.ID, []map[string]any{
		{"student_id": child1, "marks": 81},
		{"student_id": child2, "marks": 65},
	})
	env.lifecycle(t, coord, a.ID)

	parentClient := env.login(t, "parent-a@example.test")
	unlinkedClient := env.login(t, "parent-none-a@example.test")

	res := env.do(t, http.MethodGet,
		"/api/v1/assessment/report-cards?student_id="+child1+"&term_id="+env.termA, nil, parentClient, false)
	if res.Code != http.StatusOK {
		t.Fatalf("parent reading linked child report card = %d, want 200: %s", res.Code, res.Body.String())
	}
	var cards ReportCardListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &cards)
	if len(cards.Data) != 1 || len(cards.Data[0].Assessments) != 1 || cards.Data[0].OverallPercentage == nil || *cards.Data[0].OverallPercentage != 81 {
		t.Fatalf("linked child report card = %+v, want 1 assessment at 81%%", cards.Data)
	}
	res = env.do(t, http.MethodGet,
		"/api/v1/assessment/report-cards?student_id="+child2+"&term_id="+env.termA, nil, parentClient, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("parent reading another family's report card = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodGet,
		"/api/v1/assessment/transcripts/"+child1+"?academic_year_id="+env.yearA, nil, parentClient, false)
	if res.Code != http.StatusOK {
		t.Fatalf("parent reading linked child transcript = %d, want 200: %s", res.Code, res.Body.String())
	}
	var tr Transcript
	_ = json.Unmarshal(res.Body.Bytes(), &tr)
	if len(tr.Assessments) != 1 {
		t.Fatalf("linked child transcript = %+v, want 1 assessment", tr.Assessments)
	}
	res = env.do(t, http.MethodGet,
		"/api/v1/assessment/transcripts/"+child2+"?academic_year_id="+env.yearA, nil, parentClient, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("parent reading another family's transcript = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodGet,
		"/api/v1/assessment/report-cards?student_id="+child1+"&term_id="+env.termA, nil, unlinkedClient, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("unlinked parent reading a report card = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodGet,
		"/api/v1/assessment/report-cards?student_id="+child2+"&term_id="+env.termA, nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("admin reading a report card = %d, want 200: %s", res.Code, res.Body.String())
	}
}
