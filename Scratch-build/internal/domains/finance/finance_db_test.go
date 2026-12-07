// Real-database tests for the finance slice. Skipped, never
// faked, when TEST_DATABASE_URL is not set. Every test runs
// against a truncated schema in its own finance_test schema, so
// tests are independent of each other and of other packages
// sharing the database. Tenant isolation is tested on the money
// paths: a tenant-b caller must see 404 or an empty list, never a
// tenant-a row. Contract shapes are checked against the OpenAPI
// required fields for the implemented operations, and the outbox
// is checked for every transition that has an event schema.
package finance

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
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS finance_test"); err != nil {
		raw.Close()
		t.Fatalf("create finance_test schema: %v", err)
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	scopedDSN := dsn + sep + "search_path=finance_test"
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
		 WHERE table_schema = 'finance_test' AND table_name = 'finance_invoices'`).Scan(&found); err != nil {
		t.Fatalf("locate finance_invoices table: %v", err)
	}
	if found != 1 {
		t.Fatalf("finance_invoices table is missing from schema finance_test (search_path isolation broken)")
	}
	if _, err := db.Pool().Exec(ctx,
		`TRUNCATE finance_overdue_records, finance_fee_reminders, finance_ledger_entries,
		 finance_waivers, finance_refunds, finance_receipts, finance_payments,
		 finance_scholarships, finance_concessions, finance_instalments,
		 finance_invoice_lines, finance_invoices, finance_fee_schedules,
		 finance_fee_plans, finance_fee_heads, library_fines,
		 students, guardians, academic_years, campuses, tenant_configs, config_history,
		 refresh_tokens, sessions, invitations, user_tenant_memberships, users,
		 tenants, outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate finance tables: %v", err)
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

var allFinancePerms = []string{
	"finance.fee.read", "finance.fee.configure",
	"finance.invoice.read", "finance.invoice.manage",
	"finance.payment.record", "finance.payment.read", "finance.payment.refund",
	"finance.ledger.read", "finance.concession.read", "finance.concession.manage",
	"finance.reminder.manage",
}

var readOnlyFinancePerms = []string{
	"finance.fee.read", "finance.invoice.read", "finance.payment.read",
	"finance.ledger.read", "finance.concession.read",
}

type testEnv struct {
	db       *database.DB
	svc      *Service
	identity *identity.Service
	handler  http.Handler
	tenantA  string
	tenantB  string
	users    map[string]string
	yearA    string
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
	seed("admin-a@example.test", env.tenantA, perms(env.tenantA, allFinancePerms...))
	seed("reader-a@example.test", env.tenantA, perms(env.tenantA, readOnlyFinancePerms...))
	seed("noperm-a@example.test", env.tenantA, []identity.RoleAssignment{{Role: "none", ScopeType: "tenant", ScopeID: env.tenantA}})
	seed("admin-b@example.test", env.tenantB, perms(env.tenantB, allFinancePerms...))
	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO academic_years (tenant_id, name, starts_on, ends_on, status)
		 VALUES ($1, '2026-27', '2026-04-01', '2027-03-31', 'active') RETURNING id::text`,
		env.tenantA).Scan(&env.yearA); err != nil {
		t.Fatalf("seed academic year: %v", err)
	}
	for i, key := range []string{"s1", "s2"} {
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
	return env.doKey(t, method, path, body, c, csrf, "")
}

func (env *testEnv) doKey(t *testing.T, method, path string, body any, c *client, csrf bool, idemKey string) *httptest.ResponseRecorder {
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

func (env *testEnv) seedFeeHead(t *testing.T, c *client) FeeHead {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/finance/fee-heads",
		map[string]any{"category": "tuition", "code": "TUITION", "name": "Tuition"}, c, true)
	mustStatus(t, res, http.StatusCreated, "create fee head")
	var h FeeHead
	mustDecode(t, res, &h)
	return h
}

func (env *testEnv) seedFeePlan(t *testing.T, c *client, headID string) FeePlan {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/finance/fee-plans",
		map[string]any{"fee_head_id": headID, "academic_year_id": env.yearA,
			"name": "Annual Tuition", "amount": 10000.0, "currency": "INR", "instalment_count": 2}, c, true)
	mustStatus(t, res, http.StatusCreated, "create fee plan")
	var p FeePlan
	mustDecode(t, res, &p)
	return p
}

func (env *testEnv) seedInvoice(t *testing.T, c *client, key, dueDate string, lines []any) Invoice {
	t.Helper()
	body := map[string]any{
		"student_id": env.students["s1"], "due_date": dueDate, "lines": lines,
	}
	res := env.doKey(t, http.MethodPost, "/api/v1/finance/invoices", body, c, true, key)
	mustStatus(t, res, http.StatusCreated, "create invoice")
	var inv Invoice
	mustDecode(t, res, &inv)
	return inv
}

func (env *testEnv) seedPaidInvoice(t *testing.T, c *client, key string, total float64) (Invoice, Payment) {
	t.Helper()
	inv := env.seedInvoice(t, c, key+"-inv", "2027-03-31", []any{
		map[string]any{"amount": total, "currency": "INR", "description": "Tuition", "source_type": "other"},
	})
	res := env.doKey(t, http.MethodPost, "/api/v1/finance/payments",
		map[string]any{"invoice_id": inv.ID, "student_id": env.students["s1"],
			"amount": total, "currency": "INR", "method": "cash"}, c, true, key+"-pay")
	mustStatus(t, res, http.StatusCreated, "record payment")
	var pay Payment
	mustDecode(t, res, &pay)
	return inv, pay
}

func outboxTypes(t *testing.T, env *testEnv, tenant string) []string {
	t.Helper()
	rows, err := env.db.Pool().Query(context.Background(),
		`SELECT event_type FROM outbox_events WHERE tenant_id = $1 ORDER BY created_at ASC`, tenant)
	if err != nil {
		t.Fatalf("query outbox: %v", err)
	}
	defer rows.Close()
	var types []string
	for rows.Next() {
		var et string
		if err := rows.Scan(&et); err != nil {
			t.Fatalf("scan outbox: %v", err)
		}
		types = append(types, et)
	}
	return types
}

func countRows(t *testing.T, env *testEnv, table, tenant string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM `+table+` WHERE tenant_id = $1`, tenant).Scan(&n); err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func containsAll(have []string, want ...string) bool {
	for _, w := range want {
		found := false
		for _, h := range have {
			if h == w {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}
