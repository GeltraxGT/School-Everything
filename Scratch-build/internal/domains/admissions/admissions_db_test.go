// Real-database tests for the admissions slice. Skipped, never
// faked, when TEST_DATABASE_URL is not set. Every test runs against
// a truncated schema, so tests are independent of each other.
package admissions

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
	// truncates, and outbox rows all live in admissions_test, and nothing
	// here touches public. The service itself is unchanged:
	// unqualified table names resolve through the pool's
	// search_path.
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		{
			t.Fatalf("connect to test PostgreSQL: %v", err)
		}
	}
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS admissions_test"); err != nil {
		{
			raw.Close()
			t.Fatalf("create admissions_test schema: %v", err)
		}
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		{
			sep = "&"
		}
	}
	scopedDSN := dsn + sep + "search_path=admissions_test"
	db, err := database.NewFromDSN(ctx, scopedDSN)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	t.Cleanup(db.Close)
	mig, err := database.NewMigrator(db, os.DirFS("../../.."), "migrations")
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	// Packages run in parallel against one test database, so a
	// concurrent Migrate in another package can collide on
	// CREATE TABLE IF NOT EXISTS. Retry briefly; a retry after
	// the winner finishes sees the migrations as applied.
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
		`TRUNCATE refresh_tokens, sessions, invitations, user_tenant_memberships, users,
			student_status_changes, application_guardians, student_consents,
			guardian_relationships, guardians, students,
			admissions_applications, admissions_enquiries, outbox_events
			RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate people tables: %v", err)
	}
	return db
}

type testEnv struct {
	svc       *Service
	stuSvc    *students.Service
	idSvc     *identity.Service
	handler   http.Handler
	tenantA   string
	tenantB   string
	adminA    *identity.User
	adminB    *identity.User
	teacherA  *identity.User
	structure string
	year      string
}

func adminRoles(tenant string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "institution_administrator", ScopeType: "tenant", ScopeID: tenant}}
}

func teacherRoles(tenant string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "teacher", ScopeType: "class", ScopeID: "class-1"}}
}

// ensureTenant inserts the tenant registry row the membership FK
// (migration 0003) requires. Test tenants are random UUIDs with no
// registry row; without this the FK rejects the membership seed.
// ON CONFLICT is a no-op guard for repeated seeding of one tenant.
func ensureTenant(t *testing.T, db *database.DB, tenant string) {
	t.Helper()
	if _, err := db.Pool().Exec(context.Background(),
		`INSERT INTO tenants (id, legal_name, type, status) VALUES ($1::uuid, 'Test Tenant', 'school', 'active') ON CONFLICT (id) DO NOTHING`, tenant); err != nil {
		t.Fatalf("seed tenant %s: %v", tenant, err)
	}
}

func seedUser(t *testing.T, svc *identity.Service, email, tenant string, roles []identity.RoleAssignment) *identity.User {
	t.Helper()
	ctx := context.Background()
	u, err := svc.CreateUser(ctx, email, "test-only-password", "Test User")
	if err != nil {
		t.Fatalf("seed user %s: %v", email, err)
	}
	if _, err := svc.CreateMembership(ctx, u.ID, tenant, roles, u.ID); err != nil {
		t.Fatalf("seed membership %s: %v", email, err)
	}
	return u
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	db := testDB(t)
	idSvc := identity.NewService(db)
	stuSvc := students.NewService(db)
	svc := NewServiceWithStudents(db, stuSvc)
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(idSvc))
	reg.Register(students.ModuleWithService(stuSvc, idSvc))
	reg.Register(ModuleWithService(svc, idSvc))
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	env := &testEnv{svc: svc, stuSvc: stuSvc, idSvc: idSvc, handler: mux,
		tenantA: testUUID(), tenantB: testUUID(),
		structure: testUUID(), year: testUUID()}
	ensureTenant(t, db, env.tenantA)
	ensureTenant(t, db, env.tenantB)
	env.adminA = seedUser(t, idSvc, "admin-a@example.test", env.tenantA, adminRoles(env.tenantA))
	env.adminB = seedUser(t, idSvc, "admin-b@example.test", env.tenantB, adminRoles(env.tenantB))
	env.teacherA = seedUser(t, idSvc, "teacher-a@example.test", env.tenantA, teacherRoles(env.tenantA))
	return env
}

type client struct {
	session *http.Cookie
	csrf    string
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

func (env *testEnv) countEvents(t *testing.T, tenant, eventType string) int {
	t.Helper()
	var n int
	if err := env.svc.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = $2`,
		tenant, eventType).Scan(&n); err != nil {
		t.Fatalf("count %s events: %v", eventType, err)
	}
	return n
}

func (env *testEnv) createEnquiry(t *testing.T, c *client) Enquiry {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/admissions/enquiries",
		map[string]any{
			"enquirer_name": "Priya Sharma", "enquirer_phone": "+91-90000-00001",
			"applying_for_structure_id": env.structure, "academic_year_id": env.year,
		}, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create enquiry = %d, want 201: %s", res.Code, res.Body.String())
	}
	var e Enquiry
	if err := json.Unmarshal(res.Body.Bytes(), &e); err != nil {
		t.Fatalf("decode enquiry: %v", err)
	}
	return e
}

func (env *testEnv) createApplication(t *testing.T, c *client, body map[string]any) Application {
	t.Helper()
	if body == nil {
		body = map[string]any{
			"applicant_first_name": "Asha", "applicant_last_name": "Singh",
			"date_of_birth": "2015-04-02", "applying_for_structure_id": env.structure,
			"academic_year_id": env.year,
		}
	}
	res := env.do(t, http.MethodPost, "/api/v1/admissions/applications", body, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create application = %d, want 201: %s", res.Code, res.Body.String())
	}
	var a Application
	if err := json.Unmarshal(res.Body.Bytes(), &a); err != nil {
		t.Fatalf("decode application: %v", err)
	}
	return a
}

func (env *testEnv) acceptApplication(t *testing.T, c *client, id string) Application {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+id+"/decide",
		map[string]any{"decision": "accepted", "notes": "Meets criteria"}, c, true)
	if res.Code != http.StatusOK {
		t.Fatalf("decide accepted = %d, want 200: %s", res.Code, res.Body.String())
	}
	var a Application
	_ = json.Unmarshal(res.Body.Bytes(), &a)
	return a
}

func TestEnquiryCreateGetListAndIsolation(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	adminB := env.login(t, "admin-b@example.test")

	e := env.createEnquiry(t, admin)
	if e.TenantID != env.tenantA || e.Status != "open" {
		t.Fatalf("created enquiry = %+v, want tenant A and open", e)
	}
	res := env.do(t, http.MethodGet, "/api/v1/admissions/enquiries/"+e.ID, nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("get enquiry = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/admissions/enquiries/"+e.ID, nil, adminB, false)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "admissions.not_found" {
		t.Fatalf("cross-tenant enquiry get = %d %s, want 404 admissions.not_found", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/admissions/enquiries?status=open", nil, admin, false)
	var aList EnquiryListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &aList)
	if len(aList.Data) != 1 {
		t.Fatalf("tenant-a enquiry list = %d, want 1", len(aList.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/admissions/enquiries", nil, adminB, false)
	var bList EnquiryListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &bList)
	if len(bList.Data) != 0 {
		t.Fatalf("tenant-b enquiry list = %d, want 0 (cross-tenant isolation)", len(bList.Data))
	}
	res = env.do(t, http.MethodPost, "/api/v1/admissions/enquiries",
		map[string]any{
			"enquirer_name": "", "applying_for_structure_id": env.structure,
			"academic_year_id": env.year,
		}, admin, true)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "admissions.validation_failed" {
		t.Fatalf("empty enquirer_name = %d %s, want 400 admissions.validation_failed", res.Code, res.Body.String())
	}
}

func TestApplicationReviewDecideEnroll(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	adminB := env.login(t, "admin-b@example.test")

	a := env.createApplication(t, admin, nil)
	if a.Status != "submitted" {
		t.Fatalf("created application status = %q, want submitted", a.Status)
	}
	if env.countEvents(t, env.tenantA, "admissions.application.submitted") != 1 {
		t.Fatal("admissions.application.submitted was not emitted once")
	}
	res := env.do(t, http.MethodGet, "/api/v1/admissions/applications/"+a.ID, nil, adminB, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant application get = %d, want 404", res.Code)
	}

	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+a.ID+"/decide",
		map[string]any{"decision": "accepted"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("decide from submitted = %d, want 200: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+a.ID+"/review",
		map[string]any{"notes": "too late"}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "admissions.application_wrong_state" {
		t.Fatalf("review after decide = %d %s, want 409 admissions.application_wrong_state", res.Code, res.Body.String())
	}
	if env.countEvents(t, env.tenantA, "admissions.application.decided") != 1 {
		t.Fatal("admissions.application.decided was not emitted once")
	}

	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+a.ID+"/enroll",
		map[string]any{}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("enroll = %d, want 201: %s", res.Code, res.Body.String())
	}
	var st students.Student
	if err := json.Unmarshal(res.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode enrolled student: %v", err)
	}
	if st.FirstName != "Asha" || st.LastName != "Singh" || st.DateOfBirth != "2015-04-02" {
		t.Fatalf("enrolled student = %+v, want the applicant's details", st)
	}
	if st.AdmissionNumber == "" || st.StructureID != env.structure || st.AcademicYearID != env.year {
		t.Fatalf("enrolled student = %+v, want generated admission number and application structure/year", st)
	}
	if st.ApplicationID == nil || *st.ApplicationID != a.ID {
		t.Fatalf("enrolled student application_id = %+v, want %s", st.ApplicationID, a.ID)
	}
	if env.countEvents(t, env.tenantA, "students.student.created") != 1 {
		t.Fatal("students.student.created was not emitted once for the enrollment")
	}
	if env.countEvents(t, env.tenantA, "admissions.student.enrolled") != 1 {
		t.Fatal("admissions.student.enrolled was not emitted once")
	}

	res = env.do(t, http.MethodGet, "/api/v1/admissions/applications/"+a.ID, nil, admin, false)
	var enrolled Application
	_ = json.Unmarshal(res.Body.Bytes(), &enrolled)
	if enrolled.Status != "enrolled" || enrolled.StudentID == nil || *enrolled.StudentID != st.ID {
		t.Fatalf("application after enroll = %+v, want enrolled with student %s", enrolled, st.ID)
	}
	res = env.do(t, http.MethodGet, "/api/v1/students/"+st.ID, nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("enrolled student readable = %d, want 200: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+a.ID+"/enroll",
		map[string]any{}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "admissions.application_not_accepted" {
		t.Fatalf("second enroll = %d %s, want 409 admissions.application_not_accepted", res.Code, res.Body.String())
	}
	var studentCount int
	if err := env.svc.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM students WHERE tenant_id = $1`, env.tenantA).Scan(&studentCount); err != nil || studentCount != 1 {
		t.Fatalf("students in tenant A = %d, err %v, want 1 (no duplicate on second enroll)", studentCount, err)
	}
}

func TestApplicationReviewThenDecideRejected(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	a := env.createApplication(t, admin, nil)

	res := env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+a.ID+"/review",
		map[string]any{"notes": "Documents pending"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("review = %d: %s", res.Code, res.Body.String())
	}
	var reviewed Application
	_ = json.Unmarshal(res.Body.Bytes(), &reviewed)
	if reviewed.Status != "under_review" || reviewed.ReviewNotes == nil || *reviewed.ReviewNotes != "Documents pending" {
		t.Fatalf("reviewed application = %+v, want under_review with notes", reviewed)
	}
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+a.ID+"/decide",
		map[string]any{"decision": "rejected", "notes": "Incomplete file"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("decide rejected = %d: %s", res.Code, res.Body.String())
	}
	var decided Application
	_ = json.Unmarshal(res.Body.Bytes(), &decided)
	if decided.Status != "rejected" || decided.DecidedAt == nil || decided.DecidedByUserID == nil {
		t.Fatalf("decided application = %+v, want rejected with actor and time", decided)
	}
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+a.ID+"/enroll",
		map[string]any{}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "admissions.application_not_accepted" {
		t.Fatalf("enroll rejected = %d %s, want 409 admissions.application_not_accepted", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+a.ID+"/decide",
		map[string]any{"decision": "accepted"}, admin, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("decide twice = %d, want 409", res.Code)
	}
}

func TestEnrollExistingStudent(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")

	res := env.do(t, http.MethodPost, "/api/v1/students",
		map[string]any{
			"first_name": "Asha", "last_name": "Singh", "date_of_birth": "2015-04-02",
			"admission_number": "ADM-100", "structure_id": env.structure,
			"academic_year_id": env.year,
		}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create student = %d: %s", res.Code, res.Body.String())
	}
	var existing students.Student
	_ = json.Unmarshal(res.Body.Bytes(), &existing)

	a := env.createApplication(t, admin, nil)
	env.acceptApplication(t, admin, a.ID)
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+a.ID+"/enroll",
		map[string]any{"student_id": existing.ID}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("enroll existing student = %d: %s", res.Code, res.Body.String())
	}
	var linked students.Student
	_ = json.Unmarshal(res.Body.Bytes(), &linked)
	if linked.ID != existing.ID || linked.AdmissionNumber != "ADM-100" {
		t.Fatalf("enrolled student = %+v, want the existing record", linked)
	}
	var studentCount int
	if err := env.svc.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM students WHERE tenant_id = $1`, env.tenantA).Scan(&studentCount); err != nil || studentCount != 1 {
		t.Fatalf("students in tenant A = %d, err %v, want 1 (no new record created)", studentCount, err)
	}
	if env.countEvents(t, env.tenantA, "students.student.created") != 1 {
		t.Fatal("students.student.created count wrong: the direct create emitted one, enroll must not emit another")
	}
	if env.countEvents(t, env.tenantA, "admissions.student.enrolled") != 1 {
		t.Fatal("admissions.student.enrolled was not emitted once")
	}
}

func TestApplicationFromEnquiryAndGuardianLinkOnEnroll(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	e := env.createEnquiry(t, admin)

	res := env.do(t, http.MethodPost, "/api/v1/guardians",
		map[string]any{"first_name": "Ravi", "last_name": "Singh"}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create guardian = %d: %s", res.Code, res.Body.String())
	}
	var g students.Guardian
	_ = json.Unmarshal(res.Body.Bytes(), &g)

	a := env.createApplication(t, admin, map[string]any{
		"applicant_first_name": "Asha", "applicant_last_name": "Singh",
		"date_of_birth": "2015-04-02", "applying_for_structure_id": env.structure,
		"academic_year_id": env.year, "enquiry_id": e.ID, "guardian_ids": []string{g.ID},
	})
	res = env.do(t, http.MethodGet, "/api/v1/admissions/enquiries/"+e.ID, nil, admin, false)
	var converted Enquiry
	_ = json.Unmarshal(res.Body.Bytes(), &converted)
	if converted.Status != "converted" {
		t.Fatalf("enquiry after application = %q, want converted", converted.Status)
	}

	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications",
		map[string]any{
			"applicant_first_name": "No", "applicant_last_name": "Enquiry",
			"date_of_birth": "2015-04-02", "applying_for_structure_id": env.structure,
			"academic_year_id": env.year, "enquiry_id": testUUID(),
		}, admin, true)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "admissions.not_found" {
		t.Fatalf("application from unknown enquiry = %d %s, want 404 admissions.not_found", res.Code, res.Body.String())
	}

	env.acceptApplication(t, admin, a.ID)
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+a.ID+"/enroll",
		map[string]any{}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("enroll = %d: %s", res.Code, res.Body.String())
	}
	var st students.Student
	_ = json.Unmarshal(res.Body.Bytes(), &st)
	res = env.do(t, http.MethodGet, "/api/v1/students/"+st.ID+"/guardians", nil, admin, false)
	var rels students.GuardianRelationshipListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &rels)
	if len(rels.Data) != 1 || rels.Data[0].GuardianID != g.ID {
		t.Fatalf("enrolled student guardians = %+v, want the application guardian linked", rels.Data)
	}
	if env.countEvents(t, env.tenantA, "guardians.relationship.created") != 1 {
		t.Fatal("guardians.relationship.created was not emitted once for the enrollment link")
	}
}

func TestAdmissionsIsolationAndPermissions(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	adminB := env.login(t, "admin-b@example.test")
	teacher := env.login(t, "teacher-a@example.test")
	a := env.createApplication(t, admin, nil)

	res := env.do(t, http.MethodGet, "/api/v1/admissions/applications", nil, adminB, false)
	var bList ApplicationListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &bList)
	if len(bList.Data) != 0 {
		t.Fatalf("tenant-b application list = %d, want 0 (cross-tenant isolation)", len(bList.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/admissions/applications?status=submitted", nil, admin, false)
	var aList ApplicationListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &aList)
	if len(aList.Data) != 1 || aList.Data[0].ID != a.ID {
		t.Fatalf("tenant-a application list = %d, want the 1 created", len(aList.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/admissions/applications", nil, teacher, false)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher listing applications = %d, want 403", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/admissions/applications", nil, nil, false)
	if res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.unauthenticated" {
		t.Fatalf("list without session = %d %s, want 401 identity.unauthenticated", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+a.ID+"/enroll",
		map[string]any{}, teacher, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher enrolling = %d, want 403", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+a.ID+"/decide",
		map[string]any{"decision": "maybe"}, admin, true)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "admissions.validation_failed" {
		t.Fatalf("bad decision = %d %s, want 400 admissions.validation_failed", res.Code, res.Body.String())
	}
}

func TestAdmissionsModuleWithoutDatabaseReturns503(t *testing.T) {
	if os.Getenv("DATABASE_URL") != "" {
		t.Skip("DATABASE_URL is set; the no-database probe cannot run")
	}
	reg := &registry.Registry{}
	reg.Register(Module())
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/admissions/enquiries", nil)
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable || decodeError(t, res) != "admissions.database_unavailable" {
		t.Fatalf("list without DATABASE_URL = %d %s, want 503 admissions.database_unavailable", res.Code, res.Body.String())
	}
}
