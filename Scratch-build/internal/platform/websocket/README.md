# WebSocket realtime gateway (Phase 3, U5)

Delivery-only gateway for the education platform. Messages are
persisted first by the communication domain (ADR-006); this
gateway only delivers what the platform outbox already recorded,
plus ephemeral typing/presence that is never stored.

## Placement

`internal/platform/websocket/`, registered as the `websocket`
module on `GET /api/v1/ws`. A platform module, not a domain: it
owns no business state and no tables. It stays inside the
monolith (one process, the shared pgx pool, no new service, no
new infrastructure dependency).

## Library

`github.com/gorilla/websocket` v1.5.1 — the de-facto standard
Go WebSocket implementation, already present in the local module
cache (its `golang.org/x/net` dependency resolved with a plain
`go get` over the network). It provides ping/pong, read
deadlines, and write deadlines without a hand-rolled RFC 6455
implementation. No other new dependency was added.

## Auth and revocation

- Every connection authenticates with the session cookie, the
  same auth as REST (`identity.LoadSession`). Missing, expired,
  or revoked sessions get HTTP 401 before the upgrade; a
  revoked session cannot connect.
- The gateway requires `communication.conversation.read` at
  connect time; every subscribe and send is authorized again
  against communication membership (`GetConversation` — the
  exported service interface). Non-members get an error frame,
  never the messages; cross-tenant ids are 404-shaped errors,
  never a leak.
- While a connection lives, the session is revalidated every
  60s (configurable). A revoked or expired session gets an
  error frame and the socket is closed.
- What is checked: session revocation/expiry via identity.
  What remains identity-owned and is NOT checked here: a
  revoked notification *device* (notifications device.revoke)
  does not terminate a WebSocket session — identity sessions
  carry only a free-text `device_label` and no device link, so
  the gateway cannot map a socket to a device. That gap is
  flagged separately (identity-owned).

## Delivery model

- A background relay polls the platform outbox every 250ms
  (configurable) for rows after its `(occurred_at, id)` cursor
  and routes deliverable events to the hub: conversation events
  to subscribers of the conversation, notification events to
  the recipient user's connections. The poll is
  status-independent (pending/done/dead are all read) because
  the gateway delivers, it does not do relay bookkeeping.
- The relay starts lazily on the first connection (or via
  `Gateway.Start`); the cursor starts at the newest outbox row,
  so a fresh process never blasts a backlog.
- A message sent over WS goes through
  `communication.Service.SendMessage` — the same transaction +
  outbox + idempotency path as REST. The gateway never writes a
  message row itself. A retried send with the same idempotency
  key returns the original message and one row only; the
  gateway hands the original event to the retrying connection
  directly (the relay already delivered it once).

## Reconnect recovery

- `GET /api/v1/ws?last_event_id=<event_id>`: the server
  validates the anchor (400 if unknown or cross-tenant) and,
  after the upgrade, replays missed deliverable outbox events
  for the session tenant, in order, membership-filtered, capped
  at 100. Offline recipients get history on reconnect.
- `subscribe` may carry `after_message_id`: the server replays
  that conversation's persisted messages after that id from the
  database (`ListMessages` with `after`), oldest first, each
  wrapped in its original `message.created` outbox event id so
  the client never sees a duplicate.

## Delivery confirmation

- A client acks receipt with `{"type":"ack","event_id":...}`.
  The gateway resolves the outbox event, verifies membership
  and that the acker is not the sender, and flips the message
  `sent` -> `delivered`. This unit owns the `delivered`
  transition the communication domain left open.
- Placement note (see `delivery.go`): the messages table
  belongs to the communication domain, and the U5 brief
  forbids editing that domain's files while assigning the
  delivered transition to this unit. The gateway therefore
  carries one narrow, tenant-scoped, membership-checked
  `UPDATE ... SET status='delivered' WHERE status='sent'`
  here. The preferred future move is an exported
  `communication.Service.MarkDelivered` method with this
  function deleted; that needs a coordinator decision.
- Read receipts flow through the existing REST read-state path
  (`POST .../read`); the gateway broadcasts the resulting
  `communication.message.read` events but defines no WS read
  frame.

## Typing and presence

- Ephemeral only: broadcast to conversation members while
  connected, never stored as messages, never written to the
  messages table, never replayed on reconnect. Presence state
  lives in the hub's memory and is dropped on disconnect.
  Typing is rate-limited to one frame per 2s per conversation
  per connection; faster frames are dropped silently.
- `presence.online` is broadcast when a user's first socket
  subscribes to a conversation; `presence.offline` when their
  last socket leaves. A user with two tabs stays online until
  both leave.

## Bounds

- Max client frame 64 KiB; per-connection outbound queue 256
  frames (a full queue closes the connection instead of
  blocking the server); ping every 30s, pong deadline 60s;
  write deadline 10s; 120 inbound frames/min per connection
  (sends are additionally bounded by the communication
  service's 30/min sender limit); max 10 connections per user,
  1000 per process.

## Contract notes (openapi.json v0.3.0-phase3)

- Implemented to the contract: `GET /api/v1/ws`,
  `last_event_id` resume, `WebSocketEvent` frames,
  `subscribe` / `unsubscribe` / `typing` / `ack` client
  messages, `communication.conversation.read` permission,
  session tenant binding (ADR-011).
- Extensions the U5 brief requires but the contract does not
  enumerate (the contract file is coordinator-owned and was
  not edited):
  - `send` client frame: `{"type":"send","conversation_id",
    "body","client_idempotency_key","reply_to_message_id?"}`.
  - Error frames: `{"type":"error","code","message",
    "conversation_id?"}` reusing domain error codes, sent
    instead of inventing a WebSocketEvent type (the enum has
    no error type). The connection stays open unless the error
    is terminal (revoked session, frame flood).
  - `subscribe` accepts `after_message_id` for per-conversation
    message replay from the database.
- No new event schemas were invented: delivery confirmation
  has no event type in the contract, and none was added.

## Tests

- `websocket_test.go`: unit tests, no database (hub routing,
  presence, frame validation, error shapes).
- `websocket_db_test.go`: integration tests against a real
  PostgreSQL test database and a real `httptest` server dialed
  with a real gorilla client: connect + subscribe + send +
  receive, offline send then reconnect recovery with no
  duplicates, idempotent retry over WS, typing never persisted,
  cross-tenant subscribe denied, unauthenticated connect
  rejected, revoked session rejected (at connect and
  mid-connection), delivery confirmation via ack.
