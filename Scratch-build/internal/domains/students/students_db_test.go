// Real-database tests for the students + guardians slice.
// Skipped, never faked, when TEST_DATABASE_URL is not set. Every
// test runs against a truncated schema, so tests are independent of
// each other.
package students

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
	// truncates, and outbox rows all live in students_test, and nothing
	// here touches public. The service itself is unchanged:
	// unqualified table names resolve through the pool's
	// search_path.
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		{
			t.Fatalf("connect to test PostgreSQL: %v", err)
		}
	}
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS students_test"); err != nil {
		{
			raw.Close()
			t.Fatalf("create students_test schema: %v", err)
		}
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		{
			sep = "&"
		}
	}
	scopedDSN := dsn + sep + "search_path=students_test"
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
	idSvc     *identity.Service
	handler   http.Handler
	tenantA   string
	tenantB   string
	adminA    *identity.User
	adminB    *identity.User
	parentA   *identity.User
	studentA  *identity.User
	teacherA  *identity.User
	structure string
	year      string
}

func adminRoles(tenant string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "institution_administrator", ScopeType: "tenant", ScopeID: tenant}}
}

func readRoles(tenant string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "parent", ScopeType: "tenant", ScopeID: tenant, Permissions: []string{"students.record.read"}}}
}

func studentReadRoles(tenant string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "student", ScopeType: "tenant", ScopeID: tenant, Permissions: []string{"students.record.read"}}}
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

func seedUser(t *testing.T, svc *identity.Service, email, tenant string, roles []identity.RoleAssignment) (*identity.User, *identity.Membership) {
	t.Helper()
	ctx := context.Background()
	u, err := svc.CreateUser(ctx, email, "test-only-password", "Test User")
	if err != nil {
		t.Fatalf("seed user %s: %v", email, err)
	}
	m, err := svc.CreateMembership(ctx, u.ID, tenant, roles, u.ID)
	if err != nil {
		t.Fatalf("seed membership %s: %v", email, err)
	}
	return u, m
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	db := testDB(t)
	idSvc := identity.NewService(db)
	svc := NewService(db)
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(idSvc))
	reg.Register(ModuleWithService(svc, idSvc))
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	env := &testEnv{svc: svc, idSvc: idSvc, handler: mux,
		tenantA: testUUID(), tenantB: testUUID(),
		structure: testUUID(), year: testUUID()}
	ensureTenant(t, db, env.tenantA)
	ensureTenant(t, db, env.tenantB)
	env.adminA, _ = seedUser(t, idSvc, "admin-a@example.test", env.tenantA, adminRoles(env.tenantA))
	env.adminB, _ = seedUser(t, idSvc, "admin-b@example.test", env.tenantB, adminRoles(env.tenantB))
	env.parentA, _ = seedUser(t, idSvc, "parent-a@example.test", env.tenantA, readRoles(env.tenantA))
	env.studentA, _ = seedUser(t, idSvc, "student-a@example.test", env.tenantA, studentReadRoles(env.tenantA))
	env.teacherA, _ = seedUser(t, idSvc, "teacher-a@example.test", env.tenantA, teacherRoles(env.tenantA))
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

func (env *testEnv) createStudent(t *testing.T, c *client, admissionNumber string) Student {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/students",
		map[string]any{
			"first_name": "Asha", "last_name": "Singh", "date_of_birth": "2015-04-02",
			"admission_number": admissionNumber, "structure_id": env.structure,
			"academic_year_id": env.year,
		}, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create student = %d, want 201: %s", res.Code, res.Body.String())
	}
	var st Student
	if err := json.Unmarshal(res.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode student: %v", err)
	}
	return st
}

func (env *testEnv) createGuardian(t *testing.T, c *client, firstName string) Guardian {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/guardians",
		map[string]any{"first_name": firstName, "last_name": "Singh", "phone": "+91-90000-00000"}, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create guardian = %d, want 201: %s", res.Code, res.Body.String())
	}
	var g Guardian
	if err := json.Unmarshal(res.Body.Bytes(), &g); err != nil {
		t.Fatalf("decode guardian: %v", err)
	}
	return g
}

func TestStudentCreateGetListAndDuplicateAdmission(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	adminB := env.login(t, "admin-b@example.test")

	st := env.createStudent(t, admin, "ADM-001")
	if st.TenantID != env.tenantA || st.EnrollmentStatus != "enrolled" {
		t.Fatalf("created student = %+v, want tenant A and enrolled", st)
	}
	if st.DateOfBirth != "2015-04-02" {
		t.Fatalf("date_of_birth = %q, want 2015-04-02", st.DateOfBirth)
	}
	if env.countEvents(t, env.tenantA, "students.student.created") != 1 {
		t.Fatal("students.student.created was not emitted once")
	}

	res := env.do(t, http.MethodGet, "/api/v1/students/"+st.ID, nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("get student = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/students/"+st.ID, nil, adminB, false)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "students.not_found" {
		t.Fatalf("cross-tenant get = %d %s, want 404 students.not_found", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/students/"+testUUID(), nil, admin, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("unknown student get = %d, want 404", res.Code)
	}

	res = env.do(t, http.MethodGet, "/api/v1/students", nil, adminB, false)
	var bList StudentListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &bList)
	if len(bList.Data) != 0 || bList.Pagination.TotalItems != 0 {
		t.Fatalf("tenant-b list = %d items, want 0 (cross-tenant isolation)", len(bList.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/students?enrollment_status=enrolled", nil, admin, false)
	var aList StudentListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &aList)
	if len(aList.Data) != 1 || aList.Data[0].ID != st.ID {
		t.Fatalf("tenant-a list = %d items, want the 1 created", len(aList.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/students?enrollment_status=bogus", nil, admin, false)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "students.validation_failed" {
		t.Fatalf("bad status filter = %d %s, want 400 students.validation_failed", res.Code, res.Body.String())
	}

	res = env.do(t, http.MethodPost, "/api/v1/students",
		map[string]any{
			"first_name": "Other", "last_name": "Singh", "date_of_birth": "2015-04-02",
			"admission_number": "ADM-001", "structure_id": env.structure,
			"academic_year_id": env.year,
		}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "students.admission_number_in_use" {
		t.Fatalf("duplicate admission number = %d %s, want 409 students.admission_number_in_use", res.Code, res.Body.String())
	}

	res = env.do(t, http.MethodPost, "/api/v1/students",
		map[string]any{
			"last_name": "Singh", "date_of_birth": "2015-04-02",
			"admission_number": "ADM-002", "structure_id": env.structure,
			"academic_year_id": env.year,
		}, admin, true)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "students.validation_failed" {
		t.Fatalf("missing first_name = %d %s, want 400 students.validation_failed", res.Code, res.Body.String())
	}
}

func TestStudentUpdateAllowlist(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.createStudent(t, admin, "ADM-010")

	res := env.do(t, http.MethodPatch, "/api/v1/students/"+st.ID,
		map[string]any{"first_name": "Asha Rani", "roll_number": "12"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("patch student = %d: %s", res.Code, res.Body.String())
	}
	var updated Student
	_ = json.Unmarshal(res.Body.Bytes(), &updated)
	if updated.FirstName != "Asha Rani" || updated.RollNumber == nil || *updated.RollNumber != "12" {
		t.Fatalf("updated student = %+v, want new first name and roll number 12", updated)
	}
	if updated.AdmissionNumber != "ADM-010" {
		t.Fatalf("admission_number changed to %q, want ADM-010", updated.AdmissionNumber)
	}

	res = env.do(t, http.MethodPatch, "/api/v1/students/"+st.ID,
		map[string]any{"admission_number": "ADM-999"}, admin, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("patch admission_number = %d, want 400 (not allowlisted)", res.Code)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/students/"+st.ID,
		map[string]any{"enrollment_status": "withdrawn"}, admin, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("patch enrollment_status = %d, want 400 (not allowlisted)", res.Code)
	}
}

func TestStudentLifecyclePromoteTransferWithdraw(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.createStudent(t, admin, "ADM-020")
	nextStructure := testUUID()
	nextYear := testUUID()

	res := env.do(t, http.MethodPost, "/api/v1/students/"+st.ID+"/promote",
		map[string]any{"to_structure_id": nextStructure, "to_academic_year_id": nextYear, "effective_on": "2026-04-01"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("promote = %d: %s", res.Code, res.Body.String())
	}
	var promoted Student
	_ = json.Unmarshal(res.Body.Bytes(), &promoted)
	if promoted.EnrollmentStatus != "promoted" || promoted.StructureID != nextStructure || promoted.AcademicYearID != nextYear {
		t.Fatalf("promoted student = %+v, want promoted into next structure/year", promoted)
	}
	var changes int
	if err := env.svc.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM student_status_changes WHERE tenant_id = $1 AND student_id = $2 AND change_type = 'promoted'`,
		env.tenantA, st.ID).Scan(&changes); err != nil || changes != 1 {
		t.Fatalf("promotion audit rows = %d, err %v, want 1", changes, err)
	}

	thirdStructure := testUUID()
	res = env.do(t, http.MethodPost, "/api/v1/students/"+st.ID+"/transfer",
		map[string]any{"to_structure_id": thirdStructure, "reason": "Section change", "effective_on": "2026-04-02"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("transfer = %d: %s", res.Code, res.Body.String())
	}
	var transferred Student
	_ = json.Unmarshal(res.Body.Bytes(), &transferred)
	if transferred.EnrollmentStatus != "transferred" || transferred.StructureID != thirdStructure {
		t.Fatalf("transferred student = %+v, want transferred into third structure", transferred)
	}
	if env.countEvents(t, env.tenantA, "students.student.transferred") != 1 {
		t.Fatal("students.student.transferred was not emitted once")
	}

	res = env.do(t, http.MethodPost, "/api/v1/students/"+st.ID+"/withdraw",
		map[string]any{"reason": "Family relocated", "effective_on": "2026-04-03"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("withdraw = %d: %s", res.Code, res.Body.String())
	}
	var withdrawn Student
	_ = json.Unmarshal(res.Body.Bytes(), &withdrawn)
	if withdrawn.EnrollmentStatus != "withdrawn" {
		t.Fatalf("withdrawn student status = %q, want withdrawn", withdrawn.EnrollmentStatus)
	}
	if env.countEvents(t, env.tenantA, "students.student.withdrawn") != 1 {
		t.Fatal("students.student.withdrawn was not emitted once")
	}
	res = env.do(t, http.MethodGet, "/api/v1/students/"+st.ID, nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("withdrawn record still readable = %d, want 200 (records are retained)", res.Code)
	}

	res = env.do(t, http.MethodPost, "/api/v1/students/"+st.ID+"/withdraw",
		map[string]any{"reason": "Again", "effective_on": "2026-04-04"}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "students.student_wrong_state" {
		t.Fatalf("second withdraw = %d %s, want 409 students.student_wrong_state", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/students/"+st.ID+"/promote",
		map[string]any{"to_structure_id": testUUID(), "to_academic_year_id": testUUID(), "effective_on": "2026-04-05"}, admin, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("promote after withdraw = %d, want 409", res.Code)
	}
}

func TestConsentUpsertAndEvents(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.createStudent(t, admin, "ADM-030")
	g := env.createGuardian(t, admin, "Meera")
	other := env.createStudent(t, admin, "ADM-031")

	res := env.do(t, http.MethodGet, "/api/v1/students/"+st.ID+"/consent", nil, admin, false)
	var empty StudentConsentListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &empty)
	if len(empty.Data) != 0 {
		t.Fatalf("consent list before any grant = %d, want 0", len(empty.Data))
	}

	res = env.do(t, http.MethodPatch, "/api/v1/students/"+st.ID+"/consent",
		map[string]any{"consent_type": "photo_use", "granted": true}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("grant consent = %d: %s", res.Code, res.Body.String())
	}
	var c StudentConsent
	_ = json.Unmarshal(res.Body.Bytes(), &c)
	if !c.Granted || c.ConsentType != "photo_use" {
		t.Fatalf("consent = %+v, want photo_use granted", c)
	}
	if env.countEvents(t, env.tenantA, "students.consent.changed") != 1 {
		t.Fatal("students.consent.changed was not emitted once")
	}

	res = env.do(t, http.MethodPatch, "/api/v1/students/"+st.ID+"/consent",
		map[string]any{"consent_type": "photo_use", "granted": false}, admin, true)
	_ = json.Unmarshal(res.Body.Bytes(), &c)
	if c.Granted {
		t.Fatalf("consent after withdraw = %+v, want granted false", c)
	}
	res = env.do(t, http.MethodGet, "/api/v1/students/"+st.ID+"/consent", nil, admin, false)
	var list StudentConsentListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 {
		t.Fatalf("consent list = %d rows, want 1 (upsert, not a second row)", len(list.Data))
	}

	res = env.do(t, http.MethodPatch, "/api/v1/students/"+st.ID+"/consent",
		map[string]any{"consent_type": "field_trip", "granted": true, "guardian_id": g.ID}, admin, true)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "students.validation_failed" {
		t.Fatalf("consent by unlinked guardian = %d %s, want 400 (guardian not linked)", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/guardians/"+g.ID+"/relationships",
		map[string]any{"student_id": st.ID, "relationship_type": "mother"}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("link guardian = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPatch, "/api/v1/students/"+st.ID+"/consent",
		map[string]any{"consent_type": "field_trip", "granted": true, "guardian_id": g.ID}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("consent by linked guardian = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &c)
	if c.GrantedByGuardianID == nil || *c.GrantedByGuardianID != g.ID {
		t.Fatalf("consent granted_by = %+v, want guardian %s", c, g.ID)
	}

	res = env.do(t, http.MethodPatch, "/api/v1/students/"+other.ID+"/consent",
		map[string]any{"consent_type": "bogus", "granted": true}, admin, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("bogus consent_type = %d, want 400", res.Code)
	}
}

func TestGuardiansAndRelationships(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	adminB := env.login(t, "admin-b@example.test")
	st1 := env.createStudent(t, admin, "ADM-040")
	st2 := env.createStudent(t, admin, "ADM-041")
	g := env.createGuardian(t, admin, "Ravi")

	res := env.do(t, http.MethodGet, "/api/v1/guardians/"+g.ID, nil, adminB, false)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "guardians.not_found" {
		t.Fatalf("cross-tenant guardian get = %d %s, want 404 guardians.not_found", res.Code, res.Body.String())
	}

	res = env.do(t, http.MethodPatch, "/api/v1/guardians/"+g.ID,
		map[string]any{"email": "ravi@example.test", "emergency_priority": 1}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("patch guardian = %d: %s", res.Code, res.Body.String())
	}
	var updated Guardian
	_ = json.Unmarshal(res.Body.Bytes(), &updated)
	if updated.Email == nil || *updated.Email != "ravi@example.test" || updated.EmergencyPriority == nil || *updated.EmergencyPriority != 1 {
		t.Fatalf("updated guardian = %+v, want email and priority 1", updated)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/guardians/"+g.ID,
		map[string]any{"emergency_priority": 9}, admin, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("priority 9 = %d, want 400", res.Code)
	}

	// One parent linked to two children.
	for _, st := range []Student{st1, st2} {
		res = env.do(t, http.MethodPost, "/api/v1/guardians/"+g.ID+"/relationships",
			map[string]any{"student_id": st.ID, "relationship_type": "father"}, admin, true)
		if res.Code != http.StatusCreated {
			t.Fatalf("link guardian to %s = %d: %s", st.ID, res.Code, res.Body.String())
		}
	}
	if env.countEvents(t, env.tenantA, "guardians.relationship.created") != 2 {
		t.Fatal("guardians.relationship.created was not emitted twice")
	}
	res = env.do(t, http.MethodPost, "/api/v1/guardians/"+g.ID+"/relationships",
		map[string]any{"student_id": st1.ID, "relationship_type": "father"}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "guardians.relationship_exists" {
		t.Fatalf("duplicate relationship = %d %s, want 409 guardians.relationship_exists", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/students/"+st1.ID+"/guardians", nil, admin, false)
	var rels GuardianRelationshipListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &rels)
	if len(rels.Data) != 1 || rels.Data[0].GuardianID != g.ID || rels.Data[0].Verified {
		t.Fatalf("student guardians = %+v, want the 1 unverified link", rels.Data)
	}

	res = env.do(t, http.MethodPost, "/api/v1/guardians/relationships/"+rels.Data[0].ID+"/verify",
		map[string]any{"verified": true}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("verify relationship = %d: %s", res.Code, res.Body.String())
	}
	var rel GuardianRelationship
	_ = json.Unmarshal(res.Body.Bytes(), &rel)
	if !rel.Verified || rel.VerifiedAt == nil || rel.VerifiedByUserID == nil {
		t.Fatalf("verified relationship = %+v, want verified with actor and time", rel)
	}
	if env.countEvents(t, env.tenantA, "guardians.relationship.verified") != 1 {
		t.Fatal("guardians.relationship.verified was not emitted once")
	}
	res = env.do(t, http.MethodPost, "/api/v1/guardians/relationships/"+rels.Data[0].ID+"/verify",
		map[string]any{"verified": true}, adminB, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant verify = %d, want 404", res.Code)
	}

	res = env.do(t, http.MethodPost, "/api/v1/guardians/"+g.ID+"/relationships",
		map[string]any{"student_id": testUUID(), "relationship_type": "father"}, admin, true)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "students.not_found" {
		t.Fatalf("link to unknown student = %d %s, want 404 students.not_found", res.Code, res.Body.String())
	}
}

// TestStudentGuardiansEmbedGuardianNames proves the student-guardians
// list embeds the guardian's name and contact in the same response,
// so the student-detail page renders them without a per-guardian
// fetch. One request, additive fields only.
func TestStudentGuardiansEmbedGuardianNames(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.createStudent(t, admin, "ADM-060")
	res := env.do(t, http.MethodPost, "/api/v1/guardians",
		map[string]any{"first_name": "Meera", "last_name": "Nair",
			"email": "meera@example.test", "phone": "+91-90000-00060"}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create guardian = %d, want 201: %s", res.Code, res.Body.String())
	}
	var g Guardian
	_ = json.Unmarshal(res.Body.Bytes(), &g)
	res = env.do(t, http.MethodPost, "/api/v1/guardians/"+g.ID+"/relationships",
		map[string]any{"student_id": st.ID, "relationship_type": "mother"}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("link guardian = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/students/"+st.ID+"/guardians", nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("student guardians = %d, want 200: %s", res.Code, res.Body.String())
	}
	var rels GuardianRelationshipListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &rels)
	if len(rels.Data) != 1 {
		t.Fatalf("student guardians = %+v, want the 1 link", rels.Data)
	}
	rel := rels.Data[0]
	if rel.GuardianID != g.ID || rel.StudentID != st.ID ||
		rel.RelationshipType != "mother" || rel.Verified {
		t.Fatalf("student guardians = %+v, want the original link fields intact", rel)
	}
	if rel.FirstName != "Meera" || rel.LastName != "Nair" {
		t.Fatalf("student guardians = %+v, want embedded first_name Meera and last_name Nair", rel)
	}
	if rel.Email == nil || *rel.Email != "meera@example.test" {
		t.Fatalf("student guardians = %+v, want embedded email meera@example.test", rel)
	}
	if rel.Phone == nil || *rel.Phone != "+91-90000-00060" {
		t.Fatalf("student guardians = %+v, want embedded phone +91-90000-00060", rel)
	}
}

func TestParentAndStudentOwnershipNarrowing(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	studentUser := env.login(t, "student-a@example.test")
	child1 := env.createStudent(t, admin, "ADM-050")
	child2 := env.createStudent(t, admin, "ADM-051")
	res := env.do(t, http.MethodPost, "/api/v1/students",
		map[string]any{
			"first_name": "Asha", "last_name": "Singh", "date_of_birth": "2015-04-02",
			"admission_number": "ADM-052", "structure_id": env.structure,
			"academic_year_id": env.year, "user_id": env.studentA.ID,
		}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create own student = %d: %s", res.Code, res.Body.String())
	}
	var own Student
	_ = json.Unmarshal(res.Body.Bytes(), &own)

	// The parent user is linked as a guardian of child1 only, and
	// the student user is linked to the own record only. Do the
	// linking through the service with the admin auth so the test
	// sets up real rows, not fixtures.
	ctx := context.Background()
	adminAuth, err := env.idSvc.LoadSession(ctx, admin.session.Value)
	if err != nil {
		t.Fatalf("load admin session: %v", err)
	}
	g, err := env.svc.CreateGuardian(ctx, adminAuth, GuardianCreateRequest{
		FirstName: "Parent", LastName: "A", UserID: &env.parentA.ID,
	})
	if err != nil {
		t.Fatalf("seed parent guardian: %v", err)
	}
	if _, err := env.svc.CreateRelationship(ctx, adminAuth, g.ID,
		GuardianRelationshipCreateRequest{StudentID: child1.ID, RelationshipType: "mother"}, "test"); err != nil {
		t.Fatalf("seed parent link: %v", err)
	}

	res = env.do(t, http.MethodGet, "/api/v1/students/"+child1.ID, nil, parent, false)
	if res.Code != http.StatusOK {
		t.Fatalf("parent reading linked child = %d, want 200: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/students/"+child2.ID, nil, parent, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("parent reading unlinked child = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/students", nil, parent, false)
	var list StudentListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 || list.Data[0].ID != child1.ID {
		t.Fatalf("parent list = %d items, want only the linked child", len(list.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/guardians", nil, parent, false)
	var gList GuardianListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &gList)
	if len(gList.Data) != 1 || gList.Data[0].ID != g.ID {
		t.Fatalf("parent guardian list = %d items, want only their own profile", len(gList.Data))
	}

	res = env.do(t, http.MethodGet, "/api/v1/students/"+own.ID, nil, studentUser, false)
	if res.Code != http.StatusOK {
		t.Fatalf("student reading own record = %d, want 200: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/students/"+child1.ID, nil, studentUser, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("student reading another record = %d, want 404", res.Code)
	}
}

func TestStudentPermissionsAndAuth(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	teacher := env.login(t, "teacher-a@example.test")
	st := env.createStudent(t, admin, "ADM-060")

	res := env.do(t, http.MethodGet, "/api/v1/students", nil, nil, false)
	if res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.unauthenticated" {
		t.Fatalf("list without session = %d %s, want 401 identity.unauthenticated", res.Code, res.Body.String())
	}
	// A teacher whose assignment carries only the messaging
	// permission has no students.record.read: listing must be 403.
	// The preset teacher role itself holds students.record.read
	// (PRODUCT_SCOPE section 4.3), so the bare preset login no
	// longer proves the denial; it must now be able to list.
	seedUser(t, env.idSvc, "noperm-a@example.test", env.tenantA,
		[]identity.RoleAssignment{{Role: "teacher", ScopeType: "class", ScopeID: "class-1", Permissions: []string{"communication.message.send"}}})
	noPerm := env.login(t, "noperm-a@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/students", nil, noPerm, false)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher without students.record.read listing = %d, want 403", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/students", nil, teacher, false)
	if res.Code != http.StatusOK {
		t.Fatalf("preset teacher listing = %d, want 200 (PRODUCT_SCOPE 4.3 grants students.record.read)", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/students",
		map[string]any{
			"first_name": "No", "last_name": "Perm", "date_of_birth": "2015-01-01",
			"admission_number": "ADM-061", "structure_id": env.structure,
			"academic_year_id": env.year,
		}, teacher, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher creating student = %d, want 403", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/students",
		map[string]any{
			"first_name": "No", "last_name": "CSRF", "date_of_birth": "2015-01-01",
			"admission_number": "ADM-062", "structure_id": env.structure,
			"academic_year_id": env.year,
		}, admin, false)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.csrf_invalid" {
		t.Fatalf("create without CSRF = %d %s, want 403 identity.csrf_invalid", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/students/"+st.ID+"/withdraw",
		map[string]any{"reason": "x", "effective_on": "2026-04-01"}, teacher, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher withdrawing = %d, want 403", res.Code)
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
	req := httptest.NewRequest(http.MethodGet, "/api/v1/students", nil)
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable || decodeError(t, res) != "students.database_unavailable" {
		t.Fatalf("list without DATABASE_URL = %d %s, want 503 students.database_unavailable", res.Code, res.Body.String())
	}
}

// TestUnlinkedParentSeesNothing proves the own-scope fallback:
// a parent with no guardian profile and no linked child sees
// nothing, never the whole tenant. Before the fix,
// visibleStudentIDs returned "not narrowed" when the link set
// was empty, so an unlinked parent listed every student.
func TestUnlinkedParentSeesNothing(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	child1 := env.createStudent(t, admin, "ADM-070")
	child2 := env.createStudent(t, admin, "ADM-071")

	res := env.do(t, http.MethodGet, "/api/v1/students", nil, parent, false)
	var list StudentListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 0 {
		t.Fatalf("unlinked parent list = %d items, want 0", len(list.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/students/"+child1.ID, nil, parent, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("unlinked parent reading a child = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/students/"+child2.ID, nil, parent, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("unlinked parent reading another child = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/guardians", nil, parent, false)
	var gList GuardianListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &gList)
	if len(gList.Data) != 0 {
		t.Fatalf("unlinked parent guardian list = %d items, want 0", len(gList.Data))
	}
}
