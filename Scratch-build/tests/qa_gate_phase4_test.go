// QA gate tests for Phase 4 (U9). End-to-end proof of the spec §14
// Phase 4 gate — "Complete student/warden/admin workflows pass" —
// against the FULL module registry wired exactly as cmd/server/main.go
// wires it (all 15 modules: identity, institution, students,
// admissions, academics, timetable, attendance, assessment, hostel,
// library, transport, facilities, communication, notifications,
// websocket) over a real PostgreSQL database and a real httptest
// server, so a real gorilla WebSocket client can dial it.
//
// This file does NOT duplicate the domain suites (hostel 27,
// library/transport/facilities 15, communication 161,
// notifications 183, websocket 202): it proves the integrated
// system — application to allocation with the two-step parent
// approval, the gate register, inventory audit, transport linkage,
// tenant isolation on every Phase 4 path, the contract spot-check,
// and the Phase 3 regressions (gateway dedup, device revoke) —
// in one place, with the gate criteria as the test names.
//
// Known limitations are asserted as the behaviour they are, not
// fixed here (no production-code changes in this unit):
//   - (a) catalogue/copy writes emit no outbox event.
//   - (b) out-pass rejection and application withdrawal emit no
//     event; no background job marks unreturned out-passes
//     overdue (only the return call does).
//   - (c) device revoke bites at refresh, not on live session use.
//   - (d) GET /api/v1/finance/invoices has no live route: the
//     contract promises 501 platform.not_implemented, the server
//     returns 404 (TestPhase4ContractSpotCheck records the drift).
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

	gws "github.com/gorilla/websocket"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/academics"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/admissions"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/assessment"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/attendance"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/communication"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/facilities"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/hostel"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/institution"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/library"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/notifications"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/students"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/timetable"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/transport"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/httpserver"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/websocket"
)

// p4Perms is the explicit grant for the gate administrator: every
// Phase 2, Phase 3, and Phase 4 permission the end-to-end flows
// need, so the flows test the domains, not the identity role
// presets.
func p4Perms() []string {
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
		"communication.conversation.read", "communication.conversation.manage",
		"communication.message.send", "communication.moderate",
		"notifications.inbox.read", "notifications.device.manage",
		"notifications.preferences.manage",
		"notifications.template.read", "notifications.template.manage",
		"hostel.structure.read", "hostel.structure.manage",
		"hostel.application.create", "hostel.application.read",
		"hostel.allocation.read", "hostel.allocation.manage",
		"hostel.leave.approve", "hostel.outpass.create", "hostel.outpass.read",
		"hostel.visitor.read", "hostel.visitor.manage",
		"hostel.mess.read", "hostel.mess.manage",
		"hostel.ticket.read", "hostel.ticket.manage",
		"hostel.rollcall.read", "hostel.incident.report", "hostel.incident.manage",
		"hostel.inventory.read", "hostel.inventory.manage",
		"library.catalogue.read", "library.catalogue.manage",
		"library.circulation.read", "library.circulation.manage",
		"library.fine.read",
		"transport.route.read", "transport.route.manage",
		"transport.vehicle.read", "transport.vehicle.manage",
		"transport.driver.manage",
		"transport.assignment.read", "transport.assignment.manage",
		"transport.trip.manage",
		"facilities.read", "facilities.booking.read", "facilities.booking.manage",
		"facilities.inventory.manage",
		"facilities.maintenance.read", "facilities.maintenance.manage",
		"audit.read",
	}
}

func p4WardenPerms() []string {
	return []string{
		"hostel.structure.read", "hostel.structure.manage",
		"hostel.application.read", "hostel.allocation.read", "hostel.allocation.manage",
		"hostel.leave.approve", "hostel.outpass.read",
		"hostel.visitor.read", "hostel.visitor.manage",
		"hostel.mess.read", "hostel.mess.manage",
		"hostel.ticket.read", "hostel.ticket.manage",
		"hostel.rollcall.read", "attendance.mark",
		"hostel.incident.report", "hostel.incident.manage",
		"hostel.inventory.read", "hostel.inventory.manage",
	}
}

// p4ParentPerms grants the parent the allocation.manage permission
// the approve endpoint requires (ApproveApplication gates on
// hostel.allocation.manage), so the second approval step is taken
// by the parent user, not by the warden or the admin. It also
// grants the own-use communication read and device manage
// permissions the U5 preset change gave the parent role, so the
// parent can dial the gateway and register a device.
func p4ParentPerms() []string {
	return []string{
		"hostel.application.create", "hostel.application.read",
		"hostel.allocation.read", "hostel.allocation.manage",
		"hostel.outpass.read", "hostel.mess.read",
		"communication.conversation.read",
		"notifications.device.manage",
	}
}

func p4StudentPerms() []string {
	return []string{
		"hostel.application.create", "hostel.application.read",
		"hostel.allocation.read", "hostel.outpass.create", "hostel.outpass.read",
		"hostel.mess.read", "hostel.ticket.read", "hostel.incident.report",
	}
}

func p4ReaderPerms() []string {
	return []string{
		"library.catalogue.read", "library.circulation.read", "library.fine.read",
		"transport.route.read", "transport.vehicle.read", "transport.assignment.read",
		"facilities.read", "facilities.booking.read", "facilities.maintenance.read",
		"audit.read",
	}
}

type p4Client struct {
	session   *http.Cookie
	csrf      string
	refresh   *http.Cookie
	sessionID string
	rawToken  string
}

type p4Env struct {
	db       *database.DB
	handler  http.Handler
	server   *httptest.Server
	ident    *identity.Service
	comm     *communication.Service
	notif    *notifications.Service
	gw       *websocket.Gateway
	tenantA  string
	tenantB  string
	users    map[string]string
	adminA   *p4Client
	wardenA  *p4Client
	parentA  *p4Client
	studentA *p4Client
	readerA  *p4Client
	teacherA *p4Client
	adminB   *p4Client
}

func newP4Env(t *testing.T) *p4Env {
	t.Helper()
	db := testDB(t)
	// testDB truncates the Phase 1/2 tables; the Phase 3 and
	// Phase 4 tables live in the same qa_gate_test schema and
	// need their own truncate so each gate test starts empty.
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
			outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate phase 3/4 tables: %v", err)
	}
	ident := identity.NewService(db)
	stuSvc := students.NewService(db)
	attSvc := attendance.NewService(db.Pool()).WithSlotReader(timetable.NewService(db.Pool()))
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
	reg.Register(assessment.ModuleWithService(assessment.NewService(db, ident)))
	reg.Register(hostel.ModuleWithService(hostel.NewService(db, ident).WithStudentScope(stuSvc)))
	reg.Register(library.ModuleWithService(library.NewService(db, ident)))
	reg.Register(transport.ModuleWithService(transport.NewService(db, ident)))
	reg.Register(facilities.ModuleWithService(facilities.NewService(db, ident)))
	reg.Register(communication.ModuleWithService(commSvc))
	reg.Register(notifications.ModuleWithService(notifSvc))
	reg.Register(websocket.ModuleWithGateway(gw))
	handler := httpserver.New(slog.New(slog.NewTextHandler(io.Discard, nil)), reg, db.Health)
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	gw.Start(context.Background())
	t.Cleanup(gw.Stop)
	env := &p4Env{db: db, handler: handler, server: srv, ident: ident,
		comm: commSvc, notif: notifSvc, gw: gw,
		tenantA: testUUID(), tenantB: testUUID(), users: map[string]string{}}
	ensureTenant(t, db, env.tenantA, "school")
	ensureTenant(t, db, env.tenantB, "college")
	seed := func(email, tenant, role string, perms []string) (*p4Client, string) {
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
	env.adminA, _ = seed("p4-admin-a@example.test", env.tenantA, "institution_administrator", p4Perms())
	env.wardenA, _ = seed("p4-warden-a@example.test", env.tenantA, "hostel_warden", p4WardenPerms())
	env.parentA, _ = seed("p4-parent-a@example.test", env.tenantA, "parent", p4ParentPerms())
	env.studentA, _ = seed("p4-student-a@example.test", env.tenantA, "student", p4StudentPerms())
	env.readerA, _ = seed("p4-reader-a@example.test", env.tenantA, "teacher", p4ReaderPerms())
	env.teacherA, _ = seed("p4-teacher-a@example.test", env.tenantA, "teacher", p4Perms())
	env.adminB, _ = seed("p4-admin-b@example.test", env.tenantB, "institution_administrator", p4Perms())
	seed("p4-driver-a@example.test", env.tenantA, "teacher", nil)
	return env
}

func (env *p4Env) do(t *testing.T, method, path string, body any, c *p4Client, csrf bool) *httptest.ResponseRecorder {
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

func (env *p4Env) login(t *testing.T, email string) *p4Client {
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
	c := &p4Client{csrf: lr.CSRFToken, sessionID: lr.Session.ID}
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

func (env *p4Env) loginWithDevice(t *testing.T, email, deviceID string) *p4Client {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/identity/auth/login",
		map[string]any{"identifier": email, "password": "test-only-password", "device_label": "test-device", "device_id": deviceID}, nil, false)
	if res.Code != http.StatusOK {
		t.Fatalf("login %s with device = %d, want 200: %s", email, res.Code, res.Body.String())
	}
	var lr identity.LoginResponse
	if err := json.Unmarshal(res.Body.Bytes(), &lr); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if lr.Session.DeviceID != deviceID {
		t.Fatalf("login session device_id = %q, want %q", lr.Session.DeviceID, deviceID)
	}
	c := &p4Client{csrf: lr.CSRFToken, sessionID: lr.Session.ID}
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

func (env *p4Env) refresh(t *testing.T, c *p4Client) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/identity/auth/refresh", nil)
	if c.refresh != nil {
		req.AddCookie(c.refresh)
	}
	res := httptest.NewRecorder()
	env.handler.ServeHTTP(res, req)
	return res
}

func (env *p4Env) outboxCount(t *testing.T, tenant, eventType string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = $2`, tenant, eventType).Scan(&n); err != nil {
		t.Fatalf("outbox count: %v", err)
	}
	return n
}

// --- Shared flow helpers (year / structure / student) ---

func (env *p4Env) mustYearTerm(t *testing.T, c *p4Client, yearName string) (institution.AcademicYear, institution.Term) {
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

func (env *p4Env) mustStructure(t *testing.T, c *p4Client, kind, name, code, yearID string) academics.AcademicStructure {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/academics/structures",
		map[string]any{"kind": kind, "name": name, "code": code, "academic_year_id": yearID}, c, true)
	mustStatus(t, res, http.StatusCreated, "create structure "+code)
	return decodeInto[academics.AcademicStructure](t, res, "structure")
}

// mustEnrolledStudent runs the admissions flow application ->
// review -> decide -> enroll and returns the enrolled student.
func (env *p4Env) mustEnrolledStudent(t *testing.T, c *p4Client, structureID, yearID string) students.Student {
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

// mustStudentYear creates one year, one grade structure, and one
// enrolled student, returning the student id and the year id.
func (env *p4Env) mustStudentYear(t *testing.T, c *p4Client) (string, string) {
	t.Helper()
	year, _ := env.mustYearTerm(t, c, "2026-27")
	grade := env.mustStructure(t, c, "grade", "Grade 8", "G8", year.ID)
	st := env.mustEnrolledStudent(t, c, grade.ID, year.ID)
	return st.ID, year.ID
}

func (env *p4Env) mustCampus(t *testing.T, code string) string {
	t.Helper()
	var id string
	if err := env.db.Pool().QueryRow(context.Background(),
		`INSERT INTO campuses (tenant_id, name, code) VALUES ($1::uuid, $2, $3) RETURNING id::text`,
		env.tenantA, "Campus "+code, code).Scan(&id); err != nil {
		t.Fatalf("seed campus: %v", err)
	}
	return id
}

// p4HostelStructure is one building chain with a single bed in a
// capacity-1 room, so the second applicant cannot allocate and
// must waitlist.
type p4HostelStructure struct {
	building string
	block    string
	floor    string
	room     string
	bed      string
}

func (env *p4Env) mustHostelStructure(t *testing.T, c *p4Client) p4HostelStructure {
	t.Helper()
	var st p4HostelStructure
	res := env.do(t, http.MethodPost, "/api/v1/hostel/buildings",
		map[string]any{"name": "Gate Hostel", "building_type": "boys"}, c, true)
	mustStatus(t, res, http.StatusCreated, "create building")
	st.building = decodeInto[hostel.HostelBuilding](t, res, "building").ID
	res = env.do(t, http.MethodPost, "/api/v1/hostel/buildings/"+st.building+"/blocks",
		map[string]any{"building_id": st.building, "name": "Block A"}, c, true)
	mustStatus(t, res, http.StatusCreated, "create block")
	st.block = decodeInto[hostel.HostelBlock](t, res, "block").ID
	res = env.do(t, http.MethodPost, "/api/v1/hostel/blocks/"+st.block+"/floors",
		map[string]any{"block_id": st.block, "floor_number": 1}, c, true)
	mustStatus(t, res, http.StatusCreated, "create floor")
	st.floor = decodeInto[hostel.HostelFloor](t, res, "floor").ID
	res = env.do(t, http.MethodPost, "/api/v1/hostel/floors/"+st.floor+"/rooms",
		map[string]any{"floor_id": st.floor, "room_number": "101", "room_type": "single", "capacity": 1}, c, true)
	mustStatus(t, res, http.StatusCreated, "create room")
	st.room = decodeInto[hostel.HostelRoom](t, res, "room").ID
	res = env.do(t, http.MethodPost, "/api/v1/hostel/rooms/"+st.room+"/beds",
		map[string]any{"room_id": st.room, "bed_number": "B1"}, c, true)
	mustStatus(t, res, http.StatusCreated, "create bed")
	st.bed = decodeInto[hostel.HostelBed](t, res, "bed").ID
	return st
}

// mustApprovedApplication applies for studentID and approves with
// the given approver, returning the application id. The caller
// enables the two-step tenant config first when it wants the
// warden-then-parent path; otherwise one approve decides.
func (env *p4Env) mustApprovedApplication(t *testing.T, c, approver *p4Client, studentID, yearID string) string {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/hostel/applications",
		map[string]any{"student_id": studentID, "academic_year_id": yearID}, c, true)
	mustStatus(t, res, http.StatusCreated, "create hostel application")
	app := decodeInto[hostel.HostelApplication](t, res, "application")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+app.ID+"/approve",
		map[string]any{}, approver, true)
	mustStatus(t, res, http.StatusOK, "approve hostel application")
	return app.ID
}

func (env *p4Env) mustAllocation(t *testing.T, c *p4Client, studentID, bedID, yearID string) hostel.HostelAllocation {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/hostel/allocations",
		map[string]any{"student_id": studentID, "bed_id": bedID, "academic_year_id": yearID}, c, true)
	mustStatus(t, res, http.StatusCreated, "create allocation")
	return decodeInto[hostel.HostelAllocation](t, res, "allocation")
}

func (env *p4Env) bedStatus(t *testing.T, c *p4Client, bedID string) string {
	t.Helper()
	res := env.do(t, http.MethodGet, "/api/v1/hostel/beds/"+bedID, nil, c, false)
	mustStatus(t, res, http.StatusOK, "get bed")
	return decodeInto[hostel.HostelBed](t, res, "bed").Status
}

// --- Chat helpers (Phase 3 regression) ---

func (env *p4Env) mustGroup(t *testing.T, c *p4Client, members ...string) communication.Conversation {
	t.Helper()
	ids := []string{}
	for _, email := range members {
		ids = append(ids, env.users[email])
	}
	res := env.do(t, http.MethodPost, "/api/v1/communication/conversations",
		map[string]any{"type": "group", "title": "Gate Group", "member_user_ids": ids}, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create conversation = %d, want 201: %s", res.Code, res.Body.String())
	}
	return decodeInto[communication.Conversation](t, res, "conversation")
}

func (env *p4Env) mustMessage(t *testing.T, c *p4Client, convID, body, key string) (communication.Message, bool) {
	t.Helper()
	raw, err := json.Marshal(map[string]any{"body": body, "client_idempotency_key": key})
	if err != nil {
		t.Fatalf("marshal message: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/communication/conversations/"+convID+"/messages", bytes.NewReader(raw))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", key)
	req.AddCookie(c.session)
	req.Header.Set(identity.CSRFHeader, c.csrf)
	res := httptest.NewRecorder()
	env.handler.ServeHTTP(res, req)
	if res.Code != http.StatusCreated && res.Code != http.StatusOK {
		t.Fatalf("send message = %d, want 201 or 200: %s", res.Code, res.Body.String())
	}
	return decodeInto[communication.Message](t, res, "message"), res.Code == http.StatusOK
}

func (env *p4Env) messageCount(t *testing.T, convID string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM messages WHERE conversation_id = $1`, convID).Scan(&n); err != nil {
		t.Fatalf("message count: %v", err)
	}
	return n
}

func (env *p4Env) mustRegisterDevice(t *testing.T, c *p4Client, installation, token string) notifications.DeviceRegistration {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/notifications/devices",
		map[string]any{"installation_id": installation, "platform": "android", "device_token": token}, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("register device = %d, want 201: %s", res.Code, res.Body.String())
	}
	return decodeInto[notifications.DeviceRegistration](t, res, "device")
}

// --- WebSocket helpers (real gorilla client over the live server) ---

type p4Conn struct {
	t    *testing.T
	conn *gws.Conn
	recv chan []byte
	errs chan error
}

func (env *p4Env) dial(t *testing.T, c *p4Client, query string) *p4Conn {
	t.Helper()
	u := "ws" + strings.TrimPrefix(env.server.URL, "http") + "/api/v1/ws" + query
	header := http.Header{}
	if c != nil && c.session != nil {
		header.Set("Cookie", c.session.String())
	}
	dialer := gws.Dialer{HandshakeTimeout: 5 * time.Second}
	conn, res, err := dialer.Dial(u, header)
	if err != nil {
		if res != nil {
			t.Fatalf("dial %s: %v (HTTP %d)", u, err, res.StatusCode)
		}
		t.Fatalf("dial %s: %v", u, err)
	}
	wc := &p4Conn{t: t, conn: conn, recv: make(chan []byte, 64), errs: make(chan error, 1)}
	go func() {
		for {
			_, raw, err := conn.ReadMessage()
			if err != nil {
				wc.errs <- err
				return
			}
			wc.recv <- raw
		}
	}()
	t.Cleanup(func() { _ = conn.Close() })
	return wc
}

func (wc *p4Conn) send(t *testing.T, msg websocket.ClientMessage) {
	t.Helper()
	if err := wc.conn.WriteJSON(msg); err != nil {
		t.Fatalf("write frame: %v", err)
	}
}

func (wc *p4Conn) waitEvent(t *testing.T, timeout time.Duration, pred func(websocket.WebSocketEvent) bool) websocket.WebSocketEvent {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case raw := <-wc.recv:
			var ev websocket.WebSocketEvent
			if err := json.Unmarshal(raw, &ev); err != nil {
				continue
			}
			if pred(ev) {
				return ev
			}
		case err := <-wc.errs:
			t.Fatalf("connection closed while waiting for event: %v", err)
		case <-deadline:
			t.Fatal("timed out waiting for matching event")
		}
	}
}

func p4EventMessageID(ev websocket.WebSocketEvent) string {
	if v, ok := ev.Data["message_id"].(string); ok {
		return v
	}
	return ""
}

// TestPhase4HostelApplicationToAllocationE2E is gate criterion
// (a): year/term/structure/student/application, warden approval
// then parent approval with the two-step flag on, allocation,
// occupancy updated, a second applicant waitlisted when the only
// bed is taken, and vacate freeing the bed.
func TestPhase4HostelApplicationToAllocationE2E(t *testing.T) {
	env := newP4Env(t)
	admin := env.adminA
	// Two-step parent approval on for this tenant.
	if _, err := env.db.Pool().Exec(context.Background(),
		`INSERT INTO tenant_configs (tenant_id, config_version, sections)
		 VALUES ($1, 1, '{"hostel": {"parent_approval_required": true}}'::jsonb)`,
		env.tenantA); err != nil {
		t.Fatalf("seed parent approval config: %v", err)
	}
	year, _ := env.mustYearTerm(t, admin, "2026-27")
	grade := env.mustStructure(t, admin, "grade", "Grade 8", "G8", year.ID)
	s1 := env.mustEnrolledStudent(t, admin, grade.ID, year.ID)
	s2 := env.mustEnrolledStudent(t, admin, grade.ID, year.ID)
	st := env.mustHostelStructure(t, admin)

	// A student may apply only for their own record.
	if _, err := env.db.Pool().Exec(context.Background(),
		`UPDATE students SET user_id = (SELECT id FROM users WHERE email = 'p4-student-a@example.test') WHERE id = $1`, s1.ID); err != nil {
		t.Fatalf("link student login: %v", err)
	}

	// First applicant: student applies, warden approves first.
	res := env.do(t, http.MethodPost, "/api/v1/hostel/applications",
		map[string]any{"student_id": s1.ID, "academic_year_id": year.ID}, env.studentA, true)
	mustStatus(t, res, http.StatusCreated, "student creates application")
	app := decodeInto[hostel.HostelApplication](t, res, "application")
	if app.Status != "submitted" {
		t.Fatalf("application status = %q, want submitted", app.Status)
	}
	if env.outboxCount(t, env.tenantA, "hostel.application.submitted") != 1 {
		t.Fatal("hostel.application.submitted event is missing from the outbox")
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations",
		map[string]any{"student_id": s1.ID, "bed_id": st.bed, "academic_year_id": year.ID}, admin, true)
	mustStatus(t, res, http.StatusConflict, "allocation before approval")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+app.ID+"/approve",
		map[string]any{"decision_note": "verified"}, env.wardenA, true)
	mustStatus(t, res, http.StatusOK, "warden approves application")
	app = decodeInto[hostel.HostelApplication](t, res, "application")
	if app.Status != "under_review" {
		t.Fatalf("application after warden approve = %q, want under_review", app.Status)
	}
	if env.outboxCount(t, env.tenantA, "hostel.application.decided") != 0 {
		t.Fatal("decided event fired before the final approval")
	}
	// Parent approves second: the decision lands now.
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+app.ID+"/approve",
		map[string]any{"decision_note": "parent consents"}, env.parentA, true)
	mustStatus(t, res, http.StatusOK, "parent approves application")
	app = decodeInto[hostel.HostelApplication](t, res, "application")
	if app.Status != "approved" {
		t.Fatalf("application after parent approve = %q, want approved", app.Status)
	}
	if env.outboxCount(t, env.tenantA, "hostel.application.decided") != 1 {
		t.Fatal("hostel.application.decided event is missing after the final approval")
	}

	// Allocation resolves room and building from the bed chain.
	al := env.mustAllocation(t, admin, s1.ID, st.bed, year.ID)
	if al.RoomID != st.room || al.BuildingID != st.building || al.Status != "active" {
		t.Fatalf("allocation = %+v, want room %s building %s active", al, st.room, st.building)
	}
	if env.outboxCount(t, env.tenantA, "hostel.allocation.created") != 1 {
		t.Fatal("hostel.allocation.created event is missing from the outbox")
	}
	if env.outboxCount(t, env.tenantA, "hostel.bed.allocated") != 1 {
		t.Fatal("hostel.bed.allocated event is missing from the outbox")
	}
	if got := env.bedStatus(t, admin, st.bed); got != "occupied" {
		t.Fatalf("bed after allocation = %q, want occupied", got)
	}
	res = env.do(t, http.MethodGet, "/api/v1/hostel/rooms/"+st.room+"/beds", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list room beds")
	beds := decodeInto[hostel.HostelBedListResponse](t, res, "bed list")
	if len(beds.Data) != 1 || beds.Data[0].Status != "occupied" {
		t.Fatalf("room beds = %+v, want 1 occupied bed", beds.Data)
	}

	// Second applicant: approved through the same two steps, but
	// the only bed is taken, so allocation is a 409 and the
	// student waitlists at position 1.
	s2AppID := env.mustApprovedApplication(t, admin, env.wardenA, s2.ID, year.ID)
	// The helper's single approve was the warden step, so the
	// application is under_review until the parent finishes it.
	res = env.do(t, http.MethodGet, "/api/v1/hostel/applications/"+s2AppID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get s2 application")
	s2App := decodeInto[hostel.HostelApplication](t, res, "application")
	if s2App.Status != "under_review" {
		t.Fatalf("s2 application after warden approve = %q, want under_review", s2App.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+s2AppID+"/approve",
		map[string]any{}, env.parentA, true)
	mustStatus(t, res, http.StatusOK, "parent approves s2 application")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations",
		map[string]any{"student_id": s2.ID, "bed_id": st.bed, "academic_year_id": year.ID}, admin, true)
	// The live code reports hostel.bed_unavailable here, and the
	// contract now promises the same code (U0 revision, 2026-12-07,
	// which resolved the Phase 4 gate Finding 1 drift). The gate
	// asserts the live 409 behaviour; it does not change product code.
	if res.Code != http.StatusConflict || decodeError(t, res) != "hostel.bed_unavailable" {
		t.Fatalf("second allocation on the bed = %d %s, want 409 hostel.bed_unavailable", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/waitlist",
		map[string]any{"student_id": s2.ID}, admin, true)
	mustStatus(t, res, http.StatusCreated, "waitlist second applicant")
	entry := decodeInto[hostel.HostelWaitlistEntry](t, res, "waitlist entry")
	if entry.Status != "waiting" || entry.Position != 1 {
		t.Fatalf("waitlist entry = %+v, want waiting at position 1", entry)
	}

	// Vacate frees the bed: the allocation is vacated and the
	// bed is available again.
	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations/"+al.ID+"/vacate", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "vacate allocation")
	al = decodeInto[hostel.HostelAllocation](t, res, "allocation")
	if al.Status != "vacated" {
		t.Fatalf("vacated allocation status = %q, want vacated", al.Status)
	}
	if got := env.bedStatus(t, admin, st.bed); got != "available" {
		t.Fatalf("bed after vacate = %q, want available", got)
	}
}

// TestPhase4GateRegisterE2E is gate criterion (b): an out-pass
// requested, approved, and returned on time; a second out-pass
// returned late escalates to overdue; a visitor registers,
// checks in, and checks out.
func TestPhase4GateRegisterE2E(t *testing.T) {
	env := newP4Env(t)
	admin := env.adminA
	year, _ := env.mustYearTerm(t, admin, "2026-27")
	grade := env.mustStructure(t, admin, "grade", "Grade 8", "G8", year.ID)
	s1 := env.mustEnrolledStudent(t, admin, grade.ID, year.ID)
	st := env.mustHostelStructure(t, admin)
	env.mustApprovedApplication(t, admin, admin, s1.ID, year.ID)
	al := env.mustAllocation(t, admin, s1.ID, st.bed, year.ID)

	now := time.Now().UTC()
	mustOutPass := func(reason string, leave, expected time.Time) hostel.HostelOutPass {
		t.Helper()
		res := env.do(t, http.MethodPost, "/api/v1/hostel/out-passes",
			map[string]any{"student_id": s1.ID, "allocation_id": al.ID, "reason": reason,
				"leave_at": leave.Format(time.RFC3339), "expected_return_at": expected.Format(time.RFC3339)}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create out-pass")
		return decodeInto[hostel.HostelOutPass](t, res, "out-pass")
	}
	approveOutPass := func(id string) hostel.HostelOutPass {
		t.Helper()
		res := env.do(t, http.MethodPost, "/api/v1/hostel/out-passes/"+id+"/approve",
			map[string]any{"guardian_approved": true}, admin, true)
		mustStatus(t, res, http.StatusOK, "approve out-pass")
		return decodeInto[hostel.HostelOutPass](t, res, "out-pass")
	}
	returnOutPass := func(id string) hostel.HostelOutPass {
		t.Helper()
		res := env.do(t, http.MethodPost, "/api/v1/hostel/out-passes/"+id+"/return", nil, admin, true)
		mustStatus(t, res, http.StatusOK, "return out-pass")
		return decodeInto[hostel.HostelOutPass](t, res, "out-pass")
	}

	// On time: requested, approved with guardian approval,
	// returned with the actual return time kept.
	o1 := mustOutPass("family visit", now.Add(-time.Hour), now.Add(5*time.Hour))
	if o1.Status != "requested" {
		t.Fatalf("out-pass status = %q, want requested", o1.Status)
	}
	res := env.do(t, http.MethodPost, "/api/v1/hostel/out-passes/"+o1.ID+"/return", nil, admin, true)
	mustStatus(t, res, http.StatusConflict, "return before approval")
	o1 = approveOutPass(o1.ID)
	if o1.Status != "approved" || o1.GuardianApproved == nil || !*o1.GuardianApproved {
		t.Fatalf("approved out-pass = %+v, want approved with guardian approval", o1)
	}
	if env.outboxCount(t, env.tenantA, "hostel.outpass.approved") != 1 {
		t.Fatal("hostel.outpass.approved event is missing from the outbox")
	}
	o1 = returnOutPass(o1.ID)
	if o1.Status != "returned" || o1.ActualReturnAt == nil {
		t.Fatalf("returned out-pass = %+v, want returned with actual return time", o1)
	}
	if env.outboxCount(t, env.tenantA, "hostel.outpass.returned") != 1 {
		t.Fatal("hostel.outpass.returned event is missing from the outbox")
	}

	// Late: the expected return is already past, so the return
	// lands the out-pass in overdue and still fires returned.
	o2 := mustOutPass("market", now.Add(-5*time.Hour), now.Add(-time.Hour))
	o2 = approveOutPass(o2.ID)
	o2 = returnOutPass(o2.ID)
	if o2.Status != "overdue" || o2.ActualReturnAt == nil {
		t.Fatalf("late-returned out-pass = %+v, want overdue with actual return time", o2)
	}
	if env.outboxCount(t, env.tenantA, "hostel.outpass.returned") != 2 {
		t.Fatalf("outpass.returned events = %d, want 2", env.outboxCount(t, env.tenantA, "hostel.outpass.returned"))
	}
	res = env.do(t, http.MethodGet, "/api/v1/hostel/out-passes", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list out-passes")
	passes := decodeInto[hostel.HostelOutPassListResponse](t, res, "out-pass list")
	if len(passes.Data) != 2 {
		t.Fatalf("out-passes = %d, want 2", len(passes.Data))
	}

	// Visitor register: registered, check-in, check-out.
	res = env.do(t, http.MethodPost, "/api/v1/hostel/visitors",
		map[string]any{"student_id": s1.ID, "visitor_name": "Ravi Singh", "visit_date": "2026-12-06", "purpose": "meet student"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "register visitor")
	v := decodeInto[hostel.HostelVisitor](t, res, "visitor")
	if v.Status != "registered" {
		t.Fatalf("visitor status = %q, want registered", v.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/visitors/"+v.ID+"/check-out", nil, admin, true)
	mustStatus(t, res, http.StatusConflict, "check out before check-in")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/visitors/"+v.ID+"/check-in", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "check in visitor")
	v = decodeInto[hostel.HostelVisitor](t, res, "visitor")
	if v.Status != "checked_in" || v.CheckedInAt == nil {
		t.Fatalf("checked-in visitor = %+v, want checked_in with check-in time", v)
	}
	if env.outboxCount(t, env.tenantA, "hostel.visitor.checked_in") != 1 {
		t.Fatal("hostel.visitor.checked_in event is missing from the outbox")
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/visitors/"+v.ID+"/check-out", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "check out visitor")
	v = decodeInto[hostel.HostelVisitor](t, res, "visitor")
	if v.Status != "checked_out" || v.CheckedOutAt == nil {
		t.Fatalf("checked-out visitor = %+v, want checked_out with check-out time", v)
	}
}

// TestPhase4InventoryAuditE2E is gate criterion (c): a library
// issue, return, and reservation; a facility booking, an overlap
// 409, and a cancel; a facility asset issue, return, and stock
// check; and the audit trail showing every change.
func TestPhase4InventoryAuditE2E(t *testing.T) {
	env := newP4Env(t)
	admin := env.adminA
	studentID, _ := env.mustStudentYear(t, admin)
	campusID := env.mustCampus(t, "CAMP-GATE")

	// Library: catalogue, copy, issue, return, reservation.
	res := env.do(t, http.MethodPost, "/api/v1/library/catalogue",
		map[string]any{"title": "Gate Book", "author": "Test Author", "category": "textbook"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create catalogue item")
	item := decodeInto[library.CatalogueItem](t, res, "catalogue item")
	res = env.do(t, http.MethodPost, "/api/v1/library/copies",
		map[string]any{"catalogue_item_id": item.ID, "barcode": "BC-GATE-1"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create copy")
	cp := decodeInto[library.Copy](t, res, "copy")
	due := time.Now().UTC().Add(14 * 24 * time.Hour)
	res = env.do(t, http.MethodPost, "/api/v1/library/loans",
		map[string]any{"copy_id": cp.ID, "student_id": studentID, "due_at": due.Format(time.RFC3339)}, admin, true)
	mustStatus(t, res, http.StatusCreated, "issue loan")
	loan := decodeInto[library.Loan](t, res, "loan")
	if loan.Status != "active" {
		t.Fatalf("loan status = %q, want active", loan.Status)
	}
	if env.outboxCount(t, env.tenantA, "library.item.issued") != 1 {
		t.Fatal("library.item.issued event is missing from the outbox")
	}
	res = env.do(t, http.MethodGet, "/api/v1/library/copies/"+cp.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get issued copy")
	if got := decodeInto[library.Copy](t, res, "copy"); got.Status != "on_loan" {
		t.Fatalf("copy after issue = %q, want on_loan", got.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/library/loans/"+loan.ID+"/return", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "return loan")
	loan = decodeInto[library.Loan](t, res, "loan")
	if loan.Status != "returned" || loan.ReturnedAt == nil {
		t.Fatalf("returned loan = %+v, want returned with a return time", loan)
	}
	if env.outboxCount(t, env.tenantA, "library.item.returned") != 1 {
		t.Fatal("library.item.returned event is missing from the outbox")
	}
	res = env.do(t, http.MethodGet, "/api/v1/library/copies/"+cp.ID, nil, admin, false)
	if got := decodeInto[library.Copy](t, res, "copy"); got.Status != "available" {
		t.Fatalf("copy after return = %q, want available", got.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/library/reservations",
		map[string]any{"catalogue_item_id": item.ID, "student_id": studentID}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create reservation")
	rsv := decodeInto[library.Reservation](t, res, "reservation")
	if rsv.Status != "active" || rsv.QueuePosition != 1 {
		t.Fatalf("reservation = %+v, want active at queue 1", rsv)
	}
	if env.outboxCount(t, env.tenantA, "library.reservation.created") != 1 {
		t.Fatal("library.reservation.created event is missing from the outbox")
	}

	// Facilities: a booking, an overlap 409, a cancel.
	mustFacility := func(name, facilityType string) facilities.Facility {
		t.Helper()
		res := env.do(t, http.MethodPost, "/api/v1/facilities",
			map[string]any{"campus_id": campusID, "name": name, "facility_type": facilityType}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create facility "+name)
		return decodeInto[facilities.Facility](t, res, "facility")
	}
	bookingFacility := mustFacility("Gate Auditorium", "auditorium")
	res = env.do(t, http.MethodPost, "/api/v1/facilities/rooms",
		map[string]any{"facility_id": bookingFacility.ID, "name": "Hall A", "capacity": 30}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create room")
	room := decodeInto[facilities.FacilityRoom](t, res, "room")
	day := time.Date(2030, 6, 3, 10, 0, 0, 0, time.UTC)
	res = env.do(t, http.MethodPost, "/api/v1/facilities/bookings",
		map[string]any{"facility_id": bookingFacility.ID, "room_id": room.ID, "purpose": "Class",
			"starts_at": day.Format(time.RFC3339), "ends_at": day.Add(2 * time.Hour).Format(time.RFC3339)}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create booking")
	booking := decodeInto[facilities.FacilityBooking](t, res, "booking")
	if booking.Status != "requested" {
		t.Fatalf("booking status = %q, want requested", booking.Status)
	}
	if env.outboxCount(t, env.tenantA, "facilities.booking.created") != 1 {
		t.Fatal("facilities.booking.created event is missing from the outbox")
	}
	res = env.do(t, http.MethodPost, "/api/v1/facilities/bookings",
		map[string]any{"facility_id": bookingFacility.ID, "room_id": room.ID, "purpose": "Clash",
			"starts_at": day.Add(time.Hour).Format(time.RFC3339), "ends_at": day.Add(3 * time.Hour).Format(time.RFC3339)}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "facilities.booking_conflict" {
		t.Fatalf("same-room overlap = %d %s, want 409 facilities.booking_conflict", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/facilities/bookings/"+booking.ID+"/cancel", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "cancel booking")
	booking = decodeInto[facilities.FacilityBooking](t, res, "booking")
	if booking.Status != "cancelled" {
		t.Fatalf("cancelled booking status = %q, want cancelled", booking.Status)
	}
	if env.outboxCount(t, env.tenantA, "facilities.booking.cancelled") != 1 {
		t.Fatal("facilities.booking.cancelled event is missing from the outbox")
	}

	// Facilities inventory on a second facility, so the audit
	// trail for it holds exactly the asset and stock-check rows.
	assetFacility := mustFacility("Gate Sports Ground", "sports_ground")
	res = env.do(t, http.MethodPost, "/api/v1/facilities/inventory",
		map[string]any{"facility_id": assetFacility.ID, "name": "Gate Ball", "category": "sports", "quantity": 5}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create asset")
	asset := decodeInto[facilities.FacilityAsset](t, res, "asset")
	if asset.Status != "available" || asset.Quantity != 5 {
		t.Fatalf("asset = %+v, want available with quantity 5", asset)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/facilities/inventory/"+asset.ID,
		map[string]any{"status": "issued"}, admin, true)
	mustStatus(t, res, http.StatusOK, "issue asset")
	asset = decodeInto[facilities.FacilityAsset](t, res, "asset")
	if asset.Status != "issued" {
		t.Fatalf("issued asset status = %q, want issued", asset.Status)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/facilities/inventory/"+asset.ID,
		map[string]any{"status": "available"}, admin, true)
	mustStatus(t, res, http.StatusOK, "return asset")
	asset = decodeInto[facilities.FacilityAsset](t, res, "asset")
	if asset.Status != "available" {
		t.Fatalf("returned asset status = %q, want available", asset.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/facilities/stock-checks",
		map[string]any{"facility_id": assetFacility.ID, "check_date": "2030-06-01", "notes": "Gate check"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create stock check")
	check := decodeInto[facilities.FacilityStockCheck](t, res, "stock check")
	if check.DiscrepancyCount != 0 {
		t.Fatalf("stock check discrepancies = %d, want 0", check.DiscrepancyCount)
	}
	res = env.do(t, http.MethodGet, "/api/v1/facilities/audit-trail?facility_id="+assetFacility.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "read audit trail")
	audit := decodeInto[facilities.FacilityAuditEntryListResponse](t, res, "audit trail")
	if len(audit.Data) != 4 {
		t.Fatalf("audit entries = %d, want 4", len(audit.Data))
	}
	actions := map[string]bool{}
	for _, e := range audit.Data {
		actions[e.Action] = true
	}
	for _, want := range []string{"asset.created", "asset.issued", "asset.returned", "stock_check.created"} {
		if !actions[want] {
			t.Fatalf("audit trail misses action %s (has %v)", want, actions)
		}
	}
}

// TestPhase4TransportLinkageE2E is gate criterion (d): a route
// with stops, a vehicle, and a driver, then a student-route
// assignment on a stop that belongs to the route, the pickup leg,
// and the drop leg; an assignment to a stop on another route is
// rejected.
func TestPhase4TransportLinkageE2E(t *testing.T) {
	env := newP4Env(t)
	admin := env.adminA
	studentID, yearID := env.mustStudentYear(t, admin)

	mustRoute := func(code string) transport.Route {
		t.Helper()
		res := env.do(t, http.MethodPost, "/api/v1/transport/routes",
			map[string]any{"name": "Route " + code, "code": code, "start_point": "Gate", "end_point": "Town"}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create route")
		return decodeInto[transport.Route](t, res, "route")
	}
	mustStop := func(routeID, name string, sequence int) transport.Stop {
		t.Helper()
		res := env.do(t, http.MethodPost, "/api/v1/transport/routes/"+routeID+"/stops",
			map[string]any{"route_id": routeID, "name": name, "sequence": sequence}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create stop")
		return decodeInto[transport.Stop](t, res, "stop")
	}
	route := mustRoute("R-GATE")
	if route.Status != "active" {
		t.Fatalf("route status = %q, want active", route.Status)
	}
	stop1 := mustStop(route.ID, "Stop A", 1)
	stop2 := mustStop(route.ID, "Stop B", 2)
	stops := decodeInto[transport.StopListResponse](t,
		env.do(t, http.MethodGet, "/api/v1/transport/routes/"+route.ID+"/stops", nil, admin, false), "stop list")
	if len(stops.Data) != 2 || stops.Data[0].ID != stop1.ID || stops.Data[1].ID != stop2.ID {
		t.Fatalf("stops = %+v, want two in sequence order", stops.Data)
	}
	res := env.do(t, http.MethodPost, "/api/v1/transport/vehicles",
		map[string]any{"registration_number": "KA-GATE-1", "vehicle_type": "bus", "capacity": 40}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create vehicle")
	vehicle := decodeInto[transport.Vehicle](t, res, "vehicle")
	if vehicle.Status != "active" || vehicle.Capacity != 40 {
		t.Fatalf("vehicle = %+v, want active with capacity 40", vehicle)
	}
	res = env.do(t, http.MethodPost, "/api/v1/transport/drivers",
		map[string]any{"user_id": env.users["p4-driver-a@example.test"], "licence_number": "LIC-GATE", "licence_expires_at": "2030-01-01"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create driver")
	driver := decodeInto[transport.Driver](t, res, "driver")
	if driver.Status != "active" || driver.LicenceExpiresAt != "2030-01-01" {
		t.Fatalf("driver = %+v, want active with 2030 licence", driver)
	}

	// Assignment on a stop that belongs to the route.
	res = env.do(t, http.MethodPost, "/api/v1/transport/assignments",
		map[string]any{"student_id": studentID, "route_id": route.ID, "stop_id": stop1.ID, "academic_year_id": yearID}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create assignment")
	assignment := decodeInto[transport.Assignment](t, res, "assignment")
	if assignment.Status != "active" || assignment.PickupStatus != "pending" || assignment.DropStatus != "pending" {
		t.Fatalf("assignment = %+v, want active with pending legs", assignment)
	}
	if env.outboxCount(t, env.tenantA, "transport.student.mapped") != 1 {
		t.Fatal("transport.student.mapped event is missing from the outbox")
	}
	// A stop from another route is the service-rule 409.
	otherRoute := mustRoute("R-OTHER")
	otherStop := mustStop(otherRoute.ID, "Stop X", 1)
	res = env.do(t, http.MethodPost, "/api/v1/transport/assignments",
		map[string]any{"student_id": studentID, "route_id": route.ID, "stop_id": otherStop.ID, "academic_year_id": yearID}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "transport.stop_not_on_route" {
		t.Fatalf("stop not on route = %d %s, want 409 transport.stop_not_on_route", res.Code, res.Body.String())
	}
	// Pickup leg, then drop leg, each emitting a trip event.
	res = env.do(t, http.MethodPost, "/api/v1/transport/assignments/"+assignment.ID+"/pickup",
		map[string]any{"status": "picked_up"}, admin, true)
	mustStatus(t, res, http.StatusOK, "record pickup")
	assignment = decodeInto[transport.Assignment](t, res, "assignment")
	if assignment.PickupStatus != "picked_up" {
		t.Fatalf("pickup status = %q, want picked_up", assignment.PickupStatus)
	}
	res = env.do(t, http.MethodPost, "/api/v1/transport/assignments/"+assignment.ID+"/drop",
		map[string]any{"status": "dropped"}, admin, true)
	mustStatus(t, res, http.StatusOK, "record drop")
	assignment = decodeInto[transport.Assignment](t, res, "assignment")
	if assignment.DropStatus != "dropped" {
		t.Fatalf("drop status = %q, want dropped", assignment.DropStatus)
	}
	if env.outboxCount(t, env.tenantA, "transport.trip.status.changed") != 2 {
		t.Fatalf("trip events = %d, want 2", env.outboxCount(t, env.tenantA, "transport.trip.status.changed"))
	}
	// Setting the vehicle emits route.assigned.
	res = env.do(t, http.MethodPatch, "/api/v1/transport/assignments/"+assignment.ID,
		map[string]any{"vehicle_id": vehicle.ID}, admin, true)
	mustStatus(t, res, http.StatusOK, "set assignment vehicle")
	assignment = decodeInto[transport.Assignment](t, res, "assignment")
	if assignment.VehicleID == nil || *assignment.VehicleID != vehicle.ID {
		t.Fatalf("assignment vehicle = %v, want %s", assignment.VehicleID, vehicle.ID)
	}
	if env.outboxCount(t, env.tenantA, "transport.route.assigned") != 1 {
		t.Fatal("transport.route.assigned event is missing from the outbox")
	}
	// The linked rows read back in tenant A.
	res = env.do(t, http.MethodGet, "/api/v1/transport/vehicles/"+vehicle.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get vehicle")
	res = env.do(t, http.MethodGet, "/api/v1/transport/drivers/"+driver.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get driver")
	res = env.do(t, http.MethodGet, "/api/v1/transport/assignments/"+assignment.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get assignment")
	assignment = decodeInto[transport.Assignment](t, res, "assignment")
	if assignment.PickupStatus != "picked_up" || assignment.DropStatus != "dropped" {
		t.Fatalf("assignment legs after read-back = %+v, want picked_up and dropped", assignment)
	}
}

// TestPhase4TenantIsolationAllDomains is gate criterion (e): one
// read and one write per new Phase 4 domain, each denied
// cross-tenant with 404, unauthenticated with 401, and
// wrong-permission with 403.
func TestPhase4TenantIsolationAllDomains(t *testing.T) {
	env := newP4Env(t)
	admin := env.adminA
	adminB := env.adminB
	studentID, yearID := env.mustStudentYear(t, admin)
	campusID := env.mustCampus(t, "CAMP-ISO")
	st := env.mustHostelStructure(t, admin)
	res := env.do(t, http.MethodPost, "/api/v1/library/catalogue",
		map[string]any{"title": "Isolation Book", "author": "Test Author", "category": "textbook"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create catalogue item")
	item := decodeInto[library.CatalogueItem](t, res, "catalogue item")
	res = env.do(t, http.MethodPost, "/api/v1/library/copies",
		map[string]any{"catalogue_item_id": item.ID, "barcode": "BC-ISO-1"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create copy")
	cp := decodeInto[library.Copy](t, res, "copy")
	res = env.do(t, http.MethodPost, "/api/v1/transport/routes",
		map[string]any{"name": "Route ISO", "code": "R-ISO", "start_point": "Gate", "end_point": "Town"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create route")
	route := decodeInto[transport.Route](t, res, "route")
	res = env.do(t, http.MethodPost, "/api/v1/facilities",
		map[string]any{"campus_id": campusID, "name": "Isolation Hall", "facility_type": "auditorium"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create facility")
	facility := decodeInto[facilities.Facility](t, res, "facility")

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
	for _, path := range []string{"/api/v1/hostel/buildings", "/api/v1/library/catalogue", "/api/v1/transport/routes", "/api/v1/facilities"} {
		emptyList(path)
	}

	t.Run("hostel", func(t *testing.T) {
		res := env.do(t, http.MethodGet, "/api/v1/hostel/buildings/"+st.building, nil, adminB, false)
		expect404(t, res, "cross-tenant building read")
		if strings.Contains(res.Body.String(), "Gate Hostel") {
			t.Fatal("cross-tenant building read leaked the building name")
		}
		res = env.do(t, http.MethodPost, "/api/v1/hostel/buildings/"+st.building+"/blocks",
			map[string]any{"building_id": st.building, "name": "Block B"}, adminB, true)
		expect404(t, res, "cross-tenant block write")
		res = env.do(t, http.MethodGet, "/api/v1/hostel/buildings/"+st.building, nil, nil, false)
		expect401(t, res, "unauthenticated building read")
		res = env.do(t, http.MethodPost, "/api/v1/hostel/buildings",
			map[string]any{"name": "x", "building_type": "boys"}, nil, false)
		expect401(t, res, "unauthenticated building write")
		res = env.do(t, http.MethodGet, "/api/v1/hostel/buildings/"+st.building, nil, env.readerA, false)
		expect403(t, res, "reader without structure.read reads building")
		res = env.do(t, http.MethodPost, "/api/v1/hostel/buildings",
			map[string]any{"name": "x", "building_type": "boys"}, env.readerA, true)
		expect403(t, res, "reader without structure.manage creates building")
	})

	t.Run("library", func(t *testing.T) {
		res := env.do(t, http.MethodGet, "/api/v1/library/catalogue/"+item.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant catalogue read")
		if strings.Contains(res.Body.String(), "Isolation Book") {
			t.Fatal("cross-tenant catalogue read leaked the title")
		}
		res = env.do(t, http.MethodPost, "/api/v1/library/loans",
			map[string]any{"copy_id": cp.ID, "student_id": studentID, "due_at": time.Now().UTC().Add(7 * 24 * time.Hour).Format(time.RFC3339)}, adminB, true)
		expect404(t, res, "cross-tenant loan write")
		res = env.do(t, http.MethodGet, "/api/v1/library/catalogue/"+item.ID, nil, nil, false)
		expect401(t, res, "unauthenticated catalogue read")
		res = env.do(t, http.MethodPost, "/api/v1/library/catalogue",
			map[string]any{"title": "x", "author": "x", "category": "fiction"}, nil, false)
		expect401(t, res, "unauthenticated catalogue write")
		res = env.do(t, http.MethodGet, "/api/v1/library/catalogue/"+item.ID, nil, env.parentA, false)
		expect403(t, res, "parent without catalogue.read reads catalogue")
		res = env.do(t, http.MethodPost, "/api/v1/library/catalogue",
			map[string]any{"title": "x", "author": "x", "category": "fiction"}, env.parentA, true)
		expect403(t, res, "parent without catalogue.manage creates catalogue item")
	})

	t.Run("transport", func(t *testing.T) {
		res := env.do(t, http.MethodGet, "/api/v1/transport/routes/"+route.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant route read")
		res = env.do(t, http.MethodPost, "/api/v1/transport/assignments",
			map[string]any{"student_id": studentID, "route_id": route.ID, "stop_id": testUUID(), "academic_year_id": yearID}, adminB, true)
		expect404(t, res, "cross-tenant assignment write")
		res = env.do(t, http.MethodGet, "/api/v1/transport/routes/"+route.ID, nil, nil, false)
		expect401(t, res, "unauthenticated route read")
		res = env.do(t, http.MethodPost, "/api/v1/transport/routes",
			map[string]any{"name": "x", "code": "R-X", "start_point": "A", "end_point": "B"}, nil, false)
		expect401(t, res, "unauthenticated route write")
		res = env.do(t, http.MethodGet, "/api/v1/transport/routes/"+route.ID, nil, env.parentA, false)
		expect403(t, res, "parent without route.read reads route")
		res = env.do(t, http.MethodPost, "/api/v1/transport/routes",
			map[string]any{"name": "x", "code": "R-X", "start_point": "A", "end_point": "B"}, env.parentA, true)
		expect403(t, res, "parent without route.manage creates route")
	})

	t.Run("facilities", func(t *testing.T) {
		res := env.do(t, http.MethodGet, "/api/v1/facilities/"+facility.ID, nil, adminB, false)
		expect404(t, res, "cross-tenant facility read")
		day := time.Date(2030, 6, 3, 10, 0, 0, 0, time.UTC)
		res = env.do(t, http.MethodPost, "/api/v1/facilities/bookings",
			map[string]any{"facility_id": facility.ID, "purpose": "Class",
				"starts_at": day.Format(time.RFC3339), "ends_at": day.Add(time.Hour).Format(time.RFC3339)}, adminB, true)
		expect404(t, res, "cross-tenant booking write")
		res = env.do(t, http.MethodGet, "/api/v1/facilities/"+facility.ID, nil, nil, false)
		expect401(t, res, "unauthenticated facility read")
		res = env.do(t, http.MethodPost, "/api/v1/facilities",
			map[string]any{"campus_id": campusID, "name": "x", "facility_type": "room"}, nil, false)
		expect401(t, res, "unauthenticated facility write")
		res = env.do(t, http.MethodGet, "/api/v1/facilities/"+facility.ID, nil, env.parentA, false)
		expect403(t, res, "parent without facilities.read reads facility")
		res = env.do(t, http.MethodPost, "/api/v1/facilities",
			map[string]any{"campus_id": campusID, "name": "x", "facility_type": "room"}, env.parentA, true)
		expect403(t, res, "parent without booking.manage creates facility")
	})
}

// TestPhase4ContractSpotCheck compares every Phase 4 OpenAPI path
// against the live routes: an unauthenticated request must get 401
// (route exists, auth enforced), never 404 (missing) or 405
// (wrong method). It also checks every Phase 4 event schema file
// parses, declares the envelope with the matching event_type
// const, and is listed in the events registry, and records the
// known finance drift.
func TestPhase4ContractSpotCheck(t *testing.T) {
	env := newP4Env(t)

	// Health: 200, db ready, all fifteen modules listed.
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
		"communication", "notifications", "websocket"} {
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
	if len(health.Modules) != 15 {
		t.Fatalf("health modules = %d, want 15", len(health.Modules))
	}

	// Every Phase 4 contract path x method, unauthenticated: 401.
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
			if op["x-phase"] != float64(4) || op["x-planned"] == true {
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
	if checked != 163 {
		t.Fatalf("checked Phase 4 operations = %d, want 163", checked)
	}

	// Every Phase 4 event schema file: parses, declares the full
	// envelope with the matching event_type const, and is listed
	// in the events registry (api/events/README.md).
	events := []string{
		"facilities.booking.cancelled", "facilities.booking.created",
		"facilities.maintenance.requested", "facilities.maintenance.resolved",
		"hostel.allocation.created", "hostel.allocation.transferred",
		"hostel.application.decided", "hostel.application.submitted",
		"hostel.bed.allocated", "hostel.incident.reported",
		"hostel.outpass.approved", "hostel.outpass.returned",
		"hostel.resident.checked_in", "hostel.resident.checked_out",
		"hostel.rollcall.marked", "hostel.ticket.resolved",
		"hostel.visitor.checked_in",
		"library.fine.recorded", "library.item.issued",
		"library.item.overdue", "library.item.returned",
		"library.reservation.created",
		"transport.route.assigned", "transport.route.changed",
		"transport.student.mapped", "transport.trip.status.changed",
		"transport.vehicle.document.expiring",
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
	if len(events) != 27 {
		t.Fatalf("Phase 4 event schemas checked = %d, want 27", len(events))
	}

	// Drift (recorded, not fixed here): the contract now defines
	// GET /api/v1/finance/invoices as a real operation
	// (0.5.0-phase5), but no finance route is registered yet (the
	// Phase 5 finance domain builds it), so the live server still
	// answers 404.
	finRes := env.do(t, http.MethodGet, "/api/v1/finance/invoices", nil, env.adminA, false)
	if finRes.Code != http.StatusNotFound {
		t.Fatalf("GET /api/v1/finance/invoices = %d, want 404 (no live route yet; contract now defines the real operation): %s", finRes.Code, finRes.Body.String())
	}
}

// TestPhase4GatewayDedupStillHolds is the Phase 3 regression for
// the gateway duplicate-delivery window (Phase 3 Finding 2, fixed
// in U4): a message sent while the recipient is offline, then a
// subscribe landing immediately in the replay window, delivers
// exactly one copy of the missed message, never the anchor.
func TestPhase4GatewayDedupStillHolds(t *testing.T) {
	env := newP4Env(t)
	group := env.mustGroup(t, env.teacherA, "p4-parent-a@example.test")

	a := env.dial(t, env.teacherA, "")
	a.send(t, websocket.ClientMessage{Type: "subscribe", ConversationID: group.ID})
	m0, replay := env.mustMessage(t, env.teacherA, group.ID, "anchor", "gate-p4-dedup-0")
	if replay {
		t.Fatal("first send reported a replay")
	}
	anchor := a.waitEvent(t, 5*time.Second, func(ev websocket.WebSocketEvent) bool {
		return ev.Type == "communication.message.created" && p4EventMessageID(ev) == m0.ID
	})
	if anchor.EventID == "" {
		t.Fatal("anchor delivery carried no event id")
	}
	// Parent is offline when the second message is sent.
	m1, _ := env.mustMessage(t, env.teacherA, group.ID, "missed while offline", "gate-p4-dedup-1")
	if got := env.messageCount(t, group.ID); got != 2 {
		t.Fatalf("message rows = %d, want 2", got)
	}
	// Subscribe immediately, inside one relay poll interval of
	// the send: the replay must deliver m1 exactly once, and the
	// relay must not add a live second copy.
	b := env.dial(t, env.parentA, "")
	b.send(t, websocket.ClientMessage{Type: "subscribe", ConversationID: group.ID, AfterMessageID: m0.ID})
	deliveries := 0
	deadline := time.After(900 * time.Millisecond)
collect:
	for {
		select {
		case raw := <-b.recv:
			var ev websocket.WebSocketEvent
			if err := json.Unmarshal(raw, &ev); err != nil {
				continue
			}
			if ev.Type != "communication.message.created" {
				continue
			}
			switch p4EventMessageID(ev) {
			case m1.ID:
				deliveries++
			case m0.ID:
				t.Fatalf("replay delivered the anchor %q, want only messages after it", m0.ID)
			}
		case err := <-b.errs:
			t.Fatalf("connection closed while collecting replay: %v", err)
		case <-deadline:
			break collect
		}
	}
	if deliveries != 1 {
		t.Fatalf("deliveries of the missed message = %d, want exactly 1", deliveries)
	}
	if got := env.messageCount(t, group.ID); got != 2 {
		t.Fatalf("message rows after replay = %d, want 2", got)
	}
}

// TestPhase4DeviceRevokeBlocksRefresh is the Phase 3 regression
// for the U5 identity follow-up: a session bound to a device by
// device_id cannot refresh once that device is revoked. The
// refresh is rejected with 401 identity.refresh_revoked and the
// session is revoked; a session with no device link refreshes
// normally through the same revoke.
func TestPhase4DeviceRevokeBlocksRefresh(t *testing.T) {
	env := newP4Env(t)
	d := env.mustRegisterDevice(t, env.parentA, "gate-install-refresh-p4", "token-refresh-p4")
	linked := env.loginWithDevice(t, "p4-parent-a@example.test", d.ID)
	var stored *string
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT device_id::text FROM sessions WHERE id = $1`, linked.sessionID).Scan(&stored); err != nil {
		t.Fatalf("read sessions.device_id: %v", err)
	}
	if stored == nil || *stored != d.ID {
		t.Fatalf("sessions.device_id = %v, want %q", stored, d.ID)
	}
	res := env.do(t, http.MethodPost, "/api/v1/notifications/devices/"+d.ID+"/revoke", nil, env.parentA, true)
	mustStatus(t, res, http.StatusOK, "revoke device")
	if res := env.refresh(t, linked); res.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after device revoke = %d, want 401: %s", res.Code, res.Body.String())
	}
	if code := decodeError(t, env.refresh(t, linked)); code != "identity.refresh_revoked" {
		t.Fatalf("refresh after device revoke error = %q, want identity.refresh_revoked", code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/identity/auth/me", nil, linked, false)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("me after device-revoke refresh = %d, want 401 (session revoked)", res.Code)
	}
	// The parent's original session carries no device link: its
	// refresh still succeeds after the same device revoke.
	if res := env.refresh(t, env.parentA); res.Code != http.StatusOK {
		t.Fatalf("refresh without device link = %d, want 200: %s", res.Code, res.Body.String())
	}
}

// p4LoadOpenAPI is unused: the Phase 4 spot-check reuses
// p3LoadOpenAPI from the Phase 3 gate file, which already pins
// version 0.5.0-phase5.
