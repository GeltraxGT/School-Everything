package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// deliverableEventTypes are the outbox event types the gateway
// forwards to WebSocket clients. The set is exactly the
// WebSocketEvent enum in the contract: communication conversation
// and message events plus notification events. Other domain events
// (identity, academics, ...) are never broadcast here; clients
// learn about them over REST.
var deliverableEventTypes = map[string]bool{
	"communication.conversation.created":   true,
	"communication.message.created":        true,
	"communication.message.edited":         true,
	"communication.message.deleted":        true,
	"communication.message.read":           true,
	"notifications.notification.created":   true,
	"notifications.notification.delivered": true,
}

// outboxEvent is one outbox_events row as the relay reads it.
type outboxEvent struct {
	RowID         string
	EventID       string
	EventType     string
	TenantID      string
	OccurredAt    time.Time
	CorrelationID string
	Payload       map[string]any
}

// toWebSocketEvent converts an outbox row to a contract frame.
// Conversation events carry their conversation_id; notification
// events carry none (null).
func (e outboxEvent) toWebSocketEvent() WebSocketEvent {
	var convID *string
	if v, ok := e.Payload["conversation_id"].(string); ok && v != "" {
		c := v
		convID = &c
	}
	return WebSocketEvent{
		EventID: e.EventID, Type: e.EventType, TenantID: e.TenantID,
		ConversationID: convID, OccurredAt: e.OccurredAt,
		CorrelationID: e.CorrelationID, Data: e.Payload,
	}
}

// scanOutboxRow scans one relay row.
func scanOutboxRow(row pgx.Row) (outboxEvent, error) {
	var e outboxEvent
	var raw json.RawMessage
	err := row.Scan(&e.RowID, &e.EventID, &e.EventType, &e.TenantID,
		&e.OccurredAt, &e.CorrelationID, &raw)
	if err != nil {
		return e, err
	}
	e.Payload = map[string]any{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &e.Payload); err != nil {
			return e, fmt.Errorf("websocket: decode outbox payload: %w", err)
		}
	}
	return e, nil
}

const outboxColumns = `id::text, event_id, event_type, tenant_id,
	occurred_at, correlation_id, payload`

// relayCursor is the (occurred_at, id) position of the last
// outbox row the relay has processed. Outbox rows are ordered by
// (occurred_at, id), so the cursor advances monotonically and no
// event is ever delivered twice by one gateway process.
type relayCursor struct {
	occurredAt time.Time
	rowID      string
}

// initCursor positions the relay at the newest outbox row: the
// gateway delivers live events only on start, never a backlog
// blast. Reconnect recovery is the client's job, via
// last_event_id.
func (g *Gateway) initCursor(ctx context.Context) error {
	var at time.Time
	var id string
	err := g.db.Pool().QueryRow(ctx,
		`SELECT occurred_at, id::text FROM outbox_events
		 ORDER BY occurred_at DESC, id DESC LIMIT 1`).Scan(&at, &id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			g.mu.Lock()
			g.cursor = relayCursor{occurredAt: time.Now().UTC(), rowID: "00000000-0000-0000-0000-000000000000"}
			g.mu.Unlock()
			return nil
		}
		return fmt.Errorf("websocket: init relay cursor: %w", err)
	}
	g.mu.Lock()
	g.cursor = relayCursor{occurredAt: at, rowID: id}
	g.mu.Unlock()
	return nil
}

// pollOnce fetches outbox rows after the cursor (all tenants,
// oldest first) and hands deliverable ones to the hub. The poll
// is status-independent: relayed, pending, and dead rows are all
// read, because the gateway's job is delivery, not relay
// bookkeeping. Events for conversations no client subscribes to
// are dropped silently.
func (g *Gateway) pollOnce(ctx context.Context) error {
	g.mu.RLock()
	cur := g.cursor
	g.mu.RUnlock()
	rows, err := g.db.Pool().Query(ctx,
		`SELECT `+outboxColumns+` FROM outbox_events
		 WHERE (occurred_at, id) > ($1, $2::uuid)
		 ORDER BY occurred_at ASC, id ASC LIMIT 200`,
		cur.occurredAt, cur.rowID)
	if err != nil {
		return fmt.Errorf("websocket: poll outbox: %w", err)
	}
	defer rows.Close()
	var last relayCursor
	count := 0
	for rows.Next() {
		e, err := scanOutboxRow(rows)
		if err != nil {
			return err
		}
		last = relayCursor{occurredAt: e.OccurredAt, rowID: e.RowID}
		count++
		if deliverableEventTypes[e.EventType] {
			g.routeEvent(e)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("websocket: poll outbox rows: %w", err)
	}
	if count > 0 {
		g.mu.Lock()
		g.cursor = last
		g.mu.Unlock()
	}
	return nil
}

// routeEvent fans one outbox event out to the connections that
// may receive it. Conversation events go to subscribers of that
// conversation; notification events go to the recipient user's
// connections. The hub enforces tenant scoping: a connection only
// ever receives events for its own session tenant.
func (g *Gateway) routeEvent(e outboxEvent) {
	raw := marshal(e.toWebSocketEvent())
	if convID, ok := e.Payload["conversation_id"].(string); ok && convID != "" {
		g.hub.broadcastConversation(e.TenantID, convID, e.EventID, raw, "")
		return
	}
	if userID, ok := e.Payload["user_id"].(string); ok && userID != "" {
		g.hub.broadcastUser(e.TenantID, userID, e.EventID, raw)
	}
}

// relayLoop polls until ctx is cancelled. A transient poll error
// is logged and retried on the next tick; it never kills the
// loop, because a dead relay would silently drop live delivery.
func (g *Gateway) relayLoop(ctx context.Context) {
	ticker := time.NewTicker(g.cfg.PollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := g.pollOnce(ctx); err != nil && ctx.Err() == nil {
				g.warn("websocket.relay_error", "error", err)
			}
		}
	}
}

// anchorByEventID loads one outbox row by its public event_id,
// tenant-scoped. A missing or cross-tenant id is an error the
// caller turns into a 400 before the upgrade.
func (g *Gateway) anchorByEventID(ctx context.Context, tenantID, eventID string) (outboxEvent, error) {
	e, err := scanOutboxRow(g.db.Pool().QueryRow(ctx,
		`SELECT `+outboxColumns+` FROM outbox_events
		 WHERE event_id = $1 AND tenant_id = $2`, eventID, tenantID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return e, errGateway("websocket.validation_failed", 400, "last_event_id does not name an event in this tenant")
		}
		return e, fmt.Errorf("websocket: find anchor event: %w", err)
	}
	return e, nil
}

// replayAfter returns deliverable outbox events for tenantID
// after anchor, oldest first, capped at replayLimit. Each event
// is membership-checked against the communication service: a
// client only replays events for conversations it belongs to.
// Notification events are replayed only to their recipient.
func (g *Gateway) replayAfter(ctx context.Context, auth *identity.AuthContext, anchor outboxEvent) ([]outboxEvent, error) {
	tenantID := auth.ActiveTenantID()
	rows, err := g.db.Pool().Query(ctx,
		`SELECT `+outboxColumns+` FROM outbox_events
		 WHERE tenant_id = $1 AND (occurred_at, id) > ($2, $3::uuid)
		 ORDER BY occurred_at ASC, id ASC LIMIT $4`,
		tenantID, anchor.OccurredAt, anchor.RowID, g.cfg.ReplayLimit)
	if err != nil {
		return nil, fmt.Errorf("websocket: replay outbox: %w", err)
	}
	defer rows.Close()
	out := []outboxEvent{}
	for rows.Next() {
		e, err := scanOutboxRow(rows)
		if err != nil {
			return nil, err
		}
		if !deliverableEventTypes[e.EventType] {
			continue
		}
		if convID, ok := e.Payload["conversation_id"].(string); ok && convID != "" {
			if _, err := g.comm.GetConversation(ctx, auth, convID); err != nil {
				continue // not a member (or it vanished): skip, never leak
			}
		}
		if userID, ok := e.Payload["user_id"].(string); ok && userID != "" {
			if userID != auth.User.ID {
				continue
			}
		}
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("websocket: replay outbox rows: %w", err)
	}
	return out, nil
}

// replayMessagesAfter replays persisted messages of one
// conversation after a message id, oldest first, from the
// database through the communication service (ListMessages with
// after). Each message is wrapped in its original message.created
// outbox event so the client sees the same event_id it would
// have received live; a message whose outbox row is somehow
// missing gets a synthetic "replay:"+messageID id, which can
// never collide with a real event_id.
func (g *Gateway) replayMessagesAfter(ctx context.Context, auth *identity.AuthContext, convID, afterMessageID string) ([]WebSocketEvent, error) {
	list, err := g.comm.ListMessages(ctx, auth, convID, "", afterMessageID, 1, g.cfg.ReplayLimit)
	if err != nil {
		return nil, err
	}
	// ListMessages returns newest first; replay must be in order.
	out := make([]WebSocketEvent, 0, len(list.Data))
	for i := len(list.Data) - 1; i >= 0; i-- {
		m := list.Data[i]
		eventID := "replay:" + m.ID
		occurredAt := m.CreatedAt
		if id, at, err := g.eventForMessage(ctx, auth.ActiveTenantID(), m.ID); err == nil {
			eventID = id
			occurredAt = at
		}
		cid := m.ConversationID
		out = append(out, WebSocketEvent{
			EventID: eventID, Type: "communication.message.created",
			TenantID: auth.ActiveTenantID(), ConversationID: &cid,
			OccurredAt: occurredAt, CorrelationID: "",
			Data: map[string]any{
				"conversation_id": m.ConversationID, "message_id": m.ID,
				"sender_user_id": m.SenderUserID,
			},
		})
	}
	return out, nil
}

// eventForMessage finds the original message.created outbox
// event for a message, so a replay carries the live event_id.
func (g *Gateway) eventForMessage(ctx context.Context, tenantID, messageID string) (string, time.Time, error) {
	var id string
	var at time.Time
	err := g.db.Pool().QueryRow(ctx,
		`SELECT event_id, occurred_at FROM outbox_events
		 WHERE tenant_id = $1 AND event_type = 'communication.message.created'
		   AND payload->>'message_id' = $2
		 ORDER BY occurred_at ASC, id ASC LIMIT 1`,
		tenantID, messageID).Scan(&id, &at)
	if err != nil {
		return "", time.Time{}, err
	}
	return id, at, nil
}

// outboxEventByID loads one outbox row by event_id, tenant-scoped,
// for ack resolution.
func (g *Gateway) outboxEventByID(ctx context.Context, tenantID, eventID string) (outboxEvent, error) {
	return g.anchorByEventID(ctx, tenantID, eventID)
}
