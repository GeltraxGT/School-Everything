package websocket

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/communication"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/observability"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
)

// Bounds (ARCHITECTURE.md resource budget: bounded goroutines,
// payloads, connections). A slow or misbehaving client must not
// block the server or other connections.
const (
	// maxFrameBytes is the largest client frame accepted (64 KiB).
	maxFrameBytes = 64 * 1024
	// sendQueueSize bounds one connection's outbound queue. A full
	// queue closes the connection instead of growing memory.
	sendQueueSize = 256
	// maxConnsPerUser caps concurrent sockets per user.
	maxConnsPerUser = 10
	// maxConnsTotal caps concurrent sockets per process.
	maxConnsTotal = 1000
	// maxFramesPerMinute caps inbound frames per connection.
	maxFramesPerMinute = 120
	// pingInterval / pongWait bound liveness: the server pings
	// every 30s and drops a connection that misses a pong for 60s.
	pingInterval = 30 * time.Second
	pongWait     = 60 * time.Second
	// writeWait bounds one outbound write.
	writeWait = 10 * time.Second
	// revalidateInterval re-checks the session against identity
	// (revocation/expiry) while a connection lives.
	revalidateInterval = 60 * time.Second
	// typingMinInterval drops typing frames faster than one per
	// 2s per conversation per connection.
	typingMinInterval = 2 * time.Second
	// maxDeliveredIDs bounds one connection's delivered-event
	// set. Replay is capped at ReplayLimit (100), so a window
	// far above that can never hide a genuine replay.
	maxDeliveredIDs = 1024
)

// Config tunes the gateway. Zero values take the defaults above.
type Config struct {
	PollInterval       time.Duration // outbox poll cadence (default 250ms)
	ReplayLimit        int           // max events/messages replayed (default 100)
	RevalidateInterval time.Duration // session re-check cadence (default 60s)
}

// Gateway is the WebSocket realtime gateway. It authenticates the
// session cookie (same auth as REST), authorizes every
// subscription and send against communication membership, and
// delivers outbox events to subscribed connections.
type Gateway struct {
	db   *database.DB
	comm *communication.Service
	auth *identity.Service
	cfg  Config
	hub  *Hub

	mu     sync.RWMutex
	cursor relayCursor
	log    *slog.Logger

	startOnce sync.Once
	stop      context.CancelFunc
}

// errGateway builds a websocket-module error in the shared
// envelope shape.
func errGateway(code string, status int, message string) error {
	return apperrors.New("websocket", code, status, message)
}

// NewGateway returns a gateway over db, the communication
// service, and the identity service. The caller owns the pool and
// the services; the gateway opens nothing of its own.
func NewGateway(db *database.DB, comm *communication.Service, auth *identity.Service) *Gateway {
	return NewGatewayWithConfig(db, comm, auth, Config{})
}

// NewGatewayWithConfig returns a gateway with explicit tuning.
// Tests use it to shorten the poll and revalidation intervals.
func NewGatewayWithConfig(db *database.DB, comm *communication.Service, auth *identity.Service, cfg Config) *Gateway {
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 250 * time.Millisecond
	}
	if cfg.ReplayLimit <= 0 {
		cfg.ReplayLimit = 100
	}
	if cfg.RevalidateInterval <= 0 {
		cfg.RevalidateInterval = revalidateInterval
	}
	return &Gateway{
		db: db, comm: comm, auth: auth, cfg: cfg, hub: newHub(),
		log: slog.Default(),
	}
}

// Start begins the outbox relay loop. It is idempotent. The
// server starts the relay lazily on the first WebSocket
// connection, so a process that never serves WS traffic spawns no
// relay goroutine; tests call Start explicitly.
func (g *Gateway) Start(ctx context.Context) {
	g.startOnce.Do(func() {
		runCtx, cancel := context.WithCancel(ctx)
		g.stop = cancel
		if err := g.initCursor(runCtx); err != nil {
			g.warn("websocket.relay_cursor_failed", "error", err)
			// A failed cursor is not fatal: start from "now" so
			// live delivery still works; replay uses explicit
			// anchors, not the cursor.
			g.mu.Lock()
			g.cursor = relayCursor{occurredAt: time.Now().UTC(), rowID: "00000000-0000-0000-0000-000000000000"}
			g.mu.Unlock()
		}
		go g.relayLoop(runCtx)
	})
}

// Stop cancels the relay loop. Connections are closed by their
// own read/write pumps when the process shuts down.
func (g *Gateway) Stop() {
	if g.stop != nil {
		g.stop()
	}
}

// Hub exposes the connection hub for tests (connection counts,
// presence). Production code routes through the gateway.
func (g *Gateway) Hub() *Hub { return g.hub }

func (g *Gateway) warn(msg string, args ...any) {
	if g.log != nil {
		g.log.Warn(msg, args...)
	}
}

// Module registers the gateway with no database: every connect
// reports 503 instead of placeholder success (ADR-013).
func Module() registry.Module {
	return moduleWithGateway(nil)
}

// ModuleWithDB registers the gateway over the shared pool, with
// its own identity and communication services. Prefer
// ModuleWithGateway in the server, where the services already
// exist; this constructor is for standalone use.
func ModuleWithDB(db *database.DB) registry.Module {
	if db == nil {
		return Module()
	}
	auth := identity.NewService(db)
	return ModuleWithGateway(NewGateway(db, communication.NewService(db, auth), auth))
}

// ModuleWithGateway registers an explicit gateway. Tests inject
// a gateway over a test database.
func ModuleWithGateway(gw *Gateway) registry.Module {
	return moduleWithGateway(gw)
}

func moduleWithGateway(gw *Gateway) registry.Module {
	return registry.Module{
		Name:   "websocket",
		Prefix: "/api/v1/ws",
		Routes: func(mux *http.ServeMux) {
			mux.HandleFunc("GET /api/v1/ws", func(w http.ResponseWriter, r *http.Request) {
				handleWS(gw, w, r)
			})
		},
	}
}

// upgrader upgrades HTTP to WebSocket. CheckOrigin enforces
// same-origin for browser clients (an empty Origin, as sent by
// non-browser clients, is allowed); production serves wss, per
// the contract.
var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return true
		}
		// Same-host origin only: parse and compare hosts.
		return sameHostOrigin(r, origin)
	},
}

// handleWS is GET /api/v1/ws. Authentication, permission, and
// resume-cursor validation all happen before the upgrade, so a
// rejected client gets an HTTP error, never a socket.
func handleWS(gw *Gateway, w http.ResponseWriter, r *http.Request) {
	if gw == nil || gw.db == nil || gw.comm == nil || gw.auth == nil {
		writeError(w, errGateway("websocket.database_unavailable", 503, "websocket database is not configured"))
		return
	}
	auth, rawToken, err := authenticate(gw, r)
	if err != nil {
		writeError(w, err)
		return
	}
	// Permission for the gateway itself, per the contract:
	// communication.conversation.read. Per-conversation membership
	// is checked again on every subscribe and send.
	if auth.ActiveMembership == nil || !identity.HasPermission(*auth.ActiveMembership, "communication.conversation.read") {
		writeError(w, apperrors.New("identity", "identity.forbidden", 403, "Permission communication.conversation.read is required."))
		return
	}
	tenantID := auth.ActiveTenantID()
	if tenantID == "" {
		writeError(w, apperrors.New("identity", "identity.forbidden", 403, "no active tenant for this session"))
		return
	}
	// Resume cursor: validate before the upgrade so a bad
	// last_event_id is a 400, not a dropped socket.
	var anchor *outboxEvent
	if last := r.URL.Query().Get("last_event_id"); last != "" {
		a, err := gw.anchorByEventID(r.Context(), tenantID, last)
		if err != nil {
			writeError(w, err)
			return
		}
		anchor = &a
	}
	// Connection bounds, before the upgrade.
	if gw.hub.connectionCount() >= maxConnsTotal {
		writeError(w, errGateway("websocket.rate_limited", 429, "too many websocket connections; retry later"))
		return
	}
	if gw.hub.userConnectionCount(tenantID, auth.User.ID) >= maxConnsPerUser {
		writeError(w, errGateway("websocket.rate_limited", 429, "too many websocket connections for this user; retry later"))
		return
	}
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		// The upgrade already wrote its own response.
		return
	}
	// The request context ends with the handler; the relay
	// outlives one connection, so it runs on a background
	// context and stops only when the gateway stops.
	gw.Start(context.Background())
	c := newConn(gw, ws, auth, rawToken, correlationID(r))
	gw.hub.add(c)
	// Replay missed events first, in order, before any live
	// frame: a reconnecting client must not miss the gap between
	// its cursor and now, and must not see a duplicate.
	if anchor != nil {
		events, err := gw.replayAfter(r.Context(), auth, *anchor)
		if err != nil {
			c.enqueue(errorBytes("websocket.internal", "replay failed", ""))
			c.close()
			return
		}
		for _, e := range events {
			c.deliverReplay(e.toWebSocketEvent())
		}
	}
	go c.writePump()
	go c.readPump()
}

func sameHostOrigin(r *http.Request, origin string) bool {
	// Origin is scheme://host[:port]; compare hosts only, so
	// http and https on the same host both pass in tests.
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	return u.Host == r.Host
}

// authenticate resolves the session cookie to an AuthContext.
// A missing, revoked, or expired session is 401; the session
// check is the revocation check — identity.LoadSession rejects
// revoked sessions, so a revoked session cannot connect. The raw
// token is returned so the connection can revalidate while it
// lives; it is held in memory only, never logged.
func authenticate(gw *Gateway, r *http.Request) (*identity.AuthContext, string, error) {
	cookie, err := r.Cookie(identity.CookieName)
	if err != nil || cookie.Value == "" {
		return nil, "", apperrors.New("identity", "identity.unauthenticated", 401, "No valid session was presented.")
	}
	auth, err := gw.auth.LoadSession(r.Context(), cookie.Value)
	if err != nil {
		return nil, "", err
	}
	return auth, cookie.Value, nil
}

// correlationID mirrors the REST handlers: the observability
// middleware's id wins, else the request header.
func correlationID(r *http.Request) string {
	if id := observability.CorrelationID(r.Context()); id != "" {
		return id
	}
	return r.Header.Get("X-Correlation-ID")
}

func writeError(w http.ResponseWriter, err error) {
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		writeJSON(w, appErr.Status, map[string]any{"error": map[string]any{
			"code": appErr.Code, "module": appErr.Module, "message": appErr.Message,
		}})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]any{"error": map[string]any{
		"code": "websocket.internal", "module": "websocket", "message": "internal error",
	}})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
