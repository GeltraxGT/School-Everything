// Real-database tests for the attendance slice. Skipped, never
// faked, when TEST_DATABASE_URL is not set. Every test runs against
// a truncated schema, so tests are independent of each other.
package attendance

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
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/timetable"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

func newUUID() string {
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
	// truncates, and outbox rows all live in attendance_test, and nothing
	// here touches public. The service itself is unchanged:
	// unqualified table names resolve through the pool's
	// search_path.
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		{
			t.Fatalf("connect to test PostgreSQL: %v", err)
		}
	}
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS attendance_test"); err != nil {
		{
			raw.Close()
			t.Fatalf("create attendance_test schema: %v", err)
		}
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		{
			sep = "&"
		}
	}
	scopedDSN := dsn + sep + "search_path=attendance_test"
	db, err := database.NewFromDSN(ctx, scopedDSN)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	t.Cleanup(db.Close)
	mig, err := database.NewMigrator(db, os.DirFS("../../.."), "migrations")
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	// Packages run in parallel against one shared test database,
	// so two migrators can race on CREATE TABLE. Retry briefly;
	// a retry after the other migrator finishes is a no-op.
	var migErr error
	for i := 0; i < 10; i++ {
		if _, migErr = mig.Migrate(ctx); migErr == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if migErr != nil {
		t.Fatalf("Migrate: %v", migErr)
	}
	return db
}

type testEnv struct {
	identitySvc   *identity.Service
	timetableSvc  *timetable.Service
	svc           *Service
	handler       http.Handler
	db            *database.DB
	tenantA       string
	tenantB       string
	adminA        *identity.User
	teacherA      *identity.User
	teacherB      *identity.User
	adminB        *identity.User
	adminAEmail   string
	teacherAEmail string
	teacherBEmail string
	adminBEmail   string
}

// attendancePermissions are the explicit permissions a marking
// teacher holds in tests. The identity role presets do not yet
// grant attendance.mark, attendance.correct, or
// students.record.read (a gap to fix in the identity presets),
// so tests grant them explicitly on the assignment.
func attendancePermissions() []string {
	return []string{"attendance.mark", "attendance.correct", "students.record.read", "academics.timetable.manage"}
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
	identitySvc := identity.NewService(db)
	timetableSvc := timetable.NewService(db.Pool())
	svc := NewService(db.Pool()).WithSlotReader(timetableSvc)
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(identitySvc))
	reg.Register(timetable.ModuleWithService(timetableSvc, identitySvc))
	reg.Register(ModuleWithService(svc, identitySvc))
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	env := &testEnv{identitySvc: identitySvc, timetableSvc: timetableSvc, svc: svc, handler: mux, db: db, tenantA: newUUID(), tenantB: newUUID()}
	ensureTenant(t, db, env.tenantA)
	ensureTenant(t, db, env.tenantB)
	// Unique emails per env: packages share one test database and
	// run in parallel, so literal seed emails would collide across
	// packages and across runs. Tenants are already unique UUIDs.
	suffix := ids.New()[:8]
	env.adminAEmail = "admin-a-at-" + suffix + "@example.test"
	env.teacherAEmail = "teacher-a-at-" + suffix + "@example.test"
	env.teacherBEmail = "teacher-b-at-" + suffix + "@example.test"
	env.adminBEmail = "admin-b-at-" + suffix + "@example.test"
	adminRoles := []identity.RoleAssignment{{Role: "institution_administrator", ScopeType: "tenant", ScopeID: env.tenantA}}
	adminRolesB := []identity.RoleAssignment{{Role: "institution_administrator", ScopeType: "tenant", ScopeID: env.tenantB}}
	teacherRoles := []identity.RoleAssignment{{Role: "teacher", ScopeType: "class", ScopeID: "class-1", Permissions: attendancePermissions()}}
	teacherRolesB := []identity.RoleAssignment{{Role: "teacher", ScopeType: "class", ScopeID: "class-1", Permissions: attendancePermissions()}}
	env.adminA = seedUser(t, identitySvc, env.adminAEmail, env.tenantA, adminRoles)
	env.teacherA = seedUser(t, identitySvc, env.teacherAEmail, env.tenantA, teacherRoles)
	env.teacherB = seedUser(t, identitySvc, env.teacherBEmail, env.tenantB, teacherRolesB)
	env.adminB = seedUser(t, identitySvc, env.adminBEmail, env.tenantB, adminRolesB)
	return env
}

// accountant logs in a tenant A user whose role has no attendance.mark.
func (env *testEnv) accountant(t *testing.T) *client {
	t.Helper()
	email := "accountant-at-" + ids.New()[:8] + "@example.test"
	seedUser(t, env.identitySvc, email, env.tenantA, []identity.RoleAssignment{{Role: "accountant", ScopeType: "tenant", ScopeID: env.tenantA}})
	return env.login(t, email)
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

func (env *testEnv) createSlot(t *testing.T, c *client, structure, staff string, day int, starts, ends string) timetable.TimetableSlot {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/timetable/slots",
		map[string]any{"structure_id": structure, "subject_id": newUUID(), "staff_user_id": staff,
			"day_of_week": day, "starts_at": starts, "ends_at": ends, "room": "Room 1",
			"academic_year_id": newUUID()}, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create slot = %d, want 201: %s", res.Code, res.Body.String())
	}
	var slot timetable.TimetableSlot
	if err := json.Unmarshal(res.Body.Bytes(), &slot); err != nil {
		t.Fatalf("decode slot: %v", err)
	}
	return slot
}

func (env *testEnv) createSession(t *testing.T, c *client, structure, date, starts string, slotID *string) AttendanceSession {
	t.Helper()
	body := map[string]any{"structure_id": structure, "date": date, "starts_at": starts}
	if slotID != nil {
		body["timetable_slot_id"] = *slotID
	}
	res := env.do(t, http.MethodPost, "/api/v1/attendance/sessions", body, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create session = %d, want 201: %s", res.Code, res.Body.String())
	}
	var sess AttendanceSession
	if err := json.Unmarshal(res.Body.Bytes(), &sess); err != nil {
		t.Fatalf("decode session: %v", err)
	}
	return sess
}

func (env *testEnv) mark(t *testing.T, c *client, sessionID string, records []map[string]any) AttendanceRecordListResponse {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/attendance/sessions/"+sessionID+"/mark",
		map[string]any{"records": records}, c, true)
	if res.Code != http.StatusOK {
		t.Fatalf("mark session = %d, want 200: %s", res.Code, res.Body.String())
	}
	var out AttendanceRecordListResponse
	if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode records: %v", err)
	}
	return out
}

func outboxCount(t *testing.T, env *testEnv, tenant, eventType string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = $2`,
		tenant, eventType).Scan(&n); err != nil {
		t.Fatalf("count outbox %s: %v", eventType, err)
	}
	return n
}

func TestSessionCreateMarkAndSummary(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, env.teacherAEmail)
	structure := newUUID()
	slot := env.createSlot(t, teacher, structure, env.teacherA.ID, 1, "09:00", "10:00")
	sess := env.createSession(t, teacher, structure, "2026-12-07", "09:00", &slot.ID)
	if sess.Status != "scheduled" || sess.TimetableSlotID == nil || *sess.TimetableSlotID != slot.ID {
		t.Fatalf("session = %+v, want scheduled and tied to the slot", sess)
	}
	// A second session for the same slot and date is refused.
	res := env.do(t, http.MethodPost, "/api/v1/attendance/sessions",
		map[string]any{"structure_id": structure, "date": "2026-12-07", "starts_at": "09:00", "timetable_slot_id": slot.ID}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("duplicate session = %d, want 400", res.Code)
	}
	// An unknown slot reference is refused.
	res = env.do(t, http.MethodPost, "/api/v1/attendance/sessions",
		map[string]any{"structure_id": structure, "date": "2026-12-08", "starts_at": "09:00", "timetable_slot_id": newUUID()}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("unknown slot session = %d, want 400", res.Code)
	}

	student1, student2, student3 := newUUID(), newUUID(), newUUID()
	out := env.mark(t, teacher, sess.ID, []map[string]any{
		{"student_id": student1, "status": "present"},
		{"student_id": student2, "status": "absent", "note": "sick"},
		{"student_id": student3, "status": "late"},
	})
	if len(out.Data) != 3 || out.Pagination.TotalItems != 3 {
		t.Fatalf("marked records = %+v, want 3", out)
	}
	if outboxCount(t, env, env.tenantA, "attendance.marked") != 1 {
		t.Fatal("attendance.marked was not written to the outbox")
	}
	res = env.do(t, http.MethodGet, "/api/v1/attendance/sessions/"+sess.ID, nil, teacher, false)
	var got AttendanceSession
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if got.Status != "open" {
		t.Fatalf("session status after marking = %q, want open", got.Status)
	}
	res = env.do(t, http.MethodGet,
		"/api/v1/attendance/summary?student_id="+student2+"&from=2026-12-01&to=2026-12-31", nil, teacher, false)
	if res.Code != http.StatusOK {
		t.Fatalf("summary = %d: %s", res.Code, res.Body.String())
	}
	var summary AttendanceSummary
	if err := json.Unmarshal(res.Body.Bytes(), &summary); err != nil {
		t.Fatalf("decode summary: %v", err)
	}
	if summary.TotalSessions != 1 || summary.Absent != 1 || summary.Present != 0 {
		t.Fatalf("summary = %+v, want total 1, absent 1", summary)
	}
	if summary.AttendancePercentage == nil || *summary.AttendancePercentage != 0 {
		t.Fatalf("summary percentage = %v, want 0", summary.AttendancePercentage)
	}
	res = env.do(t, http.MethodGet,
		"/api/v1/attendance/summary?student_id="+student1+"&from=2026-12-01&to=2026-12-31", nil, teacher, false)
	_ = json.Unmarshal(res.Body.Bytes(), &summary)
	if summary.TotalSessions != 1 || summary.Present != 1 || summary.AttendancePercentage == nil || *summary.AttendancePercentage != 100 {
		t.Fatalf("summary = %+v, want total 1, present 1, 100%%", summary)
	}
	// Resubmitting replaces the session marks.
	out = env.mark(t, teacher, sess.ID, []map[string]any{
		{"student_id": student1, "status": "present"},
	})
	if len(out.Data) != 1 {
		t.Fatalf("re-marked records = %d, want 1 (replacement)", len(out.Data))
	}
	res = env.do(t, http.MethodGet,
		"/api/v1/attendance/summary?student_id="+student2+"&from=2026-12-01&to=2026-12-31", nil, teacher, false)
	_ = json.Unmarshal(res.Body.Bytes(), &summary)
	if summary.TotalSessions != 0 || summary.AttendancePercentage != nil {
		t.Fatalf("summary after replacement = %+v, want total 0 and null percentage", summary)
	}
}

func TestMarkClosedSessionRequiresCorrection(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, env.teacherAEmail)
	structure := newUUID()
	sess := env.createSession(t, teacher, structure, "2026-12-07", "09:00", nil)
	if _, err := env.db.Pool().Exec(context.Background(),
		`UPDATE attendance_sessions SET status = 'closed' WHERE id = $1`, sess.ID); err != nil {
		t.Fatalf("close session in test setup: %v", err)
	}
	res := env.do(t, http.MethodPost, "/api/v1/attendance/sessions/"+sess.ID+"/mark",
		map[string]any{"records": []map[string]any{{"student_id": newUUID(), "status": "present"}}}, teacher, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "attendance.session_closed" {
		t.Fatalf("mark closed session = %d %s, want 409 attendance.session_closed", res.Code, res.Body.String())
	}
}

func TestCloseSession(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, env.teacherAEmail)
	accountant := env.accountant(t)
	teacherB := env.login(t, env.teacherBEmail)
	structure := newUUID()
	student := newUUID()

	close := func(c *client, sessionID string, csrf bool) *httptest.ResponseRecorder {
		return env.do(t, http.MethodPost, "/api/v1/attendance/sessions/"+sessionID+"/close", nil, c, csrf)
	}
	// Scheduled -> closed.
	sess := env.createSession(t, teacher, structure, "2026-12-07", "09:00", nil)
	res := close(teacher, sess.ID, true)
	if res.Code != http.StatusOK {
		t.Fatalf("close scheduled session = %d: %s", res.Code, res.Body.String())
	}
	var closed AttendanceSession
	if err := json.Unmarshal(res.Body.Bytes(), &closed); err != nil {
		t.Fatalf("decode closed session: %v", err)
	}
	if closed.ID != sess.ID || closed.Status != "closed" {
		t.Fatalf("closed session = %+v, want the session closed", closed)
	}
	// Closing twice is a conflict.
	res = close(teacher, sess.ID, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "attendance.session_closed" {
		t.Fatalf("close twice = %d %s, want 409 attendance.session_closed", res.Code, res.Body.String())
	}
	// Marking a session closed through the endpoint still needs
	// a correction.
	res = env.do(t, http.MethodPost, "/api/v1/attendance/sessions/"+sess.ID+"/mark",
		map[string]any{"records": []map[string]any{{"student_id": student, "status": "present"}}}, teacher, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "attendance.session_closed" {
		t.Fatalf("mark after close = %d %s, want 409 attendance.session_closed", res.Code, res.Body.String())
	}
	// Open -> closed.
	sess2 := env.createSession(t, teacher, structure, "2026-12-08", "09:00", nil)
	env.mark(t, teacher, sess2.ID, []map[string]any{{"student_id": student, "status": "present"}})
	res = close(teacher, sess2.ID, true)
	if res.Code != http.StatusOK {
		t.Fatalf("close open session = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &closed)
	if closed.Status != "closed" {
		t.Fatalf("closed open session status = %q, want closed", closed.Status)
	}
	// No attendance.mark means no close.
	sess3 := env.createSession(t, teacher, structure, "2026-12-09", "09:00", nil)
	res = close(accountant, sess3.ID, true)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" {
		t.Fatalf("accountant close = %d %s, want 403 identity.forbidden", res.Code, res.Body.String())
	}
	// Cross-tenant close is 404, and the session is untouched.
	res = close(teacherB, sess3.ID, true)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "attendance.not_found" {
		t.Fatalf("cross-tenant close = %d %s, want 404 attendance.not_found", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/attendance/sessions/"+sess3.ID, nil, teacher, false)
	_ = json.Unmarshal(res.Body.Bytes(), &closed)
	if closed.Status != "scheduled" {
		t.Fatalf("session after cross-tenant close = %q, want scheduled", closed.Status)
	}
	// An unknown session is 404.
	res = close(teacher, newUUID(), true)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "attendance.not_found" {
		t.Fatalf("close unknown session = %d %s, want 404 attendance.not_found", res.Code, res.Body.String())
	}
	// Closing without CSRF is refused.
	res = close(teacher, sess3.ID, false)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.csrf_invalid" {
		t.Fatalf("close without CSRF = %d %s, want 403 identity.csrf_invalid", res.Code, res.Body.String())
	}
}

func TestCorrectionsApprovalTrail(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, env.teacherAEmail)
	structure := newUUID()
	sess := env.createSession(t, teacher, structure, "2026-12-07", "09:00", nil)
	student := newUUID()
	env.mark(t, teacher, sess.ID, []map[string]any{{"student_id": student, "status": "absent", "note": "sick"}})

	res := env.do(t, http.MethodPost, "/api/v1/attendance/corrections",
		map[string]any{"session_id": sess.ID, "student_id": student,
			"requested_status": "present", "reason": "was present, register error"}, teacher, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create correction = %d: %s", res.Code, res.Body.String())
	}
	var corr AttendanceCorrection
	if err := json.Unmarshal(res.Body.Bytes(), &corr); err != nil {
		t.Fatalf("decode correction: %v", err)
	}
	if corr.Status != "requested" || corr.RequestedByUserID != env.teacherA.ID {
		t.Fatalf("correction = %+v, want requested by teacher A", corr)
	}
	// The correction alone changes nothing: the record is still absent.
	res = env.do(t, http.MethodGet, "/api/v1/attendance/sessions/"+sess.ID+"/records", nil, teacher, false)
	var records AttendanceRecordListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &records)
	if len(records.Data) != 1 || records.Data[0].Status != "absent" {
		t.Fatalf("records before approval = %+v, want the record still absent", records.Data)
	}
	// A second requested correction for the same student and
	// session is refused while one is open.
	res = env.do(t, http.MethodPost, "/api/v1/attendance/corrections",
		map[string]any{"session_id": sess.ID, "student_id": student,
			"requested_status": "late", "reason": "second request"}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("duplicate pending correction = %d, want 400", res.Code)
	}
	// Approval applies the requested status and stores the trail.
	res = env.do(t, http.MethodPost, "/api/v1/attendance/corrections/"+corr.ID+"/approve",
		map[string]any{"decision": "approved"}, teacher, true)
	if res.Code != http.StatusOK {
		t.Fatalf("approve correction = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &corr)
	if corr.Status != "approved" || corr.DecidedByUserID == nil || *corr.DecidedByUserID != env.teacherA.ID {
		t.Fatalf("approved correction = %+v, want approved by teacher A", corr)
	}
	res = env.do(t, http.MethodGet, "/api/v1/attendance/sessions/"+sess.ID+"/records", nil, teacher, false)
	_ = json.Unmarshal(res.Body.Bytes(), &records)
	if len(records.Data) != 1 || records.Data[0].Status != "present" {
		t.Fatalf("records after approval = %+v, want present", records.Data)
	}
	if outboxCount(t, env, env.tenantA, "attendance.corrected") != 1 {
		t.Fatal("attendance.corrected was not written to the outbox")
	}
	// A decided correction cannot be decided again.
	res = env.do(t, http.MethodPost, "/api/v1/attendance/corrections/"+corr.ID+"/approve",
		map[string]any{"decision": "approved"}, teacher, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "attendance.correction_wrong_state" {
		t.Fatalf("approve twice = %d %s, want 409 attendance.correction_wrong_state", res.Code, res.Body.String())
	}
	// Rejection changes no record.
	student2 := newUUID()
	env.mark(t, teacher, sess.ID, []map[string]any{
		{"student_id": student, "status": "present"},
		{"student_id": student2, "status": "absent"},
	})
	res = env.do(t, http.MethodPost, "/api/v1/attendance/corrections",
		map[string]any{"session_id": sess.ID, "student_id": student2,
			"requested_status": "excused", "reason": "medical certificate"}, teacher, true)
	var corr2 AttendanceCorrection
	_ = json.Unmarshal(res.Body.Bytes(), &corr2)
	res = env.do(t, http.MethodPost, "/api/v1/attendance/corrections/"+corr2.ID+"/approve",
		map[string]any{"decision": "rejected"}, teacher, true)
	if res.Code != http.StatusOK {
		t.Fatalf("reject correction = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &corr2)
	if corr2.Status != "rejected" {
		t.Fatalf("rejected correction status = %q, want rejected", corr2.Status)
	}
	res = env.do(t, http.MethodGet, "/api/v1/attendance/sessions/"+sess.ID+"/records", nil, teacher, false)
	_ = json.Unmarshal(res.Body.Bytes(), &records)
	for _, r := range records.Data {
		if r.StudentID == student2 && r.Status != "absent" {
			t.Fatalf("record after rejection = %q, want absent", r.Status)
		}
	}
	if outboxCount(t, env, env.tenantA, "attendance.corrected") != 1 {
		t.Fatal("a rejected correction emitted attendance.corrected")
	}
}

func TestEscalationOnThirdConsecutiveAbsence(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, env.teacherAEmail)
	structure := newUUID()
	student := newUUID()
	dates := []string{"2026-12-07", "2026-12-08", "2026-12-09", "2026-12-10"}
	for i, date := range dates {
		sess := env.createSession(t, teacher, structure, date, "09:00", nil)
		env.mark(t, teacher, sess.ID, []map[string]any{{"student_id": student, "status": "absent"}})
		want := 0
		if i >= 2 {
			want = 1
		}
		if got := outboxCount(t, env, env.tenantA, "attendance.absence.escalated"); got != want {
			t.Fatalf("escalations after %d absences = %d, want %d", i+1, got, want)
		}
	}
	var reason string
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT payload->>'reason' FROM outbox_events
		 WHERE tenant_id = $1 AND event_type = 'attendance.absence.escalated'`,
		env.tenantA).Scan(&reason); err != nil {
		t.Fatalf("read escalation payload: %v", err)
	}
	if reason != "consecutive_absences" {
		t.Fatalf("escalation reason = %q, want consecutive_absences", reason)
	}
}

func TestAttendanceCrossTenantIsolation(t *testing.T) {
	env := newTestEnv(t)
	teacherA := env.login(t, env.teacherAEmail)
	teacherB := env.login(t, env.teacherBEmail)
	structure := newUUID()
	sess := env.createSession(t, teacherA, structure, "2026-12-07", "09:00", nil)
	student := newUUID()
	env.mark(t, teacherA, sess.ID, []map[string]any{{"student_id": student, "status": "present"}})

	res := env.do(t, http.MethodGet, "/api/v1/attendance/sessions/"+sess.ID, nil, teacherB, false)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "attendance.not_found" {
		t.Fatalf("cross-tenant get session = %d %s, want 404 attendance.not_found", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/attendance/sessions/"+sess.ID+"/mark",
		map[string]any{"records": []map[string]any{{"student_id": student, "status": "absent"}}}, teacherB, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant mark = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/attendance/sessions/"+sess.ID+"/records", nil, teacherB, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant records = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/attendance/sessions", nil, teacherB, false)
	var list AttendanceSessionListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 0 || list.Pagination.TotalItems != 0 {
		t.Fatalf("tenant B session list = %+v, want empty", list)
	}
	res = env.do(t, http.MethodGet,
		"/api/v1/attendance/summary?student_id="+student+"&from=2026-12-01&to=2026-12-31", nil, teacherB, false)
	if res.Code != http.StatusOK {
		t.Fatalf("cross-tenant summary = %d: %s", res.Code, res.Body.String())
	}
	var summary AttendanceSummary
	_ = json.Unmarshal(res.Body.Bytes(), &summary)
	if summary.TotalSessions != 0 {
		t.Fatalf("cross-tenant summary total = %d, want 0", summary.TotalSessions)
	}
	res = env.do(t, http.MethodGet, "/api/v1/attendance/corrections", nil, teacherB, false)
	var corrList AttendanceCorrectionListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &corrList)
	if len(corrList.Data) != 0 {
		t.Fatalf("tenant B corrections = %d, want 0", len(corrList.Data))
	}
	// Tenant A's records survived the cross-tenant attempts.
	res = env.do(t, http.MethodGet, "/api/v1/attendance/sessions/"+sess.ID+"/records", nil, teacherA, false)
	var records AttendanceRecordListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &records)
	if len(records.Data) != 1 || records.Data[0].Status != "present" {
		t.Fatalf("tenant A records after cross-tenant attempts = %+v, want the present record", records.Data)
	}
}

func TestAttendanceAuth(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, env.teacherAEmail)
	admin := env.login(t, env.adminAEmail)
	res := env.do(t, http.MethodGet, "/api/v1/attendance/sessions", nil, nil, false)
	if res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.unauthenticated" {
		t.Fatalf("sessions without session = %d %s, want 401 identity.unauthenticated", res.Code, res.Body.String())
	}
	// The administrator may list sessions; a role without
	// attendance.mark may not.
	res = env.do(t, http.MethodGet, "/api/v1/attendance/sessions", nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("admin listing sessions = %d %s, want 200", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/attendance/sessions", nil, env.accountant(t), false)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" {
		t.Fatalf("accountant listing sessions = %d %s, want 403 identity.forbidden", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/attendance/sessions",
		map[string]any{"structure_id": newUUID(), "date": "2026-12-07", "starts_at": "09:00"}, teacher, false)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.csrf_invalid" {
		t.Fatalf("create session without CSRF = %d %s, want 403 identity.csrf_invalid", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/attendance/summary", nil, teacher, false)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "attendance.validation_failed" {
		t.Fatalf("summary without student_id = %d %s, want 400 attendance.validation_failed", res.Code, res.Body.String())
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
	req := httptest.NewRequest(http.MethodGet, "/api/v1/attendance/sessions", nil)
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable || decodeError(t, res) != "attendance.database_unavailable" {
		t.Fatalf("list sessions without DATABASE_URL = %d %s, want 503 attendance.database_unavailable", res.Code, res.Body.String())
	}
}

func TestValidationHelpers(t *testing.T) {
	if !validHHMM("09:30") || validHHMM("9:30") || validHHMM("24:00") {
		t.Error("validHHMM accepts or rejects the wrong shapes")
	}
	if !validAttendanceStatus("present") || validAttendanceStatus("here") {
		t.Error("validAttendanceStatus accepts or rejects the wrong values")
	}
	if _, ok := parseDate("2026-13-01"); ok {
		t.Error("parseDate accepts an invalid month")
	}
}

// TestParentAttendanceSummaryNarrowing proves the attendance
// summary is own-scoped: a parent reads only a linked child's
// summary, another family's child is 404, an unlinked parent
// sees nothing, and a teacher still reads any summary.
func TestParentAttendanceSummaryNarrowing(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, env.teacherAEmail)
	admin := env.login(t, env.adminAEmail)
	structure := newUUID()
	year := newUUID()
	ctx := context.Background()

	// Two real student rows, so the guardian link has a target.
	seedStudent := func(admission string) string {
		var id string
		if err := env.db.Pool().QueryRow(ctx,
			`INSERT INTO students (tenant_id, admission_number, first_name, last_name,
				date_of_birth, structure_id, academic_year_id)
			 VALUES ($1, $2, 'First', 'Last', '2010-05-01', $3, $4) RETURNING id::text`,
			env.tenantA, admission, structure, year).Scan(&id); err != nil {
			t.Fatalf("seed student %s: %v", admission, err)
		}
		return id
	}
	child1 := seedStudent("ADM-ATT-1")
	child2 := seedStudent("ADM-ATT-2")

	suffix := ids.New()[:8]
	parentRoles := []identity.RoleAssignment{{Role: "parent", ScopeType: "tenant", ScopeID: env.tenantA, Permissions: []string{"students.record.read"}}}
	parent := seedUser(t, env.identitySvc, "parent-at-"+suffix+"@example.test", env.tenantA, parentRoles)
	_ = seedUser(t, env.identitySvc, "parent-none-at-"+suffix+"@example.test", env.tenantA, parentRoles)

	// Link the parent to child1 only, through the students
	// service, and wire the scope into the attendance service.
	studentsSvc := students.NewService(env.db)
	env.svc.WithStudentScope(studentsSvc)
	adminAuth, err := env.identitySvc.LoadSession(ctx, admin.session.Value)
	if err != nil {
		t.Fatalf("load admin session: %v", err)
	}
	g, err := studentsSvc.CreateGuardian(ctx, adminAuth, students.GuardianCreateRequest{
		FirstName: "Parent", LastName: "A", UserID: &parent.ID,
	})
	if err != nil {
		t.Fatalf("seed parent guardian: %v", err)
	}
	if _, err := studentsSvc.CreateRelationship(ctx, adminAuth, g.ID,
		students.GuardianRelationshipCreateRequest{StudentID: child1, RelationshipType: "mother"}, "test"); err != nil {
		t.Fatalf("seed parent link: %v", err)
	}

	slot := env.createSlot(t, teacher, structure, env.teacherA.ID, 1, "09:00", "10:00")
	sess := env.createSession(t, teacher, structure, "2026-12-07", "09:00", &slot.ID)
	env.mark(t, teacher, sess.ID, []map[string]any{
		{"student_id": child1, "status": "present"},
		{"student_id": child2, "status": "absent", "note": "sick"},
	})

	summary := func(c *client, studentID string) *httptest.ResponseRecorder {
		return env.do(t, http.MethodGet,
			"/api/v1/attendance/summary?student_id="+studentID+"&from=2026-12-01&to=2026-12-31", nil, c, false)
	}
	parentClient := env.login(t, "parent-at-"+suffix+"@example.test")
	unlinkedClient := env.login(t, "parent-none-at-"+suffix+"@example.test")

	res := summary(parentClient, child1)
	if res.Code != http.StatusOK {
		t.Fatalf("parent reading linked child summary = %d, want 200: %s", res.Code, res.Body.String())
	}
	var s AttendanceSummary
	_ = json.Unmarshal(res.Body.Bytes(), &s)
	if s.TotalSessions != 1 || s.Present != 1 {
		t.Fatalf("linked child summary = %+v, want total 1, present 1", s)
	}
	res = summary(parentClient, child2)
	if res.Code != http.StatusNotFound {
		t.Fatalf("parent reading another family's child summary = %d, want 404", res.Code)
	}
	res = summary(unlinkedClient, child1)
	if res.Code != http.StatusNotFound {
		t.Fatalf("unlinked parent reading a summary = %d, want 404", res.Code)
	}
	res = summary(teacher, child2)
	if res.Code != http.StatusOK {
		t.Fatalf("teacher reading a summary = %d, want 200: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &s)
	if s.TotalSessions != 1 || s.Absent != 1 {
		t.Fatalf("teacher summary for child2 = %+v, want total 1, absent 1", s)
	}
}

// A teacher holding attendance.mark but not academics.timetable.manage
// may open a session only for their own slot, on its weekday and time.
func TestMarkOnlyTeacherOpensOwnSlotSession(t *testing.T) {
	env := newTestEnv(t)
	manager := env.login(t, env.teacherAEmail)
	email := "mark-only-" + newUUID()[:8] + "@example.test"
	markOnly := seedUser(t, env.identitySvc, email, env.tenantA, []identity.RoleAssignment{{
		Role: "teacher", ScopeType: "class", ScopeID: "class-1",
		Permissions: []string{"attendance.mark", "academics.structure.read"},
	}})
	c := env.login(t, email)
	structure := newUUID()
	own := env.createSlot(t, manager, structure, markOnly.ID, 1, "09:00", "10:00") // Monday
	other := env.createSlot(t, manager, structure, env.teacherA.ID, 1, "11:00", "12:00")
	post := func(date, starts string, slot *string) int {
		body := map[string]any{"structure_id": structure, "date": date, "starts_at": starts}
		if slot != nil {
			body["timetable_slot_id"] = *slot
		}
		return env.do(t, http.MethodPost, "/api/v1/attendance/sessions", body, c, true).Code
	}
	if code := post("2026-12-08", "09:00", &own.ID); code != http.StatusForbidden { // Tuesday
		t.Fatalf("own slot on wrong weekday = %d, want 403", code)
	}
	if code := post("2026-12-07", "11:00", &other.ID); code != http.StatusForbidden {
		t.Fatalf("someone else's slot = %d, want 403", code)
	}
	if code := post("2026-12-07", "09:00", nil); code != http.StatusForbidden {
		t.Fatalf("no slot = %d, want 403", code)
	}
	if code := post("2026-12-07", "09:00", &own.ID); code != http.StatusCreated {
		t.Fatalf("own slot on its weekday = %d, want 201", code)
	}
}
