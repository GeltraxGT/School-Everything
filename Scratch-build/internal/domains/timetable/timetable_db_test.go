// Real-database tests for the timetable slice. Skipped, never
// faked, when TEST_DATABASE_URL is not set. Every test runs against
// a truncated schema, so tests are independent of each other.
package timetable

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
	// truncates, and outbox rows all live in timetable_test, and nothing
	// here touches public. The service itself is unchanged:
	// unqualified table names resolve through the pool's
	// search_path.
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		{
			t.Fatalf("connect to test PostgreSQL: %v", err)
		}
	}
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS timetable_test"); err != nil {
		{
			raw.Close()
			t.Fatalf("create timetable_test schema: %v", err)
		}
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		{
			sep = "&"
		}
	}
	scopedDSN := dsn + sep + "search_path=timetable_test"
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
	svc           *Service
	handler       http.Handler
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
	svc := NewService(db.Pool())
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(identitySvc))
	reg.Register(ModuleWithService(svc, identitySvc))
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	env := &testEnv{identitySvc: identitySvc, svc: svc, handler: mux, tenantA: newUUID(), tenantB: newUUID()}
	ensureTenant(t, db, env.tenantA)
	ensureTenant(t, db, env.tenantB)
	// Unique emails per env: packages share one test database and
	// run in parallel, so literal seed emails would collide across
	// packages and across runs. Tenants are already unique UUIDs.
	suffix := ids.New()[:8]
	env.adminAEmail = "admin-a-tt-" + suffix + "@example.test"
	env.teacherAEmail = "teacher-a-tt-" + suffix + "@example.test"
	env.teacherBEmail = "teacher-b-tt-" + suffix + "@example.test"
	env.adminBEmail = "admin-b-tt-" + suffix + "@example.test"
	adminRoles := []identity.RoleAssignment{{Role: "institution_administrator", ScopeType: "tenant", ScopeID: env.tenantA}}
	adminRolesB := []identity.RoleAssignment{{Role: "institution_administrator", ScopeType: "tenant", ScopeID: env.tenantB}}
	env.adminA = seedUser(t, identitySvc, env.adminAEmail, env.tenantA, adminRoles)
	env.teacherA = seedUser(t, identitySvc, env.teacherAEmail, env.tenantA,
		[]identity.RoleAssignment{{Role: "teacher", ScopeType: "class", ScopeID: "class-1"}})
	env.teacherB = seedUser(t, identitySvc, env.teacherBEmail, env.tenantB,
		[]identity.RoleAssignment{{Role: "teacher", ScopeType: "class", ScopeID: "class-1"}})
	env.adminB = seedUser(t, identitySvc, env.adminBEmail, env.tenantB, adminRolesB)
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

func slotBody(structure, subject, staff string, day int, starts, ends, room string) map[string]any {
	return map[string]any{
		"structure_id": structure, "subject_id": subject, "staff_user_id": staff,
		"day_of_week": day, "starts_at": starts, "ends_at": ends, "room": room,
		"academic_year_id": newUUID(),
	}
}

func (env *testEnv) createSlot(t *testing.T, c *client, body map[string]any) TimetableSlot {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/timetable/slots", body, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create slot = %d, want 201: %s", res.Code, res.Body.String())
	}
	var slot TimetableSlot
	if err := json.Unmarshal(res.Body.Bytes(), &slot); err != nil {
		t.Fatalf("decode slot: %v", err)
	}
	return slot
}

func outboxCount(t *testing.T, env *testEnv, tenant, eventType string) int {
	t.Helper()
	var n int
	if err := env.svc.pool.QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = $2`,
		tenant, eventType).Scan(&n); err != nil {
		t.Fatalf("count outbox %s: %v", eventType, err)
	}
	return n
}

func TestSlotCreateAndConflicts(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, env.adminAEmail)
	structure1, structure2 := newUUID(), newUUID()
	subject := newUUID()
	teacher1, teacher2 := env.teacherA.ID, newUUID()

	slot := env.createSlot(t, admin, slotBody(structure1, subject, teacher1, 1, "09:00", "10:00", "Room 12"))
	if slot.Status != "scheduled" || slot.TenantID != env.tenantA {
		t.Fatalf("created slot = %+v, want scheduled in tenant A", slot)
	}
	if outboxCount(t, env, env.tenantA, "timetable.slot.created") != 1 {
		t.Fatal("timetable.slot.created was not written to the outbox")
	}

	// Same teacher, overlapping time, different structure: conflict.
	res := env.do(t, http.MethodPost, "/api/v1/timetable/slots",
		slotBody(structure2, subject, teacher1, 1, "09:30", "10:30", "Room 13"), admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "timetable.conflict" {
		t.Fatalf("teacher overlap = %d %s, want 409 timetable.conflict", res.Code, res.Body.String())
	}
	// Same room, overlapping time, different teacher and structure: conflict.
	res = env.do(t, http.MethodPost, "/api/v1/timetable/slots",
		slotBody(structure2, subject, teacher2, 1, "09:30", "10:30", "Room 12"), admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "timetable.conflict" {
		t.Fatalf("room overlap = %d %s, want 409 timetable.conflict", res.Code, res.Body.String())
	}
	// Same structure, overlapping time, different teacher and room: conflict.
	res = env.do(t, http.MethodPost, "/api/v1/timetable/slots",
		slotBody(structure1, subject, teacher2, 1, "09:30", "10:30", "Room 13"), admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "timetable.conflict" {
		t.Fatalf("structure overlap = %d %s, want 409 timetable.conflict", res.Code, res.Body.String())
	}
	// Adjacent slots touch but do not overlap.
	env.createSlot(t, admin, slotBody(structure2, subject, teacher1, 1, "10:00", "11:00", "Room 13"))
	// Same teacher and time on a different day: no conflict.
	env.createSlot(t, admin, slotBody(structure2, subject, teacher1, 2, "09:00", "10:00", "Room 12"))
	// Invalid time range.
	res = env.do(t, http.MethodPost, "/api/v1/timetable/slots",
		slotBody(structure2, subject, teacher2, 1, "11:00", "10:00", "Room 14"), admin, true)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "timetable.validation_failed" {
		t.Fatalf("ends before starts = %d %s, want 400 timetable.validation_failed", res.Code, res.Body.String())
	}
	// Cross-tenant: the same teacher and time in tenant B is a
	// different tenant's schedule and must not conflict.
	adminB := env.login(t, env.adminBEmail)
	res = env.do(t, http.MethodPost, "/api/v1/timetable/slots",
		slotBody(structure1, subject, teacher1, 1, "09:00", "10:00", "Room 12"), adminB, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("cross-tenant same-time slot = %d, want 201: %s", res.Code, res.Body.String())
	}
	if outboxCount(t, env, env.tenantB, "timetable.slot.created") != 1 {
		t.Fatal("tenant B slot.created event missing")
	}
}

func TestConflictCheckEndpoint(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, env.adminAEmail)
	structure := newUUID()
	subject := newUUID()
	teacher := env.teacherA.ID
	env.createSlot(t, admin, slotBody(structure, subject, teacher, 3, "09:00", "10:00", "Room 7"))

	res := env.do(t, http.MethodPost, "/api/v1/timetable/conflicts",
		map[string]any{"structure_id": structure, "staff_user_id": teacher,
			"day_of_week": 3, "starts_at": "09:30", "ends_at": "10:30", "room": "Room 7"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("conflict check = %d: %s", res.Code, res.Body.String())
	}
	var out TimetableConflictListResponse
	if err := json.Unmarshal(res.Body.Bytes(), &out); err != nil {
		t.Fatalf("decode conflicts: %v", err)
	}
	if !out.HasConflict || len(out.Data) != 3 {
		t.Fatalf("conflicts = %+v, want teacher, room, and structure conflicts", out)
	}
	types := map[string]bool{}
	for _, c := range out.Data {
		types[c.ConflictType] = true
		if c.SlotID == nil {
			t.Fatal("conflict has no slot_id")
		}
	}
	for _, want := range []string{"teacher", "room", "structure"} {
		if !types[want] {
			t.Fatalf("conflict types = %v, missing %s", types, want)
		}
	}
	res = env.do(t, http.MethodPost, "/api/v1/timetable/conflicts",
		map[string]any{"structure_id": structure, "staff_user_id": teacher,
			"day_of_week": 3, "starts_at": "10:00", "ends_at": "11:00", "room": "Room 7"}, admin, true)
	_ = json.Unmarshal(res.Body.Bytes(), &out)
	if out.HasConflict || len(out.Data) != 0 {
		t.Fatalf("adjacent check = %+v, want no conflict", out)
	}
}

func TestSlotGetUpdateDelete(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, env.adminAEmail)
	adminB := env.login(t, env.adminBEmail)
	structure := newUUID()
	slot := env.createSlot(t, admin, slotBody(structure, newUUID(), env.teacherA.ID, 1, "09:00", "10:00", "Room 1"))
	other := env.createSlot(t, admin, slotBody(newUUID(), newUUID(), newUUID(), 1, "09:00", "10:00", "Room 2"))

	res := env.do(t, http.MethodGet, "/api/v1/timetable/slots/"+slot.ID, nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("get slot = %d: %s", res.Code, res.Body.String())
	}
	// Cross-tenant read is 404, never the other tenant's slot.
	res = env.do(t, http.MethodGet, "/api/v1/timetable/slots/"+slot.ID, nil, adminB, false)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "timetable.not_found" {
		t.Fatalf("cross-tenant get = %d %s, want 404 timetable.not_found", res.Code, res.Body.String())
	}
	// PATCH to a time that conflicts with the other slot's teacher
	// is refused and leaves the slot unchanged.
	res = env.do(t, http.MethodPatch, "/api/v1/timetable/slots/"+slot.ID,
		map[string]any{"staff_user_id": other.StaffUserID, "room": "Room 9"}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "timetable.conflict" {
		t.Fatalf("conflicting patch = %d %s, want 409 timetable.conflict", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/timetable/slots/"+slot.ID, nil, admin, false)
	var got TimetableSlot
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if got.StaffUserID != slot.StaffUserID || got.Room != "Room 1" {
		t.Fatalf("slot changed after refused patch: %+v", got)
	}
	// A clean PATCH succeeds and emits slot.changed.
	res = env.do(t, http.MethodPatch, "/api/v1/timetable/slots/"+slot.ID,
		map[string]any{"room": "Room 9"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("patch slot = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if got.Room != "Room 9" {
		t.Fatalf("patched room = %q, want Room 9", got.Room)
	}
	if outboxCount(t, env, env.tenantA, "timetable.slot.changed") != 1 {
		t.Fatal("timetable.slot.changed was not written to the outbox on update")
	}
	// Cross-tenant delete is 404.
	res = env.do(t, http.MethodDelete, "/api/v1/timetable/slots/"+slot.ID, nil, adminB, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant delete = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodDelete, "/api/v1/timetable/slots/"+slot.ID, nil, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("delete slot = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if got.ID != slot.ID {
		t.Fatalf("deleted slot id = %q, want %q", got.ID, slot.ID)
	}
	if outboxCount(t, env, env.tenantA, "timetable.slot.changed") != 2 {
		t.Fatal("timetable.slot.changed was not written to the outbox on delete")
	}
	res = env.do(t, http.MethodGet, "/api/v1/timetable/slots/"+slot.ID, nil, admin, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("get deleted slot = %d, want 404", res.Code)
	}
}

func TestSlotListIsolationAndAuth(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, env.adminAEmail)
	adminB := env.login(t, env.adminBEmail)
	teacher := env.login(t, env.teacherAEmail)
	env.createSlot(t, admin, slotBody(newUUID(), newUUID(), env.teacherA.ID, 1, "09:00", "10:00", "Room 1"))
	env.createSlot(t, adminB, slotBody(newUUID(), newUUID(), env.teacherB.ID, 1, "09:00", "10:00", "Room 1"))

	res := env.do(t, http.MethodGet, "/api/v1/timetable?day_of_week=1", nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("list slots = %d: %s", res.Code, res.Body.String())
	}
	var list TimetableSlotListResponse
	if err := json.Unmarshal(res.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list.Data) != 1 || list.Pagination.TotalItems != 1 || list.Data[0].TenantID != env.tenantA {
		t.Fatalf("tenant A list = %+v, want exactly the tenant A slot", list)
	}
	res = env.do(t, http.MethodGet, "/api/v1/timetable", nil, adminB, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 || list.Data[0].TenantID != env.tenantB {
		t.Fatalf("tenant B list = %+v, want exactly the tenant B slot", list)
	}
	res = env.do(t, http.MethodGet, "/api/v1/timetable", nil, nil, false)
	if res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.unauthenticated" {
		t.Fatalf("list without session = %d %s, want 401 identity.unauthenticated", res.Code, res.Body.String())
	}
	// Gap 3, option (i): a teacher holds academics.structure.read,
	// so the timetable read now accepts it. The teacher lists the
	// tenant slots (200), scoped to the session tenant.
	res = env.do(t, http.MethodGet, "/api/v1/timetable", nil, teacher, false)
	if res.Code != http.StatusOK {
		t.Fatalf("teacher listing slots = %d %s, want 200", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 || list.Data[0].TenantID != env.tenantA {
		t.Fatalf("teacher list = %+v, want exactly the tenant A slot", list)
	}
	res = env.do(t, http.MethodPost, "/api/v1/timetable/slots",
		slotBody(newUUID(), newUUID(), env.teacherA.ID, 1, "09:00", "10:00", "Room 1"), admin, false)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.csrf_invalid" {
		t.Fatalf("create without CSRF = %d %s, want 403 identity.csrf_invalid", res.Code, res.Body.String())
	}
}

func TestSubstitutions(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, env.adminAEmail)
	adminB := env.login(t, env.adminBEmail)
	// 2026-12-07 is a Monday, matching day_of_week 1.
	slot := env.createSlot(t, admin, slotBody(newUUID(), newUUID(), env.teacherA.ID, 1, "09:00", "10:00", "Room 1"))
	substitute := newUUID()

	// A substitute who already teaches an overlapping Monday slot
	// cannot cover this slot.
	env.createSlot(t, admin, slotBody(newUUID(), newUUID(), substitute, 1, "09:30", "10:30", "Room 5"))
	res := env.do(t, http.MethodPost, "/api/v1/timetable/substitutions",
		map[string]any{"slot_id": slot.ID, "absent_staff_user_id": env.teacherA.ID,
			"substitute_staff_user_id": substitute, "date": "2026-12-07"}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "timetable.substitute_conflict" {
		t.Fatalf("busy substitute = %d %s, want 409 timetable.substitute_conflict", res.Code, res.Body.String())
	}
	free := newUUID()
	res = env.do(t, http.MethodPost, "/api/v1/timetable/substitutions",
		map[string]any{"slot_id": slot.ID, "absent_staff_user_id": env.teacherA.ID,
			"substitute_staff_user_id": free, "date": "2026-12-07"}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create substitution = %d: %s", res.Code, res.Body.String())
	}
	var sub Substitution
	if err := json.Unmarshal(res.Body.Bytes(), &sub); err != nil {
		t.Fatalf("decode substitution: %v", err)
	}
	if sub.Status != "requested" || sub.Date != "2026-12-07" {
		t.Fatalf("substitution = %+v, want requested on 2026-12-07", sub)
	}
	// Cross-tenant approval is 404.
	res = env.do(t, http.MethodPost, "/api/v1/timetable/substitutions/"+sub.ID+"/approve",
		map[string]any{"decision": "approved"}, adminB, true)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "timetable.not_found" {
		t.Fatalf("cross-tenant approve = %d %s, want 404 timetable.not_found", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/timetable/substitutions/"+sub.ID+"/approve",
		map[string]any{"decision": "approved"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("approve substitution = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &sub)
	if sub.Status != "approved" || sub.ApprovedByUserID == nil || *sub.ApprovedByUserID != env.adminA.ID {
		t.Fatalf("approved substitution = %+v, want approved by admin A", sub)
	}
	res = env.do(t, http.MethodGet, "/api/v1/timetable/slots/"+slot.ID, nil, admin, false)
	var got TimetableSlot
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if got.Status != "substituted" {
		t.Fatalf("slot status after approval = %q, want substituted", got.Status)
	}
	if outboxCount(t, env, env.tenantA, "timetable.substitution.approved") != 1 {
		t.Fatal("timetable.substitution.approved was not written to the outbox")
	}
	// A decided substitution cannot be decided again.
	res = env.do(t, http.MethodPost, "/api/v1/timetable/substitutions/"+sub.ID+"/approve",
		map[string]any{"decision": "rejected"}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "timetable.substitution_wrong_state" {
		t.Fatalf("approve twice = %d %s, want 409 timetable.substitution_wrong_state", res.Code, res.Body.String())
	}
	// Rejection leaves the slot scheduled.
	slot2 := env.createSlot(t, admin, slotBody(newUUID(), newUUID(), env.teacherA.ID, 2, "09:00", "10:00", "Room 1"))
	res = env.do(t, http.MethodPost, "/api/v1/timetable/substitutions",
		map[string]any{"slot_id": slot2.ID, "absent_staff_user_id": env.teacherA.ID,
			"substitute_staff_user_id": free, "date": "2026-12-08"}, admin, true)
	var sub2 Substitution
	_ = json.Unmarshal(res.Body.Bytes(), &sub2)
	res = env.do(t, http.MethodPost, "/api/v1/timetable/substitutions/"+sub2.ID+"/approve",
		map[string]any{"decision": "rejected"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("reject substitution = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &sub2)
	if sub2.Status != "rejected" {
		t.Fatalf("rejected substitution status = %q, want rejected", sub2.Status)
	}
	res = env.do(t, http.MethodGet, "/api/v1/timetable/substitutions?status=approved", nil, admin, false)
	var list SubstitutionListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 || list.Data[0].ID != sub.ID {
		t.Fatalf("approved substitutions = %+v, want only the approved one", list.Data)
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
	req := httptest.NewRequest(http.MethodPost, "/api/v1/timetable/slots",
		strings.NewReader(`{"structure_id":"00000000-0000-0000-0000-000000000000"}`))
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable || decodeError(t, res) != "timetable.database_unavailable" {
		t.Fatalf("create slot without DATABASE_URL = %d %s, want 503 timetable.database_unavailable", res.Code, res.Body.String())
	}
}

func TestValidationHelpers(t *testing.T) {
	if !validHHMM("09:30") || validHHMM("9:30") || validHHMM("24:00") || validHHMM("09:60") {
		t.Error("validHHMM accepts or rejects the wrong shapes")
	}
	if !validUUID(newUUID()) || validUUID("not-a-uuid") || validUUID("") {
		t.Error("validUUID accepts or rejects the wrong shapes")
	}
	if validateSlotTimes(0, "09:00", "10:00") == nil || validateSlotTimes(1, "10:00", "09:00") == nil {
		t.Error("validateSlotTimes accepts an invalid day or range")
	}
}
