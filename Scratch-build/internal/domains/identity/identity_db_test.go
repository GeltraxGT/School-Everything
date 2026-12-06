// Real-database tests for the identity slice. Skipped, never
// faked, when TEST_DATABASE_URL is not set. Every test runs against
// a truncated schema, so tests are independent of each other.
package identity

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
	// Schema isolation (U9 flake fix): this package runs its test
	// database in its own schema, following the assessment
	// package's precedent. Other packages TRUNCATE the shared
	// identity tables at every test setup, so sharing the public
	// schema makes parallel `go test ./...` delete this package's
	// seeded users and outbox rows mid-test. A dedicated schema
	// removes the shared tables entirely: migrations, seeds,
	// truncates, and outbox rows all live in identity_test, and nothing
	// here touches public. The service itself is unchanged:
	// unqualified table names resolve through the pool's
	// search_path.
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		{
			t.Fatalf("connect to test PostgreSQL: %v", err)
		}
	}
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS identity_test"); err != nil {
		{
			raw.Close()
			t.Fatalf("create identity_test schema: %v", err)
		}
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		{
			sep = "&"
		}
	}
	scopedDSN := dsn + sep + "search_path=identity_test"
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
		`TRUNCATE refresh_tokens, sessions, invitations, user_tenant_memberships, users, outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate identity tables: %v", err)
	}
	return db
}

// testEnv is one test server plus the seeded users.
type testEnv struct {
	svc      *Service
	handler  http.Handler
	tenantA  string
	tenantB  string
	adminA   *User
	teacherA *User
	adminB   *User
	multi    *User
	multiA   *Membership
	multiB   *Membership
	adminAM  *Membership
}

func adminRoles(tenant string) []RoleAssignment {
	return []RoleAssignment{{Role: "institution_administrator", ScopeType: "tenant", ScopeID: tenant}}
}

func teacherRoles(tenant string) []RoleAssignment {
	return []RoleAssignment{{Role: "teacher", ScopeType: "class", ScopeID: "class-1"}}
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

func seedUser(t *testing.T, svc *Service, email, tenant string, roles []RoleAssignment) (*User, *Membership) {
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
	svc := NewService(db)
	reg := &registry.Registry{}
	reg.Register(ModuleWithService(svc))
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	env := &testEnv{svc: svc, handler: mux, tenantA: uuidString(), tenantB: uuidString()}
	ensureTenant(t, db, env.tenantA)
	ensureTenant(t, db, env.tenantB)
	env.adminA, env.adminAM = seedUser(t, svc, "admin-a@example.test", env.tenantA, adminRoles(env.tenantA))
	env.teacherA, _ = seedUser(t, svc, "teacher-a@example.test", env.tenantA, teacherRoles(env.tenantA))
	env.adminB, _ = seedUser(t, svc, "admin-b@example.test", env.tenantB, adminRoles(env.tenantB))
	ctx := context.Background()
	multi, err := svc.CreateUser(ctx, "multi@example.test", "test-only-password", "Multi Tenant")
	if err != nil {
		t.Fatalf("seed multi user: %v", err)
	}
	env.multi = multi
	env.multiA, err = svc.CreateMembership(ctx, multi.ID, env.tenantA, teacherRoles(env.tenantA), multi.ID)
	if err != nil {
		t.Fatalf("seed multi membership A: %v", err)
	}
	env.multiB, err = svc.CreateMembership(ctx, multi.ID, env.tenantB, teacherRoles(env.tenantB), multi.ID)
	if err != nil {
		t.Fatalf("seed multi membership B: %v", err)
	}
	return env
}

// client is a logged-in caller: the session cookie, the CSRF token,
// and the refresh token.
type client struct {
	session *http.Cookie
	csrf    string
	refresh *http.Cookie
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
			req.Header.Set(CSRFHeader, c.csrf)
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
	var lr LoginResponse
	if err := json.Unmarshal(res.Body.Bytes(), &lr); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	c := &client{csrf: lr.CSRFToken}
	for _, ck := range res.Result().Cookies() {
		if ck.Name == CookieName {
			c.session = ck
		}
		if ck.Name == "refresh_token" {
			c.refresh = ck
		}
	}
	if c.session == nil || c.session.Value == "" {
		t.Fatal("login set no session cookie")
	}
	if c.refresh == nil || c.refresh.Value == "" {
		t.Fatal("login set no refresh cookie")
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

func TestProbeEndpointRemoved(t *testing.T) {
	env := newTestEnv(t)
	res := env.do(t, http.MethodGet, "/api/v1/identity/tenant", nil, nil, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("GET /api/v1/identity/tenant = %d, want 404 (probe removed per ADR-011)", res.Code)
	}
}

func TestLoginMeAndTenantSelect(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")

	res := env.do(t, http.MethodGet, "/api/v1/identity/auth/me", nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("me = %d, want 200: %s", res.Code, res.Body.String())
	}
	var me MeResponse
	if err := json.Unmarshal(res.Body.Bytes(), &me); err != nil {
		t.Fatalf("decode me: %v", err)
	}
	if me.ActiveTenantID == nil || *me.ActiveTenantID != env.tenantA {
		t.Fatalf("active_tenant_id = %v, want %s (single membership auto-activates)", me.ActiveTenantID, env.tenantA)
	}
	if len(me.RolesInActiveTenant) != 1 || me.RolesInActiveTenant[0].Role != "institution_administrator" {
		t.Fatalf("roles_in_active_tenant = %+v, want the administrator assignment", me.RolesInActiveTenant)
	}

	res = env.do(t, http.MethodPost, "/api/v1/identity/auth/login",
		map[string]any{"identifier": "admin-a@example.test", "password": "wrong-password"}, nil, false)
	if res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.invalid_credentials" {
		t.Fatalf("wrong password = %d %s, want 401 identity.invalid_credentials", res.Code, res.Body.String())
	}

	res = env.do(t, http.MethodGet, "/api/v1/identity/auth/me", nil, nil, false)
	if res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.unauthenticated" {
		t.Fatalf("me without cookie = %d %s, want 401 identity.unauthenticated", res.Code, res.Body.String())
	}

	multi := env.login(t, "multi@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/identity/auth/me", nil, multi, false)
	var multiMe MeResponse
	_ = json.Unmarshal(res.Body.Bytes(), &multiMe)
	if multiMe.ActiveTenantID != nil {
		t.Fatalf("multi-membership login active_tenant_id = %v, want null", multiMe.ActiveTenantID)
	}
	res = env.do(t, http.MethodPost, "/api/v1/identity/auth/tenant/select",
		map[string]any{"membership_id": env.multiB.ID}, multi, true)
	if res.Code != http.StatusOK {
		t.Fatalf("tenant select = %d, want 200: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &multiMe)
	if multiMe.ActiveTenantID == nil || *multiMe.ActiveTenantID != env.tenantB {
		t.Fatalf("after select active_tenant_id = %v, want %s", multiMe.ActiveTenantID, env.tenantB)
	}
	res = env.do(t, http.MethodPost, "/api/v1/identity/auth/tenant/select",
		map[string]any{"membership_id": env.adminAM.ID}, multi, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("selecting another user's membership = %d, want 403: %s", res.Code, res.Body.String())
	}
}

func TestMembershipsPagination(t *testing.T) {
	env := newTestEnv(t)
	multi := env.login(t, "multi@example.test")
	res := env.do(t, http.MethodGet, "/api/v1/identity/auth/memberships?page=1&page_size=1", nil, multi, false)
	if res.Code != http.StatusOK {
		t.Fatalf("memberships = %d: %s", res.Code, res.Body.String())
	}
	var list MembershipListResponse
	if err := json.Unmarshal(res.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode memberships: %v", err)
	}
	if len(list.Data) != 1 || list.Pagination.TotalItems != 2 || list.Pagination.TotalPages != 2 || list.Pagination.PageSize != 1 {
		t.Fatalf("memberships page = %+v, want 1 item of 2, 2 pages", list.Pagination)
	}
	res = env.do(t, http.MethodGet, "/api/v1/identity/auth/memberships?page_size=500", nil, multi, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if list.Pagination.PageSize != 100 {
		t.Fatalf("page_size=500 clamped to %d, want 100", list.Pagination.PageSize)
	}
}

func TestLoginRateLimited(t *testing.T) {
	env := newTestEnv(t)
	var last *httptest.ResponseRecorder
	for i := 0; i < 6; i++ {
		last = env.do(t, http.MethodPost, "/api/v1/identity/auth/login",
			map[string]any{"identifier": "nobody@example.test", "password": "wrong-password"}, nil, false)
	}
	if last.Code != http.StatusTooManyRequests || decodeError(t, last) != "identity.rate_limited" {
		t.Fatalf("6th failed login = %d %s, want 429 identity.rate_limited", last.Code, last.Body.String())
	}
	if last.Header().Get("Retry-After") == "" {
		t.Fatal("rate-limited login sets no Retry-After header")
	}
}

func TestRefreshRotationAndReuseRevokesFamily(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/identity/auth/refresh", nil)
	req.Header.Set("Authorization", "Bearer "+teacher.refresh.Value)
	res := httptest.NewRecorder()
	env.handler.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("refresh = %d, want 200: %s", res.Code, res.Body.String())
	}
	var rr RefreshResponse
	if err := json.Unmarshal(res.Body.Bytes(), &rr); err != nil {
		t.Fatalf("decode refresh: %v", err)
	}
	if rr.RefreshToken == teacher.refresh.Value {
		t.Fatal("refresh returned the same token instead of rotating")
	}
	if rr.CSRFToken == teacher.csrf {
		t.Fatal("refresh did not rotate the CSRF token")
	}
	newSession := &http.Cookie{}
	for _, ck := range res.Result().Cookies() {
		if ck.Name == CookieName {
			newSession = ck
		}
	}
	if newSession.Value == teacher.session.Value {
		t.Fatal("refresh did not rotate the session cookie")
	}

	req = httptest.NewRequest(http.MethodPost, "/api/v1/identity/auth/refresh", nil)
	req.Header.Set("Authorization", "Bearer "+teacher.refresh.Value)
	res = httptest.NewRecorder()
	env.handler.ServeHTTP(res, req)
	if res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.refresh_revoked" {
		t.Fatalf("replayed refresh token = %d %s, want 401 identity.refresh_revoked", res.Code, res.Body.String())
	}

	fresh := &client{session: newSession, csrf: rr.CSRFToken}
	res = env.do(t, http.MethodGet, "/api/v1/identity/auth/me", nil, fresh, false)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("me after refresh-reuse = %d, want 401 (whole family revoked)", res.Code)
	}
}

func TestSessionsListRevokeAndCrossTenantIsolation(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	adminSecond := env.login(t, "admin-a@example.test")
	teacher := env.login(t, "teacher-a@example.test")
	adminB := env.login(t, "admin-b@example.test")

	res := env.do(t, http.MethodGet, "/api/v1/identity/auth/sessions", nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("sessions = %d: %s", res.Code, res.Body.String())
	}
	var list SessionListResponse
	if err := json.Unmarshal(res.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode sessions: %v", err)
	}
	if len(list.Data) != 2 {
		t.Fatalf("admin sessions = %d, want 2 (both logins, same tenant)", len(list.Data))
	}
	current := 0
	for _, s := range list.Data {
		if s.IsCurrent {
			current++
		}
		if s.TenantID != env.tenantA {
			t.Fatalf("session list returned a session for tenant %q", s.TenantID)
		}
	}
	if current != 1 {
		t.Fatalf("is_current marked on %d sessions, want 1", current)
	}
	var otherID string
	for _, s := range list.Data {
		if !s.IsCurrent {
			otherID = s.ID
		}
	}
	res = env.do(t, http.MethodPost, "/api/v1/identity/auth/sessions/"+otherID+"/revoke",
		map[string]any{"reason": "test revoke"}, admin, true)
	if res.Code != http.StatusOK || decodeError(t, res) == "identity.session_not_found" {
		t.Fatalf("revoke own other session = %d, want 200: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/identity/auth/me", nil, adminSecond, false)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("me with revoked session = %d, want 401", res.Code)
	}

	// Cross-tenant isolation: a tenant-b admin revoking a tenant-a
	// session must see 404, never 200 or 403. If tenant scoping
	// broke, this revoke would succeed and the test fails.
	res = env.do(t, http.MethodPost, "/api/v1/identity/auth/sessions/"+list.Data[0].ID+"/revoke",
		map[string]any{}, adminB, true)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "identity.session_not_found" {
		t.Fatalf("cross-tenant revoke = %d %s, want 404 identity.session_not_found", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/identity/auth/me", nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("tenant-a session survived cross-tenant revoke attempt? me = %d", res.Code)
	}

	// Same-tenant admin may revoke another user's session.
	teacherSessions := env.do(t, http.MethodGet, "/api/v1/identity/auth/sessions", nil, teacher, false)
	var teacherList SessionListResponse
	_ = json.Unmarshal(teacherSessions.Body.Bytes(), &teacherList)
	if len(teacherList.Data) != 1 {
		t.Fatalf("teacher sessions = %d, want 1", len(teacherList.Data))
	}
	res = env.do(t, http.MethodPost, "/api/v1/identity/auth/sessions/"+teacherList.Data[0].ID+"/revoke",
		map[string]any{}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("admin revoking teacher session = %d, want 200: %s", res.Code, res.Body.String())
	}
	// A teacher may not revoke another user's session.
	adminSessions := env.do(t, http.MethodGet, "/api/v1/identity/auth/sessions", nil, admin, false)
	var adminList SessionListResponse
	_ = json.Unmarshal(adminSessions.Body.Bytes(), &adminList)
	teacher2 := env.login(t, "teacher-a@example.test")
	res = env.do(t, http.MethodPost, "/api/v1/identity/auth/sessions/"+adminList.Data[0].ID+"/revoke",
		map[string]any{}, teacher2, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher revoking admin session = %d, want 403: %s", res.Code, res.Body.String())
	}
}

func TestLogoutAndCSRF(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")

	res := env.do(t, http.MethodPost, "/api/v1/identity/auth/logout", nil, admin, false)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.csrf_invalid" {
		t.Fatalf("logout without CSRF = %d %s, want 403 identity.csrf_invalid", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/identity/auth/logout", nil, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("logout = %d, want 200: %s", res.Code, res.Body.String())
	}
	var body map[string]any
	_ = json.Unmarshal(res.Body.Bytes(), &body)
	if body["revoked"] != true {
		t.Fatalf("logout body = %s, want {\"revoked\":true}", res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/identity/auth/me", nil, admin, false)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("me after logout = %d, want 401", res.Code)
	}
}

func TestInvitations(t *testing.T) {
	env := newTestEnv(t)
	ctx := context.Background()
	admin := env.login(t, "admin-a@example.test")
	teacher := env.login(t, "teacher-a@example.test")
	adminB := env.login(t, "admin-b@example.test")

	inv, rawToken, err := env.svc.CreateInvitation(ctx,
		mustAuth(t, env, admin),
		InvitationCreateRequest{Email: "new-user@example.test", Roles: teacherRoles(env.tenantA)}, "test-correlation")
	if err != nil {
		t.Fatalf("service CreateInvitation: %v", err)
	}
	if rawToken == "" {
		t.Fatal("CreateInvitation returned no token")
	}

	res := env.do(t, http.MethodPost, "/api/v1/identity/invitations",
		map[string]any{"email": "new-user@example.test", "roles": teacherRoles(env.tenantA)}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "identity.invitation_exists" {
		t.Fatalf("duplicate invitation = %d %s, want 409 identity.invitation_exists", res.Code, res.Body.String())
	}
	if strings.Contains(res.Body.String(), rawToken) {
		t.Fatal("invitation response leaks the acceptance token")
	}

	res = env.do(t, http.MethodGet, "/api/v1/identity/invitations", nil, teacher, false)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher listing invitations = %d, want 403", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/identity/invitations", nil, adminB, false)
	if res.Code != http.StatusOK {
		t.Fatalf("tenant-b admin listing invitations = %d: %s", res.Code, res.Body.String())
	}
	var bList InvitationListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &bList)
	if len(bList.Data) != 0 {
		t.Fatalf("tenant-b invitation list = %d items, want 0 (cross-tenant isolation)", len(bList.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/identity/invitations", nil, admin, false)
	var aList InvitationListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &aList)
	if len(aList.Data) != 1 || aList.Data[0].ID != inv.ID {
		t.Fatalf("tenant-a invitation list = %d items, want the 1 created", len(aList.Data))
	}
	if aList.Pagination.TotalItems != 1 {
		t.Fatalf("invitation pagination total = %d, want 1", aList.Pagination.TotalItems)
	}

	res = env.do(t, http.MethodPost, "/api/v1/identity/invitations/"+inv.ID+"/cancel", nil, adminB, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant cancel = %d, want 404", res.Code)
	}

	acceptBody := map[string]any{"password": "invited-pass-123", "display_name": "New User"}
	res = env.do(t, http.MethodPost, "/api/v1/identity/invitations/"+rawToken+"/accept", acceptBody, nil, false)
	if res.Code != http.StatusOK {
		t.Fatalf("accept invitation = %d, want 200: %s", res.Code, res.Body.String())
	}
	var lr LoginResponse
	if err := json.Unmarshal(res.Body.Bytes(), &lr); err != nil {
		t.Fatalf("decode accept response: %v", err)
	}
	if lr.User.Email != "new-user@example.test" || lr.ActiveTenantID == nil || *lr.ActiveTenantID != env.tenantA {
		t.Fatalf("accepted login = %+v, want new user in tenant A", lr)
	}
	if len(lr.Memberships) != 1 || lr.Memberships[0].Roles[0].Role != "teacher" {
		t.Fatalf("accepted memberships = %+v, want the invited teacher role", lr.Memberships)
	}

	res = env.do(t, http.MethodPost, "/api/v1/identity/invitations/"+rawToken+"/accept", acceptBody, nil, false)
	if res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.invitation_invalid" {
		t.Fatalf("replayed invitation token = %d %s, want 401 identity.invitation_invalid", res.Code, res.Body.String())
	}

	var createdEvents int
	if err := env.svc.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = 'identity.user.created'`,
		env.tenantA).Scan(&createdEvents); err != nil {
		t.Fatalf("count user.created events: %v", err)
	}
	if createdEvents != 1 {
		t.Fatalf("identity.user.created events for tenant A = %d, want 1", createdEvents)
	}
	var payload json.RawMessage
	if err := env.svc.db.Pool().QueryRow(ctx,
		`SELECT payload FROM outbox_events WHERE tenant_id = $1 AND event_type = 'identity.user.created'`,
		env.tenantA).Scan(&payload); err != nil {
		t.Fatalf("read user.created payload: %v", err)
	}
	if strings.Contains(string(payload), "invited-pass-123") || strings.Contains(string(payload), "new-user@example.test") {
		t.Fatalf("user.created event payload leaks secrets or email: %s", payload)
	}

	inv2, _, err := env.svc.CreateInvitation(ctx, mustAuth(t, env, admin),
		InvitationCreateRequest{Email: "second@example.test", Roles: teacherRoles(env.tenantA)}, "test-correlation")
	if err != nil {
		t.Fatalf("second invitation: %v", err)
	}
	res = env.do(t, http.MethodPost, "/api/v1/identity/invitations/"+inv2.ID+"/cancel", nil, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("cancel invitation = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/identity/invitations/"+inv2.ID+"/cancel", nil, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "identity.invitation_not_pending" {
		t.Fatalf("cancel twice = %d %s, want 409 identity.invitation_not_pending", res.Code, res.Body.String())
	}
}

func TestSessionRevokedEventInOutbox(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	res := env.do(t, http.MethodPost, "/api/v1/identity/auth/logout", nil, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("logout = %d: %s", res.Code, res.Body.String())
	}
	var n int
	if err := env.svc.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = 'identity.session.revoked'`,
		env.tenantA).Scan(&n); err != nil {
		t.Fatalf("count session.revoked events: %v", err)
	}
	if n != 1 {
		t.Fatalf("identity.session.revoked events = %d, want 1", n)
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
	req := httptest.NewRequest(http.MethodPost, "/api/v1/identity/auth/login",
		strings.NewReader(`{"identifier":"a@b.test","password":"x"}`))
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable || decodeError(t, res) != "identity.database_unavailable" {
		t.Fatalf("login without DATABASE_URL = %d %s, want 503 identity.database_unavailable", res.Code, res.Body.String())
	}
}

func mustAuth(t *testing.T, env *testEnv, c *client) *AuthContext {
	t.Helper()
	auth, err := env.svc.LoadSession(context.Background(), c.session.Value)
	if err != nil {
		t.Fatalf("LoadSession for test client: %v", err)
	}
	return auth
}

// stubDeviceRegistry is the test double for DeviceRegistry: it
// returns one canned status for any device id, or err.
type stubDeviceRegistry struct {
	status DeviceStatus
	err    error
}

func (s *stubDeviceRegistry) DeviceStatus(_ context.Context, _ string) (DeviceStatus, error) {
	return s.status, s.err
}

// loginWithDevice logs in presenting a device id and returns the
// client plus the decoded login response.
func (env *testEnv) loginWithDevice(t *testing.T, email, deviceID string) (*client, LoginResponse) {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/identity/auth/login",
		map[string]any{"identifier": email, "password": "test-only-password", "device_label": "test-device", "device_id": deviceID}, nil, false)
	if res.Code != http.StatusOK {
		t.Fatalf("login %s with device = %d, want 200: %s", email, res.Code, res.Body.String())
	}
	var lr LoginResponse
	if err := json.Unmarshal(res.Body.Bytes(), &lr); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	c := &client{csrf: lr.CSRFToken}
	for _, ck := range res.Result().Cookies() {
		if ck.Name == CookieName {
			c.session = ck
		}
		if ck.Name == "refresh_token" {
			c.refresh = ck
		}
	}
	return c, lr
}

func (env *testEnv) refreshWith(t *testing.T, c *client) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/identity/auth/refresh", nil)
	req.Header.Set("Authorization", "Bearer "+c.refresh.Value)
	res := httptest.NewRecorder()
	env.handler.ServeHTTP(res, req)
	return res
}

func TestLoginRecordsDeviceIDAndRefreshPreservesIt(t *testing.T) {
	env := newTestEnv(t)
	deviceID := uuidString()
	env.svc.WithDeviceRegistry(&stubDeviceRegistry{status: DeviceStatus{UserID: env.teacherA.ID, TenantID: env.tenantA}})
	c, lr := env.loginWithDevice(t, "teacher-a@example.test", deviceID)
	if lr.Session.DeviceID != deviceID {
		t.Fatalf("login session device_id = %q, want %q", lr.Session.DeviceID, deviceID)
	}
	var stored *string
	if err := env.svc.db.Pool().QueryRow(context.Background(),
		`SELECT device_id::text FROM sessions WHERE id = $1`, lr.Session.ID).Scan(&stored); err != nil {
		t.Fatalf("read sessions.device_id: %v", err)
	}
	if stored == nil || *stored != deviceID {
		t.Fatalf("sessions.device_id = %v, want %q", stored, deviceID)
	}
	res := env.refreshWith(t, c)
	if res.Code != http.StatusOK {
		t.Fatalf("refresh with linked device = %d, want 200: %s", res.Code, res.Body.String())
	}
	var rr RefreshResponse
	if err := json.Unmarshal(res.Body.Bytes(), &rr); err != nil {
		t.Fatalf("decode refresh: %v", err)
	}
	if rr.Session.DeviceID != deviceID {
		t.Fatalf("refresh session device_id = %q, want %q", rr.Session.DeviceID, deviceID)
	}
	if rr.Session.ID != lr.Session.ID {
		t.Fatalf("refresh session id = %q, want the same session %q", rr.Session.ID, lr.Session.ID)
	}
}

func TestLoginRejectsUnknownForeignAndRevokedDevice(t *testing.T) {
	env := newTestEnv(t)
	deviceID := uuidString()
	// Unknown device: the registry reports no registration.
	env.svc.WithDeviceRegistry(&stubDeviceRegistry{err: ErrDeviceNotFound})
	res := env.do(t, http.MethodPost, "/api/v1/identity/auth/login",
		map[string]any{"identifier": "teacher-a@example.test", "password": "test-only-password", "device_id": deviceID}, nil, false)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "identity.validation_failed" {
		t.Fatalf("login with unknown device = %d %s, want 400 identity.validation_failed", res.Code, res.Body.String())
	}
	// Another user's device.
	env.svc.WithDeviceRegistry(&stubDeviceRegistry{status: DeviceStatus{UserID: env.adminA.ID, TenantID: env.tenantA}})
	res = env.do(t, http.MethodPost, "/api/v1/identity/auth/login",
		map[string]any{"identifier": "teacher-a@example.test", "password": "test-only-password", "device_id": deviceID}, nil, false)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "identity.validation_failed" {
		t.Fatalf("login with another user's device = %d %s, want 400 identity.validation_failed", res.Code, res.Body.String())
	}
	// A revoked device.
	env.svc.WithDeviceRegistry(&stubDeviceRegistry{status: DeviceStatus{UserID: env.teacherA.ID, TenantID: env.tenantA, IsRevoked: true}})
	res = env.do(t, http.MethodPost, "/api/v1/identity/auth/login",
		map[string]any{"identifier": "teacher-a@example.test", "password": "test-only-password", "device_id": deviceID}, nil, false)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "identity.validation_failed" {
		t.Fatalf("login with revoked device = %d %s, want 400 identity.validation_failed", res.Code, res.Body.String())
	}
	// A malformed device id never reaches the registry.
	res = env.do(t, http.MethodPost, "/api/v1/identity/auth/login",
		map[string]any{"identifier": "teacher-a@example.test", "password": "test-only-password", "device_id": "not-a-uuid"}, nil, false)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "identity.validation_failed" {
		t.Fatalf("login with malformed device_id = %d %s, want 400 identity.validation_failed", res.Code, res.Body.String())
	}
	// No device presented: behaviour is unchanged, device_id NULL.
	env.svc.WithDeviceRegistry(nil)
	c := env.login(t, "teacher-a@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/identity/auth/me", nil, c, false)
	if res.Code != http.StatusOK {
		t.Fatalf("me without device = %d, want 200: %s", res.Code, res.Body.String())
	}
}

func TestRefreshBlockedWhenDeviceRevoked(t *testing.T) {
	env := newTestEnv(t)
	deviceID := uuidString()
	stub := &stubDeviceRegistry{status: DeviceStatus{UserID: env.teacherA.ID, TenantID: env.tenantA}}
	env.svc.WithDeviceRegistry(stub)
	c, lr := env.loginWithDevice(t, "teacher-a@example.test", deviceID)
	// While the device is live, refresh works.
	if res := env.refreshWith(t, c); res.Code != http.StatusOK {
		t.Fatalf("refresh before revoke = %d, want 200: %s", res.Code, res.Body.String())
	}
	// The first refresh rotated the token: log in again for a
	// fresh refresh token, then revoke the device.
	c, lr = env.loginWithDevice(t, "teacher-a@example.test", deviceID)
	stub.status.IsRevoked = true
	res := env.refreshWith(t, c)
	if res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.refresh_revoked" {
		t.Fatalf("refresh after device revoke = %d %s, want 401 identity.refresh_revoked", res.Code, res.Body.String())
	}
	// The session itself is revoked: the session cookie no longer
	// authenticates, and the refresh token stays dead.
	res = env.do(t, http.MethodGet, "/api/v1/identity/auth/me", nil, c, false)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("me after device-revoke refresh = %d, want 401", res.Code)
	}
	if res := env.refreshWith(t, c); res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.refresh_revoked" {
		t.Fatalf("second refresh after device revoke = %d %s, want 401 identity.refresh_revoked", res.Code, res.Body.String())
	}
	var revokedAt *time.Time
	if err := env.svc.db.Pool().QueryRow(context.Background(),
		`SELECT revoked_at FROM sessions WHERE id = $1`, lr.Session.ID).Scan(&revokedAt); err != nil {
		t.Fatalf("read revoked session: %v", err)
	}
	if revokedAt == nil {
		t.Fatal("session revoked_at is NULL after device-revoke refresh")
	}
	// A session with no device link is untouched by the revoke.
	plain := env.login(t, "teacher-a@example.test")
	if res := env.refreshWith(t, plain); res.Code != http.StatusOK {
		t.Fatalf("refresh without device link = %d, want 200: %s", res.Code, res.Body.String())
	}
}
