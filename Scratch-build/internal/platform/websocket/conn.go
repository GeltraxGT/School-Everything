package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/communication"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// Conn is one authenticated WebSocket connection. It owns its
// socket, its bounded outbound queue, its subscriptions, and its
// per-connection frame budget. Presence and subscriptions live in
// the hub; the connection only tracks which conversations it
// subscribed to, so disconnect can clean up.
type Conn struct {
	gw        *Gateway
	ws        *websocket.Conn
	id        string
	userID    string
	tenantID  string
	sessionID string
	rawToken  string // held in memory only, for revalidation; never logged
	corrID    string

	mu   sync.Mutex // guards auth, subs, frames, lastTyping, delivered
	auth *identity.AuthContext
	subs map[string]bool

	// delivered maps event_id to whether this connection
	// received it live from the relay (true) or by an explicit
	// replay (false), in FIFO order. The replay path and the
	// relay's live broadcast overlap for events created between
	// a subscribe's replay snapshot and the relay's next poll;
	// this set is the single dedup point for that overlap. It
	// is split by source on purpose: a live broadcast must
	// never repeat anything the connection already saw, but an
	// explicit replay may re-send an event a previous replay
	// sent (the client asked again), and only skips events the
	// connection already got live.
	delivered      map[string]bool
	deliveredOrder []string

	frames     []time.Time // inbound frame timestamps, rolling minute
	lastTyping map[string]time.Time

	send   chan []byte
	done   chan struct{}
	closed bool
}

// newConn builds a connection over an upgraded socket. The id is
// a random hex string (ids.New, 32 hex chars); it is internal
// only, never exposed to clients.
func newConn(gw *Gateway, ws *websocket.Conn, auth *identity.AuthContext, rawToken, corrID string) *Conn {
	return &Conn{
		gw: gw, ws: ws,
		id:         newConnID(),
		userID:     auth.User.ID,
		tenantID:   auth.ActiveTenantID(),
		sessionID:  auth.Session.ID,
		rawToken:   rawToken,
		corrID:     corrID,
		auth:       auth,
		subs:       map[string]bool{},
		delivered:  map[string]bool{},
		lastTyping: map[string]time.Time{},
		send:       make(chan []byte, sendQueueSize),
		done:       make(chan struct{}),
	}
}

func newConnID() string {
	return ids.New()
}

// enqueue offers raw to the outbound queue. It never blocks: a
// full queue means a slow client, and the connection is closed
// (the write pump sees the closed flag) instead of stalling the
// server or other connections.
func (c *Conn) enqueue(raw []byte) {
	select {
	case c.send <- raw:
	default:
		c.close()
	}
}

// deliver enqueues one relay-broadcast frame, unless this
// connection already received the same event_id, live or by
// replay. An empty event_id skips the check and always
// enqueues: it marks a frame with no identity to dedup on.
// Error frames bypass deliver entirely and use enqueue: they
// carry no event_id.
func (c *Conn) deliver(eventID string, raw []byte) {
	if eventID != "" {
		c.mu.Lock()
		if c.delivered == nil {
			c.delivered = map[string]bool{}
		}
		if _, seen := c.delivered[eventID]; seen {
			c.mu.Unlock()
			return
		}
		c.recordDeliveredLocked(eventID, true)
		c.mu.Unlock()
	}
	c.enqueue(raw)
}

// deliverReplay enqueues one explicitly replayed event, unless
// this connection already received it live from the relay. A
// replay may re-send an event a previous replay sent: the
// client asked for it again, explicitly. It records the event
// as replayed, so a later live broadcast of it is still
// deduped by deliver.
func (c *Conn) deliverReplay(e WebSocketEvent) {
	if e.EventID != "" {
		c.mu.Lock()
		if c.delivered == nil {
			c.delivered = map[string]bool{}
		}
		if live, seen := c.delivered[e.EventID]; seen && live {
			c.mu.Unlock()
			return
		}
		c.recordDeliveredLocked(e.EventID, false)
		c.mu.Unlock()
	}
	c.enqueue(marshal(e))
}

// recordDeliveredLocked records eventID with its source. The
// caller holds c.mu. The set is bounded: the oldest entry is
// evicted past maxDeliveredIDs, so a long-lived connection
// cannot grow memory without bound. Replay is capped at
// ReplayLimit (100), so a window far above that can never hide
// a genuine replay.
func (c *Conn) recordDeliveredLocked(eventID string, live bool) {
	if len(c.deliveredOrder) >= maxDeliveredIDs {
		delete(c.delivered, c.deliveredOrder[0])
		c.deliveredOrder = c.deliveredOrder[1:]
	}
	c.delivered[eventID] = live
	c.deliveredOrder = append(c.deliveredOrder, eventID)
}

// close terminates the connection once: it closes the socket and
// the done channel, removes the connection from the hub, and
// broadcasts presence.offline for conversations the user has now
// left entirely. It is safe to call from any goroutine.
func (c *Conn) close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	close(c.done)
	convs := make([]string, 0, len(c.subs))
	for convID := range c.subs {
		convs = append(convs, convID)
	}
	c.mu.Unlock()
	if c.ws != nil {
		_ = c.ws.Close()
	}
	left := c.gw.hub.remove(c, convs)
	for _, convID := range left {
		c.broadcastPresence(convID, "presence.offline")
	}
}

// writePump drains the outbound queue onto the socket, pings on
// schedule, and revalidates the session. It exits when the
// connection closes or a write fails.
func (c *Conn) writePump() {
	ping := time.NewTicker(pingInterval)
	revalidate := time.NewTicker(c.gw.cfg.RevalidateInterval)
	defer func() {
		ping.Stop()
		revalidate.Stop()
		c.close()
	}()
	for {
		select {
		case <-c.done:
			return
		case raw, ok := <-c.send:
			if !ok {
				return
			}
			_ = c.ws.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.ws.WriteMessage(websocket.TextMessage, raw); err != nil {
				return
			}
		case <-ping.C:
			_ = c.ws.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.ws.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		case <-revalidate.C:
			if !c.revalidate() {
				// Session revoked or expired while connected:
				// tell the client why, then drop the socket.
				c.enqueue(errorBytes("identity.unauthenticated", "session is no longer valid", ""))
				c.close()
				return
			}
		}
	}
}

// revalidate reloads the session from identity. A revoked or
// expired session fails LoadSession, and the connection must not
// stay open. A reloaded session refreshes memberships, so a
// permission change mid-connection takes effect on the next
// frame. The raw token is only ever passed to LoadSession.
func (c *Conn) revalidate() bool {
	auth, err := c.gw.auth.LoadSession(context.Background(), c.rawToken)
	if err != nil {
		return false
	}
	if auth.User.ID != c.userID || auth.ActiveTenantID() != c.tenantID {
		return false
	}
	c.mu.Lock()
	c.auth = auth
	c.mu.Unlock()
	return true
}

// readPump reads client frames until the socket closes or a
// protocol violation occurs. It enforces the read size limit and
// the pong deadline, and dispatches each frame.
func (c *Conn) readPump() {
	defer c.close()
	c.ws.SetReadLimit(maxFrameBytes)
	_ = c.ws.SetReadDeadline(time.Now().Add(pongWait))
	c.ws.SetPongHandler(func(string) error {
		_ = c.ws.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})
	for {
		_, raw, err := c.ws.ReadMessage()
		if err != nil {
			return
		}
		_ = c.ws.SetReadDeadline(time.Now().Add(pongWait))
		if !c.allowFrame() {
			c.enqueue(errorBytes("websocket.rate_limited", "too many frames; slow down and reconnect", ""))
			c.close()
			return
		}
		if !c.dispatch(raw) {
			return
		}
	}
}

// allowFrame enforces the per-connection frame budget: 120
// frames per rolling minute. Sends are additionally bounded by
// the communication service's 30/min sender limit.
func (c *Conn) allowFrame() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	cutoff := now.Add(-time.Minute)
	kept := c.frames[:0]
	for _, t := range c.frames {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= maxFramesPerMinute {
		c.frames = kept
		return false
	}
	c.frames = append(kept, now)
	return true
}

// dispatch handles one client frame. It returns false when the
// connection must close.
func (c *Conn) dispatch(raw []byte) bool {
	var msg ClientMessage
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&msg); err != nil {
		c.enqueue(errorBytes("websocket.validation_failed", "frame is not a valid client message", ""))
		return true
	}
	ctx := context.Background()
	switch msg.Type {
	case "subscribe":
		return c.onSubscribe(ctx, msg)
	case "unsubscribe":
		return c.onUnsubscribe(ctx, msg)
	case "typing":
		return c.onTyping(ctx, msg)
	case "ack":
		return c.onAck(ctx, msg)
	case "send":
		return c.onSend(ctx, msg)
	default:
		c.enqueue(errorBytes("websocket.validation_failed", "unknown frame type", msg.ConversationID))
		return true
	}
}

// currentAuth returns the latest revalidated AuthContext.
func (c *Conn) currentAuth() *identity.AuthContext {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.auth
}

// isMember checks conversation membership through the
// communication service (exported interface only). A non-member
// — including a cross-tenant conversation id — gets an error, so
// membership can never be probed through the gateway.
func (c *Conn) isMember(ctx context.Context, auth *identity.AuthContext, convID string) bool {
	if convID == "" {
		return false
	}
	_, err := c.gw.comm.GetConversation(ctx, auth, convID)
	return err == nil
}

// onSubscribe authorizes the subscription and records it. A
// non-member gets an error frame and no events, never the
// messages. A subscribe may carry after_message_id: the server
// then replays missed messages for that conversation from the
// database, in order, before live delivery resumes.
func (c *Conn) onSubscribe(ctx context.Context, msg ClientMessage) bool {
	auth := c.currentAuth()
	if !c.isMember(ctx, auth, msg.ConversationID) {
		c.enqueue(errorBytes("communication.not_found", "conversation was not found", msg.ConversationID))
		return true
	}
	c.mu.Lock()
	already := c.subs[msg.ConversationID]
	c.subs[msg.ConversationID] = true
	c.mu.Unlock()
	if !already {
		if first := c.gw.hub.subscribe(c, msg.ConversationID); first {
			c.broadcastPresence(msg.ConversationID, "presence.online")
		}
	}
	if msg.AfterMessageID != "" {
		events, err := c.gw.replayMessagesAfter(ctx, auth, msg.ConversationID, msg.AfterMessageID)
		if err != nil {
			c.enqueue(errorBytes("websocket.internal", "replay failed", msg.ConversationID))
			return true
		}
		for _, e := range events {
			c.deliverReplay(e)
		}
	}
	return true
}

// onUnsubscribe drops a subscription and its presence.
func (c *Conn) onUnsubscribe(ctx context.Context, msg ClientMessage) bool {
	c.mu.Lock()
	had := c.subs[msg.ConversationID]
	delete(c.subs, msg.ConversationID)
	c.mu.Unlock()
	if had {
		if last := c.gw.hub.unsubscribe(c, msg.ConversationID); last {
			c.broadcastPresence(msg.ConversationID, "presence.offline")
		}
	}
	return true
}

// onTyping broadcasts an ephemeral typing indicator to the other
// members subscribed to the conversation. It is never persisted:
// no message row, no outbox event, no replay. Frames faster than
// one per 2s per conversation are dropped silently.
func (c *Conn) onTyping(ctx context.Context, msg ClientMessage) bool {
	auth := c.currentAuth()
	if !c.isMember(ctx, auth, msg.ConversationID) {
		c.enqueue(errorBytes("communication.not_found", "conversation was not found", msg.ConversationID))
		return true
	}
	c.mu.Lock()
	last, ok := c.lastTyping[msg.ConversationID]
	now := time.Now()
	if ok && now.Sub(last) < typingMinInterval {
		c.mu.Unlock()
		return true
	}
	c.lastTyping[msg.ConversationID] = now
	c.mu.Unlock()
	convID := msg.ConversationID
	ev := WebSocketEvent{
		EventID: "typing:" + c.userID + ":" + convID + ":" + now.Format("20060102150405.000000"),
		Type:    "presence.typing", TenantID: c.tenantID, ConversationID: &convID,
		OccurredAt: now.UTC(), CorrelationID: msg.CorrelationID,
		Data: map[string]any{"user_id": c.userID, "conversation_id": convID},
	}
	c.gw.hub.broadcastConversation(c.tenantID, convID, ev.EventID, marshal(ev), c.id)
	return true
}

// onAck marks a message delivered when a connected recipient
// acks its message.created event. The ack names the outbox
// event_id; the gateway resolves it, verifies membership and
// that the acker is not the sender, and flips sent -> delivered.
// Acks for other event types, or from the sender, are no-ops.
func (c *Conn) onAck(ctx context.Context, msg ClientMessage) bool {
	auth := c.currentAuth()
	if msg.EventID == "" {
		c.enqueue(errorBytes("websocket.validation_failed", "event_id is required for ack", ""))
		return true
	}
	e, err := c.gw.outboxEventByID(ctx, c.tenantID, msg.EventID)
	if err != nil {
		c.enqueue(errorBytes("websocket.validation_failed", "event_id does not name an event in this tenant", ""))
		return true
	}
	if e.EventType != "communication.message.created" {
		return true
	}
	convID, _ := e.Payload["conversation_id"].(string)
	messageID, _ := e.Payload["message_id"].(string)
	if convID == "" || messageID == "" {
		return true
	}
	m, err := c.gw.comm.GetMessage(ctx, auth, convID, messageID)
	if err != nil {
		// Not a member (or it vanished): never confirm or deny.
		return true
	}
	if m.SenderUserID == c.userID {
		return true // the sender cannot mark their own message delivered
	}
	if err := c.gw.markDelivered(ctx, c.tenantID, convID, messageID, c.userID); err != nil {
		c.gw.warn("websocket.ack_failed", "error", err)
	}
	return true
}

// onSend persists a message through the communication service —
// the same transaction + outbox + idempotency path as REST — and
// lets the relay deliver it to subscribers. The gateway never
// writes a message row itself. A replayed send (same
// idempotency key) returns the original message: the relay has
// already delivered its event, so the gateway sends the original
// event directly to this connection only.
func (c *Conn) onSend(ctx context.Context, msg ClientMessage) bool {
	auth := c.currentAuth()
	if msg.ConversationID == "" {
		c.enqueue(errorBytes("communication.validation_failed", "conversation_id is required", ""))
		return true
	}
	req := communication.MessageCreateRequest{
		Body: msg.Body, ReplyToMessageID: msg.ReplyToMessageID,
		ClientIdempotencyKey: msg.ClientIdempotencyKey,
	}
	corrID := msg.CorrelationID
	if corrID == "" {
		corrID = c.corrID
	}
	m, replay, err := c.gw.comm.SendMessage(ctx, auth, msg.ConversationID, req, "", corrID)
	if err != nil {
		c.enqueue(errorBytes(appErrorCode(err), appErrorMessage(err), msg.ConversationID))
		return true
	}
	if replay {
		// The original event already went out through the relay;
		// hand it to this connection only, so the retry still
		// gets its confirmation without a duplicate broadcast.
		if id, at, err := c.gw.eventForMessage(ctx, c.tenantID, m.ID); err == nil {
			cid := m.ConversationID
			// A direct answer to the client's repeated send
			// frame, not a broadcast: the retrying connection
			// gets the original event back even though it
			// already saw it live, so this bypasses the dedup
			// in deliver on purpose.
			c.enqueue(marshal(WebSocketEvent{
				EventID: id, Type: "communication.message.created",
				TenantID: c.tenantID, ConversationID: &cid,
				OccurredAt: at, CorrelationID: corrID,
				Data: map[string]any{
					"conversation_id": m.ConversationID, "message_id": m.ID,
					"sender_user_id": m.SenderUserID,
				},
			}))
		}
	}
	return true
}

// broadcastPresence sends a presence event to the other members
// subscribed to a conversation. Presence is ephemeral: in memory
// only, dropped on disconnect, never replayed.
func (c *Conn) broadcastPresence(convID, eventType string) {
	now := time.Now().UTC()
	ev := WebSocketEvent{
		EventID: "presence:" + c.userID + ":" + convID + ":" + now.Format("20060102150405.000000"),
		Type:    eventType, TenantID: c.tenantID, ConversationID: &convID,
		OccurredAt: now, CorrelationID: "",
		Data: map[string]any{"user_id": c.userID, "conversation_id": convID},
	}
	c.gw.hub.broadcastConversation(c.tenantID, convID, ev.EventID, marshal(ev), c.id)
}

// appErrorCode extracts the domain error code, or a generic one.
func appErrorCode(err error) string {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return "websocket.internal"
}

// appErrorMessage extracts the domain error message, or a
// generic one. The message never carries a secret.
func appErrorMessage(err error) string {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		return appErr.Message
	}
	return "internal error"
}
