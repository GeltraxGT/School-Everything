// Real-database integration tests for the WebSocket gateway.
// Skipped, never faked, when TEST_DATABASE_URL is not set. Every
// test runs against a truncated schema in its own websocket_test
// schema and dials a real httptest server with a real gorilla
// client: the handshake, the frames, and the relay are all real.
package websocket

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	gws "github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/communication"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/httpserver"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

func wsTestDB(t *testing.T) *database.DB {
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
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS websocket_test"); err != nil {
		raw.Close()
		t.Fatalf("create websocket_test schema: %v", err)
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		sep = "&"
	}
	scopedDSN := dsn + sep + "search_path=websocket_test"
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
		`TRUNCATE message_edits, moderation_reports, blocks, message_attachments,
			message_reactions, message_reads, messages, conversation_members, conversations,
			notifications, notification_preferences, notification_templates, devices, push_deliveries,
			refresh_tokens, sessions, invitations, user_tenant_memberships, users,
			outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate websocket tables: %v", err)
	}
	return db
}

// wsTestEnv is one live test server (real TCP, so a real
// WebSocket client can dial it) plus seeded users in two tenants.
type wsTestEnv struct {
	db      *database.DB
	ident   *identity.Service
	comm    *communication.Service
	gw      *Gateway
	server  *httptest.Server
	tenantA string
	tenantB string
	users   map[string]string // email -> user id
}

type wsClient struct {
	session *http.Cookie
	csrf    string
	// sessionID is the identity session id, for revocation tests.
	sessionID string
	// rawToken is the session cookie value, for LoadSession calls.
	rawToken string
}

func wsPerms(perm ...string) []identity.RoleAssignment {
	return []identity.RoleAssignment{{Role: "teacher", ScopeType: "class", ScopeID: "class-1", Permissions: perm}}
}

func wsAdminPerms() []identity.RoleAssignment {
	return wsPerms("communication.conversation.read", "communication.conversation.manage",
		"communication.message.send", "communication.moderate")
}

func wsTeacherPerms() []identity.RoleAssignment {
	return wsPerms("communication.conversation.read", "communication.conversation.manage",
		"communication.message.send")
}

func wsParentPerms() []identity.RoleAssignment {
	return wsPerms("communication.conversation.read", "communication.message.send")
}

func newWSTestEnv(t *testing.T) *wsTestEnv {
	t.Helper()
	db := wsTestDB(t)
	ident := identity.NewService(db)
	comm := communication.NewService(db, ident)
	// Short poll and revalidation intervals keep the tests fast;
	// production defaults are 250ms / 60s.
	gw := NewGatewayWithConfig(db, comm, ident, Config{
		PollInterval: 50 * time.Millisecond, ReplayLimit: 100,
		RevalidateInterval: 300 * time.Millisecond,
	})
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(ident))
	reg.Register(communication.ModuleWithService(comm))
	reg.Register(ModuleWithGateway(gw))
	// httpserver.New adds /health/ready with the module list and
	// mounts every registered module.
	handler := httpserver.New(slog.Default(), reg, db.Health)
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	t.Cleanup(gw.Stop)
	env := &wsTestEnv{db: db, ident: ident, comm: comm, gw: gw, server: srv,
		tenantA: wsUUID(), tenantB: wsUUID(), users: map[string]string{}}
	ctx := context.Background()
	seed := func(email, tenant string, roles []identity.RoleAssignment) {
		if _, err := db.Pool().Exec(ctx,
			`INSERT INTO tenants (id, legal_name, type, status) VALUES ($1::uuid, 'Test Tenant', 'school', 'active') ON CONFLICT (id) DO NOTHING`, tenant); err != nil {
			t.Fatalf("seed tenant %s: %v", tenant, err)
		}
		u, err := ident.CreateUser(ctx, email, "test-only-password", "Test User")
		if err != nil {
			t.Fatalf("seed user %s: %v", email, err)
		}
		env.users[email] = u.ID
		if _, err := ident.CreateMembership(ctx, u.ID, tenant, roles, u.ID); err != nil {
			t.Fatalf("seed membership %s: %v", email, err)
		}
	}
	seed("admin-a@example.test", env.tenantA, wsAdminPerms())
	seed("teacher-a@example.test", env.tenantA, wsTeacherPerms())
	seed("parent-a@example.test", env.tenantA, wsParentPerms())
	seed("parent2-a@example.test", env.tenantA, wsParentPerms())
	seed("admin-b@example.test", env.tenantB, wsAdminPerms())
	return env
}

func wsUUID() string {
	h := ids.New()
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

func (env *wsTestEnv) do(t *testing.T, method, path string, body any, c *wsClient, csrf bool) *httptest.ResponseRecorder {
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
	// Route through the live server's handler so cookies and
	// routing match the dialed server exactly.
	env.server.Config.Handler.ServeHTTP(res, req)
	return res
}

func (env *wsTestEnv) login(t *testing.T, email string) *wsClient {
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
	c := &wsClient{csrf: lr.CSRFToken, sessionID: lr.Session.ID}
	for _, ck := range res.Result().Cookies() {
		if ck.Name == identity.CookieName {
			c.session = ck
			c.rawToken = ck.Value
		}
	}
	if c.session == nil || c.session.Value == "" {
		t.Fatal("login set no session cookie")
	}
	return c
}

func (env *wsTestEnv) mustGroup(t *testing.T, c *wsClient, members ...string) communication.Conversation {
	t.Helper()
	ids := []string{}
	for _, email := range members {
		ids = append(ids, env.users[email])
	}
	res := env.do(t, http.MethodPost, "/api/v1/communication/conversations",
		map[string]any{"type": "group", "title": "Test Group", "member_user_ids": ids}, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("create conversation = %d, want 201: %s", res.Code, res.Body.String())
	}
	var conv communication.Conversation
	if err := json.Unmarshal(res.Body.Bytes(), &conv); err != nil {
		t.Fatalf("decode conversation: %v", err)
	}
	return conv
}

func (env *wsTestEnv) mustMessage(t *testing.T, c *wsClient, convID, body, key string) communication.Message {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+convID+"/messages",
		map[string]any{"body": body, "client_idempotency_key": key}, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("send message = %d, want 201: %s", res.Code, res.Body.String())
	}
	var m communication.Message
	if err := json.Unmarshal(res.Body.Bytes(), &m); err != nil {
		t.Fatalf("decode message: %v", err)
	}
	return m
}

func (env *wsTestEnv) messageStatus(t *testing.T, messageID string) string {
	t.Helper()
	var status string
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT status FROM messages WHERE id = $1`, messageID).Scan(&status); err != nil {
		t.Fatalf("message status: %v", err)
	}
	return status
}

func (env *wsTestEnv) messageCount(t *testing.T, convID string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM messages WHERE conversation_id = $1`, convID).Scan(&n); err != nil {
		t.Fatalf("message count: %v", err)
	}
	return n
}

// wsConn is one dialed client plus a reader goroutine feeding
// raw frames into recv.
type wsConn struct {
	t    *testing.T
	conn *gws.Conn
	recv chan []byte
	errs chan error
}

func (env *wsTestEnv) dial(t *testing.T, c *wsClient, query string) *wsConn {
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
	wc := &wsConn{t: t, conn: conn, recv: make(chan []byte, 64), errs: make(chan error, 1)}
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

// dialExpectError dials and requires the handshake to fail with
// the given HTTP status.
func (env *wsTestEnv) dialExpectError(t *testing.T, c *wsClient, query string, wantStatus int) {
	t.Helper()
	u := "ws" + strings.TrimPrefix(env.server.URL, "http") + "/api/v1/ws" + query
	header := http.Header{}
	if c != nil && c.session != nil {
		header.Set("Cookie", c.session.String())
	}
	dialer := gws.Dialer{HandshakeTimeout: 5 * time.Second}
	conn, res, err := dialer.Dial(u, header)
	if err == nil {
		_ = conn.Close()
		t.Fatalf("dial succeeded, want HTTP %d", wantStatus)
	}
	if res == nil || res.StatusCode != wantStatus {
		t.Fatalf("dial status = %v, want %d (err %v)", res, wantStatus, err)
	}
}

func (wc *wsConn) send(t *testing.T, msg ClientMessage) {
	t.Helper()
	if err := wc.conn.WriteJSON(msg); err != nil {
		t.Fatalf("write frame: %v", err)
	}
}

// nextEvent waits for the next WebSocketEvent frame, skipping
// presence frames unless the caller wants them.
func (wc *wsConn) nextEvent(t *testing.T, timeout time.Duration) WebSocketEvent {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case raw := <-wc.recv:
			var ev WebSocketEvent
			if err := json.Unmarshal(raw, &ev); err != nil {
				t.Fatalf("decode event %s: %v", raw, err)
			}
			if strings.HasPrefix(ev.Type, "presence.") {
				continue
			}
			return ev
		case err := <-wc.errs:
			t.Fatalf("connection closed while waiting for event: %v", err)
		case <-deadline:
			t.Fatal("timed out waiting for event")
		}
	}
}

// nextFrame returns the next raw frame of any kind.
func (wc *wsConn) nextFrame(t *testing.T, timeout time.Duration) []byte {
	t.Helper()
	select {
	case raw := <-wc.recv:
		return raw
	case err := <-wc.errs:
		t.Fatalf("connection closed while waiting for frame: %v", err)
	case <-time.After(timeout):
		t.Fatal("timed out waiting for frame")
	}
	return nil
}

// waitEventDiag is waitEvent with a diagnostics dump on
// timeout: the outbox rows for the tenant, the hub presence for
// the conversation, and the relay cursor.
func (wc *wsConn) waitEventDiag(t *testing.T, env *wsTestEnv, convID string, timeout time.Duration, pred func(WebSocketEvent) bool) WebSocketEvent {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case raw := <-wc.recv:
			var ev WebSocketEvent
			if err := json.Unmarshal(raw, &ev); err != nil {
				continue
			}
			if pred(ev) {
				return ev
			}
		case err := <-wc.errs:
			t.Fatalf("connection closed while waiting for event: %v", err)
		case <-deadline:
			rows, qerr := env.db.Pool().Query(context.Background(),
				`SELECT event_id, event_type, occurred_at FROM outbox_events
				 WHERE tenant_id = $1 ORDER BY occurred_at ASC, id ASC`, env.tenantA)
			if qerr != nil {
				t.Fatalf("timed out waiting for matching event (outbox query failed: %v)", qerr)
			}
			lines := []string{}
			for rows.Next() {
				var eid, etype string
				var at time.Time
				if err := rows.Scan(&eid, &etype, &at); err == nil {
					lines = append(lines, eid+" "+etype+" "+at.Format(time.RFC3339Nano))
				}
			}
			rows.Close()
			env.gw.mu.RLock()
			cur := env.gw.cursor
			env.gw.mu.RUnlock()
			t.Fatalf("timed out waiting for matching event\noutbox:\n%s\nhub online in conv: %v\nrelay cursor: %v %s",
				strings.Join(lines, "\n"), env.gw.Hub().onlineUsers(env.tenantA, convID), cur.occurredAt.Format(time.RFC3339Nano), cur.rowID)
		}
	}
}

// waitEvent waits for an event matching pred, skipping others.
func (wc *wsConn) waitEvent(t *testing.T, timeout time.Duration, pred func(WebSocketEvent) bool) WebSocketEvent {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case raw := <-wc.recv:
			var ev WebSocketEvent
			if err := json.Unmarshal(raw, &ev); err != nil {
				continue // error frames are not events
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

// waitError waits for an error frame with the given code.
func (wc *wsConn) waitError(t *testing.T, timeout time.Duration, wantCode string) ErrorFrame {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case raw := <-wc.recv:
			var f ErrorFrame
			if err := json.Unmarshal(raw, &f); err != nil {
				continue
			}
			if f.Type == "error" {
				if f.Code != wantCode {
					t.Fatalf("error frame code = %q, want %q (frame %s)", f.Code, wantCode, raw)
				}
				return f
			}
		case err := <-wc.errs:
			t.Fatalf("connection closed while waiting for error frame: %v", err)
		case <-deadline:
			t.Fatalf("timed out waiting for error frame %q", wantCode)
		}
	}
}

// waitClosed waits for the read loop to report the connection
// closed (the server dropped the socket).
func (wc *wsConn) waitClosed(t *testing.T, timeout time.Duration) {
	t.Helper()
	select {
	case <-wc.errs:
	case <-time.After(timeout):
		t.Fatal("connection stayed open, want it closed")
	}
}

func (wc *wsConn) drain() {
	for {
		select {
		case <-wc.recv:
		default:
			return
		}
	}
}

// eventMessageID extracts the message_id from an event payload.
func eventMessageID(ev WebSocketEvent) string {
	if v, ok := ev.Data["message_id"].(string); ok {
		return v
	}
	return ""
}

func TestWSHealthIncludesGateway(t *testing.T) {
	env := newWSTestEnv(t)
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
	found := false
	for _, m := range health.Modules {
		if m == "websocket" {
			found = true
		}
	}
	if !found {
		t.Fatalf("health modules = %v, want websocket listed", health.Modules)
	}
}

func TestWSConnectSubscribeSendReceive(t *testing.T) {
	env := newWSTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	group := env.mustGroup(t, teacher, "parent-a@example.test", "parent2-a@example.test")

	a := env.dial(t, teacher, "")
	b := env.dial(t, parent, "")
	a.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	b.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	// Presence frames may arrive first; wait for the send to be
	// delivered instead of asserting on frame order.
	a.send(t, ClientMessage{Type: "send", ConversationID: group.ID, Body: "hello from teacher", ClientIdempotencyKey: "ws-key-1"})
	evA := a.waitEvent(t, 5*time.Second, func(ev WebSocketEvent) bool {
		return ev.Type == "communication.message.created"
	})
	evB := b.waitEvent(t, 5*time.Second, func(ev WebSocketEvent) bool {
		return ev.Type == "communication.message.created"
	})
	if evA.EventID != evB.EventID {
		t.Fatalf("sender and receiver saw different events: %q vs %q", evA.EventID, evB.EventID)
	}
	if eventMessageID(evA) == "" {
		t.Fatalf("event has no message_id: %+v", evA)
	}
	if evA.TenantID != env.tenantA || evA.ConversationID == nil || *evA.ConversationID != group.ID {
		t.Fatalf("event tenant/conversation = %q/%v, want %q/%q", evA.TenantID, evA.ConversationID, env.tenantA, group.ID)
	}
	if got := env.messageCount(t, group.ID); got != 1 {
		t.Fatalf("message rows = %d, want 1", got)
	}
	if got := env.messageStatus(t, eventMessageID(evA)); got != "sent" {
		t.Fatalf("message status before ack = %q, want sent", got)
	}
	// Delivery confirmation: the recipient acks, the sender's
	// ack is a no-op (a sender cannot mark their own message).
	b.send(t, ClientMessage{Type: "ack", EventID: evB.EventID})
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if env.messageStatus(t, eventMessageID(evA)) == "delivered" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if got := env.messageStatus(t, eventMessageID(evA)); got != "delivered" {
		t.Fatalf("message status after recipient ack = %q, want delivered", got)
	}
}

func TestWSOfflineReconnectRecovery(t *testing.T) {
	env := newWSTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	group := env.mustGroup(t, teacher, "parent-a@example.test", "parent2-a@example.test")

	a := env.dial(t, teacher, "")
	b := env.dial(t, parent, "")
	a.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	b.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	a.send(t, ClientMessage{Type: "send", ConversationID: group.ID, Body: "first", ClientIdempotencyKey: "rec-1"})
	first := b.waitEvent(t, 5*time.Second, func(ev WebSocketEvent) bool {
		return ev.Type == "communication.message.created"
	})
	// Parent goes offline; teacher sends while they are away.
	_ = b.conn.Close()
	time.Sleep(200 * time.Millisecond)
	env.mustMessage(t, teacher, group.ID, "second while offline", "rec-2")
	env.mustMessage(t, teacher, group.ID, "third while offline", "rec-3")
	// Reconnect with the last seen event id: exactly the two
	// missed events, in order, no duplicates, no replay of the
	// first.
	b2 := env.dial(t, parent, "?last_event_id="+url.QueryEscape(first.EventID))
	got := []WebSocketEvent{}
	for i := 0; i < 2; i++ {
		got = append(got, b2.nextEvent(t, 5*time.Second))
	}
	if len(got) != 2 {
		t.Fatalf("replayed events = %d, want 2", len(got))
	}
	if got[0].Type != "communication.message.created" || got[1].Type != "communication.message.created" {
		t.Fatalf("replayed types = %q, %q", got[0].Type, got[1].Type)
	}
	if got[0].EventID == got[1].EventID {
		t.Fatal("replayed the same event twice")
	}
	if got[0].EventID == first.EventID || got[1].EventID == first.EventID {
		t.Fatal("replay included the anchor event itself")
	}
	// Per-conversation resume from the database: subscribe with
	// after_message_id replays the missed messages, in order.
	b2.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID, AfterMessageID: eventMessageID(first)})
	replayed := []WebSocketEvent{}
	for i := 0; i < 2; i++ {
		replayed = append(replayed, b2.nextEvent(t, 5*time.Second))
	}
	if replayed[0].EventID != got[0].EventID || replayed[1].EventID != got[1].EventID {
		t.Fatalf("per-conversation replay event ids = %q, %q, want %q, %q",
			replayed[0].EventID, replayed[1].EventID, got[0].EventID, got[1].EventID)
	}
}

func TestWSIdempotentRetry(t *testing.T) {
	env := newWSTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	group := env.mustGroup(t, teacher, "parent-a@example.test", "parent2-a@example.test")

	a := env.dial(t, teacher, "")
	b := env.dial(t, parent, "")
	a.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	b.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	send := ClientMessage{Type: "send", ConversationID: group.ID, Body: "once only", ClientIdempotencyKey: "retry-key-1"}
	a.send(t, send)
	first := a.waitEvent(t, 5*time.Second, func(ev WebSocketEvent) bool {
		return ev.Type == "communication.message.created"
	})
	evB := b.waitEvent(t, 5*time.Second, func(ev WebSocketEvent) bool {
		return ev.Type == "communication.message.created"
	})
	if first.EventID != evB.EventID {
		t.Fatalf("first delivery event ids differ: %q vs %q", first.EventID, evB.EventID)
	}
	// Retry the identical send: one row only, and the retrying
	// connection gets the original event back directly.
	a.send(t, send)
	replay := a.waitEvent(t, 5*time.Second, func(ev WebSocketEvent) bool {
		return ev.Type == "communication.message.created"
	})
	if replay.EventID != first.EventID || eventMessageID(replay) != eventMessageID(first) {
		t.Fatalf("retry event = %+v, want the original %q", replay, first.EventID)
	}
	// The peer must NOT get a second broadcast for the retry.
	b.drain()
	select {
	case raw := <-b.recv:
		t.Fatalf("peer received a second broadcast for the retry: %s", raw)
	case <-time.After(600 * time.Millisecond):
	}
	if got := env.messageCount(t, group.ID); got != 1 {
		t.Fatalf("message rows after retry = %d, want 1", got)
	}
}

func TestWSTypingNeverPersisted(t *testing.T) {
	env := newWSTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	group := env.mustGroup(t, teacher, "parent-a@example.test", "parent2-a@example.test")

	a := env.dial(t, teacher, "")
	b := env.dial(t, parent, "")
	a.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	b.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	// Typing is an instant ephemeral broadcast: wait until both
	// subscribes have landed in the hub (presence is per user,
	// and whoever subscribes first broadcasts to nobody, so a
	// frame handshake would race) before typing, or the
	// indicator is correctly dropped for a not-yet-subscribed
	// peer.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		online := env.gw.Hub().onlineUsers(env.tenantA, group.ID)
		if len(online) == 2 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if len(env.gw.Hub().onlineUsers(env.tenantA, group.ID)) != 2 {
		t.Fatal("both users did not come online in the hub")
	}
	a.send(t, ClientMessage{Type: "typing", ConversationID: group.ID})
	typing := b.waitEvent(t, 5*time.Second, func(ev WebSocketEvent) bool {
		return ev.Type == "presence.typing"
	})
	if typing.Data["user_id"] != env.users["teacher-a@example.test"] {
		t.Fatalf("typing user = %v, want teacher-a", typing.Data["user_id"])
	}
	if got := env.messageCount(t, group.ID); got != 0 {
		t.Fatalf("message rows after typing = %d, want 0", got)
	}
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = 'communication.message.created'`,
		env.tenantA).Scan(&n); err != nil {
		t.Fatalf("count outbox: %v", err)
	}
	if n != 0 {
		t.Fatalf("outbox message.created events after typing = %d, want 0", n)
	}
	// Typing is never replayed: a reconnect with no anchor
	// receives no typing event.
	b2 := env.dial(t, parent, "")
	b2.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	select {
	case raw := <-b2.recv:
		var ev WebSocketEvent
		if err := json.Unmarshal(raw, &ev); err == nil && ev.Type == "presence.typing" {
			t.Fatalf("typing was replayed on reconnect: %s", raw)
		}
	case <-time.After(600 * time.Millisecond):
	}
}

func TestWSCrossTenantSubscribeDenied(t *testing.T) {
	env := newWSTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	adminB := env.login(t, "admin-b@example.test")
	group := env.mustGroup(t, teacher, "parent-a@example.test", "parent2-a@example.test")

	// admin-b belongs to tenant B; the conversation is tenant A's.
	b := env.dial(t, adminB, "")
	b.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	b.waitError(t, 5*time.Second, "communication.not_found")
	// And a cross-tenant send is refused the same way.
	b.send(t, ClientMessage{Type: "send", ConversationID: group.ID, Body: "leak?", ClientIdempotencyKey: "x-1"})
	b.waitError(t, 5*time.Second, "communication.not_found")
	if got := env.messageCount(t, group.ID); got != 0 {
		t.Fatalf("message rows after cross-tenant send = %d, want 0", got)
	}
	// A cross-tenant last_event_id is a 400 before the upgrade.
	teacherConn := env.dial(t, teacher, "")
	teacherConn.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	teacherConn.send(t, ClientMessage{Type: "send", ConversationID: group.ID, Body: "anchor", ClientIdempotencyKey: "x-2"})
	anchor := teacherConn.waitEvent(t, 5*time.Second, func(ev WebSocketEvent) bool {
		return ev.Type == "communication.message.created"
	})
	env.dialExpectError(t, adminB, "?last_event_id="+url.QueryEscape(anchor.EventID), http.StatusBadRequest)
}

func TestWSNonMemberSubscribeDenied(t *testing.T) {
	env := newWSTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	outsider := env.login(t, "parent2-a@example.test")
	// Group with teacher + parent only; parent2 is not a member.
	group := env.mustGroup(t, teacher, "parent-a@example.test")

	wc := env.dial(t, outsider, "")
	wc.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	wc.waitError(t, 5*time.Second, "communication.not_found")
	_ = parent
}

func TestWSUnauthenticatedRejected(t *testing.T) {
	env := newWSTestEnv(t)
	env.dialExpectError(t, nil, "", http.StatusUnauthorized)
}

func TestWSRevokedSessionRejected(t *testing.T) {
	env := newWSTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	group := env.mustGroup(t, teacher, "parent-a@example.test", "parent2-a@example.test")

	// Revoke before connecting: the handshake is refused.
	revoke := func(c *wsClient) {
		t.Helper()
		auth, err := env.ident.LoadSession(context.Background(), c.rawToken)
		if err != nil {
			t.Fatalf("load session for revoke: %v", err)
		}
		if err := env.ident.RevokeSession(context.Background(), auth, c.sessionID, "test revoke", ""); err != nil {
			t.Fatalf("revoke session: %v", err)
		}
	}
	revoke(teacher)
	env.dialExpectError(t, teacher, "", http.StatusUnauthorized)

	// Revoke while connected: the session revalidation (300ms
	// in tests) drops the socket.
	other := env.login(t, "teacher-a@example.test")
	wc := env.dial(t, other, "")
	wc.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	revoke(other)
	wc.waitClosed(t, 5*time.Second)
	_ = parent
	_ = group
}

func TestWSReadEventBroadcast(t *testing.T) {
	env := newWSTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	group := env.mustGroup(t, teacher, "parent-a@example.test", "parent2-a@example.test")

	a := env.dial(t, teacher, "")
	b := env.dial(t, parent, "")
	a.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	b.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	m := env.mustMessage(t, teacher, group.ID, "read me", "read-1")
	created := b.waitEvent(t, 5*time.Second, func(ev WebSocketEvent) bool {
		return ev.Type == "communication.message.created"
	})
	if eventMessageID(created) != m.ID {
		t.Fatalf("created event message = %q, want %q", eventMessageID(created), m.ID)
	}
	// Read receipt over the existing REST path; the sender gets
	// the message.read event live. The wait below dumps
	// diagnostics on timeout (outbox rows, hub presence, relay
	// cursor) so a missed delivery can be root-caused instead
	// of showing up as a bare timeout.
	res := env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/read",
		map[string]any{"last_read_message_id": m.ID}, parent, true)
	if res.Code != http.StatusOK {
		t.Fatalf("mark read = %d, want 200: %s", res.Code, res.Body.String())
	}
	readEv := a.waitEventDiag(t, env, group.ID, 5*time.Second, func(ev WebSocketEvent) bool {
		return ev.Type == "communication.message.read"
	})
	if eventMessageID(readEv) != m.ID {
		t.Fatalf("read event message = %q, want %q", eventMessageID(readEv), m.ID)
	}
	if got := env.messageStatus(t, m.ID); got != "read" {
		t.Fatalf("message status after read = %q, want read", got)
	}
}

func TestWSPresenceOnlineOffline(t *testing.T) {
	env := newWSTestEnv(t)
	teacher := env.login(t, "teacher-a@example.test")
	parent := env.login(t, "parent-a@example.test")
	group := env.mustGroup(t, teacher, "parent-a@example.test", "parent2-a@example.test")

	a := env.dial(t, teacher, "")
	b := env.dial(t, parent, "")
	// Teacher subscribes first; parent subscribing after should
	// see the teacher come online... instead assert the reverse:
	// parent subscribes, then teacher subscribes, and parent
	// receives presence.online for the teacher.
	b.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	time.Sleep(200 * time.Millisecond)
	b.drain()
	a.send(t, ClientMessage{Type: "subscribe", ConversationID: group.ID})
	online := b.waitEvent(t, 5*time.Second, func(ev WebSocketEvent) bool {
		return ev.Type == "presence.online"
	})
	if online.Data["user_id"] != env.users["teacher-a@example.test"] {
		t.Fatalf("online user = %v, want teacher-a", online.Data["user_id"])
	}
	// Teacher disconnects: parent receives presence.offline.
	_ = a.conn.Close()
	offline := b.waitEvent(t, 5*time.Second, func(ev WebSocketEvent) bool {
		return ev.Type == "presence.offline"
	})
	if offline.Data["user_id"] != env.users["teacher-a@example.test"] {
		t.Fatalf("offline user = %v, want teacher-a", offline.Data["user_id"])
	}
}
