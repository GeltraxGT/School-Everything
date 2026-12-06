// Real-database tests for the institution slice. Skipped, never
// faked, when TEST_DATABASE_URL is not set. Every test runs against
// a truncated schema, so tests are independent of each other. The
// seed order matters: the 0003 foreign key means a membership can
// only name a tenant that already has a registry row, so the
// platform tenant row is inserted first, tenants A and B are
// created through the platform endpoint, and only then are users
// given memberships in them.
package institution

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
	// Schema isolation (U9 flake fix): this package runs its test
	// database in its own schema, following the assessment
	// package's precedent. Other packages TRUNCATE the shared
	// identity tables at every test setup, so sharing the public
	// schema makes parallel `go test ./...` delete this package's
	// seeded users and outbox rows mid-test. A dedicated schema
	// removes the shared tables entirely: migrations, seeds,
	// truncates, and outbox rows all live in institution_test, and nothing
	// here touches public. The service itself is unchanged:
	// unqualified table names resolve through the pool's
	// search_path.
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		{
			t.Fatalf("connect to test PostgreSQL: %v", err)
		}
	}
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS institution_test"); err != nil {
		{
			raw.Close()
			t.Fatalf("create institution_test schema: %v", err)
		}
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		{
			sep = "&"
		}
	}
	scopedDSN := dsn + sep + "search_path=institution_test"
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
		`TRUNCATE refresh_tokens, sessions, invitations, user_tenant_memberships, users,
		 tenants, tenant_configs, config_history, campuses, academic_years, terms, holidays,
		 outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate institution tables: %v", err)
	}
	return db
}

// testEnv is one test server plus the seeded tenants and users.
type testEnv struct {
	identitySvc    *identity.Service
	svc            *Service
	handler        http.Handler
	db             *database.DB
	platformTenant string
	tenantA        string
	tenantB        string
	operator       *client
	support        *client
	adminA         *client
	teacherA       *client
	adminB         *client
	auditorA       *client
}

func adminRoles(tenant string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "institution_administrator", ScopeType: "tenant", ScopeID: tenant}}
}

func teacherRoles(tenant string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "teacher", ScopeType: "class", ScopeID: "class-1"}}
}

func platformRoles(tenant string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "Platform owner", ScopeType: "tenant", ScopeID: tenant}}
}

func supportRoles(tenant string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "Platform support", ScopeType: "tenant", ScopeID: tenant}}
}

func auditorRoles(tenant string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "auditor", ScopeType: "tenant", ScopeID: tenant}}
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	db := testDB(t)
	identitySvc := identity.NewService(db)
	svc := NewService(db, identitySvc)
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(identitySvc))
	reg.Register(ModuleWithService(svc))
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	env := &testEnv{identitySvc: identitySvc, svc: svc, handler: mux, db: db}
	ctx := context.Background()
	// The platform tenant row is the one registry row no endpoint
	// creates: the platform operator's own tenant. Insert it
	// directly, as provisioning would, so the operator's membership
	// satisfies the foreign key.
	var platformTenant string
	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO tenants (legal_name, short_name, type, status) VALUES ('Platform', '', 'school', 'active')
		 RETURNING id::text`).Scan(&platformTenant); err != nil {
		t.Fatalf("seed platform tenant: %v", err)
	}
	env.platformTenant = platformTenant
	env.operator = env.seedLogin(t, "operator@example.test", platformTenant, platformRoles(platformTenant))
	env.support = env.seedLogin(t, "support@example.test", platformTenant, supportRoles(platformTenant))

	// Tenants A and B go through the real platform endpoint.
	env.tenantA = env.createTenant(t, "Greenwood High", "school")
	env.tenantB = env.createTenant(t, "North College", "college")
	for _, id := range []string{env.tenantA, env.tenantB} {
		res := env.do(t, http.MethodPost, "/api/v1/institution/tenants/"+id+"/activate", nil, env.operator, true)
		if res.Code != http.StatusOK {
			t.Fatalf("activate tenant %s = %d: %s", id, res.Code, res.Body.String())
		}
	}
	env.adminA = env.seedLogin(t, "admin-a@example.test", env.tenantA, adminRoles(env.tenantA))
	env.teacherA = env.seedLogin(t, "teacher-a@example.test", env.tenantA, teacherRoles(env.tenantA))
	env.adminB = env.seedLogin(t, "admin-b@example.test", env.tenantB, adminRoles(env.tenantB))
	env.auditorA = env.seedLogin(t, "auditor-a@example.test", env.tenantA, auditorRoles(env.tenantA))
	return env
}

// seedLogin creates a user with one membership and logs them in.
func (env *testEnv) seedLogin(t *testing.T, email, tenant string, roles []identity.RoleAssignment) *client {
	t.Helper()
	ctx := context.Background()
	u, err := env.identitySvc.CreateUser(ctx, email, "test-only-password", "Test User")
	if err != nil {
		t.Fatalf("seed user %s: %v", email, err)
	}
	if _, err := env.identitySvc.CreateMembership(ctx, u.ID, tenant, roles, u.ID); err != nil {
		t.Fatalf("seed membership %s: %v", email, err)
	}
	return env.login(t, email)
}

func (env *testEnv) createTenant(t *testing.T, legalName, typ string) string {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/institution/tenants",
		map[string]any{"legal_name": legalName, "type": typ}, env.operator, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create tenant %s = %d: %s", legalName, res.Code, res.Body.String())
	}
	var tenant Tenant
	if err := json.Unmarshal(res.Body.Bytes(), &tenant); err != nil {
		t.Fatalf("decode tenant: %v", err)
	}
	if tenant.Status != "pending_approval" {
		t.Fatalf("new tenant status = %q, want pending_approval", tenant.Status)
	}
	if tenant.ID == "" {
		t.Fatal("created tenant has no id")
	}
	return tenant.ID
}

// client is a logged-in caller: the session cookie and CSRF token.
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

func (env *testEnv) outboxCount(t *testing.T, tenantID, eventType string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = $2`,
		tenantID, eventType).Scan(&n); err != nil {
		t.Fatalf("count outbox %s: %v", eventType, err)
	}
	return n
}

func TestTenantLifecyclePlatform(t *testing.T) {
	env := newTestEnv(t)

	// Unauthenticated callers get 401, tenant admins get 403:
	// tenant creation is platform-owner only.
	res := env.do(t, http.MethodPost, "/api/v1/institution/tenants",
		map[string]any{"legal_name": "Nope", "type": "school"}, nil, false)
	if res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.unauthenticated" {
		t.Fatalf("create tenant unauthenticated = %d %s, want 401 identity.unauthenticated", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/institution/tenants",
		map[string]any{"legal_name": "Nope", "type": "school"}, env.adminA, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("tenant admin creating a tenant = %d, want 403: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/institution/tenants",
		map[string]any{"legal_name": "Nope", "type": "school"}, env.support, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("platform support creating a tenant = %d, want 403: %s", res.Code, res.Body.String())
	}

	// Invalid type and missing name are 400, never a created row.
	res = env.do(t, http.MethodPost, "/api/v1/institution/tenants",
		map[string]any{"legal_name": "Bad Type", "type": "district"}, env.operator, true)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "institution.validation_failed" {
		t.Fatalf("bad tenant type = %d %s, want 400 institution.validation_failed", res.Code, res.Body.String())
	}

	id := env.createTenant(t, "Lifecycle School", "school")
	if env.outboxCount(t, id, "institution.tenant.created") != 1 {
		t.Fatalf("tenant.created events for %s = %d, want 1", id, env.outboxCount(t, id, "institution.tenant.created"))
	}

	// Platform support may read any tenant; a tenant admin may not.
	res = env.do(t, http.MethodGet, "/api/v1/institution/tenants/"+id, nil, env.support, false)
	if res.Code != http.StatusOK {
		t.Fatalf("support reading tenant = %d, want 200: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/institution/tenants/"+id, nil, env.adminA, false)
	if res.Code != http.StatusForbidden {
		t.Fatalf("tenant admin reading another tenant by id = %d, want 403: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/institution/tenants/"+uuidString(), nil, env.operator, false)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "institution.tenant_not_found" {
		t.Fatalf("missing tenant = %d %s, want 404 institution.tenant_not_found", res.Code, res.Body.String())
	}

	// Activate twice: the second is a 409, not a silent success.
	res = env.do(t, http.MethodPost, "/api/v1/institution/tenants/"+id+"/activate", nil, env.operator, true)
	if res.Code != http.StatusOK {
		t.Fatalf("activate = %d: %s", res.Code, res.Body.String())
	}
	var tenant Tenant
	_ = json.Unmarshal(res.Body.Bytes(), &tenant)
	if tenant.Status != "active" {
		t.Fatalf("activated tenant status = %q, want active", tenant.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/institution/tenants/"+id+"/activate", nil, env.operator, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "institution.tenant_not_pending" {
		t.Fatalf("activate twice = %d %s, want 409 institution.tenant_not_pending", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/institution/tenants/"+id+"/suspend", nil, env.operator, true)
	if res.Code != http.StatusOK {
		t.Fatalf("suspend = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &tenant)
	if tenant.Status != "suspended" {
		t.Fatalf("suspended tenant status = %q, want suspended", tenant.Status)
	}
	res = env.do(t, http.MethodPost, "/api/v1/institution/tenants/"+id+"/suspend", nil, env.operator, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "institution.tenant_not_active" {
		t.Fatalf("suspend twice = %d %s, want 409 institution.tenant_not_active", res.Code, res.Body.String())
	}
	// Activation emits no second tenant.created event.
	if env.outboxCount(t, id, "institution.tenant.created") != 1 {
		t.Fatalf("tenant.created events after activate/suspend = %d, want 1", env.outboxCount(t, id, "institution.tenant.created"))
	}
}

func TestSessionTenantAndProfile(t *testing.T) {
	env := newTestEnv(t)

	res := env.do(t, http.MethodGet, "/api/v1/institution/tenant", nil, nil, false)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("tenant without session = %d, want 401", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/institution/tenant", nil, env.adminA, false)
	if res.Code != http.StatusOK {
		t.Fatalf("session tenant = %d: %s", res.Code, res.Body.String())
	}
	var tenant Tenant
	_ = json.Unmarshal(res.Body.Bytes(), &tenant)
	if tenant.ID != env.tenantA || tenant.LegalName != "Greenwood High" {
		t.Fatalf("session tenant = %+v, want tenant A Greenwood High", tenant)
	}
	res = env.do(t, http.MethodGet, "/api/v1/institution/tenant", nil, env.adminB, false)
	_ = json.Unmarshal(res.Body.Bytes(), &tenant)
	if tenant.ID != env.tenantB {
		t.Fatalf("tenant-b session tenant = %q, want %s", tenant.ID, env.tenantB)
	}

	res = env.do(t, http.MethodPatch, "/api/v1/institution/tenant",
		map[string]any{"legal_name": "Greenwood High School", "short_name": "GHS"}, env.adminA, true)
	if res.Code != http.StatusOK {
		t.Fatalf("patch tenant = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &tenant)
	if tenant.LegalName != "Greenwood High School" || tenant.ShortName != "GHS" {
		t.Fatalf("patched tenant = %+v, want the new names", tenant)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/tenant",
		map[string]any{"legal_name": "Teacher Rename"}, env.teacherA, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher patching tenant = %d, want 403: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/tenant",
		map[string]any{}, env.adminA, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("empty tenant patch = %d, want 400", res.Code)
	}
	// Status is never updatable through the profile endpoint.
	res = env.do(t, http.MethodPatch, "/api/v1/institution/tenant",
		map[string]any{"status": "suspended"}, env.adminA, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("patch with status field = %d, want 400 (unknown field)", res.Code)
	}
	// CSRF is enforced on the unsafe request.
	res = env.do(t, http.MethodPatch, "/api/v1/institution/tenant",
		map[string]any{"short_name": "X"}, env.adminA, false)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.csrf_invalid" {
		t.Fatalf("patch without CSRF = %d %s, want 403 identity.csrf_invalid", res.Code, res.Body.String())
	}
}

func TestConfigReadPatchHistory(t *testing.T) {
	env := newTestEnv(t)

	res := env.do(t, http.MethodGet, "/api/v1/institution/config", nil, env.adminA, false)
	if res.Code != http.StatusOK {
		t.Fatalf("config read = %d: %s", res.Code, res.Body.String())
	}
	var cfg InstitutionConfig
	_ = json.Unmarshal(res.Body.Bytes(), &cfg)
	if cfg.TenantID != env.tenantA || cfg.ConfigVersion != 1 {
		t.Fatalf("initial config = %+v, want tenant A version 1", cfg)
	}

	res = env.do(t, http.MethodPatch, "/api/v1/institution/config",
		map[string]any{"branding": map[string]any{"primary_color": "#143E32"},
			"grading": map[string]any{"scheme": "percentage"}}, env.adminA, true)
	if res.Code != http.StatusOK {
		t.Fatalf("config patch = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &cfg)
	if cfg.ConfigVersion != 2 {
		t.Fatalf("config version after patch = %d, want 2", cfg.ConfigVersion)
	}
	if cfg.Branding == nil || !strings.Contains(string(cfg.Branding), "#143E32") {
		t.Fatalf("branding section = %s, want the patched colour", cfg.Branding)
	}
	if cfg.Grading == nil || !strings.Contains(string(cfg.Grading), "percentage") {
		t.Fatalf("grading section = %s, want the patched scheme", cfg.Grading)
	}
	if env.outboxCount(t, env.tenantA, "institution.config.changed") != 1 {
		t.Fatalf("config.changed events = %d, want 1", env.outboxCount(t, env.tenantA, "institution.config.changed"))
	}

	res = env.do(t, http.MethodGet, "/api/v1/institution/config/history", nil, env.adminA, false)
	if res.Code != http.StatusOK {
		t.Fatalf("config history = %d: %s", res.Code, res.Body.String())
	}
	var hist ConfigHistoryResponse
	_ = json.Unmarshal(res.Body.Bytes(), &hist)
	if len(hist.Data) != 1 || hist.Data[0].ConfigVersion != 2 {
		t.Fatalf("config history = %+v, want 1 entry at version 2", hist.Data)
	}
	got := map[string]bool{}
	for _, s := range hist.Data[0].ChangedSections {
		got[s] = true
	}
	if !got["branding"] || !got["grading"] {
		t.Fatalf("changed_sections = %v, want branding and grading", hist.Data[0].ChangedSections)
	}
	if hist.Data[0].ActorUserID == "" || hist.Data[0].AuditEntryID == "" {
		t.Fatal("history entry is missing actor or audit id")
	}
	// The event payload names the audit entry the history exposes.
	var payload json.RawMessage
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT payload FROM outbox_events WHERE tenant_id = $1 AND event_type = 'institution.config.changed'`,
		env.tenantA).Scan(&payload); err != nil {
		t.Fatalf("read config.changed payload: %v", err)
	}
	if !strings.Contains(string(payload), hist.Data[0].AuditEntryID) {
		t.Fatalf("config.changed payload %s does not name audit entry %s", payload, hist.Data[0].AuditEntryID)
	}
	if strings.Contains(string(payload), "#143E32") {
		t.Fatalf("config.changed payload carries config values: %s", payload)
	}

	// The auditor reads history; the teacher may not.
	res = env.do(t, http.MethodGet, "/api/v1/institution/config/history", nil, env.auditorA, false)
	if res.Code != http.StatusOK {
		t.Fatalf("auditor reading history = %d, want 200: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/institution/config/history", nil, env.teacherA, false)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher reading history = %d, want 403", res.Code)
	}
	// The teacher may not patch config either.
	res = env.do(t, http.MethodPatch, "/api/v1/institution/config",
		map[string]any{"branding": map[string]any{}}, env.teacherA, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher patching config = %d, want 403", res.Code)
	}
	// An empty patch performs no write (ADR-013), an unknown
	// module is rejected, and a known module is accepted.
	res = env.do(t, http.MethodPatch, "/api/v1/institution/config",
		map[string]any{}, env.adminA, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("empty config patch = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/config",
		map[string]any{"modules_enabled": []string{"identity", "made_up_domain"}}, env.adminA, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("unknown module patch = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/config",
		map[string]any{"modules_enabled": []string{"identity", "institution"}}, env.adminA, true)
	if res.Code != http.StatusOK {
		t.Fatalf("modules patch = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &cfg)
	if cfg.ConfigVersion != 3 || len(cfg.ModulesEnabled) != 2 {
		t.Fatalf("config after modules patch = %+v, want version 3 with 2 modules", cfg)
	}
	// Cross-tenant isolation: tenant B has no history entries.
	res = env.do(t, http.MethodGet, "/api/v1/institution/config/history", nil, env.adminB, false)
	_ = json.Unmarshal(res.Body.Bytes(), &hist)
	if len(hist.Data) != 0 {
		t.Fatalf("tenant-b history = %d entries, want 0", len(hist.Data))
	}
}

func TestCampuses(t *testing.T) {
	env := newTestEnv(t)

	res := env.do(t, http.MethodPost, "/api/v1/institution/campuses",
		map[string]any{"name": "Main Campus", "code": "MAIN", "timezone": "Asia/Kolkata"}, env.adminA, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create campus = %d: %s", res.Code, res.Body.String())
	}
	var campus Campus
	_ = json.Unmarshal(res.Body.Bytes(), &campus)
	if campus.TenantID != env.tenantA || campus.Status != "active" {
		t.Fatalf("campus = %+v, want tenant A, active", campus)
	}
	if env.outboxCount(t, env.tenantA, "institution.campus.created") != 1 {
		t.Fatalf("campus.created events = %d, want 1", env.outboxCount(t, env.tenantA, "institution.campus.created"))
	}

	res = env.do(t, http.MethodPost, "/api/v1/institution/campuses",
		map[string]any{"name": "Main Again", "code": "MAIN"}, env.adminA, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "institution.campus_code_in_use" {
		t.Fatalf("duplicate campus code = %d %s, want 409 institution.campus_code_in_use", res.Code, res.Body.String())
	}
	// The same code in another tenant is fine.
	res = env.do(t, http.MethodPost, "/api/v1/institution/campuses",
		map[string]any{"name": "Main Campus", "code": "MAIN"}, env.adminB, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("same code in tenant B = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/institution/campuses",
		map[string]any{"name": "Bad Zone", "code": "BAD", "timezone": "Mars/Olympus"}, env.adminA, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("bad timezone campus = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/institution/campuses",
		map[string]any{"name": "Teacher Campus", "code": "TCH"}, env.teacherA, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher creating campus = %d, want 403", res.Code)
	}

	// Cross-tenant reads are 404, never 403 or 200.
	res = env.do(t, http.MethodGet, "/api/v1/institution/campuses/"+campus.ID, nil, env.adminB, false)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "institution.campus_not_found" {
		t.Fatalf("cross-tenant campus read = %d %s, want 404 institution.campus_not_found", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/campuses/"+campus.ID,
		map[string]any{"name": "Renamed"}, env.adminB, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant campus patch = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/institution/campuses/"+campus.ID, nil, env.adminA, false)
	if res.Code != http.StatusOK {
		t.Fatalf("own campus read = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/campuses/"+campus.ID,
		map[string]any{"name": "Main Campus Renamed", "status": "inactive"}, env.adminA, true)
	if res.Code != http.StatusOK {
		t.Fatalf("patch campus = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &campus)
	if campus.Name != "Main Campus Renamed" || campus.Status != "inactive" {
		t.Fatalf("patched campus = %+v, want the new name and status", campus)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/campuses/"+campus.ID,
		map[string]any{"timezone": "Not/AZone"}, env.adminA, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("bad timezone patch = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/institution/campuses", nil, env.adminB, false)
	var list CampusListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 || list.Data[0].TenantID != env.tenantB {
		t.Fatalf("tenant-b campus list = %d items, want only its own 1", len(list.Data))
	}
}

func createYear(t *testing.T, env *testEnv, c *client, name, starts, ends string) AcademicYear {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/institution/academic-years",
		map[string]any{"name": name, "starts_on": starts, "ends_on": ends}, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create year %s = %d: %s", name, res.Code, res.Body.String())
	}
	var y AcademicYear
	if err := json.Unmarshal(res.Body.Bytes(), &y); err != nil {
		t.Fatalf("decode year: %v", err)
	}
	return y
}

func TestAcademicYearsAndTerms(t *testing.T) {
	env := newTestEnv(t)

	year := createYear(t, env, env.adminA, "2026-27", "2026-04-01", "2027-03-31")
	if year.Status != "draft" || year.TenantID != env.tenantA {
		t.Fatalf("year = %+v, want draft in tenant A", year)
	}
	res := env.do(t, http.MethodPost, "/api/v1/institution/academic-years",
		map[string]any{"name": "Overlap", "starts_on": "2026-09-01", "ends_on": "2027-06-30"}, env.adminA, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "institution.academic_year_overlap" {
		t.Fatalf("overlapping year = %d %s, want 409 institution.academic_year_overlap", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/institution/academic-years",
		map[string]any{"name": "Backwards", "starts_on": "2027-04-01", "ends_on": "2027-03-31"}, env.adminA, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("backwards year = %d, want 400", res.Code)
	}
	next := createYear(t, env, env.adminA, "2027-28", "2027-04-01", "2028-03-31")
	res = env.do(t, http.MethodPost, "/api/v1/institution/academic-years",
		map[string]any{"name": "Teacher Year", "starts_on": "2028-04-01", "ends_on": "2029-03-31"}, env.teacherA, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher creating year = %d, want 403", res.Code)
	}

	// Cross-tenant year reads and patches are 404.
	res = env.do(t, http.MethodGet, "/api/v1/institution/academic-years/"+year.ID, nil, env.adminB, false)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "institution.not_found" {
		t.Fatalf("cross-tenant year read = %d %s, want 404 institution.not_found", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/academic-years/"+year.ID,
		map[string]any{"name": "Renamed"}, env.adminB, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant year patch = %d, want 404", res.Code)
	}

	// Lifecycle: draft to active, active to closed, closed is read-only.
	res = env.do(t, http.MethodPatch, "/api/v1/institution/academic-years/"+year.ID,
		map[string]any{"status": "active"}, env.adminA, true)
	if res.Code != http.StatusOK {
		t.Fatalf("activate year = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/academic-years/"+year.ID,
		map[string]any{"status": "draft"}, env.adminA, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("active year back to draft = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/academic-years/"+next.ID,
		map[string]any{"status": "closed"}, env.adminA, true)
	if res.Code != http.StatusOK {
		t.Fatalf("close draft year = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/academic-years/"+next.ID,
		map[string]any{"name": "Too Late"}, env.adminA, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("patching a closed year = %d, want 400", res.Code)
	}

	// Terms live inside the year: dates must fall inside it.
	res = env.do(t, http.MethodPost, "/api/v1/institution/academic-years/"+year.ID+"/terms",
		map[string]any{"name": "Term 1", "starts_on": "2026-04-01", "ends_on": "2026-09-30"}, env.adminA, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create term = %d: %s", res.Code, res.Body.String())
	}
	var term Term
	_ = json.Unmarshal(res.Body.Bytes(), &term)
	if term.AcademicYearID != year.ID || term.Status != "draft" {
		t.Fatalf("term = %+v, want draft in year %s", term, year.ID)
	}
	res = env.do(t, http.MethodPost, "/api/v1/institution/academic-years/"+year.ID+"/terms",
		map[string]any{"name": "Spill", "starts_on": "2027-01-01", "ends_on": "2027-06-30"}, env.adminA, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("term spilling past the year = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/institution/academic-years/"+next.ID+"/terms",
		map[string]any{"name": "Term X", "starts_on": "2027-04-01", "ends_on": "2027-09-30"}, env.adminB, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("term in another tenant's year = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/institution/terms/"+term.ID, nil, env.adminB, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant term read = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/terms/"+term.ID,
		map[string]any{"status": "active"}, env.adminA, true)
	if res.Code != http.StatusOK {
		t.Fatalf("activate term = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/terms/"+term.ID,
		map[string]any{"status": "closed"}, env.adminA, true)
	if res.Code != http.StatusOK {
		t.Fatalf("close term = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPatch, "/api/v1/institution/terms/"+term.ID,
		map[string]any{"name": "Too Late"}, env.adminA, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("patching a closed term = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodGet, "/api/v1/institution/academic-years/"+year.ID+"/terms", nil, env.adminA, false)
	var terms TermListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &terms)
	if len(terms.Data) != 1 || terms.Data[0].ID != term.ID {
		t.Fatalf("term list = %d items, want the 1 created term", len(terms.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/institution/academic-years", nil, env.adminB, false)
	var years AcademicYearListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &years)
	if len(years.Data) != 0 {
		t.Fatalf("tenant-b year list = %d items, want 0", len(years.Data))
	}
}

func TestHolidays(t *testing.T) {
	env := newTestEnv(t)
	year := createYear(t, env, env.adminA, "2026-27", "2026-04-01", "2027-03-31")
	otherYear := createYear(t, env, env.adminB, "2026-27", "2026-04-01", "2027-03-31")

	res := env.do(t, http.MethodPost, "/api/v1/institution/holidays",
		map[string]any{"academic_year_id": year.ID, "name": "Diwali Break", "starts_on": "2026-11-08", "ends_on": "2026-11-12"}, env.adminA, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create holiday = %d: %s", res.Code, res.Body.String())
	}
	var holiday Holiday
	_ = json.Unmarshal(res.Body.Bytes(), &holiday)
	if holiday.TenantID != env.tenantA || holiday.AcademicYearID != year.ID {
		t.Fatalf("holiday = %+v, want tenant A year %s", holiday, year.ID)
	}
	res = env.do(t, http.MethodPost, "/api/v1/institution/holidays",
		map[string]any{"academic_year_id": year.ID, "name": "Spill", "starts_on": "2027-03-30", "ends_on": "2027-04-05"}, env.adminA, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("holiday spilling past the year = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/institution/holidays",
		map[string]any{"academic_year_id": otherYear.ID, "name": "Other Tenant Year", "starts_on": "2026-11-08", "ends_on": "2026-11-09"}, env.adminA, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("holiday in another tenant's year = %d, want 400", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/institution/holidays",
		map[string]any{"academic_year_id": year.ID, "name": "Teacher Holiday", "starts_on": "2026-12-25", "ends_on": "2026-12-25"}, env.teacherA, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher creating holiday = %d, want 403", res.Code)
	}

	res = env.do(t, http.MethodGet, "/api/v1/institution/holidays?academic_year_id="+year.ID, nil, env.adminA, false)
	var list HolidayListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 {
		t.Fatalf("filtered holiday list = %d items, want 1", len(list.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/institution/holidays?academic_year_id="+otherYear.ID, nil, env.adminA, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 0 {
		t.Fatalf("holiday list filtered by another tenant's year = %d items, want 0", len(list.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/institution/holidays/"+holiday.ID, nil, env.adminB, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant holiday read = %d, want 404", res.Code)
	}
	res = env.do(t, http.MethodDelete, "/api/v1/institution/holidays/"+holiday.ID, nil, env.teacherA, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("teacher deleting holiday = %d, want 403", res.Code)
	}
	res = env.do(t, http.MethodDelete, "/api/v1/institution/holidays/"+holiday.ID, nil, env.adminA, true)
	if res.Code != http.StatusOK {
		t.Fatalf("delete holiday = %d: %s", res.Code, res.Body.String())
	}
	var deleted Holiday
	_ = json.Unmarshal(res.Body.Bytes(), &deleted)
	if deleted.ID != holiday.ID {
		t.Fatalf("deleted holiday = %+v, want %s", deleted, holiday.ID)
	}
	res = env.do(t, http.MethodDelete, "/api/v1/institution/holidays/"+holiday.ID, nil, env.adminA, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("delete twice = %d, want 404", res.Code)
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
	req := httptest.NewRequest(http.MethodGet, "/api/v1/institution/tenant", nil)
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable || decodeError(t, res) != "institution.database_unavailable" {
		t.Fatalf("tenant without DATABASE_URL = %d %s, want 503 institution.database_unavailable", res.Code, res.Body.String())
	}
}
