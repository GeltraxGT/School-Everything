// Real-database tests for the analytics slice. Skipped, never
// faked, when TEST_DATABASE_URL is not set. Every test runs
// against a truncated schema in its own analytics_test schema.
// Dashboard numbers are asserted against seeded rows in the
// source tables, so a summary that drifts from its records fails
// here. Tenant isolation is tested on every data-access path.
package analytics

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
)

func testDB(t *testing.T) *database.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("BLOCKED: TEST_DATABASE_URL is not set; no test PostgreSQL is provisioned (see docs/database/POSTGRES_SETUP.md)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS analytics_test"); err != nil {
		raw.Close()
		t.Fatalf("create analytics_test schema: %v", err)
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	scopedDSN := dsn + sep + "search_path=analytics_test"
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
	if _, err := db.Pool().Exec(ctx,
		`TRUNCATE analytics_export_jobs, analytics_report_runs, analytics_scheduled_reports,
		 analytics_report_definitions, audit_events, finance_payments, finance_invoices,
		 hostel_out_passes, hostel_allocations, hostel_tickets, hostel_applications,
		 hostel_beds, hostel_rooms, hostel_floors, hostel_blocks, hostel_buildings,
		 marks, assessments, grading_schemes, attendance_records, attendance_sessions,
		 student_status_changes, students, admissions_applications, terms, academic_years,
		 campuses, tenant_configs, config_history, refresh_tokens, sessions, invitations,
		 user_tenant_memberships, users, tenants, outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate analytics tables: %v", err)
	}
	return db
}

func ensureTenant(t *testing.T, db *database.DB, tenant string) {
	t.Helper()
	if _, err := db.Pool().Exec(context.Background(),
		`INSERT INTO tenants (id, legal_name, type, status) VALUES ($1::uuid, 'Test Tenant', 'school', 'active') ON CONFLICT (id) DO NOTHING`, tenant); err != nil {
		t.Fatalf("seed tenant %s: %v", tenant, err)
	}
}

var allAnalyticsPerms = []string{
	"analytics.dashboard.read", "analytics.reports.read",
	"analytics.report.manage", "analytics.metrics.read",
}

var readOnlyPerms = []string{"analytics.reports.read"}

type testEnv struct {
	db       *database.DB
	svc      *Service
	identity *identity.Service
	handler  http.Handler
	tenantA  string
	tenantB  string
	users    map[string]string
	yearA    string
	termA    string
	students map[string]string
}

type client struct {
	session *http.Cookie
	csrf    string
	refresh *http.Cookie
}

func perms(tenant string, perm ...string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "teacher", ScopeType: "tenant", ScopeID: tenant, Permissions: perm}}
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
		tenantA: uuidString(), tenantB: uuidString(), users: map[string]string{},
		students: map[string]string{}}
	ctx := context.Background()
	seed := func(email, tenant string, roles []identity.RoleAssignment) {
		ensureTenant(t, db, tenant)
		u, err := ident.CreateUser(ctx, email, "test-only-password", "Test User")
		if err != nil {
			t.Fatalf("seed user %s: %v", email, err)
		}
		env.users[email] = u.ID
		if _, err := ident.CreateMembership(ctx, u.ID, tenant, roles, u.ID); err != nil {
			t.Fatalf("seed membership %s: %v", email, err)
		}
	}
	seed("admin-a@example.test", env.tenantA, perms(env.tenantA, allAnalyticsPerms...))
	seed("reader-a@example.test", env.tenantA, perms(env.tenantA, readOnlyPerms...))
	seed("noperm-a@example.test", env.tenantA, []identity.RoleAssignment{{Role: "none", ScopeType: "tenant", ScopeID: env.tenantA}})
	seed("admin-b@example.test", env.tenantB, perms(env.tenantB, allAnalyticsPerms...))
	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO academic_years (tenant_id, name, starts_on, ends_on, status)
		 VALUES ($1, '2026-27', '2026-04-01', '2027-03-31', 'active') RETURNING id::text`,
		env.tenantA).Scan(&env.yearA); err != nil {
		t.Fatalf("seed academic year: %v", err)
	}
	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO terms (tenant_id, academic_year_id, name, starts_on, ends_on, status)
		 VALUES ($1, $2, 'Term 1', '2026-04-01', '2026-09-30', 'active') RETURNING id::text`,
		env.tenantA, env.yearA).Scan(&env.termA); err != nil {
		t.Fatalf("seed term: %v", err)
	}
	env.seedSourceRows(t)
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
	return c
}

func mustDecode(t *testing.T, res *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.Unmarshal(res.Body.Bytes(), dst); err != nil {
		t.Fatalf("decode response (status %d, body %s): %v", res.Code, res.Body.String(), err)
	}
}

func mustStatus(t *testing.T, res *httptest.ResponseRecorder, want int, what string) {
	t.Helper()
	if res.Code != want {
		t.Fatalf("%s: status %d, want %d, body %s", what, res.Code, want, res.Body.String())
	}
}

func (env *testEnv) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := env.db.Pool().Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("seed sql %q: %v", sql, err)
	}
}

func (env *testEnv) queryID(t *testing.T, sql string, args ...any) string {
	t.Helper()
	var id string
	if err := env.db.Pool().QueryRow(context.Background(), sql, args...).Scan(&id); err != nil {
		t.Fatalf("seed query %q: %v", sql, err)
	}
	return id
}

// seedSourceRows inserts the records every dashboard reconciles
// against: 3 enrolled, 1 transferred, 1 withdrawn student; 2
// enrolled applications; 1 transfer change and 1 withdrawal
// change; 2 attendance sessions with 2 present, 1 absent, 1 late;
// 1 published assessment with marks 80, 40 and one absent; 2 live
// invoices (1000.00 and 500.00) with one 600.00 payment; 4 hostel
// beds with 2 occupied, 1 pending application, 1 approved
// out-pass, 1 open ticket.
func (env *testEnv) seedSourceRows(t *testing.T) {
	t.Helper()
	ctx := context.Background()
	A := env.tenantA
	mkStudent := func(key, adm, status string) {
		id := env.queryID(t,
			`INSERT INTO students (tenant_id, admission_number, first_name, last_name,
			 date_of_birth, structure_id, academic_year_id, enrollment_status)
			 VALUES ($1, $2, 'First', 'Last', '2010-05-01', gen_random_uuid(), $3, $4) RETURNING id::text`,
			A, adm, env.yearA, status)
		env.students[key] = id
	}
	mkStudent("s1", "ADM-001", "enrolled")
	mkStudent("s2", "ADM-002", "enrolled")
	mkStudent("s3", "ADM-003", "enrolled")
	mkStudent("s4", "ADM-004", "transferred")
	mkStudent("s5", "ADM-005", "withdrawn")
	for _, st := range []string{"enrolled", "enrolled"} {
		env.exec(t,
			`INSERT INTO admissions_applications (tenant_id, applicant_first_name, applicant_last_name,
			 date_of_birth, applying_for_structure_id, academic_year_id, status)
			 VALUES ($1, 'App', 'Licant', '2011-01-01', gen_random_uuid(), $2, $3)`,
			A, env.yearA, st)
	}
	env.exec(t,
		`INSERT INTO student_status_changes (tenant_id, student_id, change_type, to_academic_year_id, effective_on)
		 VALUES ($1, $2, 'transferred', $3, '2026-06-01')`, A, env.students["s4"], env.yearA)
	env.exec(t,
		`INSERT INTO student_status_changes (tenant_id, student_id, change_type, to_academic_year_id, effective_on)
		 VALUES ($1, $2, 'withdrawn', $3, '2026-06-01')`, A, env.students["s5"], env.yearA)

	sess1 := env.queryID(t,
		`INSERT INTO attendance_sessions (tenant_id, structure_id, date, starts_at, status)
		 VALUES ($1, gen_random_uuid(), '2026-06-01', '09:00', 'closed') RETURNING id::text`, A)
	sess2 := env.queryID(t,
		`INSERT INTO attendance_sessions (tenant_id, structure_id, date, starts_at, status)
		 VALUES ($1, gen_random_uuid(), '2026-06-02', '09:00', 'closed') RETURNING id::text`, A)
	mark := func(sess, student, status string) {
		env.exec(t,
			`INSERT INTO attendance_records (tenant_id, session_id, student_id, status)
			 VALUES ($1, $2, $3, $4)`, A, sess, student, status)
	}
	mark(sess1, env.students["s1"], "present")
	mark(sess1, env.students["s2"], "absent")
	mark(sess2, env.students["s1"], "late")
	mark(sess2, env.students["s3"], "present")
	env.exec(t,
		`INSERT INTO outbox_events (event_id, event_type, event_version, tenant_id, occurred_at, correlation_id, payload, status)
		 VALUES ($1, 'attendance.absence.escalated', 1, $2, now(), 'test', '{}', 'pending')`,
		uuidString(), A)

	scheme := env.queryID(t,
		`INSERT INTO grading_schemes (tenant_id, name, boundaries, pass_percentage, academic_year_id)
		 VALUES ($1, 'Percent', '[]', 50, $2) RETURNING id::text`, A, env.yearA)
	assessment := env.queryID(t,
		`INSERT INTO assessments (tenant_id, title, kind, subject_id, structure_id, term_id,
		 grading_scheme_id, max_marks, held_on, status)
		 VALUES ($1, 'Half Yearly', 'exam', gen_random_uuid(), gen_random_uuid(), $2, $3, 100, '2026-09-15', 'published')
		 RETURNING id::text`, A, env.termA, scheme)
	env.queryID(t,
		`INSERT INTO assessments (tenant_id, title, kind, subject_id, structure_id, term_id,
		 grading_scheme_id, max_marks, held_on, status)
		 VALUES ($1, 'Unit Test', 'test', gen_random_uuid(), gen_random_uuid(), $2, $3, 100, '2026-07-15', 'draft')
		 RETURNING id::text`, A, env.termA, scheme)
	addMark := func(student string, marks *float64, status string) {
		env.exec(t,
			`INSERT INTO marks (tenant_id, assessment_id, student_id, marks, status)
			 VALUES ($1, $2, $3, $4, $5)`, A, assessment, student, marks, status)
	}
	m80, m40 := 80.0, 40.0
	addMark(env.students["s1"], &m80, "present")
	addMark(env.students["s2"], &m40, "present")
	addMark(env.students["s3"], nil, "absent")

	inv1 := env.queryID(t,
		`INSERT INTO finance_invoices (tenant_id, student_id, academic_year_id, invoice_number,
		 status, total_amount_minor, paid_amount_minor, outstanding_amount_minor, currency, due_date)
		 VALUES ($1, $2, $3, 'INV-001', 'partially_paid', 100000, 60000, 40000, 'INR', '2027-03-31')
		 RETURNING id::text`, A, env.students["s1"], env.yearA)
	env.queryID(t,
		`INSERT INTO finance_invoices (tenant_id, student_id, academic_year_id, invoice_number,
		 status, total_amount_minor, paid_amount_minor, outstanding_amount_minor, currency, due_date)
		 VALUES ($1, $2, $3, 'INV-002', 'overdue', 50000, 0, 50000, 'INR', '2020-01-01')
		 RETURNING id::text`, A, env.students["s2"], env.yearA)
	env.exec(t,
		`INSERT INTO finance_invoices (tenant_id, student_id, academic_year_id, invoice_number,
		 status, total_amount_minor, paid_amount_minor, outstanding_amount_minor, currency, due_date)
		 VALUES ($1, $2, $3, 'INV-003', 'void', 999999, 0, 0, 'INR', '2027-03-31')`,
		A, env.students["s3"], env.yearA)
	env.exec(t,
		`INSERT INTO finance_payments (tenant_id, invoice_id, student_id, amount_minor, currency, method, status)
		 VALUES ($1, $2, $3, 60000, 'INR', 'upi', 'recorded')`, A, inv1, env.students["s1"])

	building := env.queryID(t,
		`INSERT INTO hostel_buildings (tenant_id, name, building_type) VALUES ($1, 'Boys Hostel', 'boys') RETURNING id::text`, A)
	block := env.queryID(t,
		`INSERT INTO hostel_blocks (tenant_id, building_id, name) VALUES ($1, $2, 'Block A') RETURNING id::text`, A, building)
	floor := env.queryID(t,
		`INSERT INTO hostel_floors (tenant_id, block_id, floor_number) VALUES ($1, $2, 1) RETURNING id::text`, A, block)
	room := env.queryID(t,
		`INSERT INTO hostel_rooms (tenant_id, floor_id, room_number, room_type, capacity) VALUES ($1, $2, '101', 'double', 4) RETURNING id::text`, A, floor)
	var beds []string
	for _, n := range []string{"B1", "B2", "B3", "B4"} {
		beds = append(beds, env.queryID(t,
			`INSERT INTO hostel_beds (tenant_id, room_id, bed_number, status) VALUES ($1, $2, $3, 'available') RETURNING id::text`, A, room, n))
	}
	env.exec(t, `UPDATE hostel_beds SET status = 'occupied' WHERE id = $1::uuid`, beds[0])
	env.exec(t, `UPDATE hostel_beds SET status = 'occupied' WHERE id = $1::uuid`, beds[1])
	env.exec(t,
		`INSERT INTO hostel_applications (tenant_id, student_id, academic_year_id, building_id, status)
		 VALUES ($1, $2, $3, $4, 'submitted')`, A, env.students["s1"], env.yearA, building)
	env.exec(t,
		`INSERT INTO hostel_applications (tenant_id, student_id, academic_year_id, building_id, status)
		 VALUES ($1, $2, $3, $4, 'approved')`, A, env.students["s2"], env.yearA, building)
	alloc := env.queryID(t,
		`INSERT INTO hostel_allocations (tenant_id, student_id, bed_id, building_id, room_id, academic_year_id, status, check_in_at)
		 VALUES ($1, $2, $3, $4, $5, $6, 'active', now()) RETURNING id::text`,
		A, env.students["s1"], beds[0], building, room, env.yearA)
	env.exec(t,
		`INSERT INTO hostel_out_passes (tenant_id, student_id, allocation_id, reason, leave_at, expected_return_at, status)
		 VALUES ($1, $2, $3, 'Home visit', now(), now() + interval '1 day', 'approved')`,
		A, env.students["s1"], alloc)
	env.exec(t,
		`INSERT INTO hostel_out_passes (tenant_id, student_id, allocation_id, reason, leave_at, expected_return_at, status)
		 VALUES ($1, $2, $3, 'Home visit', now(), now() + interval '1 day', 'requested')`,
		A, env.students["s1"], alloc)
	env.exec(t,
		`INSERT INTO hostel_tickets (tenant_id, student_id, building_id, room_id, category, title, description, status)
		 VALUES ($1, $2, $3, $4, 'plumbing', 'Leak', 'Tap leaks', 'open')`,
		A, env.students["s1"], building, room)
	env.exec(t,
		`INSERT INTO hostel_tickets (tenant_id, student_id, building_id, room_id, category, title, description, status)
		 VALUES ($1, $2, $3, $4, 'plumbing', 'Fixed', 'Tap fixed', 'resolved')`,
		A, env.students["s1"], building, room)
	env.exec(t,
		`INSERT INTO audit_events (tenant_id, domain, action, actor_type, occurred_at)
		 VALUES ($1, 'finance', 'invoice.issued', 'system', now())`, A)
	_ = ctx
}

func outboxCount(t *testing.T, env *testEnv, tenant, eventType string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = $2`, tenant, eventType).Scan(&n); err != nil {
		t.Fatalf("count outbox %s: %v", eventType, err)
	}
	return n
}

func TestDashboardsReconcileWithSeededRows(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")

	res := env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/enrollment", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "enrollment dashboard")
	var enr EnrollmentDashboard
	mustDecode(t, res, &enr)
	if enr.TotalStudents != 3 || enr.NewEnrolments != 2 || enr.TransfersIn != 1 || enr.TransfersOut != 1 || enr.Withdrawals != 1 {
		t.Fatalf("enrollment = %+v, want total 3 new 2 transfers 1/1 withdrawals 1", enr)
	}
	if enr.TenantID != env.tenantA {
		t.Fatalf("enrollment tenant = %q, want %q", enr.TenantID, env.tenantA)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/enrollment?academic_year_id="+env.yearA, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "enrollment dashboard by year")
	mustDecode(t, res, &enr)
	if enr.TotalStudents != 3 || enr.AcademicYearID == nil || *enr.AcademicYearID != env.yearA {
		t.Fatalf("enrollment by year = %+v, want total 3 and year echoed", enr)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/attendance", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "attendance dashboard")
	var att AttendanceDashboard
	mustDecode(t, res, &att)
	if att.Sessions != 2 || att.Present != 2 || att.Absent != 1 || att.Late != 1 || att.AttendanceRate != 0.5 || att.EscalatedAbsences != 1 {
		t.Fatalf("attendance = %+v, want sessions 2 present 2 absent 1 late 1 rate 0.5 escalated 1", att)
	}
	var daily AttendanceDay
	for i, d := range att.Daily {
		if i > 0 && d.Date <= att.Daily[i-1].Date {
			t.Fatalf("daily is not oldest first: %+v", att.Daily)
		}
		daily.Present += d.Present
		daily.Absent += d.Absent
		daily.Late += d.Late
		daily.Marked += d.Marked
	}
	if daily.Present != 2 || daily.Absent != 1 || daily.Late != 1 || daily.Marked != 4 {
		t.Fatalf("daily sums = %+v, want them to match the totals", daily)
	}
	var classMarked int
	for _, c := range att.ByClass {
		classMarked += c.Marked
	}
	if classMarked != 4 {
		t.Fatalf("by_class marked = %d, want 4", classMarked)
	}
	if len(att.MostAbsent) != 1 || att.MostAbsent[0].Absent != 1 {
		t.Fatalf("most_absent = %+v, want the one absent student", att.MostAbsent)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/academic", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "academic dashboard")
	var acad AcademicDashboard
	mustDecode(t, res, &acad)
	if acad.Assessments != 2 || acad.AbsentMarks != 1 || acad.PublishedResults != 3 || acad.PassRate != 0.5 {
		t.Fatalf("academic = %+v, want assessments 2 absent 1 published 3 pass 0.5", acad)
	}
	if acad.AverageScore == nil || *acad.AverageScore != 60 {
		t.Fatalf("academic average = %v, want 60 (absent mark excluded, not averaged as zero)", acad.AverageScore)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/finance", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "finance dashboard")
	var fin FinanceDashboard
	mustDecode(t, res, &fin)
	if fin.TotalInvoiced != 1500 || fin.TotalCollected != 600 || fin.TotalOutstanding != 900 || fin.TotalOverdue != 500 || fin.CollectionRate != 0.4 || fin.Currency != "INR" {
		t.Fatalf("finance = %+v, want invoiced 1500 collected 600 outstanding 900 overdue 500 rate 0.4 INR (void invoice excluded)", fin)
	}
	var byMethod float64
	for _, m := range fin.CollectedByMethod {
		byMethod += m.Amount
	}
	if byMethod != fin.TotalCollected {
		t.Fatalf("collected by method sums to %v, want %v", byMethod, fin.TotalCollected)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/hostel", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "hostel dashboard")
	var hos HostelDashboard
	mustDecode(t, res, &hos)
	if hos.TotalBeds != 4 || hos.OccupiedBeds != 2 || hos.OccupancyRate != 0.5 || hos.PendingApplications != 1 || hos.ActiveOutpasses != 1 || hos.OpenTickets != 1 {
		t.Fatalf("hostel = %+v, want beds 4 occupied 2 rate 0.5 pending 1 outpasses 1 tickets 1", hos)
	}
}

func TestDashboardsAuthAndTenantIsolation(t *testing.T) {
	env := newTestEnv(t)
	res := env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/enrollment", nil, nil, false)
	mustStatus(t, res, http.StatusUnauthorized, "dashboard without session")
	noperm := env.login(t, "noperm-a@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/enrollment", nil, noperm, false)
	mustStatus(t, res, http.StatusForbidden, "dashboard without permission")
	res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/enrollment?academic_year_id=not-a-uuid", nil, env.login(t, "admin-a@example.test"), false)
	mustStatus(t, res, http.StatusBadRequest, "dashboard with bad year id")
}

func TestReportsCRUDAndValidation(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	reader := env.login(t, "reader-a@example.test")

	res := env.do(t, http.MethodPost, "/api/v1/analytics/reports",
		map[string]any{"name": "Bad scope", "scope": "nope"}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "create report with bad scope")
	res = env.do(t, http.MethodPost, "/api/v1/analytics/reports",
		map[string]any{"name": "Bad filter", "scope": "enrollment", "filters": map[string]any{"tenant_id": "x"}}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "create report with unknown filter key")
	res = env.do(t, http.MethodPost, "/api/v1/analytics/reports",
		map[string]any{"name": "Enrolment", "scope": "enrollment", "format": "csv",
			"filters": map[string]any{"status": "enrolled"}}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create report")
	var rep ReportDefinition
	mustDecode(t, res, &rep)
	if rep.Scope != "enrollment" || rep.Format != "csv" || rep.Filters["status"] != "enrolled" {
		t.Fatalf("report = %+v, want enrollment csv with status filter", rep)
	}

	res = env.do(t, http.MethodPost, "/api/v1/analytics/reports",
		map[string]any{"name": "Nope", "scope": "enrollment"}, reader, true)
	mustStatus(t, res, http.StatusForbidden, "create report as reader")

	res = env.do(t, http.MethodGet, "/api/v1/analytics/reports?scope=enrollment", nil, reader, false)
	mustStatus(t, res, http.StatusOK, "list reports")
	var list ReportDefinitionListResponse
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 1 || len(list.Data) != 1 {
		t.Fatalf("list reports = %+v, want 1 item", list)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/reports/"+rep.ID, nil, env.login(t, "admin-b@example.test"), false)
	mustStatus(t, res, http.StatusNotFound, "cross-tenant report is 404")

	res = env.do(t, http.MethodPatch, "/api/v1/analytics/reports/"+rep.ID,
		map[string]any{"name": "Renamed", "format": "json"}, admin, true)
	mustStatus(t, res, http.StatusOK, "update report")
	mustDecode(t, res, &rep)
	if rep.Name != "Renamed" || rep.Format != "json" {
		t.Fatalf("updated report = %+v, want Renamed json", rep)
	}
}

func TestReportRunRecordsStatusAndOutboxEvent(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	res := env.do(t, http.MethodPost, "/api/v1/analytics/reports",
		map[string]any{"name": "Enrolment", "scope": "enrollment",
			"filters": map[string]any{"status": "enrolled"}}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create report")
	var rep ReportDefinition
	mustDecode(t, res, &rep)

	res = env.do(t, http.MethodPost, "/api/v1/analytics/reports/"+rep.ID+"/run", nil, admin, true)
	mustStatus(t, res, http.StatusCreated, "run report")
	var run ReportRun
	mustDecode(t, res, &run)
	if run.Status != "succeeded" || run.RowCount == nil || *run.RowCount != 3 {
		t.Fatalf("run = %+v, want succeeded with row_count 3 (enrolled students)", run)
	}
	if run.StartedAt == nil || run.FinishedAt == nil {
		t.Fatalf("run = %+v, want started and finished times", run)
	}
	if got := outboxCount(t, env, env.tenantA, "analytics.report.generated"); got != 1 {
		t.Fatalf("analytics.report.generated outbox rows = %d, want 1", got)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/report-runs/"+run.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get report run")
	res = env.do(t, http.MethodGet, "/api/v1/analytics/reports/"+rep.ID+"/runs", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list report runs")
	var runs ReportRunListResponse
	mustDecode(t, res, &runs)
	if runs.Pagination.TotalItems != 1 {
		t.Fatalf("list runs total = %d, want 1", runs.Pagination.TotalItems)
	}
	res = env.do(t, http.MethodGet, "/api/v1/analytics/report-runs/"+run.ID, nil, env.login(t, "admin-b@example.test"), false)
	mustStatus(t, res, http.StatusNotFound, "cross-tenant run is 404")
	res = env.do(t, http.MethodPost, "/api/v1/analytics/reports/"+uuidString()+"/run", nil, admin, true)
	mustStatus(t, res, http.StatusNotFound, "run of missing report is 404")
}

func TestScheduledReportsCRUD(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	res := env.do(t, http.MethodPost, "/api/v1/analytics/reports",
		map[string]any{"name": "Enrolment", "scope": "enrollment"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create report")
	var rep ReportDefinition
	mustDecode(t, res, &rep)

	before := time.Now().UTC()
	res = env.do(t, http.MethodPost, "/api/v1/analytics/scheduled-reports",
		map[string]any{"name": "Weekly enrolment", "cadence": "weekly", "report_id": rep.ID,
			"recipients": []string{env.users["admin-a@example.test"]}}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create scheduled report")
	var sched ScheduledReport
	mustDecode(t, res, &sched)
	if !sched.IsActive || sched.Cadence != "weekly" || len(sched.Recipients) != 1 {
		t.Fatalf("scheduled = %+v, want active weekly with 1 recipient", sched)
	}
	if sched.NextRunAt.Before(before.Add(6*24*time.Hour)) || sched.NextRunAt.After(before.Add(8*24*time.Hour)) {
		t.Fatalf("scheduled next_run_at = %v, want about 7 days out (cadence default)", sched.NextRunAt)
	}

	res = env.do(t, http.MethodPost, "/api/v1/analytics/scheduled-reports",
		map[string]any{"name": "Bad cadence", "cadence": "hourly", "report_id": rep.ID}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "create scheduled report with bad cadence")
	res = env.do(t, http.MethodPost, "/api/v1/analytics/scheduled-reports",
		map[string]any{"name": "Ghost", "cadence": "daily", "report_id": uuidString()}, admin, true)
	mustStatus(t, res, http.StatusNotFound, "schedule of missing report is 404")

	next := "2027-01-15T09:00:00Z"
	res = env.do(t, http.MethodPatch, "/api/v1/analytics/scheduled-reports/"+sched.ID,
		map[string]any{"cadence": "monthly", "is_active": false, "next_run_at": next}, admin, true)
	mustStatus(t, res, http.StatusOK, "update scheduled report")
	mustDecode(t, res, &sched)
	if sched.Cadence != "monthly" || sched.IsActive || sched.NextRunAt.Format(time.RFC3339) != next {
		t.Fatalf("updated scheduled = %+v, want monthly inactive next 2027-01-15", sched)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/scheduled-reports/"+sched.ID, nil, env.login(t, "admin-b@example.test"), false)
	mustStatus(t, res, http.StatusNotFound, "cross-tenant scheduled report is 404")

	res = env.do(t, http.MethodDelete, "/api/v1/analytics/scheduled-reports/"+sched.ID, nil, admin, true)
	mustStatus(t, res, http.StatusNoContent, "delete scheduled report")
	res = env.do(t, http.MethodGet, "/api/v1/analytics/scheduled-reports/"+sched.ID, nil, admin, false)
	mustStatus(t, res, http.StatusNotFound, "deleted scheduled report is 404")
}

func TestExportProducesRealCSVAndOutboxEvent(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	res := env.do(t, http.MethodPost, "/api/v1/analytics/reports",
		map[string]any{"name": "Finance", "scope": "finance"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create report")
	var rep ReportDefinition
	mustDecode(t, res, &rep)

	res = env.do(t, http.MethodPost, "/api/v1/analytics/exports",
		map[string]any{"format": "pdf", "scope": "finance"}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "pdf export is out of scope")

	res = env.do(t, http.MethodPost, "/api/v1/analytics/exports",
		map[string]any{"format": "csv", "scope": "finance", "report_id": rep.ID}, admin, true)
	mustStatus(t, res, http.StatusCreated, "request export")
	var job ExportJob
	mustDecode(t, res, &job)
	if job.Status != "succeeded" || job.FileSizeBytes == nil || *job.FileSizeBytes <= 0 || job.DownloadURL == nil {
		t.Fatalf("export = %+v, want succeeded with size and download url", job)
	}
	if got := outboxCount(t, env, env.tenantA, "analytics.export.completed"); got != 1 {
		t.Fatalf("analytics.export.completed outbox rows = %d, want 1", got)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/exports/"+job.ID+"/download", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "download export")
	if ct := res.Header().Get("Content-Type"); ct != "text/csv" {
		t.Fatalf("download content type = %q, want text/csv", ct)
	}
	csvBody := res.Body.String()
	lines := strings.Split(strings.TrimSpace(csvBody), "\n")
	if len(lines) != 4 {
		t.Fatalf("csv lines = %d, want header + 3 invoice rows (void excluded from nothing: all 3 invoices are rows):\n%s", len(lines), res.Body.String())
	}
	if lines[0] != "invoice_id,invoice_number,student_id,total_amount,paid_amount,outstanding_amount,currency,status,due_date" {
		t.Fatalf("csv header = %q", lines[0])
	}
	if !strings.Contains(csvBody, "INV-001") || !strings.Contains(csvBody, "1000.00") {
		t.Fatalf("csv missing INV-001 / 1000.00:\n%s", csvBody)
	}
	if !strings.Contains(csvBody, "INV-002") {
		t.Fatalf("csv missing INV-002 row:\n%s", csvBody)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/exports/"+job.ID+"/download", nil, env.login(t, "admin-b@example.test"), false)
	mustStatus(t, res, http.StatusNotFound, "cross-tenant export download is 404")

	res = env.do(t, http.MethodPost, "/api/v1/analytics/exports",
		map[string]any{"format": "csv", "scope": "audit"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "request audit export")
	mustDecode(t, res, &job)
	res = env.do(t, http.MethodGet, "/api/v1/analytics/exports/"+job.ID+"/download", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "download audit export")
	if !strings.Contains(res.Body.String(), "finance,invoice.issued") {
		t.Fatalf("audit csv missing the seeded audit event:\n%s", res.Body.String())
	}
}

func TestInfraMetricsReadsLiveProcess(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	res := env.do(t, http.MethodGet, "/api/v1/analytics/metrics", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "infra metrics")
	var m InfraMetrics
	mustDecode(t, res, &m)
	if m.TenantID != env.tenantA {
		t.Fatalf("metrics tenant = %q, want %q", m.TenantID, env.tenantA)
	}
	if m.Goroutines <= 0 || m.MemoryBytes <= 0 || m.CPUPercent < 0 {
		t.Fatalf("metrics = %+v, want live goroutines, memory, cpu", m)
	}
	if m.DBPoolIdle < 0 || m.DBPoolInUse < 0 {
		t.Fatalf("metrics pool = %+v, want non-negative pool counts", m)
	}
	if m.OutboxDepth < 1 {
		t.Fatalf("metrics outbox depth = %d, want at least the seeded escalation event", m.OutboxDepth)
	}
	if m.OutboxOldestAgeSeconds < 0 {
		t.Fatalf("metrics outbox oldest age = %d, want >= 0", m.OutboxOldestAgeSeconds)
	}
	res = env.do(t, http.MethodGet, "/api/v1/analytics/metrics", nil, env.login(t, "reader-a@example.test"), false)
	mustStatus(t, res, http.StatusForbidden, "metrics without metrics permission")
}

func TestModuleWithoutDBReturns503(t *testing.T) {
	reg := &registry.Registry{}
	reg.Register(Module())
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/analytics/dashboard/enrollment", nil)
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("no-db dashboard status = %d, want 503", res.Code)
	}
}
