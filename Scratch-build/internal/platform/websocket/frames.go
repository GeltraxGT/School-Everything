// Package websocket is the realtime gateway for the education
// platform (Phase 3, U5). It is a platform module, not a domain:
// it delivers domain events over WebSocket and never owns business
// state. Messages are persisted first by the communication domain
// (ADR-006); the gateway only delivers what the outbox already
// recorded, plus ephemeral typing/presence that is never stored.
//
// Placement: internal/platform/websocket, registered as the
// "websocket" module on GET /api/v1/ws. It stays inside the
// monolith: one process, the shared pgx pool, no new service, no
// new infrastructure dependency (no Redis/Kafka; ARCHITECTURE.md
// resource budget).
//
// Library choice: github.com/gorilla/websocket v1.5.1. It was
// already present in the local module cache (its x/net dependency
// resolved over the network with plain `go get`), it is the
// de-facto standard WebSocket implementation for Go, and it gives
// the gateway ping/pong, read deadlines, and write deadlines
// without a hand-rolled RFC 6455 implementation. No other new
// dependency was added.
package websocket

import (
	"encoding/json"
	"time"
)

// WebSocketEvent is one server-to-client frame, per the OpenAPI
// WebSocketEvent schema (openapi.json v0.3.0-phase3). Data carries
// identifiers only; clients fetch authorized details over REST.
type WebSocketEvent struct {
	EventID        string         `json:"event_id"`
	Type           string         `json:"type"`
	TenantID       string         `json:"tenant_id"`
	ConversationID *string        `json:"conversation_id"`
	OccurredAt     time.Time      `json:"occurred_at"`
	CorrelationID  string         `json:"correlation_id"`
	Data           map[string]any `json:"data"`
}

// ClientMessage is one client-to-server frame, per the OpenAPI
// WebSocketClientMessage schema, extended with the "send" type the
// gateway needs: the contract enumerates subscribe, unsubscribe,
// typing, and ack only, but the U5 brief requires a WS send path
// through the same persist-then-deliver service call as REST, with
// idempotency. The extra fields (body, client_idempotency_key,
// reply_to_message_id) are accepted only on "send" frames. The
// contract file itself is not edited (coordinator-owned); see
// README.md for the extension.
type ClientMessage struct {
	Type                 string `json:"type"`
	ConversationID       string `json:"conversation_id,omitempty"`
	CorrelationID        string `json:"correlation_id,omitempty"`
	EventID              string `json:"event_id,omitempty"`
	AfterMessageID       string `json:"after_message_id,omitempty"`
	Body                 string `json:"body,omitempty"`
	ClientIdempotencyKey string `json:"client_idempotency_key,omitempty"`
	ReplyToMessageID     string `json:"reply_to_message_id,omitempty"`
}

// ErrorFrame is the server-to-client error shape for a rejected
// frame (non-member subscribe/send, unknown ack, malformed frame,
// rate limit). The WebSocketEvent enum has no error type, so the
// gateway sends this plain object instead of inventing an event
// type; the connection stays open unless the error says otherwise.
// Codes reuse the domain error codes (identity.*, communication.*)
// so clients handle WS and REST errors the same way.
type ErrorFrame struct {
	Type           string `json:"type"` // always "error"
	Code           string `json:"code"`
	Message        string `json:"message"`
	ConversationID string `json:"conversation_id,omitempty"`
}

// marshal encodes v as JSON. Encoding cannot fail for these
// shapes; a failure is a programmer error, reported as such.
func marshal(v any) []byte {
	raw, err := json.Marshal(v)
	if err != nil {
		return []byte(`{"type":"error","code":"websocket.internal","message":"internal error"}`)
	}
	return raw
}

// errorBytes builds an error frame for code/message.
func errorBytes(code, message, conversationID string) []byte {
	return marshal(ErrorFrame{Type: "error", Code: code, Message: message, ConversationID: conversationID})
}
