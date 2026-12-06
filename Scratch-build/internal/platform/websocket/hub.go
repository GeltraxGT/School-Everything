package websocket

import (
	"sync"
)

// Hub routes events to connected clients. It holds no business
// state: subscriptions and presence live only in memory and are
// dropped when a connection closes. Routing is always
// tenant-scoped: a connection only ever receives events for its
// session tenant.
//
// Delivery model: the relay polls the platform outbox and hands
// each deliverable event to the hub; the hub fans it out to the
// connections subscribed to the event's conversation (or, for
// notification events, to the recipient user's connections).
// A connection's send queue is bounded (sendQueueSize); a client
// that does not read is disconnected instead of blocking the
// server or other connections.
type Hub struct {
	mu sync.RWMutex
	// connsByID indexes every live connection.
	connsByID map[string]*Conn
	// subs maps tenant -> conversation -> connection ids.
	subs map[string]map[string]map[string]struct{}
	// userConns maps tenant -> user -> connection ids (for
	// notification events, which name a user, not a conversation).
	userConns map[string]map[string]map[string]struct{}
	// presence maps tenant -> conversation -> user -> connection
	// count, so online/offline is per user, not per socket: a user
	// with two tabs stays online until the last one leaves.
	presence map[string]map[string]map[string]int
}

// newHub returns an empty hub.
func newHub() *Hub {
	return &Hub{
		connsByID: map[string]*Conn{},
		subs:      map[string]map[string]map[string]struct{}{},
		userConns: map[string]map[string]map[string]struct{}{},
		presence:  map[string]map[string]map[string]int{},
	}
}

// add registers a connection. The caller must have authenticated
// it already; the hub trusts the connection's tenant/user.
func (h *Hub) add(c *Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.connsByID[c.id] = c
	if h.userConns[c.tenantID] == nil {
		h.userConns[c.tenantID] = map[string]map[string]struct{}{}
	}
	if h.userConns[c.tenantID][c.userID] == nil {
		h.userConns[c.tenantID][c.userID] = map[string]struct{}{}
	}
	h.userConns[c.tenantID][c.userID][c.id] = struct{}{}
}

// remove unregisters a connection and drops all of its
// subscriptions and presence. convs is the connection's
// subscription snapshot, taken by the caller under the
// connection mutex. It returns the conversations where the
// user's presence dropped to zero, so the caller can broadcast
// presence.offline for exactly those.
func (h *Hub) remove(c *Conn, convs []string) []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.connsByID, c.id)
	if users, ok := h.userConns[c.tenantID]; ok {
		delete(users[c.userID], c.id)
		if len(users[c.userID]) == 0 {
			delete(users, c.userID)
		}
	}
	left := []string{}
	for _, convID := range convs {
		h.dropSubLocked(c.tenantID, convID, c.id)
		if users := h.presence[c.tenantID][convID]; users != nil {
			if users[c.userID] > 0 {
				users[c.userID]--
			}
			if users[c.userID] == 0 {
				delete(users, c.userID)
				if len(users) == 0 {
					delete(h.presence[c.tenantID], convID)
				}
				left = append(left, convID)
			}
		}
	}
	return left
}

// dropSubLocked removes one subscription and updates presence.
// Callers hold h.mu.
func (h *Hub) dropSubLocked(tenantID, convID, connID string) {
	if convs, ok := h.subs[tenantID]; ok {
		delete(convs[convID], connID)
		if len(convs[convID]) == 0 {
			delete(convs, convID)
		}
		if len(convs) == 0 {
			delete(h.subs, tenantID)
		}
	}
}

// subscribe records a subscription. It reports whether this
// connection is the user's first live socket in the conversation,
// which is when presence.online is due.
func (h *Hub) subscribe(c *Conn, convID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.subs[c.tenantID] == nil {
		h.subs[c.tenantID] = map[string]map[string]struct{}{}
	}
	if h.subs[c.tenantID][convID] == nil {
		h.subs[c.tenantID][convID] = map[string]struct{}{}
	}
	h.subs[c.tenantID][convID][c.id] = struct{}{}
	if h.presence[c.tenantID] == nil {
		h.presence[c.tenantID] = map[string]map[string]int{}
	}
	if h.presence[c.tenantID][convID] == nil {
		h.presence[c.tenantID][convID] = map[string]int{}
	}
	first := h.presence[c.tenantID][convID][c.userID] == 0
	h.presence[c.tenantID][convID][c.userID]++
	return first
}

// unsubscribe removes a subscription. It reports whether the user
// has no live socket left in the conversation, which is when
// presence.offline is due.
func (h *Hub) unsubscribe(c *Conn, convID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.dropSubLocked(c.tenantID, convID, c.id)
	users := h.presence[c.tenantID][convID]
	if users == nil {
		return false
	}
	if users[c.userID] > 0 {
		users[c.userID]--
	}
	if users[c.userID] == 0 {
		delete(users, c.userID)
		if len(users) == 0 {
			delete(h.presence[c.tenantID], convID)
		}
		return true
	}
	return false
}

// onlineUsers returns the user ids currently present in a
// conversation (tenant-scoped).
func (h *Hub) onlineUsers(tenantID, convID string) []string {
	h.mu.RLock()
	defer h.mu.RUnlock()
	users := h.presence[tenantID][convID]
	out := make([]string, 0, len(users))
	for u := range users {
		out = append(out, u)
	}
	return out
}

// broadcastConversation sends raw to every connection subscribed
// to convID in tenantID. exceptID skips one connection (the
// sender, for typing). eventID is the frame's event_id: each
// target connection drops the frame if it already received that
// event (replay versus live broadcast). An empty eventID skips
// the check. Delivery is best-effort and non-blocking:
// a connection whose queue is full is closed by the caller, never
// allowed to stall the fan-out.
func (h *Hub) broadcastConversation(tenantID, convID, eventID string, raw []byte, exceptID string) {
	h.mu.RLock()
	targets := []*Conn{}
	for id := range h.subs[tenantID][convID] {
		if id == exceptID {
			continue
		}
		if c, ok := h.connsByID[id]; ok {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()
	for _, c := range targets {
		c.deliver(eventID, raw)
	}
}

// broadcastUser sends raw to every connection of one user in a
// tenant (notification events, which name a user, not a
// conversation). eventID dedups the same way as
// broadcastConversation.
func (h *Hub) broadcastUser(tenantID, userID, eventID string, raw []byte) {
	h.mu.RLock()
	targets := []*Conn{}
	for id := range h.userConns[tenantID][userID] {
		if c, ok := h.connsByID[id]; ok {
			targets = append(targets, c)
		}
	}
	h.mu.RUnlock()
	for _, c := range targets {
		c.deliver(eventID, raw)
	}
}

// connectionCount reports live connections (all tenants).
func (h *Hub) connectionCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.connsByID)
}

// userConnectionCount reports live connections for one user.
func (h *Hub) userConnectionCount(tenantID, userID string) int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.userConns[tenantID][userID])
}
