// QA gate tests for Phase 3 (U9). End-to-end proof of the spec §14
// Phase 3 gate — "Online/offline chat, retries, device revocation
// and tenant isolation pass" — against the FULL module registry
// wired exactly as cmd/server/main.go wires it (all 11 modules:
// identity, institution, students, admissions, academics,
// timetable, attendance, assessment, communication, notifications,
// websocket) over a real PostgreSQL database and a real httptest
// server, so a real gorilla WebSocket client can dial it.
//
// This file does NOT duplicate the domain suites (communication
// 159, notifications 183, websocket 202): it proves the integrated
// system — offline delivery, idempotent retries over REST and WS,
// revocation, tenant isolation on every Phase 3 path, typing /
// presence never persisting, and the contract spot-check — in one
// place, with the gate criteria as the test names.
//
// Known limitations are asserted as the behaviour they are, not
// fixed here (no production-code changes in this unit):
//   - (d) GET /api/v1/finance/invoices has no live route: the
//     contract promises 501 platform.not_implemented, the server
//     returns 404 (TestPhase3ContractSpotCheck records the drift).
//
// Fixed by the Phase 4 identity follow-up (migration 0016, chat
// role presets, identity.DeviceRegistry), and asserted as fixed
// here:
//   - (a) communication.conversation.read and the own-use
//     notifications permissions are now in the chat role presets,
//     so preset-only roles can chat (TestPhase3PresetRolesCanChat).
//   - (b) sessions carry a device_id link to a notifications
//     device registration, and revoking the device blocks the
//     session's refresh tokens (TestPhase3DeviceRevokeBlocksRefresh).
//
// Skipped, never faked, when TEST_DATABASE_URL is not set.
package tests_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	gws "github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/academics"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/admissions"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/assessment"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/attendance"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/communication"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/institution"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/notifications"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/students"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/timetable"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/httpserver"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/websocket"
)

// p3Perms is the explicit grant for the gate's chat users: every
// Phase 3 permission. The chat role presets now grant the same
// read/manage permissions (see TestPhase3PresetRolesCanChat), so
// these explicit grants are the belt to the presets' braces for
// the gate's main users.
func p3Perms() []string {
	return []string{
		"communication.conversation.read", "communication.conversation.manage",
		"communication.message.send", "communication.moderate",
		"notifications.inbox.read", "notifications.device.manage",
		"notifications.preferences.manage",
		"notifications.template.read", "notifications.template.manage",
	}
}

type p3Client struct {
	session   *http.Cookie
	csrf      string
	refresh   *http.Cookie
	sessionID string
	rawToken  string
}

type p3Env struct {
	db      *database.DB
	handler http.Handler
	server  *httptest.Server
	ident   *identity.Service
	comm    *communication.Service
	notif   *notifications.Service
	fake    *notifications.FakePushAdapter
	gw      *websocket.Gateway
	tenantA string
	tenantB string
	users   map[string]string
	adminA  *p3Client
	teacher *p3Client
	parent  *p3Client
	parent2 *p3Client
	presetT *p3Client // teacher role, preset permissions only
	presetA *p3Client // institution_administrator role, preset only
	adminB  *p3Client
}

func newP3Env(t *testing.T) *p3Env {
	t.Helper()
	db := testDB(t)
	// testDB truncates the Phase 1/2 tables; the Phase 3 tables
	// live in the same qa_gate_test schema and need their own
	// truncate so each gate test starts from an empty chat.
	if _, err := db.Pool().Exec(context.Background(),
		`TRUNCATE message_edits, moderation_reports, blocks, message_attachments,
			message_reactions, message_reads, messages, conversation_members, conversations,
			notifications, notification_preferences, notification_templates, devices, push_deliveries,
			outbox_events RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate phase 3 tables: %v", err)
	}
	ident := identity.NewService(db)
	// The gate wires the device registry the production server
	// wires in main.go: identity asks it whether a session's
	// device is revoked. This test double reads the devices table
	// directly; the production implementation is a method on the
	// notifications service.
	ident.WithDeviceRegistry(&p3DeviceRegistry{db: db})
	stuSvc := students.NewService(db)
	attSvc := attendance.NewService(db.Pool()).WithSlotReader(timetable.NewService(db.Pool()))
	commSvc := communication.NewService(db, ident)
	notifSvc := notifications.NewService(db, ident)
	// Short poll and revalidation intervals keep the tests fast;
	// production defaults are 250ms / 60s.
	gw := websocket.NewGatewayWithConfig(db, commSvc, ident, websocket.Config{
		PollInterval: 50 * time.Millisecond, ReplayLimit: 100,
		RevalidateInterval: 300 * time.Millisecond,
	})
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(ident))
	reg.Register(institution.ModuleWithService(institution.NewService(db, ident)))
	reg.Register(students.ModuleWithService(stuSvc, ident))
	reg.Register(admissions.ModuleWithService(admissions.NewServiceWithStudents(db, stuSvc), ident))
	reg.Register(academics.ModuleWithService(academics.NewService(db.Pool(), ident)))
	reg.Register(timetable.ModuleWithService(timetable.NewService(db.Pool()), ident))
	reg.Register(attendance.ModuleWithService(attSvc, ident))
	reg.Register(assessment.ModuleWithService(assessment.NewService(db, ident)))
	reg.Register(communication.ModuleWithService(commSvc))
	reg.Register(notifications.ModuleWithService(notifSvc))
	reg.Register(websocket.ModuleWithGateway(gw))
	handler := httpserver.New(slog.New(slog.NewTextHandler(io.Discard, nil)), reg, db.Health)
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	gw.Start(context.Background())
	t.Cleanup(gw.Stop)
	fake, ok := notifSvc.PushAdapter().(*notifications.FakePushAdapter)
	if !ok {
		t.Fatal("notifications push adapter is not the fake adapter")
	}
	env := &p3Env{db: db, handler: handler, server: srv, ident: ident,
		comm: commSvc, notif: notifSvc, fake: fake, gw: gw,
		tenantA: testUUID(), tenantB: testUUID(), users: map[string]string{}}
	ensureTenant(t, db, env.tenantA, "school")
	ensureTenant(t, db, env.tenantB, "college")
	seed := func(email, tenant, role string, perms []string) (*p3Client, string) {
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
	env.adminA, _ = seed("p3-admin-a@example.test", env.tenantA, "institution_administrator", p3Perms())
	env.teacher, _ = seed("p3-teacher-a@example.test", env.tenantA, "teacher", p3Perms())
	env.parent, _ = seed("p3-parent-a@example.test", env.tenantA, "parent", p3Perms())
	env.parent2, _ = seed("p3-parent2-a@example.test", env.tenantA, "parent", p3Perms())
	env.presetT, _ = seed("p3-preset-teacher@example.test", env.tenantA, "teacher", nil)
	env.presetA, _ = seed("p3-preset-admin@example.test", env.tenantA, "institution_administrator", nil)
	env.adminB, _ = seed("p3-admin-b@example.test", env.tenantB, "institution_administrator", p3Perms())
	return env
}

func (env *p3Env) do(t *testing.T, method, path string, body any, c *p3Client, csrf bool) *httptest.ResponseRecorder {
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

func (env *p3Env) login(t *testing.T, email string) *p3Client {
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
	c := &p3Client{csrf: lr.CSRFToken, sessionID: lr.Session.ID}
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

// p3DeviceRegistry is the gate's test double for
// identity.DeviceRegistry. It reads the notifications devices
// table directly; the production implementation is a method on
// the notifications service, wired the same way in main.go.
type p3DeviceRegistry struct {
	db *database.DB
}

func (r *p3DeviceRegistry) DeviceStatus(ctx context.Context, deviceID string) (identity.DeviceStatus, error) {
	var st identity.DeviceStatus
	err := r.db.Pool().QueryRow(ctx,
		`SELECT user_id::text, tenant_id::text, is_revoked FROM devices WHERE id = $1`,
		deviceID).Scan(&st.UserID, &st.TenantID, &st.IsRevoked)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return st, identity.ErrDeviceNotFound
		}
		return st, fmt.Errorf("p3 device registry: %w", err)
	}
	return st, nil
}

// loginWithDevice logs in presenting a registered device id and
// returns the client. It fails the test unless the login response
// carries the device link.
func (env *p3Env) loginWithDevice(t *testing.T, email, deviceID string) *p3Client {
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
	c := &p3Client{csrf: lr.CSRFToken, sessionID: lr.Session.ID}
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

// refresh posts the client's refresh cookie to the refresh endpoint
// and returns the raw status + body, without following rotation.
func (env *p3Env) refresh(t *testing.T, c *p3Client) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/identity/auth/refresh", nil)
	if c.refresh != nil {
		req.AddCookie(c.refresh)
	}
	res := httptest.NewRecorder()
	env.handler.ServeHTTP(res, req)
	return res
}

func (env *p3Env) mustGroup(t *testing.T, c *p3Client, members ...string) communication.Conversation {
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

// mustMessage sends over REST with the Idempotency-Key header and
// returns the message plus whether the server reported a replay
// (200) rather than a fresh send (201).
func (env *p3Env) mustMessage(t *testing.T, c *p3Client, convID, body, key string) (communication.Message, bool) {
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

func (env *p3Env) messageCount(t *testing.T, convID string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM messages WHERE conversation_id = $1`, convID).Scan(&n); err != nil {
		t.Fatalf("message count: %v", err)
	}
	return n
}

func (env *p3Env) outboxCount(t *testing.T, tenant, eventType string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = $2`, tenant, eventType).Scan(&n); err != nil {
		t.Fatalf("outbox count: %v", err)
	}
	return n
}

func (env *p3Env) messageStatus(t *testing.T, messageID string) string {
	t.Helper()
	var status string
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT status FROM messages WHERE id = $1`, messageID).Scan(&status); err != nil {
		t.Fatalf("message status: %v", err)
	}
	return status
}

func (env *p3Env) mustRegisterDevice(t *testing.T, c *p3Client, installation, token string) notifications.DeviceRegistration {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/notifications/devices",
		map[string]any{"installation_id": installation, "platform": "android", "device_token": token}, c, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("register device = %d, want 201: %s", res.Code, res.Body.String())
	}
	return decodeInto[notifications.DeviceRegistration](t, res, "device")
}

// --- WebSocket helpers (real gorilla client over the live server) ---

type p3Conn struct {
	t    *testing.T
	conn *gws.Conn
	recv chan []byte
	errs chan error
}

func (env *p3Env) dial(t *testing.T, c *p3Client, query string) *p3Conn {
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
	wc := &p3Conn{t: t, conn: conn, recv: make(chan []byte, 64), errs: make(chan error, 1)}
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

func (env *p3Env) dialExpectError(t *testing.T, c *p3Client, query string, wantStatus int) {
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

func (wc *p3Conn) send(t *testing.T, msg websocket.ClientMessage) {
	t.Helper()
	if err := wc.conn.WriteJSON(msg); err != nil {
		t.Fatalf("write frame: %v", err)
	}
}

func (wc *p3Conn) waitEvent(t *testing.T, timeout time.Duration, pred func(websocket.WebSocketEvent) bool) websocket.WebSocketEvent {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case raw := <-wc.recv:
			var ev websocket.WebSocketEvent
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

// waitRawType waits for a raw frame whose "type" field equals want
// (used for presence.typing, which is not a WebSocketEvent with a
// message id).
func (wc *p3Conn) waitRawType(t *testing.T, timeout time.Duration, want string) map[string]any {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case raw := <-wc.recv:
			var f map[string]any
			if err := json.Unmarshal(raw, &f); err != nil {
				continue
			}
			if f["type"] == want {
				return f
			}
		case err := <-wc.errs:
			t.Fatalf("connection closed while waiting for frame %q: %v", want, err)
		case <-deadline:
			t.Fatalf("timed out waiting for frame %q", want)
		}
	}
}

func (wc *p3Conn) waitError(t *testing.T, timeout time.Duration, wantCode string) websocket.ErrorFrame {
	t.Helper()
	deadline := time.After(timeout)
	for {
		select {
		case raw := <-wc.recv:
			var f websocket.ErrorFrame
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

func (wc *p3Conn) waitClosed(t *testing.T, timeout time.Duration) {
	t.Helper()
	select {
	case <-wc.errs:
	case <-time.After(timeout):
		t.Fatal("connection stayed open, want it closed")
	}
}

func (wc *p3Conn) drain() {
	for {
		select {
		case <-wc.recv:
		default:
			return
		}
	}
}

// noEvent asserts no frame of the given event type arrives within
// the window (used for cross-tenant replay: silence is the proof).
func (wc *p3Conn) noEvent(t *testing.T, window time.Duration, eventType string) {
	t.Helper()
	deadline := time.After(window)
	for {
		select {
		case raw := <-wc.recv:
			var ev websocket.WebSocketEvent
			if err := json.Unmarshal(raw, &ev); err == nil && ev.Type == eventType {
				t.Fatalf("unexpected %s event during silence window: %s", eventType, raw)
			}
		case <-deadline:
			return
		}
	}
}

func p3EventMessageID(ev websocket.WebSocketEvent) string {
	if v, ok := ev.Data["message_id"].(string); ok {
		return v
	}
	return ""
}

// TestPhase3OfflineChatIdempotentE2E is gate criterion 1: a message
// sent while the recipient is offline is delivered from the
// database on reconnect, and a retried send — over REST and over
// WS — returns the original with exactly one row stored.
func TestPhase3OfflineChatIdempotentE2E(t *testing.T) {
	env := newP3Env(t)
	group := env.mustGroup(t, env.teacher, "p3-parent-a@example.test", "p3-parent2-a@example.test")

	// Parent is online for the first message, then goes offline.
	b := env.dial(t, env.parent, "")
	b.send(t, websocket.ClientMessage{Type: "subscribe", ConversationID: group.ID})
	a := env.dial(t, env.teacher, "")
	a.send(t, websocket.ClientMessage{Type: "subscribe", ConversationID: group.ID})
	m0, replay := env.mustMessage(t, env.teacher, group.ID, "first, while online", "gate-e2e-0")
	if replay {
		t.Fatal("first send reported a replay")
	}
	first := b.waitEvent(t, 5*time.Second, func(ev websocket.WebSocketEvent) bool {
		return ev.Type == "communication.message.created" && p3EventMessageID(ev) == m0.ID
	})
	if first.EventID == "" {
		t.Fatal("online delivery carried no event id")
	}
	_ = b.conn.Close()
	time.Sleep(200 * time.Millisecond)

	// Two messages while the parent is offline: REST only, no socket.
	m1, _ := env.mustMessage(t, env.teacher, group.ID, "second while offline", "gate-e2e-1")
	m2, _ := env.mustMessage(t, env.teacher, group.ID, "third while offline", "gate-e2e-2")
	if got := env.messageCount(t, group.ID); got != 3 {
		t.Fatalf("message rows after offline sends = %d, want 3", got)
	}

	// Reconnect with the last seen event id: exactly the two missed
	// events, in order, no duplicates, no replay of the first.
	b2 := env.dial(t, env.parent, "?last_event_id="+url.QueryEscape(first.EventID))
	got := []websocket.WebSocketEvent{}
	for i := 0; i < 2; i++ {
		got = append(got, b2.waitEvent(t, 5*time.Second, func(ev websocket.WebSocketEvent) bool {
			return ev.Type == "communication.message.created"
		}))
	}
	if p3EventMessageID(got[0]) != m1.ID || p3EventMessageID(got[1]) != m2.ID {
		t.Fatalf("replayed message ids = %q, %q, want %q, %q in order",
			p3EventMessageID(got[0]), p3EventMessageID(got[1]), m1.ID, m2.ID)
	}
	if got[0].EventID == got[1].EventID || got[0].EventID == first.EventID {
		t.Fatal("replay duplicated an event id")
	}

	// REST idempotency: the same key returns the original (200),
	// even with a different body — the key wins, nothing new stored.
	retry, wasReplay := env.mustMessage(t, env.teacher, group.ID, "a different body, same key", "gate-e2e-1")
	if !wasReplay {
		t.Fatal("REST retry of key gate-e2e-1 was not a replay (want 200)")
	}
	if retry.ID != m1.ID || retry.Body != m1.Body {
		t.Fatalf("REST retry returned %+v, want the original %q", retry, m1.ID)
	}
	if got := env.messageCount(t, group.ID); got != 3 {
		t.Fatalf("message rows after REST retry = %d, want 3", got)
	}

	// WS idempotency: the same send frame twice stores once, the
	// retrying connection gets the original event back, the peer
	// gets no second broadcast. Drain, let the relay settle
	// several poll ticks (50 ms each), drain again: the teacher's
	// socket already buffered the relayed m0/m1/m2 events, and
	// the first waitEvent below must see the new send, not a
	// stale replay. The new message is identified by a DB lookup
	// on its idempotency key, not by "any message.created".
	a.drain()
	time.Sleep(300 * time.Millisecond)
	a.drain()
	send := websocket.ClientMessage{Type: "send", ConversationID: group.ID, Body: "once only over ws", ClientIdempotencyKey: "gate-ws-1"}
	a.send(t, send)
	wsFirst := a.waitEvent(t, 5*time.Second, func(ev websocket.WebSocketEvent) bool {
		return ev.Type == "communication.message.created"
	})
	var wsMsgID string
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT id FROM messages WHERE conversation_id = $1 AND idempotency_key = 'gate-ws-1'`, group.ID).Scan(&wsMsgID); err != nil {
		t.Fatalf("look up WS-sent message by idempotency key: %v", err)
	}
	if p3EventMessageID(wsFirst) != wsMsgID {
		t.Fatalf("first WS event message = %q, want the new message %q (stale relayed event)", p3EventMessageID(wsFirst), wsMsgID)
	}
	a.send(t, send)
	wsRetry := a.waitEvent(t, 5*time.Second, func(ev websocket.WebSocketEvent) bool {
		return ev.Type == "communication.message.created"
	})
	if wsRetry.EventID != wsFirst.EventID || p3EventMessageID(wsRetry) != p3EventMessageID(wsFirst) {
		t.Fatalf("WS retry event = %+v, want the original %q", wsRetry, wsFirst.EventID)
	}
	b2.drain()
	select {
	case raw := <-b2.recv:
		t.Fatalf("peer received a second broadcast for the WS retry: %s", raw)
	case <-time.After(600 * time.Millisecond):
	}
	if got := env.messageCount(t, group.ID); got != 4 {
		t.Fatalf("message rows after WS retry = %d, want 4", got)
	}

	// The reconnected parent reads the full history over REST.
	// ListMessages returns newest first (created_at DESC), so
	// the WS message leads and m0 closes the page; then marks
	// it read from the newest message, and the stored status
	// becomes read.
	res := env.do(t, http.MethodGet, "/api/v1/communication/conversations/"+group.ID+"/messages", nil, env.parent, false)
	mustStatus(t, res, http.StatusOK, "list messages after reconnect")
	var list communication.MessageListResponse
	if err := json.Unmarshal(res.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode message list: %v", err)
	}
	if len(list.Data) != 4 || list.Data[0].ID != wsMsgID || list.Data[3].ID != m0.ID {
		t.Fatalf("message list = %d items, want 4 newest-first from %q to %q", len(list.Data), wsMsgID, m0.ID)
	}
	res = env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/read",
		map[string]any{"last_read_message_id": list.Data[0].ID}, env.parent, true)
	mustStatus(t, res, http.StatusOK, "mark read after reconnect")
	if got := env.messageStatus(t, list.Data[0].ID); got != "read" {
		t.Fatalf("message status after read = %q, want read", got)
	}
}

// TestPhase3RevocationBlocksPushAndSession is gate criterion 2,
// first half: a revoked device gets no push, a retried notification
// stores once, and a revoked identity session is refused by the
// WebSocket handshake, drops a live socket, and cannot refresh.
func TestPhase3RevocationBlocksPushAndSession(t *testing.T) {
	env := newP3Env(t)

	// Two devices for the parent; revoke one over HTTP.
	live := env.mustRegisterDevice(t, env.parent, "gate-install-live", "token-live")
	dead := env.mustRegisterDevice(t, env.parent, "gate-install-dead", "token-dead")
	res := env.do(t, http.MethodPost, "/api/v1/notifications/devices/"+dead.ID+"/revoke", nil, env.parent, true)
	mustStatus(t, res, http.StatusOK, "revoke device")
	if got := decodeInto[notifications.DeviceRegistration](t, res, "revoked device"); !got.IsRevoked {
		t.Fatalf("revoked device = %+v, want is_revoked true", got)
	}
	// A notification goes to the live device only: one attempt, one
	// delivery, no delivery row for the revoked device.
	n, report, err := env.notif.CreateNotification(context.Background(), env.tenantA,
		notifications.NotificationCreateRequest{UserID: env.users["p3-parent-a@example.test"], Category: notifications.CategorySystem, Title: "Hello", Body: "World"},
		"corr-gate-revoked")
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
	var rows int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM push_deliveries WHERE notification_id = $1 AND device_id = $2`, n.ID, dead.ID).Scan(&rows); err != nil || rows != 0 {
		t.Fatalf("delivery rows for revoked device = %d, %v, want 0", rows, err)
	}
	if got := env.outboxCount(t, env.tenantA, "notifications.notification.delivered"); got != 1 {
		t.Fatalf("notification.delivered events = %d, want 1", got)
	}

	// Retried notification with the same dedup key stores once.
	dedup := "gate-dedup-1"
	n1, _, err := env.notif.CreateNotification(context.Background(), env.tenantA,
		notifications.NotificationCreateRequest{UserID: env.users["p3-parent-a@example.test"], Category: notifications.CategorySystem, Title: "Dup", Body: "once", DedupKey: &dedup},
		"corr-gate-dedup-1")
	if err != nil {
		t.Fatalf("create dedup notification: %v", err)
	}
	n2, _, err := env.notif.CreateNotification(context.Background(), env.tenantA,
		notifications.NotificationCreateRequest{UserID: env.users["p3-parent-a@example.test"], Category: notifications.CategorySystem, Title: "Dup", Body: "once", DedupKey: &dedup},
		"corr-gate-dedup-2")
	if err != nil {
		t.Fatalf("retry dedup notification: %v", err)
	}
	if n2.ID != n1.ID {
		t.Fatalf("dedup retry id = %q, want the original %q", n2.ID, n1.ID)
	}
	var notifRows int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM notifications WHERE tenant_id = $1 AND user_id = $2 AND title = 'Dup'`,
		env.tenantA, env.users["p3-parent-a@example.test"]).Scan(&notifRows); err != nil || notifRows != 1 {
		t.Fatalf("dedup notification rows = %d, %v, want 1", notifRows, err)
	}

	// Revoke the teacher's session: the handshake is refused, a
	// live socket is dropped on revalidation, refresh fails 401.
	group := env.mustGroup(t, env.teacher, "p3-parent-a@example.test")
	revoke := func(c *p3Client) {
		t.Helper()
		auth, err := env.ident.LoadSession(context.Background(), c.rawToken)
		if err != nil {
			t.Fatalf("load session for revoke: %v", err)
		}
		if err := env.ident.RevokeSession(context.Background(), auth, c.sessionID, "gate revoke", ""); err != nil {
			t.Fatalf("revoke session: %v", err)
		}
	}
	other := env.login(t, "p3-teacher-a@example.test")
	wc := env.dial(t, other, "")
	wc.send(t, websocket.ClientMessage{Type: "subscribe", ConversationID: group.ID})
	revoke(other)
	wc.waitClosed(t, 5*time.Second)
	env.dialExpectError(t, other, "", http.StatusUnauthorized)
	if res := env.refresh(t, other); res.Code != http.StatusUnauthorized {
		t.Fatalf("refresh after session revoke = %d, want 401: %s", res.Code, res.Body.String())
	}
}

// TestPhase3DeviceRevokeBlocksRefresh asserts the Phase 4
// identity follow-up for limitation (b): a session bound to a
// device by device_id cannot refresh once that device is revoked.
// The refresh is rejected with 401 identity.refresh_revoked and
// the session is revoked; a session with no device link refreshes
// normally through the same revoke.
func TestPhase3DeviceRevokeBlocksRefresh(t *testing.T) {
	env := newP3Env(t)
	d := env.mustRegisterDevice(t, env.parent, "gate-install-refresh", "token-refresh")
	linked := env.loginWithDevice(t, "p3-parent-a@example.test", d.ID)
	var stored *string
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT device_id::text FROM sessions WHERE id = $1`, linked.sessionID).Scan(&stored); err != nil {
		t.Fatalf("read sessions.device_id: %v", err)
	}
	if stored == nil || *stored != d.ID {
		t.Fatalf("sessions.device_id = %v, want %q", stored, d.ID)
	}
	res := env.do(t, http.MethodPost, "/api/v1/notifications/devices/"+d.ID+"/revoke", nil, env.parent, true)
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
	if res := env.refresh(t, env.parent); res.Code != http.StatusOK {
		t.Fatalf("refresh without device link = %d, want 200: %s", res.Code, res.Body.String())
	}
}

// TestPhase3TypingPresenceNeverPersisted is gate criterion 3:
// typing/presence traffic writes no message rows and no outbox
// message events, and a per-conversation resume with
// after_message_id replays exactly the missed messages, in order.
func TestPhase3TypingPresenceNeverPersisted(t *testing.T) {
	env := newP3Env(t)
	group := env.mustGroup(t, env.teacher, "p3-parent-a@example.test")
	m0, _ := env.mustMessage(t, env.teacher, group.ID, "anchor", "gate-typing-0")

	a := env.dial(t, env.teacher, "")
	b := env.dial(t, env.parent, "")
	// Parent subscribes first; teacher subscribing after makes
	// the parent receive presence.online for the teacher. (The
	// reverse order races: whoever subscribes first broadcasts
	// to nobody.)
	b.send(t, websocket.ClientMessage{Type: "subscribe", ConversationID: group.ID})
	time.Sleep(200 * time.Millisecond)
	b.drain()
	a.send(t, websocket.ClientMessage{Type: "subscribe", ConversationID: group.ID})
	online := b.waitRawType(t, 5*time.Second, "presence.online")
	if data, ok := online["data"].(map[string]any); !ok || data["user_id"] != env.users["p3-teacher-a@example.test"] {
		t.Fatalf("presence.online frame = %v, want teacher-a online", online)
	}
	before := env.messageCount(t, group.ID)
	beforeOutbox := env.outboxCount(t, env.tenantA, "communication.message.created")
	a.send(t, websocket.ClientMessage{Type: "typing", ConversationID: group.ID})
	if got := b.waitRawType(t, 5*time.Second, "presence.typing"); got["conversation_id"] != group.ID {
		t.Fatalf("typing frame = %v, want conversation %q", got, group.ID)
	}
	// Presence traffic must not become a message, an outbox event,
	// or a row anywhere the messages table can see.
	time.Sleep(300 * time.Millisecond)
	if got := env.messageCount(t, group.ID); got != before {
		t.Fatalf("message rows after typing = %d, want %d", got, before)
	}
	if got := env.outboxCount(t, env.tenantA, "communication.message.created"); got != beforeOutbox {
		t.Fatalf("message.created outbox rows after typing = %d, want %d", got, beforeOutbox)
	}

	// Parent goes offline; one message is sent; resume with
	// after_message_id replays exactly that message, in order.
	// Settle the relay first (300 ms = several 50 ms poll
	// ticks): re-subscribing within one poll interval of the
	// send lets the relay broadcast m1 live in addition to the
	// explicit replay — the duplicate-delivery window (Finding 2).
	_ = b.conn.Close()
	time.Sleep(200 * time.Millisecond)
	m1, _ := env.mustMessage(t, env.teacher, group.ID, "missed while offline", "gate-typing-1")
	time.Sleep(300 * time.Millisecond)
	b2 := env.dial(t, env.parent, "")
	b2.send(t, websocket.ClientMessage{Type: "subscribe", ConversationID: group.ID, AfterMessageID: m0.ID})
	replayed := b2.waitEvent(t, 5*time.Second, func(ev websocket.WebSocketEvent) bool {
		return ev.Type == "communication.message.created"
	})
	if p3EventMessageID(replayed) != m1.ID {
		t.Fatalf("after_message_id replay = %q, want %q", p3EventMessageID(replayed), m1.ID)
	}
	b2.drain()
	select {
	case raw := <-b2.recv:
		var ev websocket.WebSocketEvent
		if err := json.Unmarshal(raw, &ev); err == nil && ev.Type == "communication.message.created" {
			t.Fatalf("replay delivered a second message event: %s", raw)
		}
	case <-time.After(600 * time.Millisecond):
	}
	if got := env.messageCount(t, group.ID); got != 2 {
		t.Fatalf("message rows after resume = %d, want 2", got)
	}
}

// TestPhase3TenantIsolationAllPaths is gate criterion 2, second
// half: every Phase 3 path denies cross-tenant and non-member
// access with 404 (never a leak), over REST and over WebSocket.
func TestPhase3TenantIsolationAllPaths(t *testing.T) {
	env := newP3Env(t)
	group := env.mustGroup(t, env.teacher, "p3-parent-a@example.test")
	m1, _ := env.mustMessage(t, env.teacher, group.ID, "tenant A secret", "gate-iso-1")
	// One attachment in tenant A, and one inbox notification for
	// the tenant A parent.
	res := env.do(t, http.MethodPost, "/api/v1/communication/conversations/"+group.ID+"/messages/"+m1.ID+"/attachments",
		map[string]any{"content_type": "image/png", "size_bytes": 1234}, env.teacher, true)
	mustStatus(t, res, http.StatusCreated, "create attachment")
	att := decodeInto[communication.Attachment](t, res, "attachment")
	n, _, err := env.notif.CreateNotification(context.Background(), env.tenantA,
		notifications.NotificationCreateRequest{UserID: env.users["p3-parent-a@example.test"], Category: notifications.CategorySystem, Title: "For A only", Body: "secret"},
		"corr-gate-iso")
	if err != nil {
		t.Fatalf("create notification: %v", err)
	}

	// Cross-tenant REST: 404 everywhere, never the row. Each POST
	// carries a body valid for its own endpoint: a strict decode
	// rejects an alien body with 400 before the membership check,
	// which would mask the isolation verdict.
	cases := []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/api/v1/communication/conversations/" + group.ID, nil},
		{http.MethodGet, "/api/v1/communication/conversations/" + group.ID + "/members", nil},
		{http.MethodGet, "/api/v1/communication/conversations/" + group.ID + "/messages", nil},
		{http.MethodPost, "/api/v1/communication/conversations/" + group.ID + "/messages",
			map[string]any{"body": "leak?", "client_idempotency_key": "gate-iso-x"}},
		{http.MethodGet, "/api/v1/communication/conversations/" + group.ID + "/messages/" + m1.ID, nil},
		{http.MethodGet, "/api/v1/communication/conversations/" + group.ID + "/messages/" + m1.ID + "/attachments", nil},
		{http.MethodGet, "/api/v1/communication/attachments/" + att.ID, nil},
		{http.MethodPost, "/api/v1/communication/conversations/" + group.ID + "/read",
			map[string]any{"last_read_message_id": m1.ID}},
		{http.MethodGet, "/api/v1/notifications/inbox/" + n.ID, nil},
	}
	for _, c := range cases {
		res := env.do(t, c.method, c.path, c.body, env.adminB, c.method == http.MethodPost)
		if res.Code != http.StatusNotFound {
			t.Fatalf("cross-tenant %s %s = %d, want 404: %s", c.method, c.path, res.Code, res.Body.String())
		}
		if strings.Contains(res.Body.String(), "tenant A secret") || strings.Contains(res.Body.String(), "For A only") {
			t.Fatalf("cross-tenant %s %s leaked content: %s", c.method, c.path, res.Body.String())
		}
	}
	// Cross-tenant inbox list and device list: no rows leak.
	res = env.do(t, http.MethodGet, "/api/v1/notifications/inbox", nil, env.adminB, false)
	mustStatus(t, res, http.StatusOK, "tenant B inbox list")
	if strings.Contains(res.Body.String(), n.ID) {
		t.Fatalf("tenant B inbox list contains tenant A notification %q", n.ID)
	}
	res = env.do(t, http.MethodGet, "/api/v1/notifications/devices", nil, env.adminB, false)
	mustStatus(t, res, http.StatusOK, "tenant B device list")
	var devs notifications.DeviceRegistrationListResponse
	if err := json.Unmarshal(res.Body.Bytes(), &devs); err != nil {
		t.Fatalf("decode tenant B device list: %v", err)
	}
	if len(devs.Data) != 0 {
		t.Fatalf("tenant B device list = %d rows, want 0", len(devs.Data))
	}
	// Same-tenant non-member: parent2 is in tenant A but not in
	// this group (teacher + parent only).
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/api/v1/communication/conversations/" + group.ID},
		{http.MethodGet, "/api/v1/communication/conversations/" + group.ID + "/messages"},
		{http.MethodPost, "/api/v1/communication/conversations/" + group.ID + "/messages"},
	} {
		body := any(nil)
		if c.method == http.MethodPost {
			body = map[string]any{"body": "leak?", "client_idempotency_key": "gate-iso-y"}
		}
		res := env.do(t, c.method, c.path, body, env.parent2, c.method == http.MethodPost)
		if res.Code != http.StatusNotFound {
			t.Fatalf("non-member %s %s = %d, want 404: %s", c.method, c.path, res.Code, res.Body.String())
		}
	}
	if got := env.messageCount(t, group.ID); got != 1 {
		t.Fatalf("message rows after isolation probes = %d, want 1", got)
	}

	// Cross-tenant WebSocket: subscribe and send are refused with
	// communication.not_found, a cross-tenant last_event_id is a
	// 400 before the upgrade, and a live cross-tenant socket
	// receives no replay of tenant A events.
	bad := env.dial(t, env.adminB, "")
	bad.send(t, websocket.ClientMessage{Type: "subscribe", ConversationID: group.ID})
	bad.waitError(t, 5*time.Second, "communication.not_found")
	bad.send(t, websocket.ClientMessage{Type: "send", ConversationID: group.ID, Body: "leak?", ClientIdempotencyKey: "gate-iso-z"})
	bad.waitError(t, 5*time.Second, "communication.not_found")
	// A good socket subscribes FIRST, then the anchor message is
	// sent, then the socket waits for it live: subscribing after
	// a message was created never delivers it (the relay already
	// routed it), so the old order timed out waiting for m1.
	good := env.dial(t, env.teacher, "")
	good.send(t, websocket.ClientMessage{Type: "subscribe", ConversationID: group.ID})
	anchorMsg, _ := env.mustMessage(t, env.teacher, group.ID, "ws anchor", "gate-iso-anchor")
	anchor := good.waitEvent(t, 5*time.Second, func(ev websocket.WebSocketEvent) bool {
		return ev.Type == "communication.message.created" && p3EventMessageID(ev) == anchorMsg.ID
	})
	env.dialExpectError(t, env.adminB, "?last_event_id="+url.QueryEscape(anchor.EventID), http.StatusBadRequest)
	// A tenant B socket that stays connected must hear nothing
	// about tenant A: send another A message and wait in silence.
	bad.drain()
	_, _ = env.mustMessage(t, env.teacher, group.ID, "second A secret", "gate-iso-2")
	bad.noEvent(t, 800*time.Millisecond, "communication.message.created")
}

// TestPhase3PresetRolesCanChat asserts the Phase 4 identity
// follow-up for limitation (a): the chat role presets now grant
// communication.conversation.read and the own-use notifications
// permissions, so preset-only roles can use chat, inbox,
// preferences, devices, and templates without an explicit grant.
func TestPhase3PresetRolesCanChat(t *testing.T) {
	env := newP3Env(t)
	for _, tc := range []struct {
		name string
		c    *p3Client
	}{
		{"preset teacher", env.presetT},
		{"preset institution_administrator", env.presetA},
	} {
		for _, path := range []string{
			"/api/v1/communication/conversations",
			"/api/v1/notifications/inbox",
			"/api/v1/notifications/preferences",
			"/api/v1/notifications/devices",
			"/api/v1/notifications/templates",
		} {
			res := env.do(t, http.MethodGet, path, nil, tc.c, false)
			if res.Code != http.StatusOK {
				t.Fatalf("%s GET %s = %d, want 200: %s", tc.name, path, res.Code, res.Body.String())
			}
		}
	}
	// The same paths succeed for the explicit-permission parent.
	for _, path := range []string{
		"/api/v1/communication/conversations",
		"/api/v1/notifications/inbox",
		"/api/v1/notifications/preferences",
		"/api/v1/notifications/devices",
		"/api/v1/notifications/templates",
	} {
		res := env.do(t, http.MethodGet, path, nil, env.parent, false)
		if res.Code != http.StatusOK {
			t.Fatalf("explicit-permission GET %s = %d, want 200: %s", path, res.Code, res.Body.String())
		}
	}
}

// TestPhase3ContractSpotCheck compares every Phase 3 OpenAPI path
// against the live routes: an unauthenticated request must get 401
// (route exists, auth enforced), never 404 (missing) or 405
// (wrong method). It also checks every Phase 3 event schema file
// carries the envelope with the matching event_type const, the
// health endpoint lists all three Phase 3 modules, and records the
// known drifts: the WS "send"/"error" frames and after_message_id
// are extensions the contract does not enumerate, and the planned
// finance stub has a contract path but no live route.
func TestPhase3ContractSpotCheck(t *testing.T) {
	env := newP3Env(t)

	// Health: 200, db ready, all three Phase 3 modules listed.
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
	for _, want := range []string{"communication", "notifications", "websocket"} {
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

	// Every Phase 3 contract path × method, unauthenticated: 401.
	doc := p3LoadOpenAPI(t)
	paths, ok := doc["paths"].(map[string]any)
	if !ok {
		t.Fatal("openapi.json has no paths object")
	}
	id := testUUID()
	sub := func(p string) string {
		for _, ph := range []string{"{conversationId}", "{messageId}", "{attachmentId}", "{blockedUserId}", "{userId}", "{notificationId}", "{templateId}", "{deviceId}"} {
			p = strings.ReplaceAll(p, ph, id)
		}
		return p
	}
	checked := 0
	for _, p := range sortedKeys(paths) {
		if !strings.HasPrefix(p, "/api/v1/communication") && !strings.HasPrefix(p, "/api/v1/notifications") && p != "/api/v1/ws" {
			continue
		}
		ops, ok := paths[p].(map[string]any)
		if !ok {
			t.Fatalf("path %s is not an object", p)
		}
		for _, method := range []string{"get", "post", "patch", "delete"} {
			if _, ok := ops[method]; !ok {
				continue
			}
			checked++
			if p == "/api/v1/ws" {
				env.dialExpectError(t, nil, "", http.StatusUnauthorized)
				continue
			}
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
	// 29 contract paths, 41 operations (openapi.json v0.5.0-phase5;
	// the Phase 3 spot-check pins the Phase 5 version now that the
	// contract moved on).
	if checked != 41 {
		t.Fatalf("checked Phase 3 operations = %d, want 41", checked)
	}

	// Every Phase 3 event schema file: envelope + event_type const.
	events := []string{
		"communication.conversation.created", "communication.message.created",
		"communication.message.deleted", "communication.message.edited",
		"communication.message.moderated", "communication.message.read",
		"notifications.delivery.failed", "notifications.device.invalidated",
		"notifications.device.registered", "notifications.device.revoked",
		"notifications.notification.created", "notifications.notification.delivered",
	}
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed to locate this test file")
	}
	eventsDir := filepath.Join(filepath.Dir(file), "..", "api", "events")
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
	}

	// Drift (recorded, not fixed here): the gateway's "send" /
	// "error" frames and after_message_id are extensions the
	// contract does not enumerate — the client-message enum is
	// subscribe/unsubscribe/typing/ack only.
	schemas, _ := doc["components"].(map[string]any)["schemas"].(map[string]any)
	cm, _ := schemas["WebSocketClientMessage"].(map[string]any)["properties"].(map[string]any)
	typ, _ := cm["type"].(map[string]any)
	enum, _ := typ["enum"].([]any)
	for _, v := range enum {
		if v == "send" {
			t.Fatal("contract WebSocketClientMessage enum now includes send; the extension drift is closed, update the gate doc")
		}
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

func p3LoadOpenAPI(t *testing.T) map[string]any {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime.Caller failed to locate this test file")
	}
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(file), "..", "api", "openapi", "openapi.json"))
	if err != nil {
		t.Fatalf("read openapi.json: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("parse openapi.json: %v", err)
	}
	if v, _ := doc["info"].(map[string]any)["version"].(string); v != "0.5.0-phase5" {
		t.Fatalf("openapi version = %q, want 0.5.0-phase5", v)
	}
	return doc
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if keys[j] < keys[i] {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	return keys
}
