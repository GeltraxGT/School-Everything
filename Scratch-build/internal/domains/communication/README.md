# Communication domain (Phase 3, U4)

One communication domain replaces the three parallel chat systems
from the old repos (enhanced chat, Appwrite chat, WhatsApp service).
Messages persist in PostgreSQL before any live delivery (ADR-006);
the WebSocket gateway (U5) is delivery only, never the source of
truth. Contract: `api/openapi/openapi.json` (Communication tag,
29 operations) and `api/events/communication.*.json`.

## What it owns

Tables from migration `0009_communication`: `conversations`,
`conversation_members`, `messages`, `message_reactions`,
`message_reads`, `message_attachments`, `blocks`,
`moderation_reports`, `message_edits`. No other module writes to
these tables.

- **Conversations**: direct, group, class, department, hostel,
  teacher-parent, announcement. A direct conversation with the
  same other member returns 409 `communication.conversation_exists`.
  Class conversations need an existing academic structure;
  announcements need an audience (`all`, `students`, `parents`,
  `staff`). Announcement posting is limited to members with
  `communication.conversation.manage` or `communication.moderate`
  (ordinary members are recipients only).
- **Membership gates everything**: a caller who is not a member
  sees 404, never 403, so membership cannot be probed.
  Cross-tenant ids are 404 as well.
- **Messages**: persist-then-deliver — the message row and its
  outbox record land in the same transaction
  (`TenantTxWithSetting`) before any delivery. Client idempotency
  keys (body field or `Idempotency-Key` header, header wins) make
  retries safe: a replay returns the original message (HTTP 200),
  one row, one outbox event. A concurrent retry racing the insert
  is re-read instead of failing. Body limit 10,000 characters
  (also a database CHECK). Replies, reactions (one per user per
  emoji, duplicate 409), pin/unpin, `before`/`after` cursor
  paging for missed-message recovery after a reconnect.
- **Edit / delete with audit**: the previous body goes to
  `message_edits` on every edit (readable via
  `Service.EditHistory`; no contract endpoint yet). A deleted
  message keeps its row and history; its body is never returned.
  Editing or deleting another member's message needs
  `communication.moderate` and emits
  `communication.message.moderated` in addition to the
  edited/deleted event.
- **Read states**: unread counts derive from `message_reads`,
  never from client counts. Marking read moves the reader's
  messages to status `read` and emits
  `communication.message.read`. Message status is sender-centric:
  `sent` (persisted) until a recipient reads it (`read`); there
  is no `delivered` transition in this unit — the gateway (U5)
  owns delivery confirmation.
- **Search**: full-text search over `messages.body` using the
  GIN index (`websearch_to_tsquery`), scoped to conversations the
  caller is a member of. Deleted messages never match.
- **Mute / archive**: per-user views on the member row; renaming
  needs creator or conversation admin.
- **Moderation**: reports (any member, status `open`, does not
  hide the message), member restrictions with reason and expiry
  (expired restrictions are inactive), blocks (one direction;
  duplicate 409; blocks stop direct conversations and direct
  sends, group memberships are unaffected).
- **Rate limits**: in-memory per-sender limiter, 30 sends per
  minute per tenant, following the identity login-limiter
  pattern. Over the limit is 429 `communication.rate_limited`.
  The limiter counts attempts, not stored rows, so a retried send
  over the limit is also refused until the window passes. A
  multi-instance deployment needs a shared store before this
  limit can be enforced globally.
- **Attachments**: metadata only in PostgreSQL (object key,
  content type, size). Bytes never pass through the API or
  PostgreSQL: creation returns a short-lived signed upload URL,
  reads return a short-lived signed download URL. Allowlist:
  images, PDF, plain text, Word/Excel documents; 25 MiB max.

## Events (via transactional outbox)

`communication.conversation.created`,
`communication.message.created`, `communication.message.edited`,
`communication.message.deleted`, `communication.message.read`,
`communication.message.moderated`. The moderated schema
(`api/events/communication.message.moderated.json`) did not exist
in the Phase 3 contract set — DOMAIN_MAP §§3.11–3.12 names it,
so U4 added it following the `message.deleted` envelope exactly
(data: `conversation_id`, `moderator_user_id`, `action`
(`edited` | `deleted` | `restricted`), optional `message_id` /
`restricted_user_id`). Payloads carry identifiers only, never
message bodies.

## Storage adapter

`StorageAdapter` signs short-lived upload/download URLs. The
default is `LocalAdapter`, a fake whose URLs point at the
placeholder host `storage.local` and carry an `adapter=local`
marker — it proves the metadata flow and expiry shape, not real
storage. Production wiring passes a real signed-URL adapter
(S3, GCS, or equivalent) via `NewServiceWithStorage`; the
server currently uses the default. No storage credentials exist
anywhere in this module.

## Permissions

Per the contract: `communication.conversation.read` (reads,
blocks, reports), `communication.conversation.manage` (create,
membership), `communication.message.send` (send, edit, delete,
reactions, pins, attachments), `communication.moderate`
(restrict, lift, moderator edit/delete). Note: the identity role
presets in `roles.go` do not yet grant
`communication.conversation.read` to any role (teacher, parent,
and student carry only `communication.message.send`), so reads
today need an explicit permission on the assignment — the same
pattern the assessment tests use. The identity owner should add
`communication.conversation.read` to the presets (or the
coordinator should confirm the intended bundle); this module
does not edit `roles.go`.

## Tests

- `communication_test.go`: unit tests (UUID validation, limiter,
  local adapter URLs, attachment allowlist, restriction expiry).
- `communication_db_test.go`: integration + contract tests
  against a real PostgreSQL in the `communication_test` schema
  (own schema, truncated per test): conversations + isolation,
  idempotent sends + outbox, edit/delete history, reactions /
  pins / replies, read states + unread, search, mute/archive /
  rename, members / restrict / block, attachments, rate limit,
  contract JSON shapes (all OpenAPI-required fields present).
