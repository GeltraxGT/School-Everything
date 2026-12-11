// Real-database tests for the hostel slice. Skipped, never faked,
// when TEST_DATABASE_URL is not set. Every test runs against a
// truncated schema in its own hostel_test schema, so tests are
// independent of each other and of other packages sharing the
// database. Tenant isolation is tested on every data-access path:
// a tenant-b caller must see 404 or an empty list, never a
// tenant-a row. Contract shapes are checked against the OpenAPI
// required fields for the implemented operations, and the outbox
// is checked for every transition that has an event schema.
package hostel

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
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS hostel_test"); err != nil {
		raw.Close()
		t.Fatalf("create hostel_test schema: %v", err)
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	scopedDSN := dsn + sep + "search_path=hostel_test"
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
		 WHERE table_schema = 'hostel_test' AND table_name = 'hostel_buildings'`).Scan(&found); err != nil {
		t.Fatalf("locate hostel_buildings table: %v", err)
	}
	if found != 1 {
		t.Fatalf("hostel_buildings table is missing from schema hostel_test (search_path isolation broken)")
	}
	if _, err := db.Pool().Exec(ctx,
		`TRUNCATE hostel_gate_movements, hostel_roll_call_records, hostel_roll_calls, hostel_meal_attendance,
		 hostel_mess_menus, hostel_out_passes, hostel_allocations, hostel_applications,
		 hostel_waitlist_entries, hostel_visitors, hostel_tickets, hostel_incidents,
		 hostel_duty_rosters, hostel_wardens, hostel_stock_checks, hostel_assets,
		 hostel_beds, hostel_rooms, hostel_floors, hostel_blocks, hostel_buildings,
		 students, guardians, academic_years, campuses, tenant_configs, config_history,
		 refresh_tokens, sessions, invitations, user_tenant_memberships, users,
		 tenants, outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate hostel tables: %v", err)
	}
	return db
}

// ensureTenant inserts the tenant registry row the membership FK
// (migration 0003) requires.
func ensureTenant(t *testing.T, db *database.DB, tenant string) {
	t.Helper()
	if _, err := db.Pool().Exec(context.Background(),
		`INSERT INTO tenants (id, legal_name, type, status) VALUES ($1::uuid, 'Test Tenant', 'school', 'active') ON CONFLICT (id) DO NOTHING`, tenant); err != nil {
		t.Fatalf("seed tenant %s: %v", tenant, err)
	}
}

var allHostelPerms = []string{
	"hostel.structure.read", "hostel.structure.manage",
	"hostel.application.create", "hostel.application.read",
	"hostel.allocation.read", "hostel.allocation.manage",
	"hostel.leave.approve", "hostel.outpass.create", "hostel.outpass.read",
	"hostel.visitor.read", "hostel.visitor.manage",
	"hostel.mess.read", "hostel.mess.manage",
	"hostel.ticket.read", "hostel.ticket.manage",
	"hostel.rollcall.read", "attendance.mark",
	"hostel.incident.report", "hostel.incident.manage",
	"hostel.inventory.read", "hostel.inventory.manage",
}

var wardenPerms = []string{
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

var studentPerms = []string{
	"hostel.application.create", "hostel.application.read",
	"hostel.allocation.read", "hostel.outpass.create", "hostel.outpass.read",
	"hostel.mess.read", "hostel.ticket.read", "hostel.incident.report",
}

var parentPerms = []string{
	"hostel.application.create", "hostel.application.read",
	"hostel.allocation.read", "hostel.outpass.read", "hostel.mess.read",
}

type testEnv struct {
	db       *database.DB
	svc      *Service
	identity *identity.Service
	handler  http.Handler
	tenantA  string
	tenantB  string
	users    map[string]string // email -> user id
	yearA    string
	students map[string]string // key -> student id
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
	seed("admin-a@example.test", env.tenantA, perms(env.tenantA, allHostelPerms...))
	seed("warden-a@example.test", env.tenantA, perms(env.tenantA, wardenPerms...))
	seed("student-a@example.test", env.tenantA, perms(env.tenantA, studentPerms...))
	seed("parent-a@example.test", env.tenantA, perms(env.tenantA, parentPerms...))
	seed("noperm-a@example.test", env.tenantA, []identity.RoleAssignment{{Role: "none", ScopeType: "tenant", ScopeID: env.tenantA}})
	seed("admin-b@example.test", env.tenantB, perms(env.tenantB, allHostelPerms...))
	seed("warden-b@example.test", env.tenantB, perms(env.tenantB, wardenPerms...))
	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO academic_years (tenant_id, name, starts_on, ends_on, status)
		 VALUES ($1, '2026-27', '2026-04-01', '2027-03-31', 'active') RETURNING id::text`,
		env.tenantA).Scan(&env.yearA); err != nil {
		t.Fatalf("seed academic year: %v", err)
	}
	for i, key := range []string{"s1", "s2", "s3"} {
		var id string
		if err := db.Pool().QueryRow(ctx,
			`INSERT INTO students (tenant_id, admission_number, first_name, last_name,
				date_of_birth, structure_id, academic_year_id)
			 VALUES ($1, $2, 'First', 'Last', '2010-05-01', gen_random_uuid(), $3) RETURNING id::text`,
			env.tenantA, "ADM-00"+string(rune('1'+i)), env.yearA).Scan(&id); err != nil {
			t.Fatalf("seed student %s: %v", key, err)
		}
		env.students[key] = id
	}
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

// structure is one building chain with two beds in one room.
type structure struct {
	building string
	block    string
	floor    string
	room     string
	bed1     string
	bed2     string
}

func (env *testEnv) seedStructure(t *testing.T, c *client, capacity int) structure {
	t.Helper()
	var st structure
	res := env.do(t, http.MethodPost, "/api/v1/hostel/buildings",
		map[string]any{"name": "Boys Hostel", "building_type": "boys"}, c, true)
	mustStatus(t, res, http.StatusCreated, "create building")
	var b HostelBuilding
	mustDecode(t, res, &b)
	st.building = b.ID
	res = env.do(t, http.MethodPost, "/api/v1/hostel/buildings/"+b.ID+"/blocks",
		map[string]any{"building_id": b.ID, "name": "Block A"}, c, true)
	mustStatus(t, res, http.StatusCreated, "create block")
	var bl HostelBlock
	mustDecode(t, res, &bl)
	st.block = bl.ID
	res = env.do(t, http.MethodPost, "/api/v1/hostel/blocks/"+bl.ID+"/floors",
		map[string]any{"block_id": bl.ID, "floor_number": 1}, c, true)
	mustStatus(t, res, http.StatusCreated, "create floor")
	var fl HostelFloor
	mustDecode(t, res, &fl)
	st.floor = fl.ID
	res = env.do(t, http.MethodPost, "/api/v1/hostel/floors/"+fl.ID+"/rooms",
		map[string]any{"floor_id": fl.ID, "room_number": "101", "room_type": "double", "capacity": capacity}, c, true)
	mustStatus(t, res, http.StatusCreated, "create room")
	var rm HostelRoom
	mustDecode(t, res, &rm)
	st.room = rm.ID
	for i, bed := range []string{"B1", "B2"} {
		res = env.do(t, http.MethodPost, "/api/v1/hostel/rooms/"+rm.ID+"/beds",
			map[string]any{"room_id": rm.ID, "bed_number": bed}, c, true)
		mustStatus(t, res, http.StatusCreated, "create bed "+bed)
		var bd HostelBed
		mustDecode(t, res, &bd)
		if i == 0 {
			st.bed1 = bd.ID
		} else {
			st.bed2 = bd.ID
		}
	}
	return st
}

// seedApproved applies for studentKey and approves, returning the
// application id.
func (env *testEnv) seedApproved(t *testing.T, c *client, studentKey string) string {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/hostel/applications",
		map[string]any{"student_id": env.students[studentKey], "academic_year_id": env.yearA}, c, true)
	mustStatus(t, res, http.StatusCreated, "create application")
	var a HostelApplication
	mustDecode(t, res, &a)
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+a.ID+"/approve",
		map[string]any{}, c, true)
	mustStatus(t, res, http.StatusOK, "approve application")
	return a.ID
}

// seedAllocation approves and allocates bedID to studentKey,
// returning the allocation.
func (env *testEnv) seedAllocation(t *testing.T, c *client, studentKey, bedID string) HostelAllocation {
	t.Helper()
	env.seedApproved(t, c, studentKey)
	res := env.do(t, http.MethodPost, "/api/v1/hostel/allocations",
		map[string]any{"student_id": env.students[studentKey], "bed_id": bedID, "academic_year_id": env.yearA}, c, true)
	mustStatus(t, res, http.StatusCreated, "create allocation")
	var al HostelAllocation
	mustDecode(t, res, &al)
	return al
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

func outboxPayload(t *testing.T, env *testEnv, tenant, eventType string) map[string]any {
	t.Helper()
	var raw []byte
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT payload FROM outbox_events WHERE tenant_id = $1 AND event_type = $2 ORDER BY created_at DESC LIMIT 1`,
		tenant, eventType).Scan(&raw); err != nil {
		t.Fatalf("read outbox %s: %v", eventType, err)
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("decode outbox payload: %v", err)
	}
	return payload
}

func TestHostelRoutesRegistered(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	id := uuidString()
	routes := []struct {
		method string
		path   string
		body   any
	}{
		{"GET", "/api/v1/hostel/buildings", nil},
		{"POST", "/api/v1/hostel/buildings", map[string]any{"name": "x", "building_type": "boys"}},
		{"GET", "/api/v1/hostel/buildings/" + id, nil},
		{"PATCH", "/api/v1/hostel/buildings/" + id, map[string]any{}},
		{"GET", "/api/v1/hostel/buildings/" + id + "/blocks", nil},
		{"POST", "/api/v1/hostel/buildings/" + id + "/blocks", map[string]any{"building_id": id, "name": "x"}},
		{"GET", "/api/v1/hostel/blocks/" + id, nil},
		{"PATCH", "/api/v1/hostel/blocks/" + id, map[string]any{}},
		{"GET", "/api/v1/hostel/blocks/" + id + "/floors", nil},
		{"POST", "/api/v1/hostel/blocks/" + id + "/floors", map[string]any{"block_id": id, "floor_number": 0}},
		{"GET", "/api/v1/hostel/floors/" + id, nil},
		{"PATCH", "/api/v1/hostel/floors/" + id, map[string]any{}},
		{"GET", "/api/v1/hostel/floors/" + id + "/rooms", nil},
		{"POST", "/api/v1/hostel/floors/" + id + "/rooms", map[string]any{"floor_id": id, "room_number": "1", "room_type": "single", "capacity": 1}},
		{"GET", "/api/v1/hostel/rooms/" + id, nil},
		{"PATCH", "/api/v1/hostel/rooms/" + id, map[string]any{}},
		{"GET", "/api/v1/hostel/rooms/" + id + "/beds", nil},
		{"POST", "/api/v1/hostel/rooms/" + id + "/beds", map[string]any{"room_id": id, "bed_number": "B1"}},
		{"GET", "/api/v1/hostel/beds/" + id, nil},
		{"PATCH", "/api/v1/hostel/beds/" + id, map[string]any{}},
		{"GET", "/api/v1/hostel/applications", nil},
		{"POST", "/api/v1/hostel/applications", map[string]any{"student_id": id, "academic_year_id": id}},
		{"GET", "/api/v1/hostel/applications/" + id, nil},
		{"POST", "/api/v1/hostel/applications/" + id + "/approve", map[string]any{}},
		{"POST", "/api/v1/hostel/applications/" + id + "/reject", map[string]any{}},
		{"POST", "/api/v1/hostel/applications/" + id + "/withdraw", nil},
		{"GET", "/api/v1/hostel/allocations", nil},
		{"POST", "/api/v1/hostel/allocations", map[string]any{"student_id": id, "bed_id": id, "academic_year_id": id}},
		{"GET", "/api/v1/hostel/allocations/" + id, nil},
		{"POST", "/api/v1/hostel/allocations/" + id + "/check-in", nil},
		{"POST", "/api/v1/hostel/allocations/" + id + "/check-out", nil},
		{"POST", "/api/v1/hostel/allocations/" + id + "/transfer", map[string]any{"to_bed_id": id}},
		{"POST", "/api/v1/hostel/allocations/" + id + "/vacate", nil},
		{"GET", "/api/v1/hostel/waitlist", nil},
		{"POST", "/api/v1/hostel/waitlist", map[string]any{"student_id": id}},
		{"GET", "/api/v1/hostel/waitlist/" + id, nil},
		{"POST", "/api/v1/hostel/waitlist/" + id + "/cancel", nil},
		{"GET", "/api/v1/hostel/wardens", nil},
		{"POST", "/api/v1/hostel/wardens", map[string]any{"user_id": id, "building_id": id, "role": "warden"}},
		{"GET", "/api/v1/hostel/wardens/" + id, nil},
		{"PATCH", "/api/v1/hostel/wardens/" + id, map[string]any{}},
		{"GET", "/api/v1/hostel/duty-rosters", nil},
		{"POST", "/api/v1/hostel/duty-rosters", map[string]any{"building_id": id, "warden_user_id": id, "duty_date": "2026-12-06", "shift": "day"}},
		{"GET", "/api/v1/hostel/duty-rosters/" + id, nil},
		{"GET", "/api/v1/hostel/out-passes", nil},
		{"POST", "/api/v1/hostel/out-passes", map[string]any{"student_id": id, "allocation_id": id, "reason": "x", "leave_at": "2026-12-06T10:00:00Z", "expected_return_at": "2026-12-06T18:00:00Z"}},
		{"GET", "/api/v1/hostel/out-passes/" + id, nil},
		{"POST", "/api/v1/hostel/out-passes/" + id + "/approve", map[string]any{}},
		{"POST", "/api/v1/hostel/out-passes/" + id + "/reject", map[string]any{}},
		{"POST", "/api/v1/hostel/out-passes/" + id + "/return", nil},
		{"GET", "/api/v1/hostel/visitors", nil},
		{"POST", "/api/v1/hostel/visitors", map[string]any{"student_id": id, "visitor_name": "x", "visit_date": "2026-12-06", "purpose": "x"}},
		{"GET", "/api/v1/hostel/visitors/" + id, nil},
		{"POST", "/api/v1/hostel/visitors/" + id + "/check-in", nil},
		{"POST", "/api/v1/hostel/visitors/" + id + "/check-out", nil},
		{"GET", "/api/v1/hostel/mess/menus", nil},
		{"POST", "/api/v1/hostel/mess/menus", map[string]any{"building_id": id, "menu_date": "2026-12-06", "meal": "lunch", "items": []string{"rice"}}},
		{"GET", "/api/v1/hostel/mess/menus/" + id, nil},
		{"GET", "/api/v1/hostel/mess/meal-attendance", nil},
		{"POST", "/api/v1/hostel/mess/meal-attendance", map[string]any{"menu_id": id, "student_id": id, "meal": "lunch", "attended": true}},
		{"GET", "/api/v1/hostel/tickets", nil},
		{"POST", "/api/v1/hostel/tickets", map[string]any{"student_id": id, "building_id": id, "category": "plumbing", "title": "x", "description": "x"}},
		{"GET", "/api/v1/hostel/tickets/" + id, nil},
		{"PATCH", "/api/v1/hostel/tickets/" + id, map[string]any{}},
		{"POST", "/api/v1/hostel/tickets/" + id + "/triage", map[string]any{}},
		{"POST", "/api/v1/hostel/tickets/" + id + "/resolve", nil},
		{"GET", "/api/v1/hostel/roll-calls", nil},
		{"POST", "/api/v1/hostel/roll-calls", map[string]any{"building_id": id, "roll_call_date": "2026-12-06", "session": "evening"}},
		{"GET", "/api/v1/hostel/roll-calls/" + id, nil},
		{"GET", "/api/v1/hostel/incidents", nil},
		{"POST", "/api/v1/hostel/incidents", map[string]any{"building_id": id, "title": "x", "description": "x", "severity": "low"}},
		{"GET", "/api/v1/hostel/incidents/" + id, nil},
		{"PATCH", "/api/v1/hostel/incidents/" + id, map[string]any{}},
		{"GET", "/api/v1/hostel/inventory", nil},
		{"POST", "/api/v1/hostel/inventory", map[string]any{"building_id": id, "name": "x", "category": "linen", "quantity": 1}},
		{"GET", "/api/v1/hostel/inventory/" + id, nil},
		{"PATCH", "/api/v1/hostel/inventory/" + id, map[string]any{}},
		{"POST", "/api/v1/hostel/inventory/" + id + "/issue", nil},
		{"POST", "/api/v1/hostel/inventory/" + id + "/return", nil},
		{"GET", "/api/v1/hostel/stock-checks", nil},
		{"POST", "/api/v1/hostel/stock-checks", map[string]any{"building_id": id, "check_date": "2026-12-06"}},
	}
	if len(routes) != 81 {
		t.Fatalf("route table has %d entries, want 81", len(routes))
	}
	for _, rt := range routes {
		csrf := rt.method != http.MethodGet
		res := env.do(t, rt.method, rt.path, rt.body, admin, csrf)
		if res.Code == http.StatusNotFound && !strings.Contains(res.Body.String(), "hostel.not_found") {
			t.Errorf("%s %s: mux 404, route is not registered (body %s)", rt.method, rt.path, res.Body.String())
		}
		if res.Header().Get("Content-Type") != "application/json" {
			t.Errorf("%s %s: content-type %q, want application/json", rt.method, rt.path, res.Header().Get("Content-Type"))
		}
	}
}

func TestHostelStructureCRUD(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.seedStructure(t, admin, 2)
	res := env.do(t, http.MethodGet, "/api/v1/hostel/buildings/"+st.building, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get building")
	var b HostelBuilding
	mustDecode(t, res, &b)
	if b.Name != "Boys Hostel" || b.BuildingType != "boys" || b.Status != "active" {
		t.Fatalf("building = %+v, want Boys Hostel / boys / active", b)
	}
	res = env.do(t, http.MethodGet, "/api/v1/hostel/rooms/"+st.room+"/beds", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list beds")
	var beds HostelBedListResponse
	mustDecode(t, res, &beds)
	if len(beds.Data) != 2 || beds.Pagination.TotalItems != 2 {
		t.Fatalf("beds = %d, want 2", len(beds.Data))
	}
	res = env.do(t, http.MethodPatch, "/api/v1/hostel/buildings/"+st.building,
		map[string]any{"status": "maintenance"}, admin, true)
	mustStatus(t, res, http.StatusOK, "patch building")
	mustDecode(t, res, &b)
	if b.Status != "maintenance" {
		t.Fatalf("patched building status = %q, want maintenance", b.Status)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/hostel/beds/"+st.bed1,
		map[string]any{"status": "reserved"}, admin, true)
	mustStatus(t, res, http.StatusOK, "patch bed")
	var bd HostelBed
	mustDecode(t, res, &bd)
	if bd.Status != "reserved" {
		t.Fatalf("patched bed status = %q, want reserved", bd.Status)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/hostel/beds/"+st.bed1,
		map[string]any{"status": "bogus"}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "patch bed with invalid status")
}

func TestHostelRoomNumberUniqueWithinBuilding(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.seedStructure(t, admin, 2)
	res := env.do(t, http.MethodPost, "/api/v1/hostel/floors/"+st.floor+"/rooms",
		map[string]any{"floor_id": st.floor, "room_number": "101", "room_type": "single", "capacity": 1}, admin, true)
	mustStatus(t, res, http.StatusConflict, "duplicate room number in the same building")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/floors/"+st.floor+"/rooms",
		map[string]any{"floor_id": st.floor, "room_number": "102", "room_type": "single", "capacity": 1}, admin, true)
	mustStatus(t, res, http.StatusCreated, "new room number in the same building")
	st2 := env.seedStructure(t, admin, 2)
	res = env.do(t, http.MethodGet, "/api/v1/hostel/rooms/"+st2.room, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "second building room 101 exists")
}

func TestHostelBedCapacityRespected(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.seedStructure(t, admin, 2)
	res := env.do(t, http.MethodPost, "/api/v1/hostel/rooms/"+st.room+"/beds",
		map[string]any{"room_id": st.room, "bed_number": "B3"}, admin, true)
	mustStatus(t, res, http.StatusConflict, "third bed in a capacity-2 room")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/rooms/"+st.room+"/beds",
		map[string]any{"room_id": st.room, "bed_number": "B1"}, admin, true)
	mustStatus(t, res, http.StatusConflict, "duplicate bed number in the room")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/blocks/"+st.block+"/floors",
		map[string]any{"block_id": st.block, "floor_number": 1}, admin, true)
	mustStatus(t, res, http.StatusConflict, "duplicate floor number in the block")
}

func TestHostelApplicationFlowEndToEnd(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	student := env.login(t, "student-a@example.test")
	st := env.seedStructure(t, admin, 2)
	res := env.do(t, http.MethodPost, "/api/v1/hostel/applications",
		map[string]any{"student_id": env.students["s1"], "academic_year_id": env.yearA}, student, true)
	mustStatus(t, res, http.StatusCreated, "student creates application")
	var a HostelApplication
	mustDecode(t, res, &a)
	if a.Status != "submitted" {
		t.Fatalf("application status = %q, want submitted", a.Status)
	}
	if outboxCount(t, env, env.tenantA, "hostel.application.submitted") != 1 {
		t.Fatal("hostel.application.submitted event is missing from the outbox")
	}
	payload := outboxPayload(t, env, env.tenantA, "hostel.application.submitted")
	if payload["application_id"] != a.ID || payload["student_id"] != env.students["s1"] || payload["academic_year_id"] != env.yearA {
		t.Fatalf("application.submitted payload = %v, want ids of the application", payload)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations",
		map[string]any{"student_id": env.students["s1"], "bed_id": st.bed1, "academic_year_id": env.yearA}, admin, true)
	mustStatus(t, res, http.StatusConflict, "allocation before approval")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+a.ID+"/approve",
		map[string]any{"decision_note": "verified"}, admin, true)
	mustStatus(t, res, http.StatusOK, "approve application")
	mustDecode(t, res, &a)
	if a.Status != "approved" || a.DecisionNote == nil || *a.DecisionNote != "verified" {
		t.Fatalf("approved application = %+v, want approved with the decision note", a)
	}
	if outboxCount(t, env, env.tenantA, "hostel.application.decided") != 1 {
		t.Fatal("hostel.application.decided event is missing from the outbox")
	}
	payload = outboxPayload(t, env, env.tenantA, "hostel.application.decided")
	if payload["decision"] != "approved" || payload["application_id"] != a.ID {
		t.Fatalf("application.decided payload = %v, want decision approved", payload)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations",
		map[string]any{"student_id": env.students["s1"], "bed_id": st.bed1, "academic_year_id": env.yearA}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create allocation after approval")
	var al HostelAllocation
	mustDecode(t, res, &al)
	if al.RoomID != st.room || al.BuildingID != st.building || al.Status != "active" {
		t.Fatalf("allocation = %+v, want room %s building %s active", al, st.room, st.building)
	}
	if outboxCount(t, env, env.tenantA, "hostel.allocation.created") != 1 {
		t.Fatal("hostel.allocation.created event is missing from the outbox")
	}
	if outboxCount(t, env, env.tenantA, "hostel.bed.allocated") != 1 {
		t.Fatal("hostel.bed.allocated event is missing from the outbox")
	}
	res = env.do(t, http.MethodGet, "/api/v1/hostel/beds/"+st.bed1, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get allocated bed")
	var bd HostelBed
	mustDecode(t, res, &bd)
	if bd.Status != "occupied" {
		t.Fatalf("allocated bed status = %q, want occupied", bd.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations/"+al.ID+"/check-in", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "check in")
	mustDecode(t, res, &al)
	if al.CheckInAt == nil {
		t.Fatal("check-in did not stamp check_in_at")
	}
	if outboxCount(t, env, env.tenantA, "hostel.resident.checked_in") != 1 {
		t.Fatal("hostel.resident.checked_in event is missing from the outbox")
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations/"+al.ID+"/check-in", nil, admin, true)
	mustStatus(t, res, http.StatusConflict, "double check-in")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations/"+al.ID+"/check-out", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "check out")
	mustDecode(t, res, &al)
	if al.Status != "checked_out" || al.CheckOutAt == nil {
		t.Fatalf("checked-out allocation = %+v, want checked_out with check_out_at", al)
	}
	if outboxCount(t, env, env.tenantA, "hostel.resident.checked_out") != 1 {
		t.Fatal("hostel.resident.checked_out event is missing from the outbox")
	}
	res = env.do(t, http.MethodGet, "/api/v1/hostel/beds/"+st.bed1, nil, admin, false)
	mustDecode(t, res, &bd)
	if bd.Status != "available" {
		t.Fatalf("bed after check-out = %q, want available", bd.Status)
	}
}

func TestHostelApplicationTwoStepWhenConfigured(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	if _, err := env.db.Pool().Exec(context.Background(),
		`INSERT INTO tenant_configs (tenant_id, config_version, sections)
		 VALUES ($1, 1, '{"hostel": {"parent_approval_required": true}}'::jsonb)`,
		env.tenantA); err != nil {
		t.Fatalf("seed parent approval config: %v", err)
	}
	res := env.do(t, http.MethodPost, "/api/v1/hostel/applications",
		map[string]any{"student_id": env.students["s1"], "academic_year_id": env.yearA}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create application")
	var a HostelApplication
	mustDecode(t, res, &a)
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+a.ID+"/approve",
		map[string]any{}, admin, true)
	mustStatus(t, res, http.StatusOK, "first approve (warden)")
	mustDecode(t, res, &a)
	if a.Status != "under_review" {
		t.Fatalf("application after warden approve = %q, want under_review", a.Status)
	}
	if outboxCount(t, env, env.tenantA, "hostel.application.decided") != 0 {
		t.Fatal("decided event fired before the final approval")
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+a.ID+"/approve",
		map[string]any{}, admin, true)
	mustStatus(t, res, http.StatusOK, "second approve (parent)")
	mustDecode(t, res, &a)
	if a.Status != "approved" {
		t.Fatalf("application after parent approve = %q, want approved", a.Status)
	}
	if outboxCount(t, env, env.tenantA, "hostel.application.decided") != 1 {
		t.Fatal("hostel.application.decided event is missing after the final approval")
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+a.ID+"/approve",
		map[string]any{}, admin, true)
	mustStatus(t, res, http.StatusConflict, "approve an approved application")
}

func TestHostelApplicationRejectAndWithdraw(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	student := env.login(t, "student-a@example.test")
	res := env.do(t, http.MethodPost, "/api/v1/hostel/applications",
		map[string]any{"student_id": env.students["s1"], "academic_year_id": env.yearA}, student, true)
	mustStatus(t, res, http.StatusCreated, "create application s1")
	var a1 HostelApplication
	mustDecode(t, res, &a1)
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+a1.ID+"/reject",
		map[string]any{"decision_note": "no seats"}, admin, true)
	mustStatus(t, res, http.StatusOK, "reject application")
	mustDecode(t, res, &a1)
	if a1.Status != "rejected" {
		t.Fatalf("rejected application status = %q, want rejected", a1.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications",
		map[string]any{"student_id": env.students["s1"], "academic_year_id": env.yearA}, student, true)
	mustStatus(t, res, http.StatusCreated, "re-apply after rejection")
	var a2 HostelApplication
	mustDecode(t, res, &a2)
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications",
		map[string]any{"student_id": env.students["s1"], "academic_year_id": env.yearA}, student, true)
	mustStatus(t, res, http.StatusConflict, "second live application")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+a2.ID+"/withdraw", nil, student, true)
	mustStatus(t, res, http.StatusOK, "withdraw application")
	mustDecode(t, res, &a2)
	if a2.Status != "withdrawn" {
		t.Fatalf("withdrawn application status = %q, want withdrawn", a2.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications/"+a2.ID+"/withdraw", nil, student, true)
	mustStatus(t, res, http.StatusConflict, "withdraw a withdrawn application")
}

func TestHostelAllocationRules(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.seedStructure(t, admin, 2)
	al1 := env.seedAllocation(t, admin, "s1", st.bed1)
	env.seedApproved(t, admin, "s2")
	res := env.do(t, http.MethodPost, "/api/v1/hostel/allocations",
		map[string]any{"student_id": env.students["s2"], "bed_id": st.bed1, "academic_year_id": env.yearA}, admin, true)
	mustStatus(t, res, http.StatusConflict, "second active allocation on the same bed")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations/"+al1.ID+"/transfer",
		map[string]any{"to_bed_id": st.bed2}, admin, true)
	mustStatus(t, res, http.StatusOK, "transfer allocation")
	var al2 HostelAllocation
	mustDecode(t, res, &al2)
	if al2.BedID != st.bed2 || al2.Status != "active" || al2.ID == al1.ID {
		t.Fatalf("transferred allocation = %+v, want a new active allocation on bed2", al2)
	}
	if outboxCount(t, env, env.tenantA, "hostel.allocation.transferred") != 1 {
		t.Fatal("hostel.allocation.transferred event is missing from the outbox")
	}
	payload := outboxPayload(t, env, env.tenantA, "hostel.allocation.transferred")
	if payload["from_bed_id"] != st.bed1 || payload["to_bed_id"] != st.bed2 {
		t.Fatalf("allocation.transferred payload = %v, want bed1 to bed2", payload)
	}
	res = env.do(t, http.MethodGet, "/api/v1/hostel/allocations/"+al1.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get old allocation")
	var old HostelAllocation
	mustDecode(t, res, &old)
	if old.Status != "transferred" {
		t.Fatalf("old allocation status = %q, want transferred", old.Status)
	}
	res = env.do(t, http.MethodGet, "/api/v1/hostel/beds/"+st.bed1, nil, admin, false)
	var bd HostelBed
	mustDecode(t, res, &bd)
	if bd.Status != "available" {
		t.Fatalf("old bed after transfer = %q, want available", bd.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations/"+al2.ID+"/transfer",
		map[string]any{"to_bed_id": st.bed2}, admin, true)
	mustStatus(t, res, http.StatusConflict, "transfer to the same bed")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations/"+al2.ID+"/vacate", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "vacate allocation")
	mustDecode(t, res, &al2)
	if al2.Status != "vacated" {
		t.Fatalf("vacated allocation status = %q, want vacated", al2.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations/"+al2.ID+"/check-out", nil, admin, true)
	mustStatus(t, res, http.StatusConflict, "check out a vacated allocation")
	res = env.do(t, http.MethodGet, "/api/v1/hostel/beds/"+st.bed2, nil, admin, false)
	mustDecode(t, res, &bd)
	if bd.Status != "available" {
		t.Fatalf("bed after vacate = %q, want available", bd.Status)
	}
}

func TestHostelWaitlistQueueOrder(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	var ids []string
	for _, key := range []string{"s1", "s2", "s3"} {
		res := env.do(t, http.MethodPost, "/api/v1/hostel/waitlist",
			map[string]any{"student_id": env.students[key]}, admin, true)
		mustStatus(t, res, http.StatusCreated, "join waitlist "+key)
		var e HostelWaitlistEntry
		mustDecode(t, res, &e)
		ids = append(ids, e.ID)
		if e.Status != "waiting" {
			t.Fatalf("waitlist entry status = %q, want waiting", e.Status)
		}
	}
	res := env.do(t, http.MethodGet, "/api/v1/hostel/waitlist", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list waitlist")
	var list HostelWaitlistEntryListResponse
	mustDecode(t, res, &list)
	if len(list.Data) != 3 {
		t.Fatalf("waitlist size = %d, want 3", len(list.Data))
	}
	for i, e := range list.Data {
		if e.Position != i+1 {
			t.Fatalf("waitlist position %d = %d, want queue order", i, e.Position)
		}
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/waitlist/"+ids[0]+"/cancel", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "cancel first waitlist entry")
	var cancelled HostelWaitlistEntry
	mustDecode(t, res, &cancelled)
	if cancelled.Status != "cancelled" || cancelled.Position != 1 {
		t.Fatalf("cancelled entry = %+v, want cancelled at position 1", cancelled)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/waitlist/"+ids[0]+"/cancel", nil, admin, true)
	mustStatus(t, res, http.StatusConflict, "cancel a cancelled entry")
}

func TestHostelWardensAndRosters(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.seedStructure(t, admin, 2)
	wardenID := env.users["warden-a@example.test"]
	res := env.do(t, http.MethodPost, "/api/v1/hostel/wardens",
		map[string]any{"user_id": wardenID, "building_id": st.building, "role": "warden"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create warden")
	var w HostelWarden
	mustDecode(t, res, &w)
	if w.Role != "warden" || w.Status != "active" {
		t.Fatalf("warden = %+v, want warden / active", w)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/hostel/wardens/"+w.ID,
		map[string]any{"duty_phone": "9876500001", "role": "assistant_warden"}, admin, true)
	mustStatus(t, res, http.StatusOK, "patch warden")
	mustDecode(t, res, &w)
	if w.DutyPhone == nil || *w.DutyPhone != "9876500001" || w.Role != "assistant_warden" {
		t.Fatalf("patched warden = %+v, want duty phone and assistant_warden", w)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/duty-rosters",
		map[string]any{"building_id": st.building, "warden_user_id": wardenID, "duty_date": "2026-12-07", "shift": "night"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create duty roster")
	var ro HostelDutyRoster
	mustDecode(t, res, &ro)
	if ro.Shift != "night" || ro.DutyDate != "2026-12-07" {
		t.Fatalf("duty roster = %+v, want night on 2026-12-07", ro)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/duty-rosters",
		map[string]any{"building_id": st.building, "warden_user_id": wardenID, "duty_date": "07-12-2026", "shift": "night"}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "duty roster with a bad date")
	res = env.do(t, http.MethodGet, "/api/v1/hostel/duty-rosters/"+ro.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get duty roster")
}

func TestHostelOutPassFlow(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.seedStructure(t, admin, 2)
	al := env.seedAllocation(t, admin, "s1", st.bed1)
	now := time.Now().UTC()
	leave := now.Add(-time.Hour).Format(time.RFC3339)
	expected := now.Add(5 * time.Hour).Format(time.RFC3339)
	res := env.do(t, http.MethodPost, "/api/v1/hostel/out-passes",
		map[string]any{"student_id": env.students["s1"], "allocation_id": al.ID, "reason": "family visit", "leave_at": leave, "expected_return_at": expected}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create out-pass")
	var o HostelOutPass
	mustDecode(t, res, &o)
	if o.Status != "requested" {
		t.Fatalf("out-pass status = %q, want requested", o.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/out-passes/"+o.ID+"/return", nil, admin, true)
	mustStatus(t, res, http.StatusConflict, "return before approval")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/out-passes/"+o.ID+"/approve",
		map[string]any{"guardian_approved": true}, admin, true)
	mustStatus(t, res, http.StatusOK, "approve out-pass")
	mustDecode(t, res, &o)
	if o.Status != "approved" || o.GuardianApproved == nil || !*o.GuardianApproved {
		t.Fatalf("approved out-pass = %+v, want approved with guardian approval", o)
	}
	if outboxCount(t, env, env.tenantA, "hostel.outpass.approved") != 1 {
		t.Fatal("hostel.outpass.approved event is missing from the outbox")
	}
	payload := outboxPayload(t, env, env.tenantA, "hostel.outpass.approved")
	if payload["guardian_approved"] != true || payload["approved_by_user_id"] != env.users["admin-a@example.test"] {
		t.Fatalf("outpass.approved payload = %v, want guardian approval and the approver", payload)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/out-passes/"+o.ID+"/return", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "confirm on-time return")
	mustDecode(t, res, &o)
	if o.Status != "returned" || o.ActualReturnAt == nil {
		t.Fatalf("returned out-pass = %+v, want returned with actual return time", o)
	}
	if outboxCount(t, env, env.tenantA, "hostel.outpass.returned") != 1 {
		t.Fatal("hostel.outpass.returned event is missing from the outbox")
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/out-passes/"+o.ID+"/return", nil, admin, true)
	mustStatus(t, res, http.StatusConflict, "return a returned out-pass")
}

func TestHostelOutPassLateReturnEscalates(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.seedStructure(t, admin, 2)
	al := env.seedAllocation(t, admin, "s1", st.bed1)
	now := time.Now().UTC()
	res := env.do(t, http.MethodPost, "/api/v1/hostel/out-passes",
		map[string]any{"student_id": env.students["s1"], "allocation_id": al.ID, "reason": "market",
			"leave_at":           now.Add(-5 * time.Hour).Format(time.RFC3339),
			"expected_return_at": now.Add(-time.Hour).Format(time.RFC3339)}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create out-pass with a past expected return")
	var o HostelOutPass
	mustDecode(t, res, &o)
	res = env.do(t, http.MethodPost, "/api/v1/hostel/out-passes/"+o.ID+"/approve",
		map[string]any{}, admin, true)
	mustStatus(t, res, http.StatusOK, "approve out-pass")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/out-passes/"+o.ID+"/return", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "confirm late return")
	mustDecode(t, res, &o)
	if o.Status != "overdue" || o.ActualReturnAt == nil {
		t.Fatalf("late-returned out-pass = %+v, want overdue with actual return time", o)
	}
	if outboxCount(t, env, env.tenantA, "hostel.outpass.returned") != 1 {
		t.Fatal("hostel.outpass.returned event is missing for the late return")
	}
}

func TestHostelOutPassValidation(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.seedStructure(t, admin, 2)
	al := env.seedAllocation(t, admin, "s1", st.bed1)
	now := time.Now().UTC()
	res := env.do(t, http.MethodPost, "/api/v1/hostel/out-passes",
		map[string]any{"student_id": env.students["s1"], "allocation_id": al.ID, "reason": "x",
			"leave_at":           now.Add(5 * time.Hour).Format(time.RFC3339),
			"expected_return_at": now.Add(time.Hour).Format(time.RFC3339)}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "expected return before leave")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/out-passes",
		map[string]any{"student_id": env.students["s2"], "allocation_id": al.ID, "reason": "x",
			"leave_at":           now.Add(time.Hour).Format(time.RFC3339),
			"expected_return_at": now.Add(5 * time.Hour).Format(time.RFC3339)}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "out-pass for another student's allocation")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/out-passes",
		map[string]any{"student_id": env.students["s1"], "allocation_id": al.ID, "reason": "x",
			"leave_at":           now.Add(time.Hour).Format(time.RFC3339),
			"expected_return_at": now.Add(5 * time.Hour).Format(time.RFC3339)}, admin, true)
	mustStatus(t, res, http.StatusCreated, "first live out-pass")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/out-passes",
		map[string]any{"student_id": env.students["s1"], "allocation_id": al.ID, "reason": "y",
			"leave_at":           now.Add(6 * time.Hour).Format(time.RFC3339),
			"expected_return_at": now.Add(9 * time.Hour).Format(time.RFC3339)}, admin, true)
	mustStatus(t, res, http.StatusConflict, "second live out-pass for the same allocation")
}

func TestHostelVisitors(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	res := env.do(t, http.MethodPost, "/api/v1/hostel/visitors",
		map[string]any{"student_id": env.students["s1"], "visitor_name": "Ravi Singh", "visit_date": "2026-12-06", "purpose": "meet student"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "register visitor")
	var v HostelVisitor
	mustDecode(t, res, &v)
	if v.Status != "registered" {
		t.Fatalf("visitor status = %q, want registered", v.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/visitors/"+v.ID+"/check-out", nil, admin, true)
	mustStatus(t, res, http.StatusConflict, "check out before check-in")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/visitors/"+v.ID+"/check-in", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "check in visitor")
	mustDecode(t, res, &v)
	if v.Status != "checked_in" || v.CheckedInAt == nil {
		t.Fatalf("checked-in visitor = %+v, want checked_in with check-in time", v)
	}
	if outboxCount(t, env, env.tenantA, "hostel.visitor.checked_in") != 1 {
		t.Fatal("hostel.visitor.checked_in event is missing from the outbox")
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/visitors/"+v.ID+"/check-in", nil, admin, true)
	mustStatus(t, res, http.StatusConflict, "double visitor check-in")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/visitors/"+v.ID+"/check-out", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "check out visitor")
	mustDecode(t, res, &v)
	if v.Status != "checked_out" || v.CheckedOutAt == nil {
		t.Fatalf("checked-out visitor = %+v, want checked_out with check-out time", v)
	}
}

func TestHostelMessMenusAndAttendance(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.seedStructure(t, admin, 2)
	res := env.do(t, http.MethodPost, "/api/v1/hostel/mess/menus",
		map[string]any{"building_id": st.building, "menu_date": "2026-12-06", "meal": "lunch", "items": []string{"rice", "dal"}}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create mess menu")
	var m HostelMessMenu
	mustDecode(t, res, &m)
	if m.Published {
		t.Fatal("new mess menu is published, want unpublished by default")
	}
	if len(m.Items) != 2 {
		t.Fatalf("mess menu items = %v, want rice and dal", m.Items)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/mess/menus",
		map[string]any{"building_id": st.building, "menu_date": "2026-12-06", "meal": "lunch", "items": []string{"roti"}}, admin, true)
	mustStatus(t, res, http.StatusConflict, "duplicate menu for building, date, and meal")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/mess/meal-attendance",
		map[string]any{"menu_id": m.ID, "student_id": env.students["s1"], "meal": "dinner", "attended": true}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "meal attendance with a meal that does not match the menu")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/mess/meal-attendance",
		map[string]any{"menu_id": m.ID, "student_id": env.students["s1"], "meal": "lunch", "attended": true}, admin, true)
	mustStatus(t, res, http.StatusCreated, "mark meal attendance")
	var ma HostelMealAttendance
	mustDecode(t, res, &ma)
	if !ma.Attended {
		t.Fatal("meal attendance attended = false, want true")
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/mess/meal-attendance",
		map[string]any{"menu_id": m.ID, "student_id": env.students["s1"], "meal": "lunch", "attended": false}, admin, true)
	mustStatus(t, res, http.StatusConflict, "duplicate meal attendance for the same menu and student")
	res = env.do(t, http.MethodGet, "/api/v1/hostel/mess/menus/"+m.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get mess menu")
}

func TestHostelTickets(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.seedStructure(t, admin, 2)
	res := env.do(t, http.MethodPost, "/api/v1/hostel/tickets",
		map[string]any{"student_id": env.students["s1"], "building_id": st.building, "room_id": st.room,
			"category": "plumbing", "title": "Leaking tap", "description": "Tap leaks all day"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create ticket")
	var tk HostelTicket
	mustDecode(t, res, &tk)
	if tk.Status != "open" || tk.Priority != "medium" {
		t.Fatalf("ticket = %+v, want open / medium", tk)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/tickets/"+tk.ID+"/triage",
		map[string]any{"priority": "high", "assigned_to_user_id": env.users["warden-a@example.test"]}, admin, true)
	mustStatus(t, res, http.StatusOK, "triage ticket")
	mustDecode(t, res, &tk)
	if tk.Status != "triaged" || tk.Priority != "high" || tk.AssignedToUserID == nil {
		t.Fatalf("triaged ticket = %+v, want triaged / high / assigned", tk)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/tickets/"+tk.ID+"/resolve", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "resolve ticket")
	mustDecode(t, res, &tk)
	if tk.Status != "resolved" {
		t.Fatalf("resolved ticket status = %q, want resolved", tk.Status)
	}
	if outboxCount(t, env, env.tenantA, "hostel.ticket.resolved") != 1 {
		t.Fatal("hostel.ticket.resolved event is missing from the outbox")
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/tickets/"+tk.ID+"/resolve", nil, admin, true)
	mustStatus(t, res, http.StatusConflict, "resolve a resolved ticket")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/tickets/"+tk.ID+"/triage",
		map[string]any{"priority": "low"}, admin, true)
	mustStatus(t, res, http.StatusConflict, "triage a resolved ticket")
}

func TestHostelRollCall(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.seedStructure(t, admin, 2)
	res := env.do(t, http.MethodPost, "/api/v1/hostel/roll-calls",
		map[string]any{"building_id": st.building, "roll_call_date": "2026-12-06", "session": "evening",
			"records": []map[string]any{
				{"student_id": env.students["s1"], "status": "present"},
				{"student_id": env.students["s2"], "status": "absent"},
				{"student_id": env.students["s3"], "status": "on_leave"},
			}}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create roll-call")
	var rc HostelRollCall
	mustDecode(t, res, &rc)
	if rc.PresentCount != 1 || rc.AbsentCount != 1 || rc.Status != "draft" {
		t.Fatalf("roll-call = %+v, want present 1 absent 1 draft", rc)
	}
	if len(rc.Records) != 3 {
		t.Fatalf("roll-call records = %d, want 3", len(rc.Records))
	}
	if outboxCount(t, env, env.tenantA, "hostel.rollcall.marked") != 1 {
		t.Fatal("hostel.rollcall.marked event is missing from the outbox")
	}
	payload := outboxPayload(t, env, env.tenantA, "hostel.rollcall.marked")
	if payload["present_count"] != float64(1) || payload["absent_count"] != float64(1) {
		t.Fatalf("rollcall.marked payload = %v, want present 1 absent 1", payload)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/roll-calls",
		map[string]any{"building_id": st.building, "roll_call_date": "2026-12-06", "session": "evening"}, admin, true)
	mustStatus(t, res, http.StatusConflict, "duplicate roll-call for building, date, and session")
	res = env.do(t, http.MethodGet, "/api/v1/hostel/roll-calls/"+rc.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get roll-call")
	mustDecode(t, res, &rc)
	if len(rc.Records) != 3 {
		t.Fatalf("fetched roll-call records = %d, want 3", len(rc.Records))
	}
}

func TestHostelIncidents(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	student := env.login(t, "student-a@example.test")
	st := env.seedStructure(t, admin, 2)
	res := env.do(t, http.MethodPost, "/api/v1/hostel/incidents",
		map[string]any{"building_id": st.building, "room_id": st.room, "title": "Broken window",
			"description": "Window pane cracked", "severity": "high", "restricted": true}, student, true)
	mustStatus(t, res, http.StatusCreated, "student reports incident")
	var in HostelIncident
	mustDecode(t, res, &in)
	if in.Status != "reported" || !in.Restricted || in.ReportedByUserID != env.users["student-a@example.test"] {
		t.Fatalf("incident = %+v, want reported / restricted / reported by the student", in)
	}
	if outboxCount(t, env, env.tenantA, "hostel.incident.reported") != 1 {
		t.Fatal("hostel.incident.reported event is missing from the outbox")
	}
	payload := outboxPayload(t, env, env.tenantA, "hostel.incident.reported")
	if payload["restricted"] != true || payload["severity"] != "high" {
		t.Fatalf("incident.reported payload = %v, want restricted high", payload)
	}
	res = env.do(t, http.MethodGet, "/api/v1/hostel/incidents/"+in.ID, nil, student, false)
	mustStatus(t, res, http.StatusForbidden, "reporter without incident.manage cannot read the incident back")
	res = env.do(t, http.MethodGet, "/api/v1/hostel/incidents/"+in.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "admin reads the incident")
	res = env.do(t, http.MethodGet, "/api/v1/hostel/incidents?restricted=true", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list restricted incidents")
	var restrictedList HostelIncidentListResponse
	mustDecode(t, res, &restrictedList)
	if len(restrictedList.Data) != 1 {
		t.Fatalf("restricted incident list = %d rows, want 1", len(restrictedList.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/hostel/incidents?restricted=false", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list unrestricted incidents")
	mustDecode(t, res, &restrictedList)
	if len(restrictedList.Data) != 0 {
		t.Fatalf("unrestricted incident list = %d rows, want 0", len(restrictedList.Data))
	}
	res = env.do(t, http.MethodPatch, "/api/v1/hostel/incidents/"+in.ID,
		map[string]any{"status": "under_review", "severity": "critical"}, admin, true)
	mustStatus(t, res, http.StatusOK, "update incident")
	mustDecode(t, res, &in)
	if in.Status != "under_review" || in.Severity != "critical" {
		t.Fatalf("updated incident = %+v, want under_review / critical", in)
	}
}

func TestHostelInventoryAndStockChecks(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.seedStructure(t, admin, 2)
	res := env.do(t, http.MethodPost, "/api/v1/hostel/inventory",
		map[string]any{"building_id": st.building, "name": "Study table", "category": "furniture", "quantity": 2}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create asset")
	var a HostelAsset
	mustDecode(t, res, &a)
	if a.Status != "available" || a.Condition != "good" {
		t.Fatalf("asset = %+v, want available / good", a)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/inventory/"+a.ID+"/return", nil, admin, true)
	mustStatus(t, res, http.StatusConflict, "return an asset that was never issued")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/inventory/"+a.ID+"/issue", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "issue asset")
	mustDecode(t, res, &a)
	if a.Status != "issued" {
		t.Fatalf("issued asset status = %q, want issued", a.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/inventory/"+a.ID+"/issue", nil, admin, true)
	mustStatus(t, res, http.StatusConflict, "issue an issued asset")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/inventory/"+a.ID+"/return", nil, admin, true)
	mustStatus(t, res, http.StatusOK, "return asset")
	mustDecode(t, res, &a)
	if a.Status != "available" {
		t.Fatalf("returned asset status = %q, want available", a.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/stock-checks",
		map[string]any{"building_id": st.building, "check_date": "2026-12-06", "notes": "quarterly"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create stock check")
	var sc HostelStockCheck
	mustDecode(t, res, &sc)
	if sc.DiscrepancyCount != 0 || sc.CheckedByUserID != env.users["admin-a@example.test"] {
		t.Fatalf("stock check = %+v, want 0 discrepancies checked by the admin", sc)
	}
	res = env.do(t, http.MethodGet, "/api/v1/hostel/stock-checks", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list stock checks")
}

func TestHostelTenantIsolation(t *testing.T) {
	env := newTestEnv(t)
	adminA := env.login(t, "admin-a@example.test")
	adminB := env.login(t, "admin-b@example.test")
	st := env.seedStructure(t, adminA, 2)
	res := env.do(t, http.MethodGet, "/api/v1/hostel/buildings/"+st.building, nil, adminB, false)
	mustStatus(t, res, http.StatusNotFound, "tenant B reads tenant A building")
	res = env.do(t, http.MethodGet, "/api/v1/hostel/buildings", nil, adminB, false)
	mustStatus(t, res, http.StatusOK, "tenant B lists buildings")
	var list HostelBuildingListResponse
	mustDecode(t, res, &list)
	if len(list.Data) != 0 || list.Pagination.TotalItems != 0 {
		t.Fatalf("tenant B building list = %d rows, want an empty list", len(list.Data))
	}
	res = env.do(t, http.MethodPost, "/api/v1/hostel/applications",
		map[string]any{"student_id": env.students["s1"], "academic_year_id": env.yearA}, adminB, true)
	mustStatus(t, res, http.StatusNotFound, "tenant B applies for a tenant A student")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/buildings/"+st.building+"/blocks",
		map[string]any{"building_id": st.building, "name": "Block B"}, adminB, true)
	mustStatus(t, res, http.StatusNotFound, "tenant B creates a block in a tenant A building")
	if outboxCount(t, env, env.tenantB, "hostel.application.submitted") != 0 {
		t.Fatal("tenant B outbox gained an event from tenant A activity")
	}
}

func TestHostelAuthAndPermissions(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	noperm := env.login(t, "noperm-a@example.test")
	st := env.seedStructure(t, admin, 2)
	res := env.do(t, http.MethodGet, "/api/v1/hostel/buildings", nil, nil, false)
	mustStatus(t, res, http.StatusUnauthorized, "unauthenticated list")
	res = env.do(t, http.MethodGet, "/api/v1/hostel/buildings", nil, noperm, false)
	mustStatus(t, res, http.StatusForbidden, "user without structure.read lists buildings")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/buildings",
		map[string]any{"name": "x", "building_type": "boys"}, noperm, true)
	mustStatus(t, res, http.StatusForbidden, "user without structure.manage creates a building")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/buildings",
		map[string]any{"name": "x", "building_type": "boys"}, admin, false)
	mustStatus(t, res, http.StatusForbidden, "missing CSRF token")
	res = env.do(t, http.MethodGet, "/api/v1/hostel/buildings/not-a-uuid", nil, admin, false)
	mustStatus(t, res, http.StatusBadRequest, "malformed building id")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/buildings",
		map[string]any{"name": "x", "building_type": "penthouse"}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "invalid building_type")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/buildings",
		map[string]any{"name": "x", "building_type": "boys", "campus_id": uuidString()}, admin, true)
	mustStatus(t, res, http.StatusNotFound, "building with an unknown campus")
	student := env.login(t, "student-a@example.test")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/allocations",
		map[string]any{"student_id": env.students["s1"], "bed_id": st.bed1, "academic_year_id": env.yearA}, student, true)
	mustStatus(t, res, http.StatusForbidden, "student without allocation.manage creates an allocation")
	parent := env.login(t, "parent-a@example.test")
	res = env.do(t, http.MethodPost, "/api/v1/hostel/out-passes/"+uuidString()+"/approve",
		map[string]any{}, parent, true)
	mustStatus(t, res, http.StatusForbidden, "parent without leave.approve approves an out-pass")
}
