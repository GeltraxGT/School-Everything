// Real-database tests for the audit and log-analyzer slice.
// Skipped, never faked, when TEST_DATABASE_URL is not set. Every
// test runs against a truncated schema in its own loganalyzer_test
// schema, so tests are independent of each other and of other
// packages sharing the database. Tenant isolation is tested on
// every data-access path: a tenant-b caller must see 404 or an
// empty list, never a tenant-a row. Append-only is proved at the
// database layer, and safe exports are proved by seeding a
// secret-looking value and asserting it never appears in the CSV.
package loganalyzer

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

// uuidString formats a 128-bit hex id as a UUID string, for
// tenant ids in tests.
func uuidString() string {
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
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS loganalyzer_test"); err != nil {
		raw.Close()
		t.Fatalf("create loganalyzer_test schema: %v", err)
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	scopedDSN := dsn + sep + "search_path=loganalyzer_test"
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
		 WHERE table_schema = 'loganalyzer_test' AND table_name = 'audit_events'`).Scan(&found); err != nil {
		t.Fatalf("locate audit_events table: %v", err)
	}
	if found != 1 {
		t.Fatalf("audit_events table is missing from schema loganalyzer_test (search_path isolation broken)")
	}
	if _, err := db.Pool().Exec(ctx,
		`TRUNCATE audit_events, app_log_entries, audit_error_groups,
		 audit_saved_searches, audit_export_jobs,
		 refresh_tokens, sessions, invitations, user_tenant_memberships, users,
		 tenants, outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate audit tables: %v", err)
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

var allLogPerms = []string{
	"audit.read", "audit.log.read", "audit.log.manage", "audit.export.manage",
}

var readOnlyLogPerms = []string{"audit.read", "audit.log.read"}

type testEnv struct {
	db       *database.DB
	svc      *Service
	identity *identity.Service
	handler  http.Handler
	tenantA  string
	tenantB  string
	users    map[string]string // email -> user id
}

type client struct {
	session *http.Cookie
	csrf    string
	refresh *http.Cookie
}

func perms(tenant string, perm ...string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "auditor", ScopeType: "tenant", ScopeID: tenant, Permissions: perm}}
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
		tenantA: uuidString(), tenantB: uuidString(), users: map[string]string{}}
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
	seed("admin-a@example.test", env.tenantA, perms(env.tenantA, allLogPerms...))
	seed("reader-a@example.test", env.tenantA, perms(env.tenantA, readOnlyLogPerms...))
	seed("noperm-a@example.test", env.tenantA, []identity.RoleAssignment{{Role: "none", ScopeType: "tenant", ScopeID: env.tenantA}})
	seed("admin-b@example.test", env.tenantB, perms(env.tenantB, allLogPerms...))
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

// adminAuth builds a service-level AuthContext with every audit
// permission, for methods with no HTTP route (error-group refresh).
func (env *testEnv) adminAuth() *identity.AuthContext {
	return &identity.AuthContext{
		User: identity.User{ID: env.users["admin-a@example.test"]},
		ActiveMembership: &identity.Membership{
			TenantID: env.tenantA,
			Roles:    []identity.RoleAssignment{{Role: "auditor", Permissions: allLogPerms}},
		},
	}
}

// seedAuditEvent inserts one audit event directly, as the
// platform would. detailsJSON is a JSON object string.
func (env *testEnv) seedAuditEvent(t *testing.T, tenant, domain, action, occurredAt, detailsJSON string) string {
	t.Helper()
	var id string
	actor := env.users["admin-a@example.test"]
	if tenant == env.tenantB {
		actor = env.users["admin-b@example.test"]
	}
	err := env.db.Pool().QueryRow(context.Background(),
		`INSERT INTO audit_events (tenant_id, domain, action, actor_id, actor_type, details, occurred_at)
		 VALUES ($1, $2, $3, $4, 'user', $5, $6) RETURNING id::text`,
		tenant, domain, action, actor, detailsJSON, occurredAt).Scan(&id)
	if err != nil {
		t.Fatalf("seed audit event: %v", err)
	}
	return id
}

// seedLog inserts one application log entry directly, as the
// platform would.
func (env *testEnv) seedLog(t *testing.T, tenant, module, operation, severity, message, correlationID, errorCode, occurredAt string) string {
	t.Helper()
	var id string
	var errCode any
	if errorCode != "" {
		errCode = errorCode
	}
	err := env.db.Pool().QueryRow(context.Background(),
		`INSERT INTO app_log_entries (tenant_id, module, operation, severity, message, correlation_id, error_code, occurred_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id::text`,
		tenant, module, operation, severity, message, correlationID, errCode, occurredAt).Scan(&id)
	if err != nil {
		t.Fatalf("seed log entry: %v", err)
	}
	return id
}

func TestAuditEventsListAndGet(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	actorA := env.users["admin-a@example.test"]
	ev1 := env.seedAuditEvent(t, env.tenantA, "finance", "finance.payment.recorded", "2026-12-07T09:00:00Z", `{"correlation_id":"corr-trace-1"}`)
	env.seedAuditEvent(t, env.tenantA, "finance", "finance.invoice.issued", "2026-12-07T09:30:00Z", `{}`)
	env.seedAuditEvent(t, env.tenantA, "hostel", "hostel.bed.allocated", "2026-12-07T10:00:00Z", `{}`)
	env.seedAuditEvent(t, env.tenantB, "finance", "finance.payment.recorded", "2026-12-07T09:00:00Z", `{}`)

	res := env.do(t, http.MethodGet, "/api/v1/audit/events", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list audit events")
	var list AuditEventListResponse
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 3 {
		t.Fatalf("list audit events total = %d, want 3 (tenant B row must not leak)", list.Pagination.TotalItems)
	}

	res = env.do(t, http.MethodGet, "/api/v1/audit/events?domain=finance&action=finance.payment.recorded", nil, admin, false)
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 1 || list.Data[0].ID != ev1 {
		t.Fatalf("filtered audit events = %+v, want only %s", list.Data, ev1)
	}

	res = env.do(t, http.MethodGet, "/api/v1/audit/events?actor_id="+actorA+"&from=2026-12-07T09:15:00Z&to=2026-12-07T10:00:00Z", nil, admin, false)
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 2 {
		t.Fatalf("actor+time filtered audit events total = %d, want 2", list.Pagination.TotalItems)
	}

	res = env.do(t, http.MethodGet, "/api/v1/audit/events/"+ev1, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get audit event")
	var ev AuditEvent
	mustDecode(t, res, &ev)
	if ev.Domain != "finance" || ev.Action != "finance.payment.recorded" {
		t.Fatalf("get audit event = %+v, want the finance payment event", ev)
	}

	adminB := env.login(t, "admin-b@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/audit/events/"+ev1, nil, adminB, false)
	mustStatus(t, res, http.StatusNotFound, "cross-tenant get audit event")

	res = env.do(t, http.MethodGet, "/api/v1/audit/events", nil, nil, false)
	mustStatus(t, res, http.StatusUnauthorized, "unauthenticated list audit events")
	noperm := env.login(t, "noperm-a@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/audit/events", nil, noperm, false)
	mustStatus(t, res, http.StatusForbidden, "no-permission list audit events")
	res = env.do(t, http.MethodGet, "/api/v1/audit/events?from=not-a-time", nil, admin, false)
	mustStatus(t, res, http.StatusBadRequest, "invalid from filter")
}

func TestAppendOnlyTriggersRejectMutation(t *testing.T) {
	env := newTestEnv(t)
	ev := env.seedAuditEvent(t, env.tenantA, "finance", "finance.payment.recorded", "2026-12-07T09:00:00Z", `{}`)
	logID := env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "info", "payment ok", "corr-1", "", "2026-12-07T09:00:00Z")
	ctx := context.Background()
	if _, err := env.db.Pool().Exec(ctx,
		`UPDATE audit_events SET action = 'tampered' WHERE id = $1`, ev); err == nil {
		t.Fatal("UPDATE audit_events succeeded, want the append-only trigger to reject it")
	} else if !strings.Contains(err.Error(), "append-only") {
		t.Fatalf("UPDATE audit_events error = %v, want it to mention append-only", err)
	}
	if _, err := env.db.Pool().Exec(ctx,
		`DELETE FROM audit_events WHERE id = $1`, ev); err == nil {
		t.Fatal("DELETE audit_events succeeded, want the append-only trigger to reject it")
	}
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
	var count int
	if err := env.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM audit_events WHERE id = $1 AND action = 'finance.payment.recorded'`, ev).Scan(&count); err != nil || count != 1 {
		t.Fatalf("audit event row changed after rejected mutations: count %d, err %v", count, err)
	}
}

func TestSearchLogsFiltersAndPagination(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "error", "payment failed for invoice", "corr-err-1", "finance.payment_failed", "2026-12-07T09:00:00Z")
	env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "error", "payment failed again", "corr-err-2", "finance.payment_failed", "2026-12-07T09:30:00Z")
	env.seedLog(t, env.tenantA, "hostel", "hostel.bed.allocated", "info", "bed allocated", "corr-ok-1", "", "2026-12-07T10:00:00Z")
	env.seedLog(t, env.tenantB, "finance", "finance.payment.recorded", "error", "other tenant failure", "corr-err-1", "finance.payment_failed", "2026-12-07T09:00:00Z")

	res := env.do(t, http.MethodGet, "/api/v1/audit/logs?severity=error", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "search logs by severity")
	var list AppLogEntryListResponse
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 2 {
		t.Fatalf("error logs total = %d, want 2", list.Pagination.TotalItems)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs?module=hostel", nil, admin, false)
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 1 || list.Data[0].Module != "hostel" {
		t.Fatalf("hostel logs = %+v, want 1", list.Data)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs?correlation_id=corr-err-1", nil, admin, false)
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 1 {
		t.Fatalf("correlation logs total = %d, want 1 (tenant B row must not leak)", list.Pagination.TotalItems)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs?q=payment+failed", nil, admin, false)
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 2 {
		t.Fatalf("free-text logs total = %d, want 2", list.Pagination.TotalItems)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs?page=2&page_size=1", nil, admin, false)
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 3 || list.Pagination.TotalPages != 3 || len(list.Data) != 1 {
		t.Fatalf("paged logs = %+v, want page 2 of 3 with 1 row", list.Pagination)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs?severity=fatal", nil, admin, false)
	mustStatus(t, res, http.StatusBadRequest, "invalid severity")

	adminB := env.login(t, "admin-b@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs?correlation_id=corr-ok-1", nil, adminB, false)
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 0 {
		t.Fatalf("tenant B sees tenant A log entries: %+v", list.Data)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/logs", nil, nil, false)
	mustStatus(t, res, http.StatusUnauthorized, "unauthenticated search logs")
}

func TestErrorGroupsDerivedFromLogs(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "error", "payment failed once", "corr-err-1", "finance.payment_failed", "2026-12-07T09:00:00Z")
	env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "error", "payment failed twice", "corr-err-2", "finance.payment_failed", "2026-12-07T09:30:00Z")
	env.seedLog(t, env.tenantA, "finance", "finance.invoice.issued", "error", "invoice failed", "corr-err-3", "finance.invoice_failed", "2026-12-07T10:00:00Z")
	env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "info", "payment ok", "corr-ok-1", "", "2026-12-07T10:30:00Z")

	count, err := env.svc.RefreshErrorGroups(context.Background(), env.adminAuth())
	if err != nil {
		t.Fatalf("RefreshErrorGroups: %v", err)
	}
	if count != 2 {
		t.Fatalf("RefreshErrorGroups count = %d, want 2 groups", count)
	}
	res := env.do(t, http.MethodGet, "/api/v1/audit/error-groups", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list error groups")
	var list ErrorGroupListResponse
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 2 {
		t.Fatalf("error groups total = %d, want 2", list.Pagination.TotalItems)
	}
	var paymentGroup *ErrorGroup
	for i := range list.Data {
		if list.Data[i].ErrorCode == "finance.payment_failed" {
			paymentGroup = &list.Data[i]
		}
	}
	if paymentGroup == nil {
		t.Fatalf("payment_failed group missing: %+v", list.Data)
	}
	if paymentGroup.OccurrenceCount != 2 {
		t.Fatalf("payment_failed occurrence_count = %d, want 2", paymentGroup.OccurrenceCount)
	}
	if paymentGroup.FirstSeen.Hour() != 9 || paymentGroup.LastSeen.Hour() != 9 || paymentGroup.LastSeen.Minute() != 30 {
		t.Fatalf("payment_failed first/last seen = %v / %v, want 09:00 / 09:30", paymentGroup.FirstSeen, paymentGroup.LastSeen)
	}
	if paymentGroup.SampleCorrelationID == nil || *paymentGroup.SampleCorrelationID != "corr-err-2" {
		t.Fatalf("payment_failed sample correlation = %v, want corr-err-2", paymentGroup.SampleCorrelationID)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/error-groups/"+paymentGroup.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get error group")
	res = env.do(t, http.MethodGet, "/api/v1/audit/error-groups?module=hostel", nil, admin, false)
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 0 {
		t.Fatalf("hostel error groups = %d, want 0", list.Pagination.TotalItems)
	}
	adminB := env.login(t, "admin-b@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/audit/error-groups/"+paymentGroup.ID, nil, adminB, false)
	mustStatus(t, res, http.StatusNotFound, "cross-tenant get error group")
}

func TestCorrelationTrace(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "info", "payment started", "corr-trace-1", "", "2026-12-07T09:00:00Z")
	env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "error", "payment failed", "corr-trace-1", "finance.payment_failed", "2026-12-07T09:05:00Z")
	env.seedAuditEvent(t, env.tenantA, "finance", "finance.payment.recorded", "2026-12-07T09:06:00Z", `{"correlation_id":"corr-trace-1"}`)
	env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "info", "unrelated", "corr-other", "", "2026-12-07T09:10:00Z")
	env.seedLog(t, env.tenantB, "finance", "finance.payment.recorded", "info", "other tenant", "corr-trace-1", "", "2026-12-07T09:00:00Z")

	res := env.do(t, http.MethodGet, "/api/v1/audit/correlation/corr-trace-1", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get correlation trace")
	var trace CorrelationTrace
	mustDecode(t, res, &trace)
	if len(trace.LogEntries) != 2 || len(trace.AuditEvents) != 1 {
		t.Fatalf("trace = %d logs + %d events, want 2 + 1", len(trace.LogEntries), len(trace.AuditEvents))
	}
	if !trace.LogEntries[0].OccurredAt.Before(trace.LogEntries[1].OccurredAt) {
		t.Fatal("trace log entries are not in time order")
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/correlation/corr-missing", nil, admin, false)
	mustStatus(t, res, http.StatusNotFound, "unknown correlation trace")
	adminB := env.login(t, "admin-b@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/audit/correlation/corr-other", nil, adminB, false)
	mustStatus(t, res, http.StatusNotFound, "cross-tenant correlation trace")
}

func TestSavedSearchCRUDAndExecute(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "error", "payment failed", "corr-err-1", "finance.payment_failed", "2026-12-07T09:00:00Z")
	env.seedLog(t, env.tenantA, "hostel", "hostel.bed.allocated", "info", "bed allocated", "corr-ok-1", "", "2026-12-07T10:00:00Z")

	res := env.do(t, http.MethodPost, "/api/v1/audit/saved-searches",
		map[string]any{"name": "Finance errors", "query": map[string]any{"severity": "error", "module": "finance"}}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create saved search")
	var sv SavedSearch
	mustDecode(t, res, &sv)
	if sv.OwnerID != env.users["admin-a@example.test"] || sv.Name != "Finance errors" {
		t.Fatalf("created saved search = %+v, want owner admin-a and name Finance errors", sv)
	}

	res = env.do(t, http.MethodPost, "/api/v1/audit/saved-searches",
		map[string]any{"name": "Bad", "query": map[string]any{"bogus": "x"}}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "create saved search with unknown query key")
	res = env.do(t, http.MethodPost, "/api/v1/audit/saved-searches",
		map[string]any{"name": "", "query": map[string]any{"severity": "error"}}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "create saved search with empty name")
	reader := env.login(t, "reader-a@example.test")
	res = env.do(t, http.MethodPost, "/api/v1/audit/saved-searches",
		map[string]any{"name": "Nope", "query": map[string]any{"severity": "error"}}, reader, true)
	mustStatus(t, res, http.StatusForbidden, "create saved search without manage permission")

	res = env.do(t, http.MethodGet, "/api/v1/audit/saved-searches", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "list saved searches")
	var list SavedSearchListResponse
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 1 {
		t.Fatalf("saved searches total = %d, want 1", list.Pagination.TotalItems)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/saved-searches/"+sv.ID, nil, admin, false)
	mustStatus(t, res, http.StatusOK, "get saved search")

	executed, err := env.svc.ExecuteSavedSearch(context.Background(), env.adminAuth(), sv.ID, 1, 20)
	if err != nil {
		t.Fatalf("ExecuteSavedSearch: %v", err)
	}
	if executed.Pagination.TotalItems != 1 || executed.Data[0].Severity != "error" {
		t.Fatalf("executed saved search = %+v, want the 1 finance error log", executed.Data)
	}

	res = env.do(t, http.MethodPatch, "/api/v1/audit/saved-searches/"+sv.ID,
		map[string]any{"name": "All finance", "query": map[string]any{"module": "finance"}}, admin, true)
	mustStatus(t, res, http.StatusOK, "update saved search")
	mustDecode(t, res, &sv)
	if sv.Name != "All finance" {
		t.Fatalf("updated saved search name = %q, want All finance", sv.Name)
	}
	executed, err = env.svc.ExecuteSavedSearch(context.Background(), env.adminAuth(), sv.ID, 1, 20)
	if err != nil {
		t.Fatalf("ExecuteSavedSearch after update: %v", err)
	}
	if executed.Pagination.TotalItems != 1 {
		t.Fatalf("executed updated search total = %d, want 1 finance log", executed.Pagination.TotalItems)
	}

	res = env.do(t, http.MethodDelete, "/api/v1/audit/saved-searches/"+sv.ID, nil, admin, true)
	mustStatus(t, res, http.StatusOK, "delete saved search")
	res = env.do(t, http.MethodGet, "/api/v1/audit/saved-searches/"+sv.ID, nil, admin, false)
	mustStatus(t, res, http.StatusNotFound, "get deleted saved search")
	adminB := env.login(t, "admin-b@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/audit/saved-searches", nil, adminB, false)
	mustDecode(t, res, &list)
	if list.Pagination.TotalItems != 0 {
		t.Fatalf("tenant B sees tenant A saved searches: %+v", list.Data)
	}
}

func TestSafeExportRedactsAndIsolates(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	env.seedAuditEvent(t, env.tenantA, "finance", "finance.payment.recorded", "2026-12-07T09:00:00Z", `{"api_key":"sk-live-SECRET-VALUE-123","invoice_id":"inv-1"}`)
	env.seedAuditEvent(t, env.tenantA, "hostel", "hostel.bed.allocated", "2026-12-07T10:00:00Z", `{}`)
	env.seedAuditEvent(t, env.tenantB, "finance", "finance.payment.recorded", "2026-12-07T09:00:00Z", `{"api_key":"sk-live-OTHER-TENANT-SECRET"}`)
	env.seedLog(t, env.tenantA, "finance", "finance.payment.recorded", "error", "payment failed password=hunter2-secret-value", "corr-err-1", "finance.payment_failed", "2026-12-07T09:00:00Z")
	env.seedLog(t, env.tenantB, "finance", "finance.payment.recorded", "error", "other tenant password=other-secret-value", "corr-err-1", "finance.payment_failed", "2026-12-07T09:00:00Z")

	res := env.do(t, http.MethodPost, "/api/v1/audit/exports",
		map[string]any{"scope": "audit_events", "format": "csv", "filters": map[string]any{"domain": "finance"}}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create audit export")
	var job AuditExportJob
	mustDecode(t, res, &job)
	if job.Status != "succeeded" || job.RecordCount == nil || *job.RecordCount != 1 {
		t.Fatalf("audit export job = %+v, want succeeded with 1 record", job)
	}
	if job.DownloadURL == nil || !strings.HasSuffix(*job.DownloadURL, "/download") {
		t.Fatalf("audit export job download_url = %v, want a download path", job.DownloadURL)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/exports/"+job.ID+"/download", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "download audit export")
	if ct := res.Header().Get("Content-Type"); ct != "text/csv" {
		t.Fatalf("export content type = %q, want text/csv", ct)
	}
	csvText := res.Body.String()
	if strings.Contains(csvText, "sk-live-SECRET-VALUE-123") {
		t.Fatalf("audit export CSV leaks the seeded secret: %q", csvText)
	}
	if strings.Contains(csvText, "sk-live-OTHER-TENANT-SECRET") || strings.Contains(csvText, "hostel.bed.allocated") {
		t.Fatalf("audit export CSV leaks another tenant or an unfiltered row: %q", csvText)
	}
	if !strings.Contains(csvText, "[redacted]") || !strings.Contains(csvText, "finance.payment.recorded") || !strings.Contains(csvText, "inv-1") {
		t.Fatalf("audit export CSV missing redaction or the expected row: %q", csvText)
	}

	res = env.do(t, http.MethodPost, "/api/v1/audit/exports",
		map[string]any{"scope": "app_logs", "format": "csv"}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create log export")
	mustDecode(t, res, &job)
	if job.RecordCount == nil || *job.RecordCount != 1 {
		t.Fatalf("log export job record_count = %v, want 1", job.RecordCount)
	}
	res = env.do(t, http.MethodGet, "/api/v1/audit/exports/"+job.ID+"/download", nil, admin, false)
	mustStatus(t, res, http.StatusOK, "download log export")
	csvText = res.Body.String()
	if strings.Contains(csvText, "hunter2-secret-value") || strings.Contains(csvText, "other-secret-value") {
		t.Fatalf("log export CSV leaks a secret or another tenant row: %q", csvText)
	}
	if !strings.Contains(csvText, "[redacted]") || !strings.Contains(csvText, "payment failed") {
		t.Fatalf("log export CSV missing redaction or the expected row: %q", csvText)
	}

	var trail int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM audit_events WHERE tenant_id = $1 AND action = 'audit.export.requested'`, env.tenantA).Scan(&trail); err != nil || trail != 2 {
		t.Fatalf("audit trail export records = %d, want 2 (one per export), err %v", trail, err)
	}

	res = env.do(t, http.MethodPost, "/api/v1/audit/exports",
		map[string]any{"scope": "app_logs", "format": "pdf"}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "export with pdf format")
	res = env.do(t, http.MethodPost, "/api/v1/audit/exports",
		map[string]any{"scope": "everything", "format": "csv"}, admin, true)
	mustStatus(t, res, http.StatusBadRequest, "export with invalid scope")
	reader := env.login(t, "reader-a@example.test")
	res = env.do(t, http.MethodPost, "/api/v1/audit/exports",
		map[string]any{"scope": "app_logs", "format": "csv"}, reader, true)
	mustStatus(t, res, http.StatusForbidden, "export without export permission")
	adminB := env.login(t, "admin-b@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/audit/exports/"+job.ID, nil, adminB, false)
	mustStatus(t, res, http.StatusNotFound, "cross-tenant get export")
	res = env.do(t, http.MethodGet, "/api/v1/audit/exports/"+job.ID+"/download", nil, adminB, false)
	mustStatus(t, res, http.StatusNotFound, "cross-tenant download export")
}

func TestNoPublicLogIngestionEndpoint(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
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
	var count int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM app_log_entries WHERE message = 'injected'`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("injected log rows = %d, want 0", count)
	}
}
