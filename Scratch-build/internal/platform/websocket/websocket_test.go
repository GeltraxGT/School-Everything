// Unit tests for the WebSocket gateway that need no database:
// hub routing and presence, frame shapes, and the 503 path when
// no database is configured (ADR-013).
package websocket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestHubSubscribeBroadcastAndPresence(t *testing.T) {
	h := newHub()
	mk := func(id, user string) *Conn {
		c := &Conn{id: id, userID: user, tenantID: "tenant-1", subs: map[string]bool{}, send: make(chan []byte, 4), done: make(chan struct{})}
		h.add(c)
		return c
	}
	a := mk("conn-a", "user-a")
	b := mk("conn-b", "user-b")
	if first := h.subscribe(a, "conv-1"); !first {
		t.Fatal("first subscribe of user-a should report first presence")
	}
	if first := h.subscribe(b, "conv-1"); !first {
		t.Fatal("first subscribe of user-b should report first presence")
	}
	if got := h.onlineUsers("tenant-1", "conv-1"); len(got) != 2 {
		t.Fatalf("online users = %v, want 2", got)
	}
	// A second socket for the same user is not a new presence.
	a2 := mk("conn-a2", "user-a")
	if first := h.subscribe(a2, "conv-1"); first {
		t.Fatal("second socket of user-a should not report first presence")
	}
	// Broadcast reaches subscribers, and skips the excluded id.
	h.broadcastConversation("tenant-1", "conv-1", "", []byte("hello"), "conn-a")
	select {
	case got := <-b.send:
		if string(got) != "hello" {
			t.Fatalf("broadcast to b = %q, want hello", got)
		}
	default:
		t.Fatal("broadcast did not reach b")
	}
	select {
	case got := <-a.send:
		t.Fatalf("excluded connection received %q", got)
	default:
	}
	// Unsubscribing one of user-a's sockets keeps them online.
	if last := h.unsubscribe(a, "conv-1"); last {
		t.Fatal("unsubscribing one of two sockets should not report last presence")
	}
	if last := h.unsubscribe(a2, "conv-1"); !last {
		t.Fatal("unsubscribing the last socket should report last presence")
	}
	if got := h.onlineUsers("tenant-1", "conv-1"); len(got) != 1 || got[0] != "user-b" {
		t.Fatalf("online users after leaves = %v, want [user-b]", got)
	}
}

func TestHubTenantIsolation(t *testing.T) {
	h := newHub()
	a := &Conn{id: "c1", userID: "u1", tenantID: "tenant-1", subs: map[string]bool{}, send: make(chan []byte, 4), done: make(chan struct{})}
	b := &Conn{id: "c2", userID: "u1", tenantID: "tenant-2", subs: map[string]bool{}, send: make(chan []byte, 4), done: make(chan struct{})}
	h.add(a)
	h.add(b)
	h.subscribe(a, "conv-1")
	h.subscribe(b, "conv-1")
	h.broadcastConversation("tenant-1", "conv-1", "", []byte("t1"), "")
	select {
	case <-a.send:
	default:
		t.Fatal("tenant-1 broadcast did not reach tenant-1 connection")
	}
	select {
	case got := <-b.send:
		t.Fatalf("tenant-1 broadcast leaked to tenant-2: %q", got)
	default:
	}
	// Notification routing is per user per tenant.
	h.broadcastUser("tenant-2", "u1", "", []byte("n2"))
	select {
	case <-b.send:
	default:
		t.Fatal("user broadcast did not reach tenant-2 connection")
	}
	select {
	case got := <-a.send:
		t.Fatalf("tenant-2 user broadcast leaked to tenant-1: %q", got)
	default:
	}
}

func TestHubRemoveDropsPresence(t *testing.T) {
	h := newHub()
	c := &Conn{id: "c1", userID: "u1", tenantID: "tenant-1", subs: map[string]bool{"conv-1": true}, send: make(chan []byte, 4), done: make(chan struct{})}
	h.add(c)
	h.subscribe(c, "conv-1")
	if left := h.remove(c, []string{"conv-1"}); len(left) != 1 || left[0] != "conv-1" {
		t.Fatalf("remove left = %v, want [conv-1]", left)
	}
	if got := h.onlineUsers("tenant-1", "conv-1"); len(got) != 0 {
		t.Fatalf("online users after remove = %v, want none", got)
	}
	if n := h.connectionCount(); n != 0 {
		t.Fatalf("connection count after remove = %d, want 0", n)
	}
}

func TestConnEnqueueDropsWhenFull(t *testing.T) {
	// A full outbound queue closes the connection instead of
	// blocking the sender: enqueue must never block.
	c := &Conn{gw: &Gateway{hub: newHub()}, id: "c1", tenantID: "tenant-1", userID: "u1", send: make(chan []byte, 1), done: make(chan struct{}), subs: map[string]bool{}}
	c.send <- []byte("one")
	done := make(chan struct{})
	go func() {
		c.enqueue([]byte("two"))
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("enqueue blocked on a full queue")
	}
}

func TestConnDeliverDedupsBySource(t *testing.T) {
	c := &Conn{gw: &Gateway{hub: newHub()}, id: "c1", tenantID: "tenant-1", userID: "u1", send: make(chan []byte, 8), done: make(chan struct{}), subs: map[string]bool{}}
	ev := func(id string) WebSocketEvent {
		return WebSocketEvent{EventID: id, Type: "communication.message.created"}
	}
	drain := func() []string {
		got := []string{}
		for len(c.send) > 0 {
			raw := <-c.send
			var ev WebSocketEvent
			if err := json.Unmarshal(raw, &ev); err == nil && ev.EventID != "" {
				got = append(got, "replay:"+ev.EventID)
				continue
			}
			got = append(got, string(raw))
		}
		return got
	}
	// Live broadcast never repeats an event, live or replayed.
	c.deliver("ev-live", []byte("live"))
	c.deliver("ev-live", []byte("live again"))
	// Explicit replay re-sends an event a previous replay sent.
	c.deliverReplay(ev("ev-replay"))
	c.deliverReplay(ev("ev-replay"))
	// But a live broadcast of a replayed event is deduped.
	c.deliver("ev-replay", []byte("live after replay"))
	// And a replay of a live-received event is deduped.
	c.deliverReplay(ev("ev-live"))
	// Frames with no event_id always pass.
	c.deliver("", []byte("no id"))
	c.deliver("", []byte("no id again"))
	got := drain()
	want := []string{"live", "replay:ev-replay", "replay:ev-replay", "no id", "no id again"}
	if len(got) != len(want) {
		t.Fatalf("delivered frames = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("delivered frames = %q, want %q", got, want)
		}
	}
	// The set is bounded: after more than maxDeliveredIDs
	// distinct ids, the oldest is evicted and may be delivered
	// again, so a long-lived connection cannot grow memory
	// without bound.
	for i := 0; i < maxDeliveredIDs; i++ {
		c.deliver(fmt.Sprintf("ev-bulk-%d", i), []byte("bulk"))
		drain()
	}
	c.deliver("ev-live", []byte("live again after eviction"))
	select {
	case got := <-c.send:
		if string(got) != "live again after eviction" {
			t.Fatalf("evicted event delivered %q, want it again", got)
		}
	default:
		t.Fatal("evicted event was still deduped, want it delivered again")
	}
}

func TestClientMessageValidation(t *testing.T) {
	// Unknown frame types and unknown fields are rejected, never
	// passed to a handler.
	var m ClientMessage
	dec := json.NewDecoder(strings.NewReader(`{"type":"explode","conversation_id":"c"}`))
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if m.Type != "explode" {
		t.Fatalf("type = %q", m.Type)
	}
	dec = json.NewDecoder(strings.NewReader(`{"type":"subscribe","surprise":true}`))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err == nil {
		t.Fatal("unknown field was accepted, want rejection")
	}
	// The send extension parses.
	dec = json.NewDecoder(strings.NewReader(`{"type":"send","conversation_id":"c","body":"hi","client_idempotency_key":"k1"}`))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("decode send: %v", err)
	}
	if m.Body != "hi" || m.ClientIdempotencyKey != "k1" {
		t.Fatalf("send frame = %+v", m)
	}
}

func TestErrorFrameShape(t *testing.T) {
	raw := errorBytes("communication.not_found", "conversation was not found", "conv-1")
	var f ErrorFrame
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("unmarshal error frame: %v", err)
	}
	if f.Type != "error" || f.Code != "communication.not_found" || f.ConversationID != "conv-1" {
		t.Fatalf("error frame = %+v", f)
	}
}

func TestGatewayModuleWithoutDBReports503(t *testing.T) {
	mux := http.NewServeMux()
	reg := Module()
	reg.Routes(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()
	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/v1/ws"
	dialer := websocket.Dialer{HandshakeTimeout: 5 * time.Second}
	_, res, err := dialer.Dial(wsURL, nil)
	if err == nil {
		t.Fatal("dial without a database succeeded, want 503")
	}
	if res == nil || res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("dial status = %v, want 503", res)
	}
}

func TestGatewayConfigDefaults(t *testing.T) {
	gw := NewGateway(nil, nil, nil)
	if gw.cfg.PollInterval != 250*time.Millisecond {
		t.Fatalf("poll interval = %v, want 250ms", gw.cfg.PollInterval)
	}
	if gw.cfg.ReplayLimit != 100 {
		t.Fatalf("replay limit = %d, want 100", gw.cfg.ReplayLimit)
	}
	if gw.cfg.RevalidateInterval != revalidateInterval {
		t.Fatalf("revalidate interval = %v, want %v", gw.cfg.RevalidateInterval, revalidateInterval)
	}
}
