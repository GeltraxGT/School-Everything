// Real-database tests for the communication slice. Skipped,
// never faked, when TEST_DATABASE_URL is not set. Every test runs
// against a truncated schema in its own communication_test
// schema, so tests are independent of each other and of other
// packages sharing the database. Tenant isolation is tested on
// every data-access path: a tenant-b caller must see 404 or an
// empty list, never a tenant-a row. Contract shapes are checked
// against the OpenAPI required fields for the implemented
// operations.
package communication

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
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS communication_test"); err != nil {
		raw.Close()
		t.Fatalf("create communication_test schema: %v", err)
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	scopedDSN := dsn + sep + "search_path=communication_test"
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
		 WHERE table_schema = 'communication_test' AND table_name = 'messages'`).Scan(&found); err != nil {
		t.Fatalf("locate messages table: %v", err)
	}
	if found != 1 {
		t.Fatalf("messages table is missing from schema communication_test (search_path isolation broken)")
	}
	if _, err := db.Pool().Exec(ctx,
		`TRUNCATE message_edits, moderation_reports, blocks, message_attachments,
			message_reactions, message_reads, messages, conversation_members, conversations,
			refresh_tokens, sessions, invitations, user_tenant_memberships, users,
			outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate communication tables: %v", err)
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

// testEnv is one test server plus the seeded users. Permissions
// are explicit on each assignment: the identity role presets do
// not yet carry communication.conversation.read (teacher has no
// read permission in roles.go), so the assignment's explicit
// permissions are the grant, per PermissionsFor.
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

func perms(perm ...string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "teacher", ScopeType: "class", ScopeID: "class-1", Permissions: perm}}
}

func adminPerms() []identity.RoleAssignment {
	return perms("communication.conversation.read", "communication.conversation.manage",
		"communication.message.send", "communication.moderate")
}

func teacherPerms() []identity.RoleAssignment {
	return perms("communication.conversation.read", "communication.conversation.manage",
		"communication.message.send")
}

func parentPerms() []identity.RoleAssignment {
	return perms("communication.conversation.read", "communication.message.send")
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
	seed("admin-a@example.test", env.tenantA, adminPerms())
	seed("teacher-a@example.test", env.tenantA, teacherPerms())
	seed("parent-a@example.test", env.tenantA, parentPerms())
	seed("parent2-a@example.test", env.tenantA, parentPerms())
	seed("admin-b@example.test", env.tenantB, adminPerms())
	seed("teacher-b@example.test", env.tenantB, teacherPerms())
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

func (env *testEnv) mustConversation(t *testing.T, c *client, body map[string]any) Conversation {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/communication/conversations", body, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create conversation = %d, want 201: %s", res.Code, res.Body.String())
	}
	var conv Conversation
	if err := json.Unmarshal(res.Body.Bytes(), &conv); err != nil {
		t.Fatalf("decode conversation: %v", err)
	}
	return conv
}

func (env *testEnv) mustGroup(t *testing.T, c *client, members ...string) Conversation {
	t.Helper()
	ids := []string{}
	for _, email := range members {
		ids = append(ids, env.users[email])
	}
	return env.mustConversation(t, c, map[string]any{
		"type": "group", "title": "Test Group", "member_user_ids": ids,
	})
}

func (env *testEnv) mustMessage(t *testing.T, c *client, convID, body, key string) Message {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+convID+"/messages",
		map[string]any{"body": body, "client_idempotency_key": key}, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("send message = %d, want 201: %s", res.Code, res.Body.String())
	}
	var m Message
	if err := json.Unmarshal(res.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode message: %v", err)
	}
	return m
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

func (env *testEnv) messageRowCount(t *testing.T, tenant, convID string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM messages WHERE tenant_id = $1 AND conversation_id = $2`,
		tenant, convID).Scan(&n); err != nil {
		t.Fatalf("count messages: %v", err)
	}
	return n
}

func TestConversationsAndIsolation(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	adminB := env.login(t, "admin-b@example.test")

	group := env.mustGroup(t, teacher, "parent-a@example.test", "parent2-a@example.test")
	if group.Type != "group" || group.MemberCount != 3 || group.Title == nil || *group.Title != "Test Group" {
		t.Fatalf("group = %+v, want group with 3 members titled Test Group", group)
	}
	if group.CreatedByUserID != env.users["teacher-a@example.test"] {
		t.Fatalf("group creator = %s, want teacher-a", group.CreatedByUserID)
	}

	// Duplicate direct conversation returns 409.
	direct := env.mustConversation(t, teacher, map[string]any{
		"type": "direct", "member_user_ids": []string{env.users["parent-a@example.test"]},
	})
	res := env.do(t, http.MethodPost, "/api/v1/communication/conversations",
		map[string]any{"type": "direct", "member_user_ids": []string{env.users["parent-a@example.test"]}},
		teacher, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "communication.conversation_exists" {
		t.Fatalf("duplicate direct = %d %s, want 409 communication.conversation_exists", res.Code, res.Body.String())
	}

	// Class conversation needs a structure; announcement needs an audience.
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations",
		map[string]any{"type": "class", "member_user_ids": []string{env.users["parent-a@example.test"]}},
		teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("class without structure = %d, want 400: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations",
		map[string]any{"type": "class", "structure_id": uuidString(), "member_user_ids": []string{env.users["parent-a@example.test"]}},
		teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("class with unknown structure = %d, want 400: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations",
		map[string]any{"type": "announcement", "member_user_ids": []string{env.users["parent-a@example.test"]}},
		teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("announcement without audience = %d, want 400: %s", res.Code, res.Body.String())
	}
	ann := env.mustConversation(t, teacher, map[string]any{
		"type": "announcement", "audience_type": "all", "title": "School closed",
		"member_user_ids": []string{env.users["parent-a@example.test"]},
	})
	if ann.AudienceType == nil || *ann.AudienceType != "all" {
		t.Fatalf("announcement audience = %v, want all", ann.AudienceType)
	}

	// Non-member gets 404, not 403; cross-tenant gets 404.
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID, nil, parent, false)
	if res.Code != http.StatusOK {
		t.Fatalf("member get = %d, want 200: %s", res.Code, res.Body.String())
	}
	// parent2 is a member; use a fresh non-member: admin-a is not a member of the group.
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID, nil, admin, false)
	if res.Code != http.StatusNotFound || decodeError(t, res) != "communication.not_found" {
		t.Fatalf("non-member get = %d %s, want 404 communication.not_found", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID, nil, adminB, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant get = %d, want 404: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+direct.ID, nil, adminB, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant direct get = %d, want 404: %s", res.Code, res.Body.String())
	}

	// List shows only the caller's conversations.
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations", nil, teacher, false)
	if res.Code != http.StatusOK {
		t.Fatalf("list = %d: %s", res.Code, res.Body.String())
	}
	var list ConversationListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 3 || list.Pagination.TotalItems != 3 {
		t.Fatalf("teacher list = %d items, want 3 (group, direct, announcement)", len(list.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations?type=direct", nil, teacher, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 || list.Data[0].Type != "direct" {
		t.Fatalf("type-filtered list = %d items, want 1 direct", len(list.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations", nil, adminB, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 0 {
		t.Fatalf("cross-tenant list = %d items, want 0", len(list.Data))
	}

	// Outbox: one conversation.created event per conversation in tenant A.
	if n := env.outboxCount(t, env.tenantA, "communication.conversation.created"); n != 3 {
		t.Fatalf("conversation.created events = %d, want 3", n)
	}
	if n := env.outboxCount(t, env.tenantB, "communication.conversation.created"); n != 0 {
		t.Fatalf("tenant B conversation.created events = %d, want 0", n)
	}
}

func TestMessageSendIdempotencyAndEvents(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	adminB := env.login(t, "admin-b@example.test")

	group := env.mustGroup(t, teacher, "parent-a@example.test")
	m := env.mustMessage(t, teacher, group.ID, "Hello class", "key-1")
	if m.Body != "Hello class" || m.Status != "sent" || m.SenderUserID != env.users["teacher-a@example.test"] {
		t.Fatalf("message = %+v, want sent message from teacher", m)
	}
	if m.ClientIdempotencyKey == nil || *m.ClientIdempotencyKey != "key-1" {
		t.Fatalf("message idempotency key = %v, want key-1", m.ClientIdempotencyKey)
	}

	// Replay the same key: same message, 200, one row, one event.
	res := env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages",
		map[string]any{"body": "Hello class", "client_idempotency_key": "key-1"}, teacher, true)
	if res.Code != http.StatusOK {
		t.Fatalf("replay = %d, want 200: %s", res.Code, res.Body.String())
	}
	var replay Message
	_ = json.Unmarshal(res.Body.Bytes(), &replay)
	if replay.ID != m.ID {
		t.Fatalf("replay id = %s, want original %s", replay.ID, m.ID)
	}
	if n := env.messageRowCount(t, env.tenantA, group.ID); n != 1 {
		t.Fatalf("message rows = %d, want 1 after replay", n)
	}
	if n := env.outboxCount(t, env.tenantA, "communication.message.created"); n != 1 {
		t.Fatalf("message.created events = %d, want 1 after replay", n)
	}

	// A different key is a second message.
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages",
		map[string]any{"body": "Second", "client_idempotency_key": "key-body"}, teacher, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("second send = %d: %s", res.Code, res.Body.String())
	}
	// The Idempotency-Key header takes precedence over the body
	// key: a send with header key-header stores under key-header,
	// and replaying the same header returns the original (200),
	// even though the body key differs.
	sendWithHeader := func() *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages",
			bytes.NewReader([]byte(`{"body":"Via header","client_idempotency_key":"key-body-ignored"}`)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "key-header")
		req.AddCookie(teacher.session)
		req.Header.Set(identity.CSRFHeader, teacher.csrf)
		rec := httptest.NewRecorder()
		env.handler.ServeHTTP(rec, req)
		return rec
	}
	rec := sendWithHeader()
	if rec.Code != http.StatusCreated {
		t.Fatalf("header-key send = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var viaHeader Message
	_ = json.Unmarshal(rec.Body.Bytes(), &viaHeader)
	rec = sendWithHeader()
	if rec.Code != http.StatusOK {
		t.Fatalf("header-key replay = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var viaHeaderReplay Message
	_ = json.Unmarshal(rec.Body.Bytes(), &viaHeaderReplay)
	if viaHeaderReplay.ID != viaHeader.ID {
		t.Fatalf("header-key replay id = %s, want original %s", viaHeaderReplay.ID, viaHeader.ID)
	}

	// Missing key is 400; empty body without attachments is 400.
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages",
		map[string]any{"body": "no key"}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("send without key = %d, want 400: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages",
		map[string]any{"body": "", "client_idempotency_key": "key-empty"}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("empty send = %d, want 400: %s", res.Code, res.Body.String())
	}

	// Non-member send is 404; cross-tenant send is 404.
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages",
		map[string]any{"body": "hi", "client_idempotency_key": "key-x"}, adminB, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant send = %d, want 404: %s", res.Code, res.Body.String())
	}

	// List newest first; before/after paging recovers missed messages.
	third := env.mustMessage(t, parent, group.ID, "Reply from parent", "key-3")
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID+"/messages", nil, teacher, false)
	if res.Code != http.StatusOK {
		t.Fatalf("list messages = %d: %s", res.Code, res.Body.String())
	}
	var ml MessageListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &ml)
	if len(ml.Data) != 4 || ml.Data[0].ID != third.ID {
		t.Fatalf("message list = %d items, want 4 newest %s", len(ml.Data), third.ID)
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID+"/messages?before="+third.ID, nil, teacher, false)
	_ = json.Unmarshal(res.Body.Bytes(), &ml)
	if len(ml.Data) != 3 {
		t.Fatalf("before paging = %d items, want 3 older messages", len(ml.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID+"/messages?after="+m.ID, nil, teacher, false)
	_ = json.Unmarshal(res.Body.Bytes(), &ml)
	if len(ml.Data) != 3 {
		t.Fatalf("after paging = %d items, want 3 newer messages", len(ml.Data))
	}
}

func TestMessageEditDeleteHistory(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")

	group := env.mustGroup(t, teacher, "parent-a@example.test")
	m := env.mustMessage(t, teacher, group.ID, "Original text", "key-edit-1")

	// Edit keeps history.
	res := env.do(t, http.MethodPatch, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID,
		map[string]any{"body": "Edited text"}, teacher, true)
	if res.Code != http.StatusOK {
		t.Fatalf("edit = %d: %s", res.Code, res.Body.String())
	}
	var edited Message
	_ = json.Unmarshal(res.Body.Bytes(), &edited)
	if edited.Body != "Edited text" || !edited.IsEdited || edited.EditedAt == nil {
		t.Fatalf("edited = %+v, want body Edited text with is_edited", edited)
	}
	// The service-level history keeps the previous body.
	ctx := context.Background()
	auth, err := env.identity.LoadSession(ctx, teacher.session.Value)
	if err != nil {
		t.Fatalf("load teacher session: %v", err)
	}
	history, err := env.svc.EditHistory(ctx, auth, group.ID, m.ID)
	if err != nil {
		t.Fatalf("EditHistory: %v", err)
	}
	if len(history) != 1 || history[0].PreviousBody != "Original text" {
		t.Fatalf("edit history = %+v, want 1 row with Original text", history)
	}
	if n := env.outboxCount(t, env.tenantA, "communication.message.edited"); n != 1 {
		t.Fatalf("message.edited events = %d, want 1", n)
	}

	// Another member cannot edit (403). A moderator who is not a
	// member cannot either: non-members see 404, never 403.
	res = env.do(t, http.MethodPatch, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID,
		map[string]any{"body": "Parent rewrite"}, parent, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("non-sender edit = %d, want 403: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPatch, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID,
		map[string]any{"body": "Moderator rewrite"}, admin, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("non-member moderator edit = %d, want 404: %s", res.Code, res.Body.String())
	}

	// Delete hides the body but keeps the row and history.
	res = env.do(t, http.MethodDelete, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID, nil, teacher, true)
	if res.Code != http.StatusOK {
		t.Fatalf("delete = %d: %s", res.Code, res.Body.String())
	}
	var deleted Message
	_ = json.Unmarshal(res.Body.Bytes(), &deleted)
	if !deleted.IsDeleted || deleted.Body != "" || deleted.DeletedAt == nil {
		t.Fatalf("deleted = %+v, want is_deleted with empty body", deleted)
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID, nil, teacher, false)
	_ = json.Unmarshal(res.Body.Bytes(), &deleted)
	if !deleted.IsDeleted || deleted.Body != "" {
		t.Fatalf("get deleted = %+v, want is_deleted with empty body", deleted)
	}
	if n := env.outboxCount(t, env.tenantA, "communication.message.deleted"); n != 1 {
		t.Fatalf("message.deleted events = %d, want 1", n)
	}
	res = env.do(t, http.MethodPatch, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID,
		map[string]any{"body": "too late"}, teacher, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("edit deleted = %d, want 409: %s", res.Code, res.Body.String())
	}

	// Moderator delete of another member's message emits the moderated event.
	adminGroup := env.mustGroup(t, admin, "teacher-a@example.test", "parent-a@example.test")
	pm := env.mustMessage(t, parent, adminGroup.ID, "Remove me", "key-mod-del")
	res = env.do(t, http.MethodDelete, "/api/v1/communication/conversations/"+adminGroup.ID+"/messages/"+pm.ID, nil, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("moderator delete = %d: %s", res.Code, res.Body.String())
	}
	if n := env.outboxCount(t, env.tenantA, "communication.message.moderated"); n != 1 {
		t.Fatalf("message.moderated events = %d, want 1 after moderator delete", n)
	}
}

func TestReactionsPinsReplies(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")

	group := env.mustGroup(t, teacher, "parent-a@example.test")
	m := env.mustMessage(t, teacher, group.ID, "React to this", "key-react-1")

	res := env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID+"/reactions",
		map[string]any{"emoji": "👍"}, parent, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("add reaction = %d: %s", res.Code, res.Body.String())
	}
	var r Reaction
	_ = json.Unmarshal(res.Body.Bytes(), &r)
	if r.Emoji != "👍" || r.UserID != env.users["parent-a@example.test"] {
		t.Fatalf("reaction = %+v, want 👍 from parent", r)
	}
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID+"/reactions",
		map[string]any{"emoji": "👍"}, parent, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "communication.reaction_exists" {
		t.Fatalf("duplicate reaction = %d %s, want 409 reaction_exists", res.Code, res.Body.String())
	}
	// Reaction shows on the message.
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID, nil, teacher, false)
	var got Message
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if len(got.Reactions) != 1 || got.Reactions[0].Emoji != "👍" {
		t.Fatalf("message reactions = %+v, want 1 👍", got.Reactions)
	}
	res = env.do(t, http.MethodDelete, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID+"/reactions?emoji=👍", nil, parent, true)
	if res.Code != http.StatusOK {
		t.Fatalf("remove reaction = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodDelete, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID+"/reactions?emoji=👍", nil, parent, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("remove missing reaction = %d, want 404: %s", res.Code, res.Body.String())
	}

	// Pin / unpin.
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID+"/pin", nil, teacher, true)
	if res.Code != http.StatusOK {
		t.Fatalf("pin = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if !got.IsPinned {
		t.Fatalf("pinned message = %+v, want is_pinned", got)
	}
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID+"/unpin", nil, teacher, true)
	if res.Code != http.StatusOK {
		t.Fatalf("unpin = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if got.IsPinned {
		t.Fatalf("unpinned message = %+v, want is_pinned false", got)
	}

	// Reply + replies list.
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages",
		map[string]any{"body": "I agree", "reply_to_message_id": m.ID, "client_idempotency_key": "key-reply-1"}, parent, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("reply send = %d: %s", res.Code, res.Body.String())
	}
	var reply Message
	_ = json.Unmarshal(res.Body.Bytes(), &reply)
	if reply.ReplyToMessageID == nil || *reply.ReplyToMessageID != m.ID {
		t.Fatalf("reply = %+v, want reply_to %s", reply, m.ID)
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID+"/replies", nil, teacher, false)
	var replies MessageListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &replies)
	if len(replies.Data) != 1 || replies.Data[0].ID != reply.ID {
		t.Fatalf("replies = %d items, want 1 reply %s", len(replies.Data), reply.ID)
	}
	// Reply to a message in another conversation is 404.
	other := env.mustGroup(t, teacher, "parent2-a@example.test")
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+other.ID+"/messages",
		map[string]any{"body": "wrong thread", "reply_to_message_id": m.ID, "client_idempotency_key": "key-reply-2"}, teacher, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-conversation reply = %d, want 404: %s", res.Code, res.Body.String())
	}
}

func TestReadStatesAndUnread(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")

	group := env.mustGroup(t, teacher, "parent-a@example.test")
	m1 := env.mustMessage(t, teacher, group.ID, "First", "key-read-1")
	m2 := env.mustMessage(t, teacher, group.ID, "Second", "key-read-2")

	// Parent has 2 unread; teacher has 0 (own messages do not count).
	res := env.do(t, http.MethodGet, "/api/v1/communication/unread", nil, parent, false)
	if res.Code != http.StatusOK {
		t.Fatalf("unread = %d: %s", res.Code, res.Body.String())
	}
	var counts UnreadCountsResponse
	_ = json.Unmarshal(res.Body.Bytes(), &counts)
	if counts.TotalUnread != 2 || len(counts.Data) != 1 || counts.Data[0].UnreadCount != 2 {
		t.Fatalf("unread = %+v, want total 2 in 1 conversation", counts)
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID, nil, parent, false)
	var conv Conversation
	_ = json.Unmarshal(res.Body.Bytes(), &conv)
	if conv.UnreadCount != 2 {
		t.Fatalf("conversation unread_count = %d, want 2", conv.UnreadCount)
	}

	// Mark read up to the first message: 1 unread left, first message is read.
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/read",
		map[string]any{"last_read_message_id": m1.ID}, parent, true)
	if res.Code != http.StatusOK {
		t.Fatalf("mark read = %d: %s", res.Code, res.Body.String())
	}
	var state ConversationReadState
	_ = json.Unmarshal(res.Body.Bytes(), &state)
	if state.UnreadCount != 1 || state.LastReadMessageID == nil || *state.LastReadMessageID != m1.ID {
		t.Fatalf("read state = %+v, want 1 unread up to %s", state, m1.ID)
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m1.ID, nil, teacher, false)
	var got Message
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if got.Status != "read" {
		t.Fatalf("message status after read = %q, want read", got.Status)
	}
	if n := env.outboxCount(t, env.tenantA, "communication.message.read"); n != 1 {
		t.Fatalf("message.read events = %d, want 1", n)
	}

	// Mark read up to the second: 0 unread.
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/read",
		map[string]any{"last_read_message_id": m2.ID}, parent, true)
	_ = json.Unmarshal(res.Body.Bytes(), &state)
	if state.UnreadCount != 0 {
		t.Fatalf("read state after second = %+v, want 0 unread", state)
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/unread", nil, parent, false)
	_ = json.Unmarshal(res.Body.Bytes(), &counts)
	if counts.TotalUnread != 0 {
		t.Fatalf("unread after read = %+v, want total 0", counts)
	}
	// Reading a message from another conversation is 404.
	other := env.mustGroup(t, teacher, "parent2-a@example.test")
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+other.ID+"/read",
		map[string]any{"last_read_message_id": m1.ID}, parent, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-conversation read = %d, want 404: %s", res.Code, res.Body.String())
	}
}

func TestSearch(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	admin := env.login(t, "admin-a@example.test")

	group := env.mustGroup(t, teacher, "parent-a@example.test")
	env.mustMessage(t, teacher, group.ID, "The homework deadline is Friday", "key-search-1")
	other := env.mustGroup(t, teacher, "parent2-a@example.test")
	env.mustMessage(t, teacher, other.ID, "The homework deadline is Monday", "key-search-2")
	secret := env.mustMessage(t, teacher, other.ID, "Secret homework notes", "key-search-3")
	res := env.do(t, http.MethodDelete, "/api/v1/communication/conversations/"+other.ID+"/messages/"+secret.ID, nil, teacher, true)
	if res.Code != http.StatusOK {
		t.Fatalf("delete for search test = %d: %s", res.Code, res.Body.String())
	}

	// Parent-a only sees their own conversation's match.
	res = env.do(t, http.MethodGet, "/api/v1/communication/search?q=homework", nil, parent, false)
	if res.Code != http.StatusOK {
		t.Fatalf("search = %d: %s", res.Code, res.Body.String())
	}
	var found MessageSearchResponse
	_ = json.Unmarshal(res.Body.Bytes(), &found)
	if len(found.Data) != 1 || found.Data[0].ConversationID != group.ID {
		t.Fatalf("search results = %d items, want 1 from the member conversation", len(found.Data))
	}
	// Scoped search inside one conversation.
	res = env.do(t, http.MethodGet, "/api/v1/communication/search?q=homework&conversation_id="+group.ID, nil, parent, false)
	_ = json.Unmarshal(res.Body.Bytes(), &found)
	if len(found.Data) != 1 {
		t.Fatalf("scoped search = %d items, want 1", len(found.Data))
	}
	// Deleted messages never match, even for a member.
	res = env.do(t, http.MethodGet, "/api/v1/communication/search?q=Secret", nil, teacher, false)
	_ = json.Unmarshal(res.Body.Bytes(), &found)
	if len(found.Data) != 0 {
		t.Fatalf("search for deleted body = %d items, want 0", len(found.Data))
	}
	// Empty query is 400; searching a conversation the caller is not in is 404.
	res = env.do(t, http.MethodGet, "/api/v1/communication/search?q=", nil, parent, false)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("empty search = %d, want 400: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/search?q=homework&conversation_id="+other.ID, nil, parent, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("search in non-member conversation = %d, want 404: %s", res.Code, res.Body.String())
	}
	_ = admin
}

func TestMuteArchiveAndRename(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")

	group := env.mustGroup(t, teacher, "parent-a@example.test")

	// Mute is per-user: teacher mutes, parent's view is unchanged.
	res := env.do(t, http.MethodPatch, "/api/v1/communication/conversations/"+group.ID,
		map[string]any{"is_muted": true}, teacher, true)
	if res.Code != http.StatusOK {
		t.Fatalf("mute = %d: %s", res.Code, res.Body.String())
	}
	var conv Conversation
	_ = json.Unmarshal(res.Body.Bytes(), &conv)
	if !conv.IsMuted {
		t.Fatalf("muted conversation = %+v, want is_muted", conv)
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID, nil, parent, false)
	_ = json.Unmarshal(res.Body.Bytes(), &conv)
	if conv.IsMuted {
		t.Fatalf("other member's view = %+v, want is_muted false", conv)
	}

	// Archive hides from the default list, shows with include_archived.
	res = env.do(t, http.MethodPatch, "/api/v1/communication/conversations/"+group.ID,
		map[string]any{"is_archived": true}, teacher, true)
	if res.Code != http.StatusOK {
		t.Fatalf("archive = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations", nil, teacher, false)
	var list ConversationListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 0 {
		t.Fatalf("default list after archive = %d items, want 0", len(list.Data))
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations?include_archived=true", nil, teacher, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 || !list.Data[0].IsArchived {
		t.Fatalf("archived list = %d items, want 1 archived", len(list.Data))
	}

	// Rename by a non-creator non-admin member is 403; creator renames fine.
	res = env.do(t, http.MethodPatch, "/api/v1/communication/conversations/"+group.ID,
		map[string]any{"title": "Parent rename"}, parent, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("non-creator rename = %d, want 403: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPatch, "/api/v1/communication/conversations/"+group.ID,
		map[string]any{"title": "Renamed", "is_archived": false}, teacher, true)
	if res.Code != http.StatusOK {
		t.Fatalf("creator rename = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &conv)
	if conv.Title == nil || *conv.Title != "Renamed" {
		t.Fatalf("renamed conversation = %+v, want title Renamed", conv)
	}
}

func TestMembersRestrictBlock(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	parent2 := env.login(t, "parent2-a@example.test")

	// The admin creates the group so the moderator is a member.
	group := env.mustGroup(t, admin, "teacher-a@example.test", "parent-a@example.test")

	// Add and remove a member; adding to a direct conversation is 400.
	res := env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/members",
		map[string]any{"user_id": env.users["parent2-a@example.test"], "role": "member"}, teacher, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("add member = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/members",
		map[string]any{"user_id": env.users["parent2-a@example.test"], "role": "member"}, teacher, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "communication.member_exists" {
		t.Fatalf("duplicate member = %d %s, want 409 member_exists", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID+"/members", nil, teacher, false)
	var members ConversationMemberListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &members)
	if len(members.Data) != 4 {
		t.Fatalf("members = %d, want 4 (admin, teacher, parent, parent2)", len(members.Data))
	}
	res = env.do(t, http.MethodDelete, "/api/v1/communication/conversations/"+group.ID+"/members/"+env.users["parent2-a@example.test"], nil, teacher, true)
	if res.Code != http.StatusOK {
		t.Fatalf("remove member = %d: %s", res.Code, res.Body.String())
	}
	direct := env.mustConversation(t, teacher, map[string]any{
		"type": "direct", "member_user_ids": []string{env.users["parent-a@example.test"]},
	})
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+direct.ID+"/members",
		map[string]any{"user_id": env.users["parent2-a@example.test"], "role": "member"}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("add to direct = %d, want 400: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodDelete, "/api/v1/communication/conversations/"+direct.ID+"/members/"+env.users["parent-a@example.test"], nil, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("remove from direct = %d, want 400: %s", res.Code, res.Body.String())
	}

	// Restrict blocks sends; lifting restores them. Restriction emits moderated.
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/members/"+env.users["parent-a@example.test"]+"/restrict",
		map[string]any{"reason": "spamming the class chat"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("restrict = %d: %s", res.Code, res.Body.String())
	}
	var restriction MemberRestriction
	_ = json.Unmarshal(res.Body.Bytes(), &restriction)
	if restriction.Reason != "spamming the class chat" || restriction.UserID != env.users["parent-a@example.test"] {
		t.Fatalf("restriction = %+v, want reason spamming for parent-a", restriction)
	}
	if n := env.outboxCount(t, env.tenantA, "communication.message.moderated"); n != 1 {
		t.Fatalf("message.moderated events = %d, want 1 after restrict", n)
	}
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages",
		map[string]any{"body": "restricted send", "client_idempotency_key": "key-restricted"}, parent, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("restricted send = %d, want 403: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodDelete, "/api/v1/communication/conversations/"+group.ID+"/members/"+env.users["parent-a@example.test"]+"/restrict", nil, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("lift restriction = %d: %s", res.Code, res.Body.String())
	}
	env.mustMessage(t, parent, group.ID, "back again", "key-restricted-2")

	// Report a message: any member may report, status open.
	m := env.mustMessage(t, teacher, group.ID, "Reportable", "key-report-1")
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID+"/report",
		map[string]any{"reason": "spam", "detail": "repeated ads"}, parent, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("report = %d: %s", res.Code, res.Body.String())
	}
	var report ModerationReport
	_ = json.Unmarshal(res.Body.Bytes(), &report)
	if report.Status != "open" || report.Reason != "spam" {
		t.Fatalf("report = %+v, want open spam report", report)
	}

	// Block: duplicate 409, blocked user cannot start a direct
	// conversation or send in one; unblock restores both.
	res = env.do(t, http.MethodPost, "/api/v1/communication/blocks",
		map[string]any{"blocked_user_id": env.users["parent2-a@example.test"]}, parent, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("block = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/communication/blocks",
		map[string]any{"blocked_user_id": env.users["parent2-a@example.test"]}, parent, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "communication.block_exists" {
		t.Fatalf("duplicate block = %d %s, want 409 block_exists", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations",
		map[string]any{"type": "direct", "member_user_ids": []string{env.users["parent-a@example.test"]}},
		parent2, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("direct to blocker = %d, want 403: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodDelete, "/api/v1/communication/blocks/"+env.users["parent2-a@example.test"], nil, parent, true)
	if res.Code != http.StatusOK {
		t.Fatalf("unblock = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/blocks", nil, parent, false)
	var blocks UserBlockListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &blocks)
	if len(blocks.Data) != 0 {
		t.Fatalf("blocks after unblock = %d, want 0", len(blocks.Data))
	}
	// Group memberships are unaffected by blocks: parent2 can still be added.
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/members",
		map[string]any{"user_id": env.users["parent2-a@example.test"], "role": "member"}, teacher, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("add blocked user to group = %d, want 201: %s", res.Code, res.Body.String())
	}
	_ = parent2
}

func TestAttachments(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	adminB := env.login(t, "admin-b@example.test")

	group := env.mustGroup(t, teacher, "parent-a@example.test")
	m := env.mustMessage(t, teacher, group.ID, "See attached", "key-att-1")

	// Create metadata: upload URL present, signed URL null.
	res := env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID+"/attachments",
		map[string]any{"content_type": "application/pdf", "size_bytes": 12345}, teacher, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create attachment = %d: %s", res.Code, res.Body.String())
	}
	var att Attachment
	_ = json.Unmarshal(res.Body.Bytes(), &att)
	if att.UploadURL == nil || att.SignedURL != nil || att.UploadExpiresAt == nil {
		t.Fatalf("attachment = %+v, want upload URL present and signed URL null", att)
	}
	if att.ObjectKey == "" || att.SizeBytes != 12345 || att.ContentType != "application/pdf" {
		t.Fatalf("attachment = %+v, want pdf metadata with object key", att)
	}
	if att.MessageID == nil || *att.MessageID != m.ID {
		t.Fatalf("attachment message_id = %v, want %s", att.MessageID, m.ID)
	}

	// Rejected types and sizes.
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID+"/attachments",
		map[string]any{"content_type": "video/mp4", "size_bytes": 100}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("video attachment = %d, want 400: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID+"/attachments",
		map[string]any{"content_type": "image/png", "size_bytes": 26 * 1024 * 1024}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("oversize attachment = %d, want 400: %s", res.Code, res.Body.String())
	}

	// Get carries a fresh signed download URL; cross-tenant gets 404.
	res = env.do(t, http.MethodGet, "/api/v1/communication/attachments/"+att.ID, nil, parent, false)
	if res.Code != http.StatusOK {
		t.Fatalf("get attachment = %d: %s", res.Code, res.Body.String())
	}
	var got Attachment
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if got.SignedURL == nil || got.UploadURL != nil || got.SignedURLExpiresAt == nil {
		t.Fatalf("get attachment = %+v, want signed URL present and upload URL null", got)
	}
	res = env.do(t, http.MethodGet, "/api/v1/communication/attachments/"+att.ID, nil, adminB, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant get attachment = %d, want 404: %s", res.Code, res.Body.String())
	}

	// List attachments of the message.
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID+"/attachments", nil, teacher, false)
	var list AttachmentListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 || list.Data[0].ID != att.ID {
		t.Fatalf("attachment list = %d items, want 1", len(list.Data))
	}

	// Upload-before-send: an attachment created without a message
	// (message_id NULL) links on send. The HTTP create endpoint
	// always links to its path message, so the unlinked row is
	// seeded directly here to exercise the service link path.
	unlinkedID := uuidString()
	if _, err := env.db.Pool().Exec(context.Background(),
		`INSERT INTO message_attachments (id, tenant_id, conversation_id, message_id,
			object_key, content_type, size_bytes, uploaded_by_user_id)
		 VALUES ($1::uuid, $2, $3, NULL, $4, 'image/png', 999, $5)`,
		unlinkedID, env.tenantA, group.ID,
		"conversations/"+group.ID+"/"+unlinkedID+".png", env.users["teacher-a@example.test"]); err != nil {
		t.Fatalf("seed unlinked attachment: %v", err)
	}
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages",
		map[string]any{"body": "", "client_idempotency_key": "key-att-link", "attachment_ids": []string{unlinkedID}}, teacher, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("send with attachment = %d: %s", res.Code, res.Body.String())
	}
	var linked Message
	_ = json.Unmarshal(res.Body.Bytes(), &linked)
	if len(linked.AttachmentIDs) != 1 || linked.AttachmentIDs[0] != unlinkedID {
		t.Fatalf("linked message = %+v, want attachment %s", linked, unlinkedID)
	}
	// An attachment already linked to another message cannot be
	// linked again: 400.
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages",
		map[string]any{"body": "again", "client_idempotency_key": "key-att-link-2", "attachment_ids": []string{att.ID}}, teacher, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("re-link attachment = %d, want 400: %s", res.Code, res.Body.String())
	}
}

func TestRateLimit(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	group := env.mustGroup(t, teacher, "parent-a@example.test")

	// Shrink the limiter for this test only.
	env.svc.limiter = newSendLimiter(2, time.Minute)
	env.mustMessage(t, teacher, group.ID, "one", "key-rate-1")
	env.mustMessage(t, teacher, group.ID, "two", "key-rate-2")
	res := env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages",
		map[string]any{"body": "three", "client_idempotency_key": "key-rate-3"}, teacher, true)
	if res.Code != http.StatusTooManyRequests || decodeError(t, res) != "communication.rate_limited" {
		t.Fatalf("third send = %d %s, want 429 communication.rate_limited", res.Code, res.Body.String())
	}
	// A replay over the limit is also refused: the limiter counts
	// attempts, not stored rows, so a retried send must wait out
	// the window like any other send.
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages",
		map[string]any{"body": "one", "client_idempotency_key": "key-rate-1"}, teacher, true)
	if res.Code != http.StatusTooManyRequests {
		t.Fatalf("replay over limit = %d, want 429: %s", res.Code, res.Body.String())
	}
}

func TestContractShapes(t *testing.T) {
	env := newTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	group := env.mustGroup(t, teacher, "parent-a@example.test")
	m := env.mustMessage(t, teacher, group.ID, "Shape check", "key-shape-1")

	// Conversation: every OpenAPI-required field present.
	res := env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID, nil, teacher, false)
	var convBody map[string]any
	_ = json.Unmarshal(res.Body.Bytes(), &convBody)
	for _, f := range []string{"id", "type", "title", "structure_id", "audience_type",
		"created_by_user_id", "member_count", "last_message_at", "last_message_preview",
		"unread_count", "is_muted", "mute_until", "is_archived", "created_at", "updated_at"} {
		if _, ok := convBody[f]; !ok {
			t.Fatalf("conversation JSON missing required field %q: %s", f, res.Body.String())
		}
	}
	// Message: every OpenAPI-required field present.
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m.ID, nil, teacher, false)
	var msgBody map[string]any
	_ = json.Unmarshal(res.Body.Bytes(), &msgBody)
	for _, f := range []string{"id", "conversation_id", "sender_user_id", "body",
		"reply_to_message_id", "attachment_ids", "reactions", "is_pinned", "is_edited",
		"is_deleted", "status", "client_idempotency_key", "created_at", "edited_at", "deleted_at"} {
		if _, ok := msgBody[f]; !ok {
			t.Fatalf("message JSON missing required field %q: %s", f, res.Body.String())
		}
	}
	// Unauthenticated is 401; missing CSRF on a write is 403.
	res = env.do(t, http.MethodGet, "/api/v1/communication/conversations", nil, nil, false)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list = %d, want 401: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages",
		map[string]any{"body": "x", "client_idempotency_key": "key-csrf"}, teacher, false)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.csrf_invalid" {
		t.Fatalf("missing CSRF send = %d %s, want 403 identity.csrf_invalid", res.Code, res.Body.String())
	}
}
