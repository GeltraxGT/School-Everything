// Real-database tests for the notifications slice. Skipped, never
// faked, when TEST_DATABASE_URL is not set. Every test runs
// against a truncated schema, so tests are independent of each
// other. Tenant isolation is tested on every data-access path:
// a tenant-b caller must see 404 or an empty list, never a
// tenant-a row. A revoked device must never receive a push.
package notifications

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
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
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
)

func testDB(t *testing.T) *database.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("BLOCKED: TEST_DATABASE_URL is not set; no test PostgreSQL is provisioned (see docs/database/POSTGRES_SETUP.md)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Schema isolation, following the assessment package's
	// precedent: this package runs its test database in its own
	// schema so parallel `go test ./...` cannot delete another
	// package's seeded rows mid-test.
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS notifications_test"); err != nil {
		raw.Close()
		t.Fatalf("create notifications_test schema: %v", err)
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	scopedDSN := dsn + sep + "search_path=notifications_test"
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
		 WHERE table_schema = 'notifications_test' AND table_name = 'notifications'`).Scan(&found); err != nil {
		t.Fatalf("locate notifications table: %v", err)
	}
	if found != 1 {
		t.Fatalf("notifications table is missing from schema notifications_test (search_path isolation broken)")
	}
	if _, err := db.Pool().Exec(ctx,
		`TRUNCATE notifications, notification_preferences, notification_templates,
			devices, push_deliveries, tenants,
			refresh_tokens, sessions, invitations, user_tenant_memberships, users,
			outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate notifications tables: %v", err)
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

type testEnv struct {
	db         *database.DB
	svc        *Service
	fake       *FakePushAdapter
	identity   *identity.Service
	handler    http.Handler
	tenantA    string
	tenantB    string
	userA      string
	userA2     string
	userB      string
	userNoPerm string
}

type client struct {
	session *http.Cookie
	csrf    string
	refresh *http.Cookie
}

func allNotifPerms() []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "teacher", ScopeType: "class", ScopeID: "class-1", Permissions: []string{
		permInboxRead, permDeviceManage, permPreferencesManage, permTemplateRead, permTemplateManage,
	}}}
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	db := testDB(t)
	ident := identity.NewService(db)
	fake := NewFakePushAdapter()
	svc := NewServiceWithAdapters(db, ident, fake, NoopEmailAdapter{}, NoopSMSAdapter{})
	svc.SetRetryBackoff(func(int) time.Duration { return 0 })
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(ident))
	reg.Register(ModuleWithService(svc))
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	env := &testEnv{db: db, svc: svc, fake: fake, identity: ident, handler: mux,
		tenantA: uuidString(), tenantB: uuidString()}
	ctx := context.Background()
	seed := func(email, tenant string, roles []identity.RoleAssignment) string {
		ensureTenant(t, db, tenant)
		u, err := ident.CreateUser(ctx, email, "test-only-password", "Test User")
		if err != nil {
			t.Fatalf("seed user %s: %v", email, err)
		}
		if _, err := ident.CreateMembership(ctx, u.ID, tenant, roles, u.ID); err != nil {
			t.Fatalf("seed membership %s: %v", email, err)
		}
		return u.ID
	}
	env.userA = seed("user-a@example.test", env.tenantA, allNotifPerms())
	env.userA2 = seed("user-a2@example.test", env.tenantA, allNotifPerms())
	env.userB = seed("user-b@example.test", env.tenantB, allNotifPerms())
	// A bare teacher no longer has no permissions: Phase 4 grants
	// preset teachers the chat and own-use notifications
	// permissions, so the no-permission user uses an unknown role,
	// which grants nothing (fail closed).
	env.userNoPerm = seed("noperm-a@example.test", env.tenantA,
		[]identity.RoleAssignment{{Role: "unknown", ScopeType: "class", ScopeID: "class-1", Permissions: []string{}}})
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

func (env *testEnv) outboxCount(t *testing.T, tenant, eventType string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = $2`,
		tenant, eventType).Scan(&n); err != nil {
		t.Fatalf("count %s events: %v", eventType, err)
	}
	return n
}

// authContext loads the session auth context for a logged-in
// client, for direct service calls.
func (env *testEnv) authContext(t *testing.T, c *client) *identity.AuthContext {
	t.Helper()
	auth, err := env.identity.LoadSession(context.Background(), c.session.Value)
	if err != nil {
		t.Fatalf("load session: %v", err)
	}
	return auth
}

// mustNotify creates a notification through the service and
// returns it. The fake adapter delivers to registered devices.
func (env *testEnv) mustNotify(t *testing.T, tenant, userID, category, title string) *Notification {
	t.Helper()
	n, _, err := env.svc.CreateNotification(context.Background(), tenant,
		NotificationCreateRequest{UserID: userID, Category: category, Title: title, Body: "body for " + title},
		"test-correlation")
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}
	return n
}

// mustRegisterDevice registers a device over HTTP and returns it.
func (env *testEnv) mustRegisterDevice(t *testing.T, c *client, installation, token, platform string) DeviceRegistration {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/notifications/devices",
		map[string]any{"installation_id": installation, "platform": platform, "device_token": token}, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("register device = %d, want 201: %s", res.Code, res.Body.String())
	}
	if strings.Contains(res.Body.String(), token) {
		t.Fatalf("register device response contains the raw token")
	}
	var d DeviceRegistration
	if err := json.Unmarshal(res.Body.Bytes(), &d); err != nil {
		t.Fatalf("decode device: %v", err)
	}
	return d
}

// mustTemplate creates a template through the service.
func (env *testEnv) mustTemplate(t *testing.T, auth *identity.AuthContext, key, category string) *NotificationTemplate {
	t.Helper()
	tmpl, err := env.svc.CreateTemplate(context.Background(), auth, TemplateCreateRequest{
		Key: key, Name: "Template " + key, Category: category,
		Channels:             []string{ChannelInApp, ChannelPush},
		DefaultTitleTemplate: "Hello {{name}}",
		DefaultBodyTemplate:  "Your {{subject}} result is {{marks}}.",
		Locales: []TemplateLocale{
			{Locale: "hi", TitleTemplate: "नमस्ते {{name}}", BodyTemplate: "{{subject}} परिणाम {{marks}} है।"},
		},
	})
	if err != nil {
		t.Fatalf("create template: %v", err)
	}
	return tmpl
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

func TestInboxListGetMarkReadAndCounts(t *testing.T) {
	env := newTestEnv(t)
	a := env.login(t, "user-a@example.test")
	b := env.login(t, "user-b@example.test")

	n1 := env.mustNotify(t, env.tenantA, env.userA, CategoryAssessment, "Results published")
	n2 := env.mustNotify(t, env.tenantA, env.userA, CategoryAssessment, "Marks entered")
	n3 := env.mustNotify(t, env.tenantA, env.userA, CategorySystem, "Maintenance window")

	// List: newest first, paginated.
	res := env.do(t, http.MethodGet, "/api/v1/notifications/inbox?page_size=2", nil, a, false)
	if res.Code != http.StatusOK {
		t.Fatalf("list inbox = %d: %s", res.Code, res.Body.String())
	}
	var list NotificationListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 2 || list.Pagination.TotalItems != 3 || list.Pagination.TotalPages != 2 {
		t.Fatalf("inbox page 1 = %d items total %d pages %d, want 2/3/2",
			len(list.Data), list.Pagination.TotalItems, list.Pagination.TotalPages)
	}
	if list.Data[0].ID != n3.ID {
		t.Fatalf("newest first: got %s, want %s", list.Data[0].ID, n3.ID)
	}
	res = env.do(t, http.MethodGet, "/api/v1/notifications/inbox?page=2&page_size=2", nil, a, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 {
		t.Fatalf("inbox page 2 = %d items, want 1", len(list.Data))
	}

	// Category filter + unread-only filter.
	res = env.do(t, http.MethodGet, "/api/v1/notifications/inbox?category=assessment", nil, a, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 2 {
		t.Fatalf("category filter = %d items, want 2", len(list.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/notifications/inbox?category=bogus", nil, a, false)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "notifications.validation_failed" {
		t.Fatalf("bad category = %d %s, want 400 notifications.validation_failed", res.Code, res.Body.String())
	}

	// Get one.
	res = env.do(t, http.MethodGet, "/api/v1/notifications/inbox/"+n1.ID, nil, a, false)
	if res.Code != http.StatusOK {
		t.Fatalf("get notification = %d: %s", res.Code, res.Body.String())
	}
	var got Notification
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if got.Title != "Results published" || got.IsRead || got.DeliveryStatus != DeliveryQueued {
		t.Fatalf("get notification = %+v, want unread queued Results published", got)
	}

	// Unread counts before any read.
	counts, err := env.svc.UnreadCounts(context.Background(), env.authContext(t, a))
	if err != nil {
		t.Fatalf("unread counts: %v", err)
	}
	if counts.Total != 3 || counts.ByCategory[CategoryAssessment] != 2 || counts.ByCategory[CategorySystem] != 1 {
		t.Fatalf("unread counts = %+v, want total 3 assessment 2 system 1", counts)
	}

	// Mark one read.
	res = env.do(t, http.MethodPost, "/api/v1/notifications/inbox/"+n1.ID+"/read", nil, a, true)
	if res.Code != http.StatusOK {
		t.Fatalf("mark read = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if !got.IsRead || got.ReadAt == nil {
		t.Fatalf("marked notification = %+v, want read with read_at", got)
	}
	if got.DeliveryStatus != DeliveryQueued {
		t.Fatalf("mark read changed delivery_status to %q, want queued", got.DeliveryStatus)
	}
	res = env.do(t, http.MethodGet, "/api/v1/notifications/inbox?unread_only=true", nil, a, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 2 {
		t.Fatalf("unread-only after one read = %d items, want 2", len(list.Data))
	}

	// Mark all read.
	res = env.do(t, http.MethodPost, "/api/v1/notifications/inbox/mark-all-read", nil, a, true)
	if res.Code != http.StatusOK {
		t.Fatalf("mark all read = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 3 {
		t.Fatalf("mark all read returned %d items, want 3", len(list.Data))
	}
	for _, n := range list.Data {
		if !n.IsRead {
			t.Fatalf("mark all read left %s unread", n.ID)
		}
	}
	counts, err = env.svc.UnreadCounts(context.Background(), env.authContext(t, a))
	if err != nil || counts.Total != 0 {
		t.Fatalf("unread counts after mark-all-read = %+v, %v, want total 0", counts, err)
	}
	_ = n2

	// Cross-tenant: b sees an empty inbox and 404 on a's rows.
	res = env.do(t, http.MethodGet, "/api/v1/notifications/inbox", nil, b, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 0 {
		t.Fatalf("tenant-b inbox = %d items, want 0", len(list.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/notifications/inbox/"+n1.ID, nil, b, false)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "notifications.not_found" {
		t.Fatalf("cross-tenant get = %d %s, want 404 notifications.not_found", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/notifications/inbox/"+n1.ID+"/read", nil, b, true)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "notifications.not_found" {
		t.Fatalf("cross-tenant mark read = %d %s, want 404 notifications.not_found", res.Code, res.Body.String())
	}

	// Malformed id is a 400, not a 500.
	res = env.do(t, http.MethodGet, "/api/v1/notifications/inbox/not-a-uuid", nil, a, false)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "notifications.validation_failed" {
		t.Fatalf("malformed id = %d %s, want 400 notifications.validation_failed", res.Code, res.Body.String())
	}

	// Auth: no session is 401, no permission is 403.
	res = env.do(t, http.MethodGet, "/api/v1/notifications/inbox", nil, nil, false)
	if res.Code != http.StatusUnauthorized || decodeError(t, res) != "identity.unauthenticated" {
		t.Fatalf("inbox without session = %d %s, want 401 identity.unauthenticated", res.Code, res.Body.String())
	}
	noPerm := env.login(t, "noperm-a@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/notifications/inbox", nil, noPerm, false)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" {
		t.Fatalf("inbox without permission = %d %s, want 403 identity.forbidden", res.Code, res.Body.String())
	}
}

func TestDedupStoresOnce(t *testing.T) {
	env := newTestEnv(t)
	key := "results-2026-half-yearly"
	req := NotificationCreateRequest{
		UserID: env.userA, Category: CategoryAssessment,
		Title: "Results published", Body: "Half yearly results are out.",
		DedupKey: &key,
	}
	first, _, err := env.svc.CreateNotification(context.Background(), env.tenantA, req, "corr-1")
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	second, _, err := env.svc.CreateNotification(context.Background(), env.tenantA, req, "corr-2")
	if err != nil {
		t.Fatalf("second create with same dedup key: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("dedup second id = %s, want %s (stored once)", second.ID, first.ID)
	}
	var count int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM notifications WHERE tenant_id = $1 AND user_id = $2`,
		env.tenantA, env.userA).Scan(&count); err != nil || count != 1 {
		t.Fatalf("notification rows = %d, %v, want 1", count, err)
	}
	if got := env.outboxCount(t, env.tenantA, eventNotificationCreated); got != 1 {
		t.Fatalf("notification.created events = %d, want 1 (no duplicate event)", got)
	}
	// Same key, different category is a different dedup scope.
	req.Category = CategorySystem
	third, _, err := env.svc.CreateNotification(context.Background(), env.tenantA, req, "corr-3")
	if err != nil {
		t.Fatalf("create with same key other category: %v", err)
	}
	if third.ID == first.ID {
		t.Fatal("same dedup key in another category returned the same row, want a new row")
	}
}

func TestPreferencesDefaultsUpdateAndQuietHours(t *testing.T) {
	env := newTestEnv(t)
	a := env.login(t, "user-a@example.test")
	b := env.login(t, "user-b@example.test")

	// Defaults on first read.
	res := env.do(t, http.MethodGet, "/api/v1/notifications/preferences", nil, a, false)
	if res.Code != http.StatusOK {
		t.Fatalf("get preferences = %d: %s", res.Code, res.Body.String())
	}
	var prefs NotificationPreferences
	_ = json.Unmarshal(res.Body.Bytes(), &prefs)
	if !prefs.PushEnabled || !prefs.EmailEnabled || prefs.SMSEnabled || prefs.LockScreenPrivacy != PrivacyMinimal {
		t.Fatalf("default preferences = %+v, want push+email on, sms off, minimal", prefs)
	}
	if prefs.QuietHoursStart != nil || prefs.QuietHoursEnd != nil {
		t.Fatalf("default quiet hours = %v/%v, want nil", prefs.QuietHoursStart, prefs.QuietHoursEnd)
	}

	// Update: quiet hours + category opt-out + sms on.
	now := time.Now().UTC()
	start := now.Add(-1 * time.Hour).Format("15:04")
	end := now.Add(1 * time.Hour).Format("15:04")
	res = env.do(t, http.MethodPatch, "/api/v1/notifications/preferences",
		map[string]any{
			"sms_enabled": true, "lock_screen_privacy": "full",
			"quiet_hours_start": start, "quiet_hours_end": end,
			"quiet_hours_timezone": "UTC",
			"categories":           map[string]any{"assessment": false},
		}, a, true)
	if res.Code != http.StatusOK {
		t.Fatalf("update preferences = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &prefs)
	if !prefs.SMSEnabled || prefs.LockScreenPrivacy != PrivacyFull {
		t.Fatalf("updated preferences = %+v, want sms on, full privacy", prefs)
	}
	if prefs.QuietHoursStart == nil || *prefs.QuietHoursStart != start {
		t.Fatalf("quiet hours start = %v, want %s", prefs.QuietHoursStart, start)
	}
	if prefs.Categories[CategoryAssessment] {
		t.Fatalf("assessment category opt-out not stored: %+v", prefs.Categories)
	}

	// Per-user isolation: b sees their own defaults, not a's.
	res = env.do(t, http.MethodGet, "/api/v1/notifications/preferences", nil, b, false)
	_ = json.Unmarshal(res.Body.Bytes(), &prefs)
	if prefs.SMSEnabled || prefs.QuietHoursStart != nil {
		t.Fatalf("tenant-b preferences = %+v, want defaults (per-user isolation)", prefs)
	}

	// Validation: bad HH:MM, bad category, bad privacy, bad
	// timezone. (An unpaired start alone is only invalid when no
	// end is stored; that case is checked after the null-clear
	// below, once the stored end is gone.)
	for _, body := range []map[string]any{
		{"quiet_hours_start": "25:00", "quiet_hours_end": "07:00"},
		{"categories": map[string]any{"bogus": true}},
		{"lock_screen_privacy": "everything"},
		{"quiet_hours_timezone": "Not/AZone", "quiet_hours_start": "22:00", "quiet_hours_end": "07:00"},
	} {
		res = env.do(t, http.MethodPatch, "/api/v1/notifications/preferences", body, a, true)
		if res.Code != http.StatusBadRequest || decodeError(t, res) != "notifications.validation_failed" {
			t.Fatalf("PATCH %v = %d %s, want 400 notifications.validation_failed", body, res.Code, res.Body.String())
		}
	}

	// Explicit null turns quiet hours off.
	res = env.do(t, http.MethodPatch, "/api/v1/notifications/preferences",
		map[string]any{"quiet_hours_start": nil, "quiet_hours_end": nil}, a, true)
	if res.Code != http.StatusOK {
		t.Fatalf("clear quiet hours = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &prefs)
	if prefs.QuietHoursStart != nil || prefs.QuietHoursEnd != nil || prefs.QuietHoursTimezone != nil {
		t.Fatalf("quiet hours after null-clear = %v/%v/%v, want all nil",
			prefs.QuietHoursStart, prefs.QuietHoursEnd, prefs.QuietHoursTimezone)
	}
	// The other fields survived the null-clear.
	if !prefs.SMSEnabled {
		t.Fatal("null-clear dropped sms_enabled, want it preserved")
	}

	// Unpaired quiet hours: a start with no stored end is a 400.
	res = env.do(t, http.MethodPatch, "/api/v1/notifications/preferences",
		map[string]any{"quiet_hours_start": "22:00"}, a, true)
	if res.Code != http.StatusBadRequest || decodeError(t, res) != "notifications.validation_failed" {
		t.Fatalf("unpaired quiet_hours_start = %d %s, want 400 notifications.validation_failed", res.Code, res.Body.String())
	}

	// Auth: 401 without a session, 403 without the permission.
	res = env.do(t, http.MethodGet, "/api/v1/notifications/preferences", nil, nil, false)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("preferences without session = %d, want 401", res.Code)
	}
	noPerm := env.login(t, "noperm-a@example.test")
	res = env.do(t, http.MethodGet, "/api/v1/notifications/preferences", nil, noPerm, false)
	if res.Code != http.StatusForbidden {
		t.Fatalf("preferences without permission = %d, want 403", res.Code)
	}
}

func TestTemplatesCreateUpdateRenderAndIsolation(t *testing.T) {
	env := newTestEnv(t)
	a := env.login(t, "user-a@example.test")
	b := env.login(t, "user-b@example.test")
	authA := env.authContext(t, a)

	tmpl := env.mustTemplate(t, authA, "assessment.results.published", CategoryAssessment)
	if tmpl.Version != 1 {
		t.Fatalf("new template version = %d, want 1", tmpl.Version)
	}
	// Duplicate key in the same tenant is a 409.
	if _, err := env.svc.CreateTemplate(context.Background(), authA, TemplateCreateRequest{
		Key: "assessment.results.published", Name: "Again", Category: CategoryAssessment,
		Channels: []string{ChannelInApp}, DefaultTitleTemplate: "x", DefaultBodyTemplate: "y",
	}); err == nil || decodeErrorCode(err) != "notifications.template_exists" {
		t.Fatalf("duplicate template key error = %v, want 409 notifications.template_exists", err)
	}
	// Update bumps the version.
	updated, err := env.svc.UpdateTemplate(context.Background(), authA, tmpl.ID, TemplateUpdateRequest{
		Name: strptr("Results published (v2)"),
	})
	if err != nil {
		t.Fatalf("update template: %v", err)
	}
	if updated.Version != 2 || updated.Name != "Results published (v2)" {
		t.Fatalf("updated template = version %d name %q, want version 2", updated.Version, updated.Name)
	}
	// Same key in another tenant is fine (tenant-scoped keys).
	authB := env.authContext(t, b)
	other, err := env.svc.CreateTemplate(context.Background(), authB, TemplateCreateRequest{
		Key: "assessment.results.published", Name: "B template", Category: CategoryAssessment,
		Channels: []string{ChannelInApp}, DefaultTitleTemplate: "B {{name}}", DefaultBodyTemplate: "B body",
	})
	if err != nil {
		t.Fatalf("same template key in tenant B: %v", err)
	}
	_ = other

	// List/get over HTTP, tenant-scoped.
	res := env.do(t, http.MethodGet, "/api/v1/notifications/templates", nil, a, false)
	if res.Code != http.StatusOK {
		t.Fatalf("list templates = %d: %s", res.Code, res.Body.String())
	}
	var list NotificationTemplateListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 || list.Data[0].Key != "assessment.results.published" {
		t.Fatalf("tenant-a templates = %+v, want 1 with the created key", list.Data)
	}
	res = env.do(t, http.MethodGet, "/api/v1/notifications/templates?category=system", nil, a, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 0 {
		t.Fatalf("category=system templates = %d, want 0", len(list.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/notifications/templates", nil, b, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 || list.Data[0].Name != "B template" {
		t.Fatalf("tenant-b templates = %+v, want only the B template", list.Data)
	}
	res = env.do(t, http.MethodGet, "/api/v1/notifications/templates/"+tmpl.ID, nil, b, false)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "notifications.not_found" {
		t.Fatalf("cross-tenant template get = %d %s, want 404 notifications.not_found", res.Code, res.Body.String())
	}
	// The contract shape carries no version field.
	res = env.do(t, http.MethodGet, "/api/v1/notifications/templates/"+tmpl.ID, nil, a, false)
	if res.Code != http.StatusOK {
		t.Fatalf("get template = %d: %s", res.Code, res.Body.String())
	}
	if strings.Contains(res.Body.String(), `"version"`) {
		t.Fatalf("template response contains a version field, want contract-exact shape: %s", res.Body.String())
	}

	// Render through a notification: Hindi locale wins.
	n, _, err := env.svc.CreateNotification(context.Background(), env.tenantA,
		NotificationCreateRequest{
			UserID: env.userA, Category: CategoryAssessment, TemplateKey: "assessment.results.published",
			Locale: "hi", Variables: map[string]string{"name": "Riya", "subject": "Mathematics", "marks": "88"},
		}, "corr-render")
	if err != nil {
		t.Fatalf("create from template: %v", err)
	}
	if n.Title != "नमस्ते Riya" || n.Body != "Mathematics परिणाम 88 है।" {
		t.Fatalf("rendered notification = %q / %q, want Hindi render", n.Title, n.Body)
	}
	// Missing variable fails the create, no row stored.
	if _, _, err := env.svc.CreateNotification(context.Background(), env.tenantA,
		NotificationCreateRequest{
			UserID: env.userA, Category: CategoryAssessment, TemplateKey: "assessment.results.published",
			Locale: "en", Variables: map[string]string{"name": "Riya"},
		}, "corr-missing-var"); err == nil {
		t.Fatal("create from template with a missing variable: got nil error, want validation failure")
	}
	// Unknown template key is a 404.
	if _, _, err := env.svc.CreateNotification(context.Background(), env.tenantA,
		NotificationCreateRequest{
			UserID: env.userA, Category: CategoryAssessment, TemplateKey: "no.such.template",
		}, "corr-no-template"); err == nil || decodeErrorCode(err) != "notifications.not_found" {
		t.Fatalf("unknown template key error = %v, want 404 notifications.not_found", err)
	}
}

func strptr(s string) *string { return &s }

func decodeErrorCode(err error) string {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return err.Error()
}

func TestDeviceRegisterRotateListRevoke(t *testing.T) {
	env := newTestEnv(t)
	a := env.login(t, "user-a@example.test")
	a2 := env.login(t, "user-a2@example.test")
	b := env.login(t, "user-b@example.test")

	// Register.
	d := env.mustRegisterDevice(t, a, "install-1", "token-one", PlatformAndroid)
	if d.Platform != PlatformAndroid || d.IsRevoked || d.UserID != env.userA {
		t.Fatalf("registered device = %+v, want android active for user A", d)
	}
	if got := env.outboxCount(t, env.tenantA, eventDeviceRegistered); got != 1 {
		t.Fatalf("device.registered events = %d, want 1", got)
	}
	// The raw token is stored only as a hash, never in plaintext.
	var storedHash string
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT token_hash FROM devices WHERE id = $1`, d.ID).Scan(&storedHash); err != nil {
		t.Fatalf("load stored token hash: %v", err)
	}
	if storedHash == "token-one" || storedHash != sha256Hex("token-one") {
		t.Fatalf("stored token hash = %q, want SHA-256 hex of the token", storedHash)
	}

	// Rotate: same installation, new token -> same row, new hash,
	// no second registered event.
	d2 := env.mustRegisterDevice(t, a, "install-1", "token-two", PlatformAndroid)
	if d2.ID != d.ID {
		t.Fatalf("rotated device id = %s, want %s (same registration)", d2.ID, d.ID)
	}
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT token_hash FROM devices WHERE id = $1`, d.ID).Scan(&storedHash); err != nil || storedHash != sha256Hex("token-two") {
		t.Fatalf("rotated token hash = %q, %v, want hash of token-two", storedHash, err)
	}
	if got := env.outboxCount(t, env.tenantA, eventDeviceRegistered); got != 1 {
		t.Fatalf("device.registered events after rotation = %d, want 1 (no second event)", got)
	}

	// Same installation under a different user is a 409.
	res := env.do(t, http.MethodPost, "/api/v1/notifications/devices",
		map[string]any{"installation_id": "install-1", "platform": "ios", "device_token": "token-other"}, a2, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "notifications.device_exists" {
		t.Fatalf("same installation other user = %d %s, want 409 notifications.device_exists", res.Code, res.Body.String())
	}

	// Validation: bad platform, empty token.
	for _, body := range []map[string]any{
		{"installation_id": "install-2", "platform": "windows", "device_token": "tok"},
		{"installation_id": "install-2", "platform": "ios", "device_token": ""},
		{"installation_id": "", "platform": "ios", "device_token": "tok"},
	} {
		res = env.do(t, http.MethodPost, "/api/v1/notifications/devices", body, a, true)
		if res.Code != http.StatusBadRequest || decodeError(t, res) != "notifications.validation_failed" {
			t.Fatalf("POST %v = %d %s, want 400 notifications.validation_failed", body, res.Code, res.Body.String())
		}
	}

	// Second device, then list.
	d3 := env.mustRegisterDevice(t, a, "install-2", "token-three", PlatformIOS)
	res = env.do(t, http.MethodGet, "/api/v1/notifications/devices", nil, a, false)
	if res.Code != http.StatusOK {
		t.Fatalf("list devices = %d: %s", res.Code, res.Body.String())
	}
	var list DeviceRegistrationListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 2 || list.Pagination.TotalItems != 2 {
		t.Fatalf("device list = %d items, want 2", len(list.Data))
	}
	if strings.Contains(res.Body.String(), "token-one") || strings.Contains(res.Body.String(), "token-three") {
		t.Fatal("device list response contains a raw token")
	}
	// Cross-tenant list is empty.
	res = env.do(t, http.MethodGet, "/api/v1/notifications/devices", nil, b, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 0 {
		t.Fatalf("tenant-b device list = %d items, want 0", len(list.Data))
	}

	// Revoke: returns the revoked row, publishes the event.
	res = env.do(t, http.MethodPost, "/api/v1/notifications/devices/"+d3.ID+"/revoke", nil, a, true)
	if res.Code != http.StatusOK {
		t.Fatalf("revoke device = %d: %s", res.Code, res.Body.String())
	}
	var revoked DeviceRegistration
	_ = json.Unmarshal(res.Body.Bytes(), &revoked)
	if !revoked.IsRevoked || revoked.RevokedAt == nil {
		t.Fatalf("revoked device = %+v, want is_revoked with revoked_at", revoked)
	}
	if got := env.outboxCount(t, env.tenantA, eventDeviceRevoked); got != 1 {
		t.Fatalf("device.revoked events = %d, want 1", got)
	}
	// Revoking again is idempotent: no second event.
	res = env.do(t, http.MethodPost, "/api/v1/notifications/devices/"+d3.ID+"/revoke", nil, a, true)
	if res.Code != http.StatusOK {
		t.Fatalf("re-revoke device = %d: %s", res.Code, res.Body.String())
	}
	if got := env.outboxCount(t, env.tenantA, eventDeviceRevoked); got != 1 {
		t.Fatalf("device.revoked events after re-revoke = %d, want 1", got)
	}
	// Cross-tenant and cross-user revoke are 404.
	res = env.do(t, http.MethodPost, "/api/v1/notifications/devices/"+d.ID+"/revoke", nil, b, true)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "notifications.not_found" {
		t.Fatalf("cross-tenant revoke = %d %s, want 404 notifications.not_found", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/notifications/devices/"+d.ID+"/revoke", nil, a2, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-user revoke = %d, want 404", res.Code)
	}
	// Auth: 401 without a session, 403 without the permission.
	res = env.do(t, http.MethodPost, "/api/v1/notifications/devices/"+d.ID+"/revoke", nil, nil, false)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("revoke without session = %d, want 401", res.Code)
	}
}

// TestDeviceStatusForIdentityRegistry covers the production
// identity.DeviceRegistry implementation on the notifications
// service: identity refresh asks it whether a session's device
// is revoked, so the read path must report the owner, the tenant,
// and the revoked flag, and must report a missing device as
// identity.ErrDeviceNotFound (identity treats a stale link as
// not revoked).
func TestDeviceStatusForIdentityRegistry(t *testing.T) {
	env := newTestEnv(t)
	a := env.login(t, "user-a@example.test")
	ctx := context.Background()

	d := env.mustRegisterDevice(t, a, "install-status", "token-status", PlatformAndroid)
	st, err := env.svc.DeviceStatus(ctx, d.ID)
	if err != nil {
		t.Fatalf("DeviceStatus(active) = %v, want no error", err)
	}
	if st.UserID != env.userA || st.TenantID != env.tenantA || st.IsRevoked {
		t.Fatalf("DeviceStatus(active) = %+v, want user %s tenant %s not revoked", st, env.userA, env.tenantA)
	}

	auth := env.authContext(t, a)
	if _, err := env.svc.RevokeDevice(ctx, auth, d.ID, "test-correlation"); err != nil {
		t.Fatalf("RevokeDevice = %v, want no error", err)
	}
	st, err = env.svc.DeviceStatus(ctx, d.ID)
	if err != nil {
		t.Fatalf("DeviceStatus(revoked) = %v, want no error", err)
	}
	if !st.IsRevoked || st.UserID != env.userA {
		t.Fatalf("DeviceStatus(revoked) = %+v, want revoked for user %s", st, env.userA)
	}

	if _, err := env.svc.DeviceStatus(ctx, uuidString()); !errors.Is(err, identity.ErrDeviceNotFound) {
		t.Fatalf("DeviceStatus(missing) = %v, want identity.ErrDeviceNotFound", err)
	}
}

func TestRevokedDeviceReceivesNoPush(t *testing.T) {
	env := newTestEnv(t)
	a := env.login(t, "user-a@example.test")

	live := env.mustRegisterDevice(t, a, "install-live", "token-live", PlatformAndroid)
	dead := env.mustRegisterDevice(t, a, "install-dead", "token-dead", PlatformIOS)
	// Revoke one of the two devices.
	res := env.do(t, http.MethodPost, "/api/v1/notifications/devices/"+dead.ID+"/revoke", nil, a, true)
	if res.Code != http.StatusOK {
		t.Fatalf("revoke device = %d: %s", res.Code, res.Body.String())
	}
	n, report, err := env.svc.CreateNotification(context.Background(), env.tenantA,
		NotificationCreateRequest{UserID: env.userA, Category: CategorySystem, Title: "Hello", Body: "World"},
		"corr-revoked")
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}
	if report.PushAttempted != 1 || report.PushDelivered != 1 {
		t.Fatalf("delivery report = %+v, want 1 attempted 1 delivered (revoked device skipped)", report)
	}
	sends := env.fake.Sends()
	if len(sends) != 1 || sends[0].Device.DeviceID != live.ID {
		t.Fatalf("fake sends = %+v, want exactly one send to the live device", sends)
	}
	if n.DeliveryStatus != DeliveryDelivered {
		t.Fatalf("notification delivery_status = %q, want delivered", n.DeliveryStatus)
	}
	if got := env.outboxCount(t, env.tenantA, eventNotificationDelivered); got != 1 {
		t.Fatalf("notification.delivered events = %d, want 1", got)
	}
	// No delivery row exists for the revoked device.
	var rows int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM push_deliveries WHERE notification_id = $1 AND device_id = $2`,
		n.ID, dead.ID).Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("delivery rows for revoked device = %d, %v, want 0", rows, err)
	}
}

func TestDeliveryRetriesThenDeadLetter(t *testing.T) {
	env := newTestEnv(t)
	a := env.login(t, "user-a@example.test")
	d := env.mustRegisterDevice(t, a, "install-flaky", "token-flaky", PlatformAndroid)
	// The next two sends fail transiently; the third also fails
	// because the fake only delivers after the armed budget.
	env.fake.FailTransient(d.ID, MaxDeliveryAttempts)

	n, report, err := env.svc.CreateNotification(context.Background(), env.tenantA,
		NotificationCreateRequest{UserID: env.userA, Category: CategorySystem, Title: "Flaky", Body: "retry me"},
		"corr-flaky")
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}
	if report.PushAttempted != 1 || report.PushFailed != 1 {
		t.Fatalf("first attempt report = %+v, want 1 attempted 1 failed", report)
	}
	if n.DeliveryStatus != DeliveryQueued {
		t.Fatalf("after first failure delivery_status = %q, want queued (retries remain)", n.DeliveryStatus)
	}
	// Retry until the budget is exhausted.
	for i := 0; i < MaxDeliveryAttempts; i++ {
		attempted, err := env.svc.RetryDeliveries(context.Background(), env.tenantA, "corr-retry")
		if err != nil {
			t.Fatalf("retry %d: %v", i, err)
		}
		if i < MaxDeliveryAttempts-1 && attempted != 1 {
			t.Fatalf("retry %d attempted = %d, want 1", i, attempted)
		}
	}
	// The notification is now a dead letter.
	got, err := env.svc.GetNotification(context.Background(), env.authContext(t, a), n.ID)
	if err != nil {
		t.Fatalf("get notification: %v", err)
	}
	if got.DeliveryStatus != DeliveryFailed {
		t.Fatalf("after exhausted retries delivery_status = %q, want failed", got.DeliveryStatus)
	}
	if c := env.outboxCount(t, env.tenantA, eventDeliveryFailed); c != 1 {
		t.Fatalf("delivery.failed events = %d, want 1", c)
	}
	dead, err := env.svc.ListDeadLetters(context.Background(), env.authContext(t, a), 1, 20)
	if err != nil {
		t.Fatalf("list dead letters: %v", err)
	}
	if len(dead.Data) != 1 || dead.Data[0].ID != n.ID {
		t.Fatalf("dead letters = %+v, want the failed notification", dead.Data)
	}
	// A further retry attempts nothing: the budget is spent.
	attempted, err := env.svc.RetryDeliveries(context.Background(), env.tenantA, "corr-retry-done")
	if err != nil || attempted != 0 {
		t.Fatalf("retry after exhaustion = %d, %v, want 0, nil", attempted, err)
	}
	// The dead-letter listing is per-user: another user's list is empty.
	a2 := env.login(t, "user-a2@example.test")
	dead2, err := env.svc.ListDeadLetters(context.Background(), env.authContext(t, a2), 1, 20)
	if err != nil || len(dead2.Data) != 0 {
		t.Fatalf("other user's dead letters = %+v, %v, want empty", dead2.Data, err)
	}
}

func TestDeliveryRecoversOnRetry(t *testing.T) {
	env := newTestEnv(t)
	a := env.login(t, "user-a@example.test")
	d := env.mustRegisterDevice(t, a, "install-recover", "token-recover", PlatformAndroid)
	env.fake.FailTransient(d.ID, 1) // first send fails once

	n, _, err := env.svc.CreateNotification(context.Background(), env.tenantA,
		NotificationCreateRequest{UserID: env.userA, Category: CategorySystem, Title: "Recover", Body: "once"},
		"corr-recover")
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}
	if n.DeliveryStatus != DeliveryQueued {
		t.Fatalf("after transient failure delivery_status = %q, want queued", n.DeliveryStatus)
	}
	attempted, err := env.svc.RetryDeliveries(context.Background(), env.tenantA, "corr-recover-retry")
	if err != nil || attempted != 1 {
		t.Fatalf("retry = %d, %v, want 1, nil", attempted, err)
	}
	got, err := env.svc.GetNotification(context.Background(), env.authContext(t, a), n.ID)
	if err != nil {
		t.Fatalf("get notification: %v", err)
	}
	if got.DeliveryStatus != DeliveryDelivered {
		t.Fatalf("after recovery delivery_status = %q, want delivered", got.DeliveryStatus)
	}
	if c := env.outboxCount(t, env.tenantA, eventDeliveryFailed); c != 0 {
		t.Fatalf("delivery.failed events = %d, want 0 (recovered)", c)
	}
}

func TestInvalidTokenRevokesDeviceAndDeadLetters(t *testing.T) {
	env := newTestEnv(t)
	a := env.login(t, "user-a@example.test")
	d := env.mustRegisterDevice(t, a, "install-bad-token", "token-bad", PlatformAndroid)
	env.fake.MarkInvalid(d.ID)

	n, report, err := env.svc.CreateNotification(context.Background(), env.tenantA,
		NotificationCreateRequest{UserID: env.userA, Category: CategorySystem, Title: "Bad token", Body: "gone"},
		"corr-invalid")
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}
	if report.PushFailed != 1 {
		t.Fatalf("invalid-token report = %+v, want 1 failed", report)
	}
	// The device is revoked by cleanup, never retried.
	dev, err := env.svc.deviceByID(context.Background(), env.tenantA, d.ID)
	if err != nil {
		t.Fatalf("load device: %v", err)
	}
	if !dev.IsRevoked {
		t.Fatal("device with an invalid token is not revoked")
	}
	if c := env.outboxCount(t, env.tenantA, eventDeviceInvalidated); c != 1 {
		t.Fatalf("device.invalidated events = %d, want 1", c)
	}
	// Invalid-token failure is terminal: the notification is a
	// dead letter immediately, with no retry budget spent waiting.
	got, err := env.svc.GetNotification(context.Background(), env.authContext(t, a), n.ID)
	if err != nil {
		t.Fatalf("get notification: %v", err)
	}
	if got.DeliveryStatus != DeliveryFailed {
		t.Fatalf("invalid-token delivery_status = %q, want failed", got.DeliveryStatus)
	}
	if c := env.outboxCount(t, env.tenantA, eventDeliveryFailed); c != 1 {
		t.Fatalf("delivery.failed events = %d, want 1", c)
	}
	attempted, err := env.svc.RetryDeliveries(context.Background(), env.tenantA, "corr-invalid-retry")
	if err != nil || attempted != 0 {
		t.Fatalf("retry after invalidation = %d, %v, want 0, nil (never retried)", attempted, err)
	}
}

func TestQuietHoursDefersPushThenDelivers(t *testing.T) {
	env := newTestEnv(t)
	a := env.login(t, "user-a@example.test")
	d := env.mustRegisterDevice(t, a, "install-quiet", "token-quiet", PlatformAndroid)

	// Quiet hours covering right now (UTC).
	now := time.Now().UTC()
	start := now.Add(-1 * time.Hour).Format("15:04")
	end := now.Add(1 * time.Hour).Format("15:04")
	res := env.do(t, http.MethodPatch, "/api/v1/notifications/preferences",
		map[string]any{"quiet_hours_start": start, "quiet_hours_end": end, "quiet_hours_timezone": "UTC"}, a, true)
	if res.Code != http.StatusOK {
		t.Fatalf("set quiet hours = %d: %s", res.Code, res.Body.String())
	}
	n, report, err := env.svc.CreateNotification(context.Background(), env.tenantA,
		NotificationCreateRequest{UserID: env.userA, Category: CategorySystem, Title: "Quiet", Body: "shh"},
		"corr-quiet")
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}
	if !report.DeferredQuietHours || report.PushAttempted != 0 {
		t.Fatalf("quiet-hours report = %+v, want deferred, 0 attempted", report)
	}
	if len(env.fake.Sends()) != 0 {
		t.Fatalf("fake sends during quiet hours = %d, want 0", len(env.fake.Sends()))
	}
	if n.DeliveryStatus != DeliveryQueued {
		t.Fatalf("quiet-hours delivery_status = %q, want queued", n.DeliveryStatus)
	}
	// The delivery row is queued, not suppressed: a retry during
	// quiet hours still defers.
	attempted, err := env.svc.RetryDeliveries(context.Background(), env.tenantA, "corr-quiet-retry")
	if err != nil || attempted != 0 {
		t.Fatalf("retry during quiet hours = %d, %v, want 0, nil", attempted, err)
	}
	// Clear quiet hours: the queued delivery goes out on retry.
	res = env.do(t, http.MethodPatch, "/api/v1/notifications/preferences",
		map[string]any{"quiet_hours_start": nil, "quiet_hours_end": nil}, a, true)
	if res.Code != http.StatusOK {
		t.Fatalf("clear quiet hours = %d: %s", res.Code, res.Body.String())
	}
	attempted, err = env.svc.RetryDeliveries(context.Background(), env.tenantA, "corr-quiet-after")
	if err != nil || attempted != 1 {
		t.Fatalf("retry after quiet hours = %d, %v, want 1, nil", attempted, err)
	}
	sends := env.fake.Sends()
	if len(sends) != 1 || sends[0].Device.DeviceID != d.ID {
		t.Fatalf("fake sends after quiet hours = %+v, want 1 to the device", sends)
	}
	got, err := env.svc.GetNotification(context.Background(), env.authContext(t, a), n.ID)
	if err != nil {
		t.Fatalf("get notification: %v", err)
	}
	if got.DeliveryStatus != DeliveryDelivered {
		t.Fatalf("after quiet hours delivery_status = %q, want delivered", got.DeliveryStatus)
	}
}

func TestCategoryOptOutSuppressesPushOnly(t *testing.T) {
	env := newTestEnv(t)
	a := env.login(t, "user-a@example.test")
	_ = env.mustRegisterDevice(t, a, "install-optout", "token-optout", PlatformAndroid)
	res := env.do(t, http.MethodPatch, "/api/v1/notifications/preferences",
		map[string]any{"categories": map[string]any{"assessment": false}}, a, true)
	if res.Code != http.StatusOK {
		t.Fatalf("opt out of assessment = %d: %s", res.Code, res.Body.String())
	}
	n, report, err := env.svc.CreateNotification(context.Background(), env.tenantA,
		NotificationCreateRequest{UserID: env.userA, Category: CategoryAssessment, Title: "Opted out", Body: "no push"},
		"corr-optout")
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}
	if !report.CategorySuppressed || report.PushAttempted != 0 {
		t.Fatalf("opt-out report = %+v, want suppressed, 0 attempted", report)
	}
	if len(env.fake.Sends()) != 0 {
		t.Fatalf("fake sends for opted-out category = %d, want 0", len(env.fake.Sends()))
	}
	// The inbox row is still there: opt-out suppresses push, not
	// the record.
	got, err := env.svc.GetNotification(context.Background(), env.authContext(t, a), n.ID)
	if err != nil {
		t.Fatalf("get opted-out notification: %v", err)
	}
	if got.Title != "Opted out" {
		t.Fatalf("opted-out notification missing from inbox: %+v", got)
	}
	// Another category still delivers.
	_, report, err = env.svc.CreateNotification(context.Background(), env.tenantA,
		NotificationCreateRequest{UserID: env.userA, Category: CategorySystem, Title: "Still on", Body: "push"},
		"corr-optout-2")
	if err != nil {
		t.Fatalf("create system notification: %v", err)
	}
	if report.PushDelivered != 1 {
		t.Fatalf("system notification report = %+v, want 1 delivered", report)
	}
}

func TestCreateNotificationValidationAndMembership(t *testing.T) {
	env := newTestEnv(t)
	// Non-member recipient is a 404, not a leak.
	if _, _, err := env.svc.CreateNotification(context.Background(), env.tenantA,
		NotificationCreateRequest{UserID: env.userB, Category: CategorySystem, Title: "Hi", Body: "x"},
		"corr-nonmember"); err == nil || decodeErrorCode(err) != "notifications.not_found" {
		t.Fatalf("non-member recipient error = %v, want 404 notifications.not_found", err)
	}
	// Bad category, overlong title, bad user id.
	for _, req := range []NotificationCreateRequest{
		{UserID: env.userA, Category: "bogus", Title: "Hi", Body: "x"},
		{UserID: env.userA, Category: CategorySystem, Title: strings.Repeat("x", 201), Body: "x"},
		{UserID: "not-a-uuid", Category: CategorySystem, Title: "Hi", Body: "x"},
		{UserID: env.userA, Category: CategorySystem, Title: "Hi", Body: strings.Repeat("x", 1001)},
	} {
		if _, _, err := env.svc.CreateNotification(context.Background(), env.tenantA, req, "corr-bad"); err == nil {
			t.Fatalf("create %+v: got nil error, want validation failure", req)
		}
	}
}
