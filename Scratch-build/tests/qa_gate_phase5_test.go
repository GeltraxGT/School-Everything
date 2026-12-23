// QA gate tests for Phase 5 (U8). End-to-end proof of the spec §14
// Phase 5 gate — "Financial idempotency, auditability and report
// correctness pass" — against the FULL module registry wired exactly
// as cmd/server/main.go wires it (all 18 modules: identity,
// institution, students, admissions, academics, timetable,
// attendance, assessment, hostel, library, transport, facilities,
// finance, analytics, audit, communication, notifications,
// websocket) over a real PostgreSQL database and a real httptest
// server.
//
// This file does NOT duplicate the domain suites (finance 51,
// analytics 22, audit 15 operations in the contract; finance,
// analytics, and loganalyzer package tests cover the per-domain
// rules): it proves the integrated system — fee structure to
// payment with idempotent replay, receipt and ledger
// reconciliation, the refund path moving money back, ledger and
// audit exports with tenant scoping and redaction, dashboard
// numbers equal to the seeded source rows, log search and
// correlation traces, tenant isolation on every new Phase 5 path,
// the contract spot-check, and the role presets carrying the 19
// Phase 5 permissions — in one place, with the gate criteria as
// the test names.
//
// Known limitations are asserted as the behaviour they are, not
// fixed here (no production-code changes in this unit):
//   - (a) a concession is a standalone grant record: creating one
//     does not change any invoice total (no invoice adjustment
//     path exists). The gate asserts the invoice is unchanged
//     after the concession lands.
//   - (b) reconciliation TotalCollected is gross payments, not net
//     of refunds: after a refund, collected + outstanding !=
//     invoiced, and the net identity is collected - refunded +
//     outstanding = invoiced.
//   - (c) report runs and exports are synchronous and export CSV
//     lives in service memory (restart loses it); no PDF export.
//   - (d) several finance writes have no outbox event (no
//     schema): fee heads, plans, schedules, and instalments.
//   - (e) parent/student own-scope narrowing is tenant +
//     permission only.
//
// Skipped, never faked, when TEST_DATABASE_URL is not set.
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
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/academics"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/admissions"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/analytics"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/assessment"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/attendance"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/communication"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/facilities"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/finance"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/hostel"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/institution"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/library"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/loganalyzer"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/notifications"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/students"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/timetable"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/transport"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/httpserver"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/websocket"
)

// p5Perms is the explicit grant for the gate administrator: every
// Phase 2, Phase 3, and Phase 4 permission the end-to-end flows
// need, plus all 19 Phase 5 permissions (11 finance, 4
// analytics, 4 audit), so the flows test the domains, not the
// identity role presets. The presets themselves are covered by
// TestPhase5RolePresetsCarryPhase5Permissions.
func p5Perms() []string {
	return append(p4Perms(),
		"finance.fee.read", "finance.fee.configure",
		"finance.invoice.read", "finance.invoice.manage",
		"finance.payment.record", "finance.payment.read", "finance.payment.refund",
		"finance.ledger.read",
		"finance.concession.read", "finance.concession.manage",
		"finance.reminder.manage",
		"analytics.dashboard.read", "analytics.reports.read",
		"analytics.report.manage", "analytics.metrics.read",
		"audit.log.read", "audit.log.manage", "audit.export.manage",
	)
}

// p5ReadPerms is the read-only Phase 5 grant: the wrong-permission
// user for every write in the isolation test.
func p5ReadPerms() []string {
	return []string{
		"finance.fee.read", "finance.invoice.read", "finance.payment.read",
		"finance.ledger.read", "finance.concession.read",
		"analytics.dashboard.read", "analytics.reports.read",
		"audit.read", "audit.log.read",
	}
}

type p5Client = p4Client

type p5Env struct {
	db            *database.DB
	handler       http.Handler
	server        *httptest.Server
	ident         *identity.Service
	tenantA       string
	tenantB       string
	users         map[string]string
	adminA        *p5Client
	adminB        *p5Client
	readerA       *p5Client
	adminPresetA  *p5Client
	accountantA   *p5Client
	auditorA      *p5Client
	parentPresetA *p5Client
}

func newP5Env(t *testing.T) *p5Env {
	t.Helper()
	db := testDB(t)
	// testDB truncates the Phase 1/2 tables and newP4Env's
	// truncate covers Phase 3/4; the Phase 5 tables live in the
	// same qa_gate_test schema and need their own truncate so
	// each gate test starts empty.
	if _, err := db.Pool().Exec(context.Background(),
		`TRUNCATE message_edits, moderation_reports, blocks, message_attachments,
			message_reactions, message_reads, messages, conversation_members, conversations,
			notifications, notification_preferences, notification_templates, devices, push_deliveries,
			hostel_roll_call_records, hostel_roll_calls, hostel_meal_attendance,
			hostel_mess_menus, hostel_out_passes, hostel_allocations, hostel_applications,
			hostel_waitlist_entries, hostel_visitors, hostel_tickets, hostel_incidents,
			hostel_duty_rosters, hostel_wardens, hostel_stock_checks, hostel_assets,
			hostel_beds, hostel_rooms, hostel_floors, hostel_blocks, hostel_buildings,
			library_catalogue_items, library_copies, library_loans,
			library_reservations, library_fines,
			transport_routes, transport_stops, transport_vehicles,
			transport_vehicle_documents, transport_drivers, transport_attendants,
			transport_assignments,
			facilities, facility_rooms, facility_bookings, facility_assets,
			facility_maintenance_requests, facility_stock_checks, facility_audit_entries,
			finance_fee_heads, finance_fee_plans, finance_fee_schedules,
			finance_invoices, finance_invoice_lines, finance_instalments,
			finance_concessions, finance_scholarships, finance_payments,
			finance_receipts, finance_refunds, finance_waivers,
			finance_ledger_entries, finance_fee_reminders, finance_overdue_records,
			analytics_report_definitions, analytics_report_runs,
			analytics_scheduled_reports, analytics_export_jobs,
			audit_events, app_log_entries, audit_error_groups,
			audit_saved_searches, audit_export_jobs,
			outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate phase 3/4/5 tables: %v", err)
	}
	ident := identity.NewService(db)
	stuSvc := students.NewService(db)
	attSvc := attendance.NewService(db.Pool()).WithSlotReader(timetable.NewService(db.Pool())).WithStudentScope(stuSvc)
	commSvc := communication.NewService(db, ident)
	notifSvc := notifications.NewService(db, ident)
	// Production wiring from cmd/server/main.go: identity asks
	// the notifications service whether a session's device is
	// revoked. No test double here.
	ident.WithDeviceRegistry(notifSvc)
	gw := websocket.NewGatewayWithConfig(db, commSvc, ident, websocket.Config{
		PollInterval: 50 * time.Millisecond, ReplayLimit: 100,
		RevalidateInterval: 300 * time.Millisecond,
	})
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(ident))
	reg.Register(institution.ModuleWithService(institution.NewService(db, ident)))
	reg.Register(students.ModuleWithService(stuSvc, ident))
	reg.Register(admissions.ModuleWithService(admissions.NewService(db), ident))
	reg.Register(academics.ModuleWithService(academics.NewService(db.Pool(), ident)))
	reg.Register(timetable.ModuleWithService(timetable.NewService(db.Pool()), ident))
	reg.Register(attendance.ModuleWithService(attSvc, ident))
	reg.Register(assessment.ModuleWithService(assessment.NewService(db, ident).WithStudentScope(stuSvc)))
	reg.Register(hostel.ModuleWithService(hostel.NewService(db, ident).WithStudentScope(stuSvc)))
	reg.Register(library.ModuleWithService(library.NewService(db, ident)))
	reg.Register(transport.ModuleWithService(transport.NewService(db, ident)))
	reg.Register(facilities.ModuleWithService(facilities.NewService(db, ident)))
	reg.Register(finance.ModuleWithService(finance.NewService(db, ident).WithStudentScope(stuSvc)))
	reg.Register(analytics.ModuleWithService(analytics.NewService(db, ident)))
	reg.Register(loganalyzer.ModuleWithService(loganalyzer.NewService(db, ident)))
	reg.Register(communication.ModuleWithService(commSvc))
	reg.Register(notifications.ModuleWithService(notifSvc))
	reg.Register(websocket.ModuleWithGateway(gw))
	handler := httpserver.New(slog.New(slog.NewTextHandler(io.Discard, nil)), reg, db.Health)
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	gw.Start(context.Background())
	t.Cleanup(gw.Stop)
	env := &p5Env{db: db, handler: handler, server: srv, ident: ident,
		tenantA: testUUID(), tenantB: testUUID(), users: map[string]string{}}
	ensureTenant(t, db, env.tenantA, "school")
	ensureTenant(t, db, env.tenantB, "college")
	seed := func(email, tenant, role string, perms []string) (*p5Client, string) {
		ctx := context.Background()
		u, err := ident.CreateUser(ctx, email, "test-only-password", "Test User")
		if err != nil {
			t.Fatalf("seed user %s: %v", email, err)
		}
		env.users[email] = u.ID
		roles := []identity.RoleAssignment{{Role: role, ScopeType: "tenant", ScopeID: tenant, Permissions: perms}}
		if _, err := ident.CreateMembership(ctx, u.ID, tenant, roles, u.ID); err != nil {
			t.Fatalf("seed membership %s: %v", email, err)
		}
		return env.login(t, email), u.ID
	}
	env.adminA, _ = seed("p5-admin-a@example.test", env.tenantA, "institution_administrator", p5Perms())
	env.adminB, _ = seed("p5-admin-b@example.test", env.tenantB, "institution_administrator", p5Perms())
	env.readerA, _ = seed("p5-reader-a@example.test", env.tenantA, "teacher", p5ReadPerms())
	// Preset-only users: no explicit permissions, so the role
	// preset applies (identity.PermissionsFor). These are the
	// users the preset test exercises.
	env.adminPresetA, _ = seed("p5-admin-preset-a@example.test", env.tenantA, "institution_administrator", nil)
	env.accountantA, _ = seed("p5-accountant-a@example.test", env.tenantA, "accountant", nil)
	env.auditorA, _ = seed("p5-auditor-a@example.test", env.tenantA, "auditor", nil)
	env.parentPresetA, _ = seed("p5-parent-preset-a@example.test", env.tenantA, "parent", nil)
	return env
}

func (env *p5Env) do(t *testing.T, method, path string, body any, c *p5Client, csrf bool) *httptest.ResponseRecorder {
	t.Helper()
	return env.doKey(t, method, path, body, c, csrf, "")
}

func (env *p5Env) doKey(t *testing.T, method, path string, body any, c *p5Client, csrf bool, idemKey string) *httptest.ResponseRecorder {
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
	if idemKey != "" {
		req.Header.Set("Idempotency-Key", idemKey)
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

func (env *p5Env) login(t *testing.T, email string) *p5Client {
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
	c := &p5Client{csrf: lr.CSRFToken, sessionID: lr.Session.ID}
	for _, ck := range res.Result().Cookies() {
		switch ck.Name {
		case identity.CookieName:
			c.session = ck
			c.rawToken = ck.Value
		case "refresh_token":
			c.refresh = ck
		}
	}
	if c.session == nil || c.session.Value == "" {
		t.Fatal("login set no session cookie")
	}
	if c.refresh == nil || c.refresh.Value == "" {
		t.Fatal("login set no refresh cookie")
	}
	return c
}

func (env *p5Env) outboxCount(t *testing.T, tenant, eventType string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = $2`, tenant, eventType).Scan(&n); err != nil {
		t.Fatalf("outbox count: %v", err)
	}
	return n
}

func (env *p5Env) countRows(t *testing.T, table, tenant string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM `+table+` WHERE tenant_id = $1`, tenant).Scan(&n); err != nil {
		t.Fatalf("count rows %s: %v", table, err)
	}
	return n
}

func (env *p5Env) exec(t *testing.T, sql string, args ...any) {
	t.Helper()
	if _, err := env.db.Pool().Exec(context.Background(), sql, args...); err != nil {
		t.Fatalf("seed sql %q: %v", sql, err)
	}
}

func (env *p5Env) queryID(t *testing.T, sql string, args ...any) string {
	t.Helper()
	var id string
	if err := env.db.Pool().QueryRow(context.Background(), sql, args...).Scan(&id); err != nil {
		t.Fatalf("seed query %q: %v", sql, err)
	}
	return id
}

// --- Shared flow helpers (year / structure / student) ---

func (env *p5Env) mustYearTerm(t *testing.T, c *p5Client, yearName string) (institution.AcademicYear, institution.Term) {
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

func (env *p5Env) mustStructure(t *testing.T, c *p5Client, kind, name, code, yearID string) academics.AcademicStructure {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/academics/structures",
		map[string]any{"kind": kind, "name": name, "code": code, "academic_year_id": yearID}, c, true)
	mustStatus(t, res, http.StatusCreated, "create structure "+code)
	return decodeInto[academics.AcademicStructure](t, res, "structure")
}

func (env *p5Env) mustEnrolledStudent(t *testing.T, c *p5Client, structureID, yearID string) students.Student {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/admissions/applications",
		map[string]any{
			"applicant_first_name": "Asha", "applicant_last_name": "Singh",
			"date_of_birth": "2015-04-02", "applying_for_structure_id": structureID,
			"academic_year_id": yearID,
		}, c, true)
	mustStatus(t, res, http.StatusCreated, "create application")
	app := decodeInto[admissions.Application](t, res, "application")
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+app.ID+"/review",
		map[string]any{"notes": "Documents verified"}, c, true)
	mustStatus(t, res, http.StatusOK, "review application")
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+app.ID+"/decide",
		map[string]any{"decision": "accepted", "notes": "Meets criteria"}, c, true)
	mustStatus(t, res, http.StatusOK, "decide application")
	res = env.do(t, http.MethodPost, "/api/v1/admissions/applications/"+app.ID+"/enroll",
		map[string]any{}, c, true)
	mustStatus(t, res, http.StatusCreated, "enroll application")
	return decodeInto[students.Student](t, res, "enrolled student")
}

func (env *p5Env) mustStudentYear(t *testing.T, c *p5Client) (string, string) {
	t.Helper()
	year, _ := env.mustYearTerm(t, c, "2026-27")
	grade := env.mustStructure(t, c, "grade", "Grade 8", "G8", year.ID)
	st := env.mustEnrolledStudent(t, c, grade.ID, year.ID)
	return st.ID, year.ID
}

// --- Finance flow helpers ---

func (env *p5Env) mustFeeHead(t *testing.T, c *p5Client, code string) finance.FeeHead {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/finance/fee-heads",
		map[string]any{"category": "tuition", "code": code, "name": "Tuition Fees"}, c, true)
	mustStatus(t, res, http.StatusCreated, "create fee head "+code)
	return decodeInto[finance.FeeHead](t, res, "fee head")
}

func (env *p5Env) mustFeePlan(t *testing.T, c *p5Client, headID, yearID string, amount float64) finance.FeePlan {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/finance/fee-plans",
		map[string]any{"fee_head_id": headID, "academic_year_id": yearID,
			"name": "Annual Tuition", "amount": amount, "currency": "INR", "instalment_count": 2}, c, true)
	mustStatus(t, res, http.StatusCreated, "create fee plan")
	return decodeInto[finance.FeePlan](t, res, "fee plan")
}

func (env *p5Env) mustInvoice(t *testing.T, c *p5Client, key, studentID, yearID, planID string, lines []any) finance.Invoice {
	t.Helper()
	body := map[string]any{"student_id": studentID, "due_date": "2027-03-31", "lines": lines}
	if yearID != "" {
		body["academic_year_id"] = yearID
	}
	if planID != "" {
		body["fee_plan_id"] = planID
	}
	res := env.doKey(t, http.MethodPost, "/api/v1/finance/invoices", body, c, true, key)
	mustStatus(t, res, http.StatusCreated, "create invoice")
	return decodeInto[finance.Invoice](t, res, "invoice")
}

func (env *p5Env) getInvoice(t *testing.T, c *p5Client, invoiceID string) finance.Invoice {
	t.Helper()
	res := env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+invoiceID, nil, c, false)
	mustStatus(t, res, http.StatusOK, "get invoice")
	return decodeInto[finance.Invoice](t, res, "invoice")
}

func (env *p5Env) mustPayment(t *testing.T, c *p5Client, key, invoiceID, studentID string, amount float64, method string) finance.Payment {
	t.Helper()
	res := env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": invoiceID, "student_id": studentID,
			"amount": amount, "currency": "INR", "method": method}, c, true, key)
	mustStatus(t, res, http.StatusCreated, "record payment")
	return decodeInto[finance.Payment](t, res, "payment")
}

// --- Audit/log seed helpers (direct SQL, as the platform would write) ---

func (env *p5Env) seedAuditEvent(t *testing.T, tenant, domain, action, occurredAt, detailsJSON string) string {
	t.Helper()
	actor := env.users["p5-admin-a@example.test"]
	if tenant == env.tenantB {
		actor = env.users["p5-admin-b@example.test"]
	}
	var id string
	if err := env.db.Pool().QueryRow(context.Background(),
		`INSERT INTO audit_events (tenant_id, domain, action, actor_id, actor_type, details, occurred_at)
		 VALUES ($1, $2, $3, $4, 'user', $5, $6) RETURNING id::text`,
		tenant, domain, action, actor, detailsJSON, occurredAt).Scan(&id); err != nil {
		t.Fatalf("seed audit event: %v", err)
	}
	return id
}

func (env *p5Env) seedLog(t *testing.T, tenant, module, operation, severity, message, correlationID, errorCode, occurredAt string) string {
	t.Helper()
	var errCode any
	if errorCode != "" {
		errCode = errorCode
	}
	var id string
	if err := env.db.Pool().QueryRow(context.Background(),
		`INSERT INTO app_log_entries (tenant_id, module, operation, severity, message, correlation_id, error_code, occurred_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id::text`,
		tenant, module, operation, severity, message, correlationID, errCode, occurredAt).Scan(&id); err != nil {
		t.Fatalf("seed log entry: %v", err)
	}
	return id
}

// TestPhase5FeeToPaymentE2E is gate criterion (1): fee head ->
// fee plan -> fee schedule -> invoice -> concession -> payment
// (with Idempotency-Key replay returning the original) -> receipt
// -> ledger entries reconcile, and the refund path moves money
// back and recomputes totals.
func TestPhase5FeeToPaymentE2E(t *testing.T) {
	env := newP5Env(t)
	admin := env.adminA
	studentID, yearID := env.mustStudentYear(t, admin)

	// Missing Idempotency-Key on the money write is 400.
	res := env.do(t, http.MethodPost, "/api/v1/finance/invoices",
		map[string]any{"student_id": studentID, "due_date": "2027-03-31",
			"lines": []any{map[string]any{"amount": 100.0, "currency": "INR", "description": "Tuition", "source_type": "other"}}},
		admin, true)
	mustStatus(t, res, http.StatusBadRequest, "invoice without idempotency key")

	head := env.mustFeeHead(t, admin, "TUITION")
	plan := env.mustFeePlan(t, admin, head.ID, yearID, 10000)
	if plan.Amount != 10000 || plan.Currency != "INR" || plan.InstalmentCount != 2 {
		t.Fatalf("fee plan = %+v, want 10000 INR in 2 instalments", plan)
	}
	res = env.do(t, http.MethodPost, "/api/v1/finance/fee-schedules",
		map[string]any{"fee_plan_id": plan.ID, "name": "Term 1", "amount": 5000.0,
			"currency": "INR", "due_date": "2026-06-01", "sequence": 1}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create fee schedule")
	sched := decodeInto[finance.FeeSchedule](t, res, "fee schedule")
	if sched.Amount != 5000 || sched.Sequence != 1 {
		t.Fatalf("fee schedule = %+v, want 5000 at sequence 1", sched)
	}

	// Invoice total is the sum of its lines, nothing else.
	inv := env.mustInvoice(t, admin, "gate-p5-inv-1", studentID, yearID, plan.ID, []any{
		map[string]any{"amount": 6000.0, "currency": "INR", "description": "Tuition Term 1", "source_type": "fee_head"},
		map[string]any{"amount": 4000.0, "currency": "INR", "description": "Examination", "source_type": "examination_fee"},
	})
	if inv.TotalAmount != 10000 || inv.PaidAmount != 0 || inv.OutstandingAmount != 10000 || inv.Status != "issued" {
		t.Fatalf("invoice totals = %+v, want total 10000 paid 0 outstanding 10000 issued", inv)
	}
	var lineSum float64
	for _, l := range inv.Lines {
		lineSum += l.Amount
	}
	if len(inv.Lines) != 2 || lineSum != inv.TotalAmount {
		t.Fatalf("invoice lines sum = %v over %d lines, want 10000 over 2", lineSum, len(inv.Lines))
	}
	if inv.FeePlanID == nil || *inv.FeePlanID != plan.ID {
		t.Fatalf("invoice fee_plan_id = %v, want %s", inv.FeePlanID, plan.ID)
	}
	if env.outboxCount(t, env.tenantA, "finance.invoice.issued") != 1 {
		t.Fatal("finance.invoice.issued event is missing from the outbox")
	}

	// Concession: a standalone grant. It records and emits its
	// event, and it does not change the invoice totals: there is
	// no invoice-adjustment path for concessions.
	res = env.do(t, http.MethodPost, "/api/v1/finance/concessions",
		map[string]any{"student_id": studentID, "academic_year_id": yearID, "fee_head_id": head.ID,
			"type": "fixed_discount", "value_type": "fixed_amount", "value": 500.0, "reason": "Sibling discount"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create concession")
	conc := decodeInto[finance.Concession](t, res, "concession")
	if conc.Value != 500 || conc.Status != "active" {
		t.Fatalf("concession = %+v, want 500 active", conc)
	}
	if env.outboxCount(t, env.tenantA, "finance.concession.applied") != 1 {
		t.Fatal("finance.concession.applied event is missing from the outbox")
	}
	if after := env.getInvoice(t, admin, inv.ID); after.OutstandingAmount != 10000 {
		t.Fatalf("invoice outstanding after concession = %v, want 10000 (concessions do not adjust invoices)", after.OutstandingAmount)
	}

	// Overpaying is 400; paying more than outstanding never lands.
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": inv.ID, "student_id": studentID,
			"amount": 10000.01, "currency": "INR", "method": "cash"}, admin, true, "gate-p5-pay-over")
	mustStatus(t, res, http.StatusBadRequest, "overpayment rejected")

	// Partial payment: receipt issued, invoice partially paid.
	pay1 := env.mustPayment(t, admin, "gate-p5-pay-1", inv.ID, studentID, 4000, "upi")
	if pay1.Amount != 4000 || pay1.Status != "recorded" || pay1.ReceiptID == nil {
		t.Fatalf("payment = %+v, want 4000 recorded with a receipt", pay1)
	}
	res = env.do(t, http.MethodGet, "/api/v1/finance/receipts/"+*pay1.ReceiptID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get receipt")
	receipt := decodeInto[finance.Receipt](t, res, "receipt")
	if receipt.ReceiptNumber != "RCP-000001" || receipt.Amount != 4000 || receipt.InvoiceID != inv.ID {
		t.Fatalf("receipt = %+v, want RCP-000001 for 4000 on the invoice", receipt)
	}
	if after := env.getInvoice(t, admin, inv.ID); after.Status != "partially_paid" || after.PaidAmount != 4000 || after.OutstandingAmount != 6000 {
		t.Fatalf("invoice after partial payment = %+v, want partially_paid 4000/6000", after)
	}

	// Idempotent replay: same key, same body returns the
	// original payment with 200 and creates no second row or
	// receipt.
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": inv.ID, "student_id": studentID,
			"amount": 4000.0, "currency": "INR", "method": "upi"}, admin, true, "gate-p5-pay-1")
	mustStatus(t, res, http.StatusOK, "payment replay returns 200")
	replay := decodeInto[finance.Payment](t, res, "replayed payment")
	if replay.ID != pay1.ID {
		t.Fatalf("payment replay returned a different payment: %s vs %s", replay.ID, pay1.ID)
	}
	if n := env.countRows(t, "finance_payments", env.tenantA); n != 1 {
		t.Fatalf("payment rows after replay = %d, want 1", n)
	}
	if n := env.countRows(t, "finance_receipts", env.tenantA); n != 1 {
		t.Fatalf("receipt rows after payment replay = %d, want 1", n)
	}
	// Same key, different amount is 409 with the stable code.
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": inv.ID, "student_id": studentID,
			"amount": 4001.0, "currency": "INR", "method": "upi"}, admin, true, "gate-p5-pay-1")
	if res.Code != http.StatusConflict || decodeError(t, res) != "finance.idempotency_key_conflict" {
		t.Fatalf("payment replay with different amount = %d %s, want 409 finance.idempotency_key_conflict", res.Code, res.Body.String())
	}
	// Missing key on the money write is 400.
	res = env.do(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": inv.ID, "student_id": studentID,
			"amount": 100.0, "currency": "INR", "method": "cash"}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "payment without idempotency key")

	// Full payment settles the invoice: collected + outstanding
	// = invoiced while no refund exists.
	env.mustPayment(t, admin, "gate-p5-pay-2", inv.ID, studentID, 6000, "cash")
	if after := env.getInvoice(t, admin, inv.ID); after.Status != "paid" || after.PaidAmount != 10000 || after.OutstandingAmount != 0 {
		t.Fatalf("invoice after full payment = %+v, want paid 10000/0", after)
	}
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": inv.ID, "student_id": studentID,
			"amount": 1.0, "currency": "INR", "method": "cash"}, admin, true, "gate-p5-pay-3")
	if res.Code != http.StatusConflict || decodeError(t, res) != "finance.invoice_already_paid" {
		t.Fatalf("payment on paid invoice = %d %s, want 409 finance.invoice_already_paid", res.Code, res.Body.String())
	}

	// Ledger: invoice debit 10000, two payment credits, balance 0.
	res = env.do(t, http.MethodGet, "/api/v1/finance/ledger-entries?student_id="+studentID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list ledger entries")
	ledger := decodeInto[finance.LedgerEntryListResponse](t, res, "ledger")
	if len(ledger.Data) != 3 {
		t.Fatalf("ledger entries = %d, want 3", len(ledger.Data))
	}
	var debit, credit float64
	for _, e := range ledger.Data {
		debit += e.DebitAmount
		credit += e.CreditAmount
	}
	if debit != 10000 || credit != 10000 {
		t.Fatalf("ledger sums: debit %v credit %v, want 10000/10000", debit, credit)
	}
	if ledger.Data[0].BalanceAfter != 0 {
		t.Fatalf("ledger balance after = %v, want 0", ledger.Data[0].BalanceAfter)
	}
	// Reconciliation before the refund: the gate identity holds.
	res = env.do(t, http.MethodGet, "/api/v1/finance/reconciliation", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "reconciliation")
	recon := decodeInto[finance.ReconciliationSummary](t, res, "reconciliation")
	if recon.TotalInvoiced != 10000 || recon.TotalCollected != 10000 || recon.TotalOutstanding != 0 || recon.TotalRefunded != 0 {
		t.Fatalf("reconciliation = %+v, want invoiced 10000 collected 10000 outstanding 0 refunded 0", recon)
	}
	if recon.TotalCollected+recon.TotalOutstanding != recon.TotalInvoiced {
		t.Fatalf("reconciliation identity fails: collected %v + outstanding %v != invoiced %v",
			recon.TotalCollected, recon.TotalOutstanding, recon.TotalInvoiced)
	}
	types := map[string]bool{}
	for _, e := range []string{"finance.invoice.issued", "finance.payment.recorded", "finance.receipt.issued"} {
		if env.outboxCount(t, env.tenantA, e) == 0 {
			t.Fatalf("outbox event %s is missing", e)
		}
		types[e] = true
	}

	// Refund path: request, approve, money moves back, totals
	// recompute. A refund over the payment is 400.
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/refunds",
		map[string]any{"payment_id": pay1.ID, "student_id": studentID,
			"amount": 4001.0, "currency": "INR", "reason": "Too much"}, admin, true, "gate-p5-ref-big")
	mustStatus(t, res, http.StatusBadRequest, "refund exceeding payment")
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/refunds",
		map[string]any{"payment_id": pay1.ID, "student_id": studentID,
			"amount": 2000.0, "currency": "INR", "reason": "Duplicate charge"}, admin, true, "gate-p5-ref-1")
	mustStatus(t, res, http.StatusCreated, "request refund")
	ref := decodeInto[finance.Refund](t, res, "refund")
	if ref.Status != "requested" {
		t.Fatalf("refund status = %q, want requested", ref.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/finance/refunds/"+ref.ID+"/approve",
		map[string]any{"decision_note": "Verified"}, admin, true)
	mustStatus(t, res, http.StatusOK, "approve refund")
	approved := decodeInto[finance.Refund](t, res, "approved refund")
	if approved.Status != "approved" || approved.DecidedBy == nil {
		t.Fatalf("approved refund = %+v, want approved with a decider", approved)
	}
	// Drift (recorded, not fixed here — Gate Finding 1): the
	// contract's 409 example promises
	// finance.refund_already_decided, but the live service
	// returns finance.refund_not_requested on a second decide.
	// The gate asserts the live 409 behaviour; the money still
	// does not move twice (the invoice totals below are read
	// after this attempt).
	res = env.do(t, http.MethodPost, "/api/v1/finance/refunds/"+ref.ID+"/approve", nil, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "finance.refund_not_requested" {
		t.Fatalf("approve refund twice = %d %s, want 409 finance.refund_not_requested", res.Code, res.Body.String())
	}
	if after := env.getInvoice(t, admin, inv.ID); after.Status != "partially_paid" || after.PaidAmount != 8000 || after.OutstandingAmount != 2000 {
		t.Fatalf("invoice after refund approval = %+v, want partially_paid 8000/2000", after)
	}
	if env.outboxCount(t, env.tenantA, "finance.refund.approved") != 1 {
		t.Fatal("finance.refund.approved event is missing from the outbox")
	}
	// Ledger after the refund: the refund debit joins the book,
	// debit 12000 against credit 10000, balance back to 2000.
	res = env.do(t, http.MethodGet, "/api/v1/finance/ledger-entries?student_id="+studentID, nil, admin, false)
	ledger = decodeInto[finance.LedgerEntryListResponse](t, res, "ledger after refund")
	if len(ledger.Data) != 4 {
		t.Fatalf("ledger entries after refund = %d, want 4", len(ledger.Data))
	}
	debit, credit = 0, 0
	for _, e := range ledger.Data {
		debit += e.DebitAmount
		credit += e.CreditAmount
	}
	if debit != 12000 || credit != 10000 {
		t.Fatalf("ledger sums after refund: debit %v credit %v, want 12000/10000", debit, credit)
	}
	if ledger.Data[0].BalanceAfter != 2000 {
		t.Fatalf("ledger balance after refund = %v, want 2000", ledger.Data[0].BalanceAfter)
	}
	// Reconciliation after the refund: collected stays gross, so
	// the net identity is collected - refunded + outstanding =
	// invoiced.
	res = env.do(t, http.MethodGet, "/api/v1/finance/reconciliation", nil, admin, false)
	recon = decodeInto[finance.ReconciliationSummary](t, res, "reconciliation after refund")
	if recon.TotalInvoiced != 10000 || recon.TotalCollected != 10000 || recon.TotalOutstanding != 2000 || recon.TotalRefunded != 2000 {
		t.Fatalf("reconciliation after refund = %+v, want invoiced 10000 collected 10000 outstanding 2000 refunded 2000", recon)
	}
	if recon.TotalCollected-recon.TotalRefunded+recon.TotalOutstanding != recon.TotalInvoiced {
		t.Fatalf("net reconciliation identity fails: %v - %v + %v != %v",
			recon.TotalCollected, recon.TotalRefunded, recon.TotalOutstanding, recon.TotalInvoiced)
	}
}

// TestPhase5LedgerAndAuditExports is gate criterion (2): the
// analytics finance export carries the seeded invoice rows with
// correct totals, the audit export carries the seeded audit rows
// and no secret, and cross-tenant downloads return 404, never
// another tenant's rows.
func TestPhase5LedgerAndAuditExports(t *testing.T) {
	env := newP5Env(t)
	admin := env.adminA
	adminB := env.adminB
	studentID, yearID := env.mustStudentYear(t, admin)
	inv := env.mustInvoice(t, admin, "gate-p5-exp-inv", studentID, yearID, "", []any{
		map[string]any{"amount": 2500.0, "currency": "INR", "description": "Tuition", "source_type": "fee_head"},
	})
	env.mustPayment(t, admin, "gate-p5-exp-pay", inv.ID, studentID, 1000, "upi")
	// A second invoice in tenant B must never appear in tenant
	// A's export.
	studentB, yearB := env.mustStudentYear(t, adminB)
	invB := env.mustInvoice(t, adminB, "gate-p5-exp-inv-b", studentB, yearB, "", []any{
		map[string]any{"amount": 777.0, "currency": "INR", "description": "Other tenant", "source_type": "other"},
	})
	_ = invB

	// Analytics export, scope finance: header + the one tenant-A
	// invoice row, totals matching the ledger read.
	res := env.do(t, http.MethodPost, "/api/v1/analytics/exports",
		map[string]any{"format": "csv", "scope": "finance"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "request finance export")
	job := decodeInto[analytics.ExportJob](t, res, "export job")
	if job.Status != "succeeded" || job.FileSizeBytes == nil || *job.FileSizeBytes <= 0 || job.DownloadURL == nil {
		t.Fatalf("export job = %+v, want succeeded with size and download url", job)
	}
	if env.outboxCount(t, env.tenantA, "analytics.export.completed") != 1 {
		t.Fatal("analytics.export.completed event is missing from the outbox")
	}
	res = env.do(t, http.MethodGet, "/api/v1/analytics/exports/"+job.ID+"/download", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "download finance export")
	if ct := res.Header().Get("Content-Type"); ct != "text/csv" {
		t.Fatalf("export content type = %q, want text/csv", ct)
	}
	csvBody := res.Body.String()
	lines := strings.Split(strings.TrimSpace(csvBody), "\n")
	if len(lines) != 2 {
		t.Fatalf("finance csv lines = %d, want header + 1 invoice row:\n%s", len(lines), csvBody)
	}
	if lines[0] != "invoice_id,invoice_number,student_id,total_amount,paid_amount,outstanding_amount,currency,status,due_date" {
		t.Fatalf("finance csv header = %q", lines[0])
	}
	if !strings.Contains(csvBody, inv.InvoiceNumber) || !strings.Contains(csvBody, "2500.00") ||
		!strings.Contains(csvBody, "1000.00") || !strings.Contains(csvBody, "1500.00") {
		t.Fatalf("finance csv missing the invoice row or its totals:\n%s", csvBody)
	}
	if strings.Contains(csvBody, invB.ID) {
		t.Fatalf("finance csv leaks the tenant B invoice id:\n%s", csvBody)
	}
	// Invoice numbers are monotonic per tenant, so both tenants
	// legitimately number their first invoice INV-000001; the
	// leak check above uses the tenant B invoice UUID, which
	// must never appear.
	// PDF is out of scope: 400, never a PDF.
	res = env.do(t, http.MethodPost, "/api/v1/analytics/exports",
		map[string]any{"format": "pdf", "scope": "finance"}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "pdf export is out of scope")
	// Cross-tenant download and get are 404; tenant B's own list
	// holds only its export.
	res = env.do(t, http.MethodGet, "/api/v1/analytics/exports/"+job.ID+"/download", nil, adminB, false)
	expect404(t, res, "cross-tenant export download")
	res = env.do(t, http.MethodGet, "/api/v1/analytics/exports/"+job.ID, nil, adminB, false)
	expect404(t, res, "cross-tenant export get")
	res = env.do(t, http.MethodGet, "/api/v1/analytics/exports", nil, adminB, false)
	mustStatus(t, res, http.StatusOK, "tenant B export list")
	exportsB := decodeInto[analytics.ExportJobListResponse](t, res, "tenant B exports")
	if len(exportsB.Data) != 0 {
		t.Fatalf("tenant B export list = %d rows, want 0", len(exportsB.Data))
	}

	// Audit export: seeded rows, redaction, tenant scoping.
	env.seedAuditEvent(t, env.tenantA, "finance", "finance.payment.recorded", "2026-12-07T09:00:00Z",
		`{"api_key":"sk-live-GATE-SECRET-7X","invoice_id":"`+inv.ID+`"}`)
	env.seedAuditEvent(t, env.tenantA, "hostel", "hostel.bed.allocated", "2026-12-07T10:00:00Z", `{}`)
	env.seedAuditEvent(t, env.tenantB, "finance", "finance.payment.recorded", "2026-12-07T09:00:00Z",
		`{"api_key":"sk-live-OTHER-TENANT-SECRET"}`)
	res = env.do(t, http.MethodPost, "/api/v1/audit/exports",
		map[string]any{"scope": "audit_events", "format": "csv", "filters": map[string]any{"domain": "finance"}}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create audit export")
	auditJob := decodeInto[loganalyzer.AuditExportJob](t, res, "audit export job")
	if auditJob.Status != "succeeded" || auditJob.RecordCount == nil || *auditJob.RecordCount != 1 {
		t.Fatalf("audit export job = %+v, want succeeded with 1 record", auditJob)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/exports/"+auditJob.ID+"/download", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "download audit export")
	auditCSV := res.Body.String()
	if strings.Contains(auditCSV, "sk-live-GATE-SECRET-7X") {
		t.Fatalf("audit export CSV leaks the seeded secret: %q", auditCSV)
	}
	if strings.Contains(auditCSV, "sk-live-OTHER-TENANT-SECRET") || strings.Contains(auditCSV, "hostel.bed.allocated") {
		t.Fatalf("audit export CSV leaks another tenant or an unfiltered row: %q", auditCSV)
	}
	if !strings.Contains(auditCSV, "[redacted]") || !strings.Contains(auditCSV, "finance.payment.recorded") {
		t.Fatalf("audit export CSV missing redaction or the expected row: %q", auditCSV)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/exports/"+auditJob.ID+"/download", nil, adminB, false)
	expect404(t, res, "cross-tenant audit export download")
	// Every export writes its own audit trail row.
	var trail int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM audit_events WHERE tenant_id = $1 AND action = 'audit.export.requested'`, env.tenantA).Scan(&trail); err != nil || trail != 1 {
		t.Fatalf("audit trail export records = %d, want 1, err %v", trail, err)
	}
}

// p5SeedAnalyticsRows inserts the records every dashboard
// reconciles against, following the U5 reconciliation pattern in
// internal/domains/analytics/analytics_db_test.go with fresh
// seeds: 3 enrolled, 1 transferred, 1 withdrawn student; 2
// enrolled applications; 1 transfer change and 1 withdrawal
// change; 2 attendance sessions with 2 present, 1 absent, 1
// late; 1 published assessment with marks 80, 40 and one absent;
// 2 live invoices (1000.00 and 500.00) with one 600.00 payment;
// 4 hostel beds with 2 occupied, 1 pending application, 1
// approved out-pass, 1 open ticket.
func (env *p5Env) p5SeedAnalyticsRows(t *testing.T) (yearID, termID string, students map[string]string) {
	t.Helper()
	A := env.tenantA
	students = map[string]string{}
	yearID = env.queryID(t,
		`INSERT INTO academic_years (tenant_id, name, starts_on, ends_on, status)
		 VALUES ($1, '2026-27', '2026-04-01', '2027-03-31', 'active') RETURNING id::text`, A)
	termID = env.queryID(t,
		`INSERT INTO terms (tenant_id, academic_year_id, name, starts_on, ends_on, status)
		 VALUES ($1, $2, 'Term 1', '2026-04-01', '2026-09-30', 'active') RETURNING id::text`, A, yearID)
	mkStudent := func(key, adm, status string) {
		id := env.queryID(t,
			`INSERT INTO students (tenant_id, admission_number, first_name, last_name,
			 date_of_birth, structure_id, academic_year_id, enrollment_status)
			 VALUES ($1, $2, 'First', 'Last', '2010-05-01', gen_random_uuid(), $3, $4) RETURNING id::text`,
			A, adm, yearID, status)
		students[key] = id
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
			A, yearID, st)
	}
	env.exec(t,
		`INSERT INTO student_status_changes (tenant_id, student_id, change_type, to_academic_year_id, effective_on)
		 VALUES ($1, $2, 'transferred', $3, '2026-06-01')`, A, students["s4"], yearID)
	env.exec(t,
		`INSERT INTO student_status_changes (tenant_id, student_id, change_type, to_academic_year_id, effective_on)
		 VALUES ($1, $2, 'withdrawn', $3, '2026-06-01')`, A, students["s5"], yearID)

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
	mark(sess1, students["s1"], "present")
	mark(sess1, students["s2"], "absent")
	mark(sess2, students["s1"], "late")
	mark(sess2, students["s3"], "present")
	env.exec(t,
		`INSERT INTO outbox_events (event_id, event_type, event_version, tenant_id, occurred_at, correlation_id, payload, status)
		 VALUES ($1, 'attendance.absence.escalated', 1, $2, now(), 'test', '{}', 'pending')`,
		testUUID(), A)

	scheme := env.queryID(t,
		`INSERT INTO grading_schemes (tenant_id, name, boundaries, pass_percentage, academic_year_id)
		 VALUES ($1, 'Percent', '[]', 50, $2) RETURNING id::text`, A, yearID)
	assessmentID := env.queryID(t,
		`INSERT INTO assessments (tenant_id, title, kind, subject_id, structure_id, term_id,
		 grading_scheme_id, max_marks, held_on, status)
		 VALUES ($1, 'Half Yearly', 'exam', gen_random_uuid(), gen_random_uuid(), $2, $3, 100, '2026-09-15', 'published')
		 RETURNING id::text`, A, termID, scheme)
	env.exec(t,
		`INSERT INTO assessments (tenant_id, title, kind, subject_id, structure_id, term_id,
		 grading_scheme_id, max_marks, held_on, status)
		 VALUES ($1, 'Unit Test', 'test', gen_random_uuid(), gen_random_uuid(), $2, $3, 100, '2026-07-15', 'draft')`,
		A, termID, scheme)
	addMark := func(student string, marks *float64, status string) {
		env.exec(t,
			`INSERT INTO marks (tenant_id, assessment_id, student_id, marks, status)
			 VALUES ($1, $2, $3, $4, $5)`, A, assessmentID, student, marks, status)
	}
	m80, m40 := 80.0, 40.0
	addMark(students["s1"], &m80, "present")
	addMark(students["s2"], &m40, "present")
	addMark(students["s3"], nil, "absent")

	inv1 := env.queryID(t,
		`INSERT INTO finance_invoices (tenant_id, student_id, academic_year_id, invoice_number,
		 status, total_amount_minor, paid_amount_minor, outstanding_amount_minor, currency, due_date)
		 VALUES ($1, $2, $3, 'INV-001', 'partially_paid', 100000, 60000, 40000, 'INR', '2027-03-31')
		 RETURNING id::text`, A, students["s1"], yearID)
	env.queryID(t,
		`INSERT INTO finance_invoices (tenant_id, student_id, academic_year_id, invoice_number,
		 status, total_amount_minor, paid_amount_minor, outstanding_amount_minor, currency, due_date)
		 VALUES ($1, $2, $3, 'INV-002', 'overdue', 50000, 0, 50000, 'INR', '2020-01-01')
		 RETURNING id::text`, A, students["s2"], yearID)
	env.exec(t,
		`INSERT INTO finance_invoices (tenant_id, student_id, academic_year_id, invoice_number,
		 status, total_amount_minor, paid_amount_minor, outstanding_amount_minor, currency, due_date)
		 VALUES ($1, $2, $3, 'INV-003', 'void', 999999, 0, 0, 'INR', '2027-03-31')`,
		A, students["s3"], yearID)
	env.exec(t,
		`INSERT INTO finance_payments (tenant_id, invoice_id, student_id, amount_minor, currency, method, status)
		 VALUES ($1, $2, $3, 60000, 'INR', 'upi', 'recorded')`, A, inv1, students["s1"])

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
		 VALUES ($1, $2, $3, $4, 'submitted')`, A, students["s1"], yearID, building)
	env.exec(t,
		`INSERT INTO hostel_applications (tenant_id, student_id, academic_year_id, building_id, status)
		 VALUES ($1, $2, $3, $4, 'approved')`, A, students["s2"], yearID, building)
	alloc := env.queryID(t,
		`INSERT INTO hostel_allocations (tenant_id, student_id, bed_id, building_id, room_id, academic_year_id, status, check_in_at)
		 VALUES ($1, $2, $3, $4, $5, $6, 'active', now()) RETURNING id::text`,
		A, students["s1"], beds[0], building, room, yearID)
	env.exec(t,
		`INSERT INTO hostel_out_passes (tenant_id, student_id, allocation_id, reason, leave_at, expected_return_at, status)
		 VALUES ($1, $2, $3, 'Home visit', now(), now() + interval '1 day', 'approved')`,
		A, students["s1"], alloc)
	env.exec(t,
		`INSERT INTO hostel_out_passes (tenant_id, student_id, allocation_id, reason, leave_at, expected_return_at, status)
		 VALUES ($1, $2, $3, 'Home visit', now(), now() + interval '1 day', 'requested')`,
		A, students["s1"], alloc)
	env.exec(t,
		`INSERT INTO hostel_tickets (tenant_id, student_id, building_id, room_id, category, title, description, status)
		 VALUES ($1, $2, $3, $4, 'plumbing', 'Leak', 'Tap leaks', 'open')`,
		A, students["s1"], building, room)
	env.exec(t,
		`INSERT INTO hostel_tickets (tenant_id, student_id, building_id, room_id, category, title, description, status)
		 VALUES ($1, $2, $3, $4, 'plumbing', 'Fixed', 'Tap fixed', 'resolved')`,
		A, students["s1"], building, room)
	env.exec(t,
		`INSERT INTO audit_events (tenant_id, domain, action, actor_type, occurred_at)
		 VALUES ($1, 'finance', 'invoice.issued', 'system', now())`, A)
	return yearID, termID, students
}

// TestPhase5AnalyticsReconciliation is gate criterion (3): every
// dashboard number equals the underlying seeded records, a report
// run counts the seeded rows, and the finance export carries the
// seeded invoice rows.
func TestPhase5AnalyticsReconciliation(t *testing.T) {
	env := newP5Env(t)
	admin := env.adminA
	yearID, _, _ := env.p5SeedAnalyticsRows(t)

	res := env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/enrollment", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "enrollment dashboard")
	enr := decodeInto[analytics.EnrollmentDashboard](t, res, "enrollment dashboard")
	if enr.TotalStudents != 3 || enr.NewEnrolments != 2 || enr.TransfersIn != 1 || enr.TransfersOut != 1 || enr.Withdrawals != 1 {
		t.Fatalf("enrollment = %+v, want total 3 new 2 transfers 1/1 withdrawals 1", enr)
	}
	if enr.TenantID != env.tenantA {
		t.Fatalf("enrollment tenant = %q, want %q", enr.TenantID, env.tenantA)
	}
	res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/enrollment?academic_year_id="+yearID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "enrollment dashboard by year")
	enr = decodeInto[analytics.EnrollmentDashboard](t, res, "enrollment dashboard by year")
	if enr.TotalStudents != 3 || enr.AcademicYearID == nil || *enr.AcademicYearID != yearID {
		t.Fatalf("enrollment by year = %+v, want total 3 and year echoed", enr)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/attendance", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "attendance dashboard")
	att := decodeInto[analytics.AttendanceDashboard](t, res, "attendance dashboard")
	if att.Sessions != 2 || att.Present != 2 || att.Absent != 1 || att.Late != 1 || att.AttendanceRate != 0.5 || att.EscalatedAbsences != 1 {
		t.Fatalf("attendance = %+v, want sessions 2 present 2 absent 1 late 1 rate 0.5 escalated 1", att)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/academic", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "academic dashboard")
	acad := decodeInto[analytics.AcademicDashboard](t, res, "academic dashboard")
	if acad.Assessments != 2 || acad.AbsentMarks != 1 || acad.PublishedResults != 3 || acad.PassRate != 0.5 {
		t.Fatalf("academic = %+v, want assessments 2 absent 1 published 3 pass 0.5", acad)
	}
	if acad.AverageScore == nil || *acad.AverageScore != 60 {
		t.Fatalf("academic average = %v, want 60 (absent mark excluded, not averaged as zero)", acad.AverageScore)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/finance", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "finance dashboard")
	fin := decodeInto[analytics.FinanceDashboard](t, res, "finance dashboard")
	if fin.TotalInvoiced != 1500 || fin.TotalCollected != 600 || fin.TotalOutstanding != 900 || fin.TotalOverdue != 500 || fin.CollectionRate != 0.4 || fin.Currency != "INR" {
		t.Fatalf("finance = %+v, want invoiced 1500 collected 600 outstanding 900 overdue 500 rate 0.4 INR (void invoice excluded)", fin)
	}
	// The finance dashboard agrees with the finance
	// reconciliation endpoint over the same seeded rows.
	res = env.do(t, http.MethodGet, "/api/v1/finance/reconciliation", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "finance reconciliation")
	recon := decodeInto[finance.ReconciliationSummary](t, res, "reconciliation")
	if recon.TotalInvoiced != fin.TotalInvoiced || recon.TotalCollected != fin.TotalCollected ||
		recon.TotalOutstanding != fin.TotalOutstanding || recon.TotalOverdue != fin.TotalOverdue {
		t.Fatalf("reconciliation %+v disagrees with finance dashboard %+v", recon, fin)
	}

	res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/hostel", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "hostel dashboard")
	hos := decodeInto[analytics.HostelDashboard](t, res, "hostel dashboard")
	if hos.TotalBeds != 4 || hos.OccupiedBeds != 2 || hos.OccupancyRate != 0.5 || hos.PendingApplications != 1 || hos.ActiveOutpasses != 1 || hos.OpenTickets != 1 {
		t.Fatalf("hostel = %+v, want beds 4 occupied 2 rate 0.5 pending 1 outpasses 1 tickets 1", hos)
	}

	// Report run counts the seeded enrolled students, and the
	// finance export carries all three seeded invoice rows.
	res = env.do(t, http.MethodPost, "/api/v1/analytics/reports",
		map[string]any{"name": "Enrolment", "scope": "enrollment",
			"filters": map[string]any{"status": "enrolled"}}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create report")
	rep := decodeInto[analytics.ReportDefinition](t, res, "report")
	res = env.do(t, http.MethodPost, "/api/v1/analytics/reports/"+rep.ID+"/run", nil, admin, true)
	mustStatus(t, res, http.StatusCreated, "run report")
	run := decodeInto[analytics.ReportRun](t, res, "report run")
	if run.Status != "succeeded" || run.RowCount == nil || *run.RowCount != 3 {
		t.Fatalf("run = %+v, want succeeded with row_count 3 (enrolled students)", run)
	}
	if env.outboxCount(t, env.tenantA, "analytics.report.generated") != 1 {
		t.Fatal("analytics.report.generated event is missing from the outbox")
	}
	res = env.do(t, http.MethodPost, "/api/v1/analytics/reports",
		map[string]any{"name": "Finance", "scope": "finance"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create finance report for export")
	finRep := decodeInto[analytics.ReportDefinition](t, res, "finance report")
	res = env.do(t, http.MethodPost, "/api/v1/analytics/exports",
		map[string]any{"format": "csv", "scope": "finance", "report_id": finRep.ID}, admin, true)
	mustStatus(t, res, http.StatusCreated, "request finance export")
	job := decodeInto[analytics.ExportJob](t, res, "export job")
	res = env.do(t, http.MethodGet, "/api/v1/analytics/exports/"+job.ID+"/download", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "download finance export")
	csvBody := res.Body.String()
	lines := strings.Split(strings.TrimSpace(csvBody), "\n")
	if len(lines) != 4 {
		t.Fatalf("csv lines = %d, want header + 3 invoice rows:\n%s", len(lines), csvBody)
	}
	if !strings.Contains(csvBody, "INV-001") || !strings.Contains(csvBody, "1000.00") || !strings.Contains(csvBody, "INV-002") {
		t.Fatalf("csv missing the seeded invoice rows:\n%s", csvBody)
	}
}

// TestPhase5LogIngestionAndSearch is gate criterion (4): seeded
// app-log and audit rows are searchable and filterable, one
// correlation id traces across logs and audit events, redaction
// holds in CSV output, the tables are append-only, and there is
// no public ingestion write endpoint.
func TestPhase5LogIngestionAndSearch(t *testing.T) {
	env := newP5Env(t)
	admin := env.adminA
	adminB := env.adminB
	ev1 := env.seedAuditEvent(t, env.tenantA, "finance", "finance.payment.recorded", "2026-12-07T09:00:00Z", `{"correlation_id":"corr-gate-1"}`)
	env.seedAuditEvent(t, env.tenantA, "finance", "finance.invoice.issued", "2026-12-07T09:30:00Z", `{}`)
	env.seedAuditEvent(t, env.tenantA, "hostel", "hostel.bed.allocated", "2026-12-07T10:00:00Z", `{}`)
	env.seedAuditEvent(t, env.tenantB, "finance", "finance.payment.recorded", "2026-12-07T09:00:00Z", `{}`)
	env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "error", "payment failed for invoice", "corr-gate-1", "finance.payment_failed", "2026-12-07T09:00:00Z")
	env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "error", "payment failed again", "corr-gate-2", "finance.payment_failed", "2026-12-07T09:30:00Z")
	env.seedLog(t, env.tenantA, "hostel", "hostel.bed.allocated", "info", "bed allocated", "corr-gate-1", "", "2026-12-07T10:00:00Z")
	env.seedLog(t, env.tenantB, "finance", "finance.payment.recorded", "error", "other tenant failure", "corr-gate-1", "finance.payment_failed", "2026-12-07T09:00:00Z")

	// Search: severity, module, correlation id, free text, paging.
	res := env.do(t, http.MethodGet, "/api/v1/audit/logs?severity=error", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "search logs by severity")
	list := decodeInto[loganalyzer.AppLogEntryListResponse](t, res, "error logs")
	if list.Pagination.TotalItems != 2 {
		t.Fatalf("error logs total = %d, want 2", list.Pagination.TotalItems)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs?module=hostel", nil, admin, false)
	list = decodeInto[loganalyzer.AppLogEntryListResponse](t, res, "hostel logs")
	if list.Pagination.TotalItems != 1 || list.Data[0].Module != "hostel" {
		t.Fatalf("hostel logs = %+v, want 1", list.Data)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs?correlation_id=corr-gate-1", nil, admin, false)
	list = decodeInto[loganalyzer.AppLogEntryListResponse](t, res, "correlation logs")
	if list.Pagination.TotalItems != 2 {
		t.Fatalf("correlation logs total = %d, want 2 (tenant B row must not leak)", list.Pagination.TotalItems)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs?q=payment+failed", nil, admin, false)
	list = decodeInto[loganalyzer.AppLogEntryListResponse](t, res, "free-text logs")
	if list.Pagination.TotalItems != 2 {
		t.Fatalf("free-text logs total = %d, want 2", list.Pagination.TotalItems)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs?page=2&page_size=1", nil, admin, false)
	list = decodeInto[loganalyzer.AppLogEntryListResponse](t, res, "paged logs")
	if list.Pagination.TotalItems != 3 || list.Pagination.TotalPages != 3 || len(list.Data) != 1 {
		t.Fatalf("paged logs = %+v, want page 2 of 3 with 1 row", list.Pagination)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs?severity=fatal", nil, admin, false)
	mustStatus(t, res, http.StatusBadRequest, "invalid severity")
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs", nil, nil, false)
	expect401(t, res, "unauthenticated search logs")
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs", nil, env.readerA, false)
	mustStatus(t, res, http.StatusOK, "reader with log.read searches logs")

	// Audit events: domain/action filter, actor+time filter, get.
	res = env.do(t, http.MethodGet, "/api/v1/audit/events", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list audit events")
	events := decodeInto[loganalyzer.AuditEventListResponse](t, res, "audit events")
	if events.Pagination.TotalItems != 3 {
		t.Fatalf("audit events total = %d, want 3 (tenant B row must not leak)", events.Pagination.TotalItems)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/events?domain=finance&action=finance.payment.recorded", nil, admin, false)
	events = decodeInto[loganalyzer.AuditEventListResponse](t, res, "filtered audit events")
	if events.Pagination.TotalItems != 1 || events.Data[0].ID != ev1 {
		t.Fatalf("filtered audit events = %+v, want only %s", events.Data, ev1)
	}
	actorA := env.users["p5-admin-a@example.test"]
	res = env.do(t, http.MethodGet, "/api/v1/audit/events?actor_id="+actorA+"&from=2026-12-07T09:15:00Z&to=2026-12-07T10:00:00Z", nil, admin, false)
	events = decodeInto[loganalyzer.AuditEventListResponse](t, res, "actor+time audit events")
	if events.Pagination.TotalItems != 2 {
		t.Fatalf("actor+time audit events total = %d, want 2", events.Pagination.TotalItems)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/events/"+ev1, nil, adminB, false)
	expect404(t, res, "cross-tenant get audit event")

	// Correlation trace: one id across logs and audit events, in
	// time order, tenant-scoped.
	res = env.do(t, http.MethodGet, "/api/v1/audit/correlation/corr-gate-1", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get correlation trace")
	trace := decodeInto[loganalyzer.CorrelationTrace](t, res, "correlation trace")
	if len(trace.LogEntries) != 2 || len(trace.AuditEvents) != 1 {
		t.Fatalf("trace = %d logs + %d events, want 2 + 1", len(trace.LogEntries), len(trace.AuditEvents))
	}
	if !trace.LogEntries[0].OccurredAt.Before(trace.LogEntries[1].OccurredAt) {
		t.Fatal("trace log entries are not in time order")
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/correlation/corr-missing", nil, admin, false)
	mustStatus(t, res, http.StatusNotFound, "unknown correlation trace")
	// corr-gate-2 exists only in tenant A: tenant B sees 404.
	res = env.do(t, http.MethodGet, "/api/v1/audit/correlation/corr-gate-2", nil, adminB, false)
	mustStatus(t, res, http.StatusNotFound, "cross-tenant correlation trace")
	// corr-gate-1 also exists in tenant B as its own row: the
	// tenant B trace returns only that row, never tenant A's.
	res = env.do(t, http.MethodGet, "/api/v1/audit/correlation/corr-gate-1", nil, adminB, false)
	mustStatus(t, res, http.StatusOK, "tenant B correlation trace for its own row")
	traceB := decodeInto[loganalyzer.CorrelationTrace](t, res, "tenant B correlation trace")
	if len(traceB.LogEntries) != 1 || len(traceB.AuditEvents) != 0 {
		t.Fatalf("tenant B trace = %d logs + %d events, want 1 + 0", len(traceB.LogEntries), len(traceB.AuditEvents))
	}
	if traceB.LogEntries[0].Message != "other tenant failure" {
		t.Fatalf("tenant B trace log = %q, want its own row only", traceB.LogEntries[0].Message)
	}

	// Append-only triggers reject mutation of both tables.
	ctx := context.Background()
	if _, err := env.db.Pool().Exec(ctx,
		`UPDATE audit_events SET action = 'tampered' WHERE id = $1`, ev1); err == nil {
		t.Fatal("UPDATE audit_events succeeded, want the append-only trigger to reject it")
	} else if !strings.Contains(err.Error(), "append-only") {
		t.Fatalf("UPDATE audit_events error = %v, want it to mention append-only", err)
	}
	if _, err := env.db.Pool().Exec(ctx,
		`DELETE FROM audit_events WHERE id = $1`, ev1); err == nil {
		t.Fatal("DELETE audit_events succeeded, want the append-only trigger to reject it")
	}
	logID := env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "info", "payment ok", "corr-gate-9", "", "2026-12-07T09:00:00Z")
	if _, err := env.db.Pool().Exec(ctx,
		`UPDATE app_log_entries SET message = 'tampered' WHERE id = $1`, logID); err == nil {
		t.Fatal("UPDATE app_log_entries succeeded, want the append-only trigger to reject it")
	} else if !strings.Contains(err.Error(), "append-only") {
		t.Fatalf("UPDATE app_log_entries error = %v, want it to mention append-only", err)
	}
	if _, err := env.db.Pool().Exec(ctx,
		`DELETE FROM app_log_entries WHERE id = $1`, logID); err == nil {
		t.Fatal("DELETE app_log_entries succeeded, want the append-only trigger to reject it")
	}

	// No public ingestion write endpoint: every mutation-shaped
	// call is 404 or 405 and writes no row.
	for _, tc := range []struct{ method, path string }{
		{"POST", "/api/v1/audit/logs"},
		{"POST", "/api/v1/audit/events"},
		{"PATCH", "/api/v1/audit/events/11111111-1111-1111-1111-111111111111"},
		{"DELETE", "/api/v1/audit/events/11111111-1111-1111-1111-111111111111"},
		{"PATCH", "/api/v1/audit/logs/11111111-1111-1111-1111-111111111111"},
		{"DELETE", "/api/v1/audit/logs/11111111-1111-1111-1111-111111111111"},
	} {
		res := env.do(t, tc.method, tc.path, map[string]any{"message": "injected"}, admin, true)
		if res.Code != http.StatusNotFound && res.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s %s: status %d, want 404 or 405 (no ingestion or mutation route)", tc.method, tc.path, res.Code)
		}
	}
	var injected int
	if err := env.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM app_log_entries WHERE message = 'injected'`).Scan(&injected); err != nil || injected != 0 {
		t.Fatalf("injected log rows = %d, want 0", injected)
	}

	// Redaction holds in CSV output: seed a fake secret in both
	// a details object and a log message, then assert it never
	// appears in either export.
	env.seedAuditEvent(t, env.tenantA, "finance", "finance.payment.recorded", "2026-12-07T11:00:00Z",
		`{"api_key":"sk-live-GATE-SECRET-9Z","invoice_id":"inv-gate"}`)
	env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "error", "payment failed password=hunter2-gate-secret", "corr-gate-3", "finance.payment_failed", "2026-12-07T11:00:00Z")
	res = env.do(t, http.MethodPost, "/api/v1/audit/exports",
		map[string]any{"scope": "audit_events", "format": "csv", "filters": map[string]any{"domain": "finance"}}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create audit export for redaction")
	job := decodeInto[loganalyzer.AuditExportJob](t, res, "audit export job")
	res = env.do(t, http.MethodGet, "/api/v1/audit/exports/"+job.ID+"/download", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "download audit export for redaction")
	auditCSV := res.Body.String()
	if strings.Contains(auditCSV, "sk-live-GATE-SECRET-9Z") {
		t.Fatalf("audit export CSV leaks the seeded secret: %q", auditCSV)
	}
	if !strings.Contains(auditCSV, "[redacted]") || !strings.Contains(auditCSV, "finance.payment.recorded") {
		t.Fatalf("audit export CSV missing redaction or the expected row: %q", auditCSV)
	}
	res = env.do(t, http.MethodPost, "/api/v1/audit/exports",
		map[string]any{"scope": "app_logs", "format": "csv"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create log export for redaction")
	job = decodeInto[loganalyzer.AuditExportJob](t, res, "log export job")
	res = env.do(t, http.MethodGet, "/api/v1/audit/exports/"+job.ID+"/download", nil, admin, false)
	logCSV := res.Body.String()
	if strings.Contains(logCSV, "hunter2-gate-secret") || strings.Contains(logCSV, "other-secret-value") {
		t.Fatalf("log export CSV leaks a secret: %q", logCSV)
	}
	if !strings.Contains(logCSV, "[redacted]") || !strings.Contains(logCSV, "payment failed") {
		t.Fatalf("log export CSV missing redaction or the expected row: %q", logCSV)
	}
}

// TestPhase5TenantIsolationAllNewDomains is gate criterion (5):
// one read and one write per new Phase 5 domain, each denied
// cross-tenant with 404, unauthenticated with 401, and
// wrong-permission with 403.
func TestPhase5TenantIsolationAllNewDomains(t *testing.T) {
	env := newP5Env(t)
	admin := env.adminA
	adminB := env.adminB
	reader := env.readerA
	studentID, yearID := env.mustStudentYear(t, admin)
	head := env.mustFeeHead(t, admin, "TUITION")
	inv := env.mustInvoice(t, admin, "gate-p5-iso-inv", studentID, yearID, "", []any{
		map[string]any{"amount": 100.0, "currency": "INR", "description": "Tuition", "source_type": "fee_head"},
	})
	_ = head
	res := env.do(t, http.MethodPost, "/api/v1/analytics/reports",
		map[string]any{"name": "Enrolment", "scope": "enrollment"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create report")
	rep := decodeInto[analytics.ReportDefinition](t, res, "report")
	ev := env.seedAuditEvent(t, env.tenantA, "finance", "finance.invoice.issued", "2026-12-07T09:00:00Z", `{}`)
	env.seedLog(t, env.tenantA, "finance", "finance.invoice.issued", "info", "invoice issued", "corr-iso-1", "", "2026-12-07T09:00:00Z")

	// A tenant B list is 200 with zero rows, never a leak.
	emptyList := func(path string) {
		t.Helper()
		res := env.do(t, http.MethodGet, path, nil, adminB, false)
		mustStatus(t, res, http.StatusOK, "tenant B list "+path)
		var list struct {
			Data []json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &list); err != nil {
			t.Fatalf("decode tenant B list %s: %v", path, err)
		}
		if len(list.Data) != 0 {
			t.Fatalf("tenant B list %s = %d rows, want 0", path, len(list.Data))
		}
	}
	for _, path := range []string{"/api/v1/finance/invoices", "/api/v1/finance/fee-heads",
		"/api/v1/analytics/reports", "/api/v1/analytics/exports",
		"/api/v1/audit/events", "/api/v1/audit/logs"} {
		emptyList(path)
	}

	t.Run("finance", func(t *testing.T) {
		res := env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+inv.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant invoice read")
		if strings.Contains(res.Body.String(), inv.InvoiceNumber) {
			t.Fatal("cross-tenant invoice read leaked the invoice number")
		}
		res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
			map[string]any{"invoice_id": inv.ID, "student_id": studentID,
				"amount": 10.0, "currency": "INR", "method": "cash"}, adminB, true, "gate-p5-iso-pay")
		expect404(t, res, "cross-tenant payment write")
		res = env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+inv.ID, nil, nil, false)
		expect401(t, res, "unauthenticated invoice read")
		res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
			map[string]any{"invoice_id": inv.ID, "student_id": studentID,
				"amount": 10.0, "currency": "INR", "method": "cash"}, nil, false, "gate-p5-iso-pay-2")
		expect401(t, res, "unauthenticated payment write")
		res = env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+inv.ID, nil, reader, false)
		mustStatus(t, res, http.StatusOK, "reader with invoice.read reads invoice")
		res = env.do(t, http.MethodPost, "/api/v1/finance/fee-heads",
			map[string]any{"category": "tuition", "code": "X", "name": "X"}, reader, true)
		expect403(t, res, "reader without fee.configure creates fee head")
		res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
			map[string]any{"invoice_id": inv.ID, "student_id": studentID,
				"amount": 10.0, "currency": "INR", "method": "cash"}, reader, true, "gate-p5-iso-pay-3")
		expect403(t, res, "reader without payment.record records payment")
		res = env.do(t, http.MethodGet, "/api/v1/finance/ledger-entries?student_id="+studentID, nil, adminB, false)
		mustStatus(t, res, http.StatusOK, "tenant B ledger list")
		var ledger finance.LedgerEntryListResponse
		if err := json.Unmarshal(res.Body.Bytes(), &ledger); err != nil {
			t.Fatalf("decode tenant B ledger: %v", err)
		}
		if len(ledger.Data) != 0 {
			t.Fatalf("tenant B ledger = %d rows, want 0", len(ledger.Data))
		}
	})

	t.Run("analytics", func(t *testing.T) {
		res := env.do(t, http.MethodGet, "/api/v1/analytics/reports/"+rep.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant report read")
		res = env.do(t, http.MethodPost, "/api/v1/analytics/reports/"+rep.ID+"/run", nil, adminB, true)
		expect404(t, res, "cross-tenant report run")
		res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/enrollment", nil, nil, false)
		expect401(t, res, "unauthenticated dashboard read")
		res = env.do(t, http.MethodPost, "/api/v1/analytics/reports",
			map[string]any{"name": "x", "scope": "enrollment"}, nil, false)
		expect401(t, res, "unauthenticated report write")
		res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/enrollment", nil, reader, false)
		mustStatus(t, res, http.StatusOK, "reader with dashboard.read reads dashboard")
		res = env.do(t, http.MethodPost, "/api/v1/analytics/reports",
			map[string]any{"name": "x", "scope": "enrollment"}, reader, true)
		expect403(t, res, "reader without report.manage creates report")
		res = env.do(t, http.MethodGet, "/api/v1/analytics/metrics", nil, reader, false)
		expect403(t, res, "reader without metrics.read reads metrics")
		// Dashboards are tenant-scoped at read time: tenant B
		// sees zero students, never tenant A's.
		res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/enrollment", nil, adminB, false)
		mustStatus(t, res, http.StatusOK, "tenant B enrollment dashboard")
		enr := decodeInto[analytics.EnrollmentDashboard](t, res, "tenant B enrollment")
		if enr.TotalStudents != 0 || enr.TenantID != env.tenantB {
			t.Fatalf("tenant B enrollment = %+v, want 0 students in tenant B", enr)
		}
	})

	t.Run("audit", func(t *testing.T) {
		res := env.do(t, http.MethodGet, "/api/v1/audit/events/"+ev, nil, adminB, false)
		expect404(t, res, "cross-tenant audit event read")
		res = env.do(t, http.MethodPost, "/api/v1/audit/exports",
			map[string]any{"scope": "app_logs", "format": "csv"}, adminB, true)
		mustStatus(t, res, http.StatusCreated, "tenant B audit export succeeds in its own tenant")
		jobB := decodeInto[loganalyzer.AuditExportJob](t, res, "tenant B audit export")
		if jobB.RecordCount == nil || *jobB.RecordCount != 0 {
			t.Fatalf("tenant B audit export record_count = %v, want 0 (no tenant B logs)", jobB.RecordCount)
		}
		res = env.do(t, http.MethodGet, "/api/v1/audit/events/"+ev, nil, nil, false)
		expect401(t, res, "unauthenticated audit event read")
		res = env.do(t, http.MethodGet, "/api/v1/audit/logs", nil, nil, false)
		expect401(t, res, "unauthenticated log search")
		res = env.do(t, http.MethodPost, "/api/v1/audit/exports",
			map[string]any{"scope": "app_logs", "format": "csv"}, reader, true)
		expect403(t, res, "reader without export.manage creates export")
		res = env.do(t, http.MethodPost, "/api/v1/audit/saved-searches",
			map[string]any{"name": "x", "query": map[string]any{"severity": "error"}}, reader, true)
		expect403(t, res, "reader without log.manage creates saved search")
		res = env.do(t, http.MethodGet, "/api/v1/audit/correlation/corr-iso-1", nil, adminB, false)
		mustStatus(t, res, http.StatusNotFound, "cross-tenant correlation trace")
	})
}

// TestPhase5ContractSpotCheck is gate criterion (6): the contract
// version is 0.5.0-phase5, the counts are 283 paths / 409
// operations / 88 Phase 5 operations / 383 schemas, every Phase 5
// operation exists live (unauthenticated gets 401, never 404),
// the 10 Phase 5 event schemas declare the full envelope, and
// GET /api/v1/finance/invoices is a real live route now (the
// Phase 3/4 404 drift is resolved).
func TestPhase5ContractSpotCheck(t *testing.T) {
	env := newP5Env(t)

	// Health: 200, db ready, all eighteen modules listed.
	res, err := http.Get(env.server.URL + "/health/ready")
	if err != nil {
		t.Fatalf("health/ready: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		t.Fatalf("health/ready = %d, want 200: %s", res.StatusCode, body)
	}
	var health struct {
		Status  string   `json:"status"`
		DB      string   `json:"db"`
		Modules []string `json:"modules"`
	}
	if err := json.NewDecoder(res.Body).Decode(&health); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if health.DB != "ready" {
		t.Fatalf("health db = %q, want ready", health.DB)
	}
	for _, want := range []string{"identity", "institution", "students", "admissions", "academics",
		"timetable", "attendance", "assessment", "hostel", "library", "transport", "facilities",
		"finance", "analytics", "audit", "communication", "notifications", "websocket"} {
		found := false
		for _, m := range health.Modules {
			if m == want {
				found = true
			}
		}
		if !found {
			t.Fatalf("health modules = %v, want %q listed", health.Modules, want)
		}
	}
	if len(health.Modules) != 18 {
		t.Fatalf("health modules = %d, want 18", len(health.Modules))
	}

	// Contract counts and version.
	doc := p3LoadOpenAPI(t)
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		t.Fatal("openapi.json has no paths object")
	}
	components, _ := doc["components"].(map[string]any)
	schemas, _ := components["schemas"].(map[string]any)
	if len(paths) != 283 {
		t.Fatalf("openapi paths = %d, want 283", len(paths))
	}
	if len(schemas) != 404 {
		t.Fatalf("openapi schemas = %d, want 404", len(schemas))
	}
	ops := 0
	phase5 := 0
	for _, rawItem := range paths {
		item, ok := rawItem.(map[string]any)
		if !ok {
			t.Fatal("openapi path is not an object")
		}
		for method, rawOp := range item {
			if strings.HasPrefix(method, "x-") {
				continue
			}
			ops++
			op, ok := rawOp.(map[string]any)
			if !ok {
				t.Fatalf("operation %s is not an object", method)
			}
			if op["x-phase"] == float64(5) && op["x-planned"] != true {
				phase5++
			}
		}
	}
	if ops != 409 {
		t.Fatalf("openapi operations = %d, want 409", ops)
	}
	if phase5 != 88 {
		t.Fatalf("Phase 5 operations = %d, want 88", phase5)
	}

	// Every Phase 5 contract operation, unauthenticated: 401.
	paramRe := regexp.MustCompile(`\{[^}]+\}`)
	sub := func(p string) string {
		return paramRe.ReplaceAllString(p, testUUID())
	}
	checked := 0
	for _, p := range sortedKeys(paths) {
		ops, ok := paths[p].(map[string]any)
		if !ok {
			t.Fatalf("path %s is not an object", p)
		}
		for _, method := range []string{"get", "post", "patch", "delete"} {
			rawOp, ok := ops[method]
			if !ok {
				continue
			}
			op, ok := rawOp.(map[string]any)
			if !ok {
				t.Fatalf("operation %s %s is not an object", method, p)
			}
			if op["x-phase"] != float64(5) || op["x-planned"] == true {
				continue
			}
			checked++
			var body any
			if method == "post" || method == "patch" {
				body = map[string]any{}
			}
			res := env.do(t, strings.ToUpper(method), sub(p), body, nil, false)
			if res.Code != http.StatusUnauthorized {
				t.Fatalf("unauthenticated %s %s = %d, want 401 (route missing or auth not enforced): %s",
					strings.ToUpper(method), p, res.Code, res.Body.String())
			}
		}
	}
	if checked != 88 {
		t.Fatalf("checked Phase 5 operations = %d, want 88", checked)
	}

	// Every Phase 5 event schema file: parses, declares the full
	// envelope with the matching event_type const, and is listed
	// in the events registry (api/events/README.md).
	events := []string{
		"analytics.export.completed", "analytics.report.generated",
		"audit.event.recorded",
		"finance.concession.applied", "finance.invoice.issued",
		"finance.invoice.overdue", "finance.payment.recorded",
		"finance.receipt.issued", "finance.refund.approved",
		"finance.waiver.approved",
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed to locate this test file")
	}
	apiDir := filepath.Join(filepath.Dir(file), "..", "api")
	eventsDir := filepath.Join(apiDir, "events")
	registryRaw, err := os.ReadFile(filepath.Join(eventsDir, "README.md"))
	if err != nil {
		t.Fatalf("read events README: %v", err)
	}
	for _, name := range events {
		raw, err := os.ReadFile(filepath.Join(eventsDir, name+".json"))
		if err != nil {
			t.Fatalf("read event schema %s: %v", name, err)
		}
		var schema map[string]any
		if err := json.Unmarshal(raw, &schema); err != nil {
			t.Fatalf("parse event schema %s: %v", name, err)
		}
		props, ok := schema["properties"].(map[string]any)
		if !ok {
			t.Fatalf("event schema %s has no properties", name)
		}
		for _, f := range []string{"event_id", "event_type", "event_version", "tenant_id", "occurred_at", "correlation_id", "trace_id", "idempotency_key", "data"} {
			if _, ok := props[f]; !ok {
				t.Fatalf("event schema %s missing envelope field %q", name, f)
			}
		}
		et, ok := props["event_type"].(map[string]any)
		if !ok {
			t.Fatalf("event schema %s has no event_type object", name)
		}
		if et["const"] != name {
			t.Fatalf("event schema %s event_type const = %v, want %q", name, et["const"], name)
		}
		if !strings.Contains(string(registryRaw), name) {
			t.Fatalf("event schema %s is not listed in the events registry README", name)
		}
	}
	if len(events) != 10 {
		t.Fatalf("Phase 5 event schemas checked = %d, want 10", len(events))
	}

	// The Phase 3/4 drift is resolved: GET /finance/invoices is
	// a real live route now, authenticated 200, never 404/501.
	finRes := env.do(t, http.MethodGet, "/api/v1/finance/invoices", nil, env.adminA, false)
	if finRes.Code != http.StatusOK {
		t.Fatalf("GET /api/v1/finance/invoices = %d, want 200 (live route): %s", finRes.Code, finRes.Body.String())
	}
}

// TestPhase5RolePresetsCarryPhase5Permissions proves the 19 Phase
// 5 permissions (11 finance, 4 analytics, 4 audit) are carried by
// the role presets: each permission below is exercised by a user
// holding ONLY the preset role, with no explicit grant.
func TestPhase5RolePresetsCarryPhase5Permissions(t *testing.T) {
	env := newP5Env(t)
	admin := env.adminA
	accountant := env.accountantA
	auditor := env.auditorA
	parent := env.parentPresetA
	adminPreset := env.adminPresetA
	studentID, yearID := env.mustStudentYear(t, admin)
	head := env.mustFeeHead(t, admin, "TUITION")

	// Own-scope narrowing: the parent preset reads only linked
	// children, so link the preset parent to the seeded student
	// before exercising the preset's finance reads. The reads
	// below prove the preset carries the permission; the link
	// proves the permission alone is not a tenant-wide grant.
	parentID := env.users["p5-parent-preset-a@example.test"]
	var guardianID string
	if err := env.db.Pool().QueryRow(context.Background(),
		`INSERT INTO guardians (tenant_id, user_id, first_name, last_name)
		 VALUES ($1, $2, 'Parent', 'Preset') RETURNING id::text`,
		env.tenantA, parentID).Scan(&guardianID); err != nil {
		t.Fatalf("seed parent guardian: %v", err)
	}
	if _, err := env.db.Pool().Exec(context.Background(),
		`INSERT INTO guardian_relationships (tenant_id, guardian_id, student_id, relationship_type)
		 VALUES ($1, $2, $3, 'mother')`, env.tenantA, guardianID, studentID); err != nil {
		t.Fatalf("seed parent link: %v", err)
	}

	// finance.fee.configure + finance.fee.read: the accountant
	// preset creates a fee head; the auditor preset lists it
	// (the parent preset holds no fee.read).
	res := env.do(t, http.MethodPost, "/api/v1/finance/fee-heads",
		map[string]any{"category": "tuition", "code": "PRESET", "name": "Preset Head"}, accountant, true)
	mustStatus(t, res, http.StatusCreated, "accountant preset creates fee head")
	presetHead := decodeInto[finance.FeeHead](t, res, "preset fee head")
	res = env.do(t, http.MethodGet, "/api/v1/finance/fee-heads", nil, auditor, false)
	mustStatus(t, res, http.StatusOK, "auditor preset lists fee heads")
	res = env.do(t, http.MethodPost, "/api/v1/finance/fee-heads",
		map[string]any{"category": "tuition", "code": "NOPE", "name": "Nope"}, parent, true)
	expect403(t, res, "parent preset cannot create fee head")

	// finance.invoice.manage + finance.invoice.read: the
	// accountant preset creates the invoice; the parent preset
	// reads it.
	inv := env.mustInvoice(t, accountant, "gate-p5-preset-inv", studentID, yearID, "", []any{
		map[string]any{"amount": 500.0, "currency": "INR", "description": "Tuition", "source_type": "fee_head"},
	})
	res = env.do(t, http.MethodGet, "/api/v1/finance/invoices/"+inv.ID, nil, parent, false)
	mustStatus(t, res, http.StatusOK, "parent preset reads invoice")

	// finance.payment.record + finance.payment.read: the
	// accountant preset records a payment; the parent preset
	// lists payments.
	pay := env.mustPayment(t, accountant, "gate-p5-preset-pay", inv.ID, studentID, 200, "cash")
	res = env.do(t, http.MethodGet, "/api/v1/finance/payments", nil, parent, false)
	mustStatus(t, res, http.StatusOK, "parent preset lists payments")

	// finance.payment.refund: the accountant preset requests and
	// approves a refund on that payment.
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/refunds",
		map[string]any{"payment_id": pay.ID, "student_id": studentID,
			"amount": 50.0, "currency": "INR", "reason": "Preset check"}, accountant, true, "gate-p5-preset-ref")
	mustStatus(t, res, http.StatusCreated, "accountant preset requests refund")
	ref := decodeInto[finance.Refund](t, res, "preset refund")
	res = env.do(t, http.MethodPost, "/api/v1/finance/refunds/"+ref.ID+"/approve", nil, accountant, true)
	mustStatus(t, res, http.StatusOK, "accountant preset approves refund")

	// finance.ledger.read: the auditor preset reads the ledger.
	res = env.do(t, http.MethodGet, "/api/v1/finance/ledger-entries?student_id="+studentID, nil, auditor, false)
	mustStatus(t, res, http.StatusOK, "auditor preset reads ledger")
	ledger := decodeInto[finance.LedgerEntryListResponse](t, res, "auditor ledger")
	if len(ledger.Data) != 3 {
		t.Fatalf("auditor ledger entries = %d, want 3 (invoice debit, payment credit, refund debit)", len(ledger.Data))
	}

	// finance.concession.manage + finance.concession.read: the
	// accountant preset creates a concession; the parent preset
	// reads it.
	res = env.do(t, http.MethodPost, "/api/v1/finance/concessions",
		map[string]any{"student_id": studentID, "academic_year_id": yearID, "fee_head_id": head.ID,
			"type": "percentage_discount", "value_type": "percentage", "value": 10.0}, accountant, true)
	mustStatus(t, res, http.StatusCreated, "accountant preset creates concession")
	res = env.do(t, http.MethodGet, "/api/v1/finance/concessions", nil, parent, false)
	mustStatus(t, res, http.StatusOK, "parent preset lists concessions")

	// finance.reminder.manage: the accountant preset reminds an
	// unpaid invoice.
	inv2 := env.mustInvoice(t, admin, "gate-p5-preset-inv2", studentID, yearID, "", []any{
		map[string]any{"amount": 100.0, "currency": "INR", "description": "Tuition", "source_type": "other"},
	})
	res = env.do(t, http.MethodPost, "/api/v1/finance/invoices/"+inv2.ID+"/remind", nil, accountant, true)
	mustStatus(t, res, http.StatusCreated, "accountant preset sends reminder")
	_ = presetHead

	// analytics.dashboard.read + analytics.reports.read +
	// analytics.report.manage + analytics.metrics.read: the
	// institution administrator preset reads the dashboard and
	// reports, creates a report, and reads metrics.
	res = env.do(t, http.MethodGet, "/api/v1/analytics/dashboard/enrollment", nil, adminPreset, false)
	mustStatus(t, res, http.StatusOK, "admin preset reads dashboard")
	res = env.do(t, http.MethodGet, "/api/v1/analytics/reports", nil, adminPreset, false)
	mustStatus(t, res, http.StatusOK, "admin preset lists reports")
	res = env.do(t, http.MethodPost, "/api/v1/analytics/reports",
		map[string]any{"name": "Preset", "scope": "enrollment"}, adminPreset, true)
	mustStatus(t, res, http.StatusCreated, "admin preset creates report")
	res = env.do(t, http.MethodGet, "/api/v1/analytics/metrics", nil, adminPreset, false)
	mustStatus(t, res, http.StatusOK, "admin preset reads metrics")

	// audit.read + audit.log.read + audit.export.manage: the
	// auditor preset lists audit events and logs and exports.
	env.seedAuditEvent(t, env.tenantA, "finance", "finance.invoice.issued", "2026-12-07T09:00:00Z", `{}`)
	res = env.do(t, http.MethodGet, "/api/v1/audit/events", nil, auditor, false)
	mustStatus(t, res, http.StatusOK, "auditor preset lists audit events")
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs", nil, auditor, false)
	mustStatus(t, res, http.StatusOK, "auditor preset searches logs")
	res = env.do(t, http.MethodPost, "/api/v1/audit/exports",
		map[string]any{"scope": "app_logs", "format": "csv"}, auditor, true)
	mustStatus(t, res, http.StatusCreated, "auditor preset creates audit export")

	// audit.log.manage: the administrator preset creates a saved
	// search. The auditor preset cannot record a payment: the
	// presets are fail-closed per permission, not blanket admin.
	res = env.do(t, http.MethodPost, "/api/v1/audit/saved-searches",
		map[string]any{"name": "Preset", "query": map[string]any{"severity": "error"}}, adminPreset, true)
	mustStatus(t, res, http.StatusCreated, "admin preset creates saved search")
	res = env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": inv2.ID, "student_id": studentID,
			"amount": 10.0, "currency": "INR", "method": "cash"}, auditor, true, "gate-p5-preset-pay-aud")
	expect403(t, res, "auditor preset cannot record payment")
}
