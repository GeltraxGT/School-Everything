-- 0009: communication-owned tables: conversations, members,
-- messages, reactions, read states, attachments, blocks,
-- moderation reports, and message edit history.
-- Owner: internal/domains/communication. No other module writes
-- to these tables; other modules read communication data through
-- the communication interface, never by direct SQL.
--
-- Foreign keys exist only where the referenced table exists in
-- this branch. conversation_id, message_id, and reply_to_id
-- reference tables created here, so they carry FKs.
-- structure_id references academic_structures (0004): a class
-- conversation names its structure, and the FK means a class
-- conversation cannot name a structure that does not exist; leave
-- structure_id NULL for non-class conversations. User references
-- (created_by, sender, member, blocker, reporter, editor) FK
-- users (0002): a row cannot name a user that does not exist, and
-- deleting a user is blocked while their communication rows
-- exist, which is the correct shape for institutional records.
-- tenant_id is a plain UUID with NO FK to tenants, following
-- 0004-0007: tenant existence is enforced by membership in the
-- service layer (ADR-011), and domain tests seed random tenant
-- UUIDs without a registry row.
--
-- Persist first, deliver second (ADR-006): a message row exists
-- before any WebSocket or push delivery. A retried send stores
-- one row: idempotency_key is UNIQUE per (tenant, conversation,
-- sender). A deleted message keeps its row and body for audit;
-- the service never returns the body of a deleted message.
-- Attachments are metadata only: object_key, content_type, and
-- size_bytes live here, bytes live in private object storage and
-- never in PostgreSQL. Devices store a token hash, never a raw
-- token; that table lives in 0010.
-- is_deleted / is_edited are kept consistent with deleted_at /
-- edited_at by CHECK, so the two views of the same fact cannot
-- drift. Restriction state lives on the member row: the contract
-- exposes the current restriction, not a restriction history.
CREATE TABLE IF NOT EXISTS conversations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    type text NOT NULL
        CHECK (type IN ('direct', 'group', 'class', 'department', 'hostel', 'teacher_parent', 'announcement')),
    title text,
    structure_id uuid REFERENCES academic_structures (id) ON DELETE SET NULL,
    audience_type text
        CHECK (audience_type IS NULL OR audience_type IN ('all', 'students', 'parents', 'staff')),
    created_by_user_id uuid NOT NULL REFERENCES users (id),
    last_message_at timestamptz,
    last_message_preview text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (type <> 'class' OR structure_id IS NOT NULL),
    CHECK (type <> 'announcement' OR audience_type IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS idx_conversations_tenant_type
    ON conversations (tenant_id, type, updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_conversations_tenant_structure
    ON conversations (tenant_id, structure_id);

CREATE TABLE IF NOT EXISTS conversation_members (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    conversation_id uuid NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users (id),
    role text NOT NULL DEFAULT 'member'
        CHECK (role IN ('member', 'admin')),
    muted boolean NOT NULL DEFAULT false,
    mute_until timestamptz,
    archived boolean NOT NULL DEFAULT false,
    is_restricted boolean NOT NULL DEFAULT false,
    restricted_until timestamptz,
    restricted_reason text,
    restricted_by_user_id uuid REFERENCES users (id),
    joined_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, conversation_id, user_id),
    CHECK (is_restricted OR restricted_until IS NULL),
    CHECK (is_restricted OR restricted_reason IS NULL)
);

-- Membership lookup: the conversations one user belongs to.
CREATE INDEX IF NOT EXISTS idx_conversation_members_tenant_user
    ON conversation_members (tenant_id, user_id, conversation_id);
CREATE INDEX IF NOT EXISTS idx_conversation_members_conversation
    ON conversation_members (conversation_id, user_id);

CREATE TABLE IF NOT EXISTS messages (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    conversation_id uuid NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    sender_user_id uuid NOT NULL REFERENCES users (id),
    body text NOT NULL DEFAULT '',
    reply_to_id uuid REFERENCES messages (id) ON DELETE SET NULL,
    idempotency_key text NOT NULL,
    status text NOT NULL DEFAULT 'sent'
        CHECK (status IN ('sent', 'delivered', 'read')),
    is_pinned boolean NOT NULL DEFAULT false,
    is_edited boolean NOT NULL DEFAULT false,
    edited_at timestamptz,
    is_deleted boolean NOT NULL DEFAULT false,
    deleted_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, conversation_id, sender_user_id, idempotency_key),
    CHECK (char_length(body) <= 10000),
    CHECK (is_edited = (edited_at IS NOT NULL)),
    CHECK (is_deleted = (deleted_at IS NOT NULL))
);

-- Message list by conversation, newest first, with a stable
-- tiebreak for cursor pagination.
CREATE INDEX IF NOT EXISTS idx_messages_tenant_conversation_created
    ON messages (tenant_id, conversation_id, created_at DESC, id DESC);
-- Replies to one message, and the reply target's conversation.
CREATE INDEX IF NOT EXISTS idx_messages_reply_to
    ON messages (conversation_id, reply_to_id, created_at ASC);
-- Unread counts: messages after a member's last read time.
CREATE INDEX IF NOT EXISTS idx_messages_tenant_created
    ON messages (tenant_id, created_at DESC);
-- Full-text search backing /communication/search. No pg_trgm
-- dependency: plain tsvector over the body.
CREATE INDEX IF NOT EXISTS idx_messages_body_search
    ON messages USING gin (to_tsvector('english', body));

CREATE TABLE IF NOT EXISTS message_reactions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    message_id uuid NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users (id),
    emoji text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, message_id, user_id, emoji),
    CHECK (char_length(emoji) <= 16)
);

CREATE INDEX IF NOT EXISTS idx_message_reactions_message
    ON message_reactions (message_id, created_at ASC);

CREATE TABLE IF NOT EXISTS message_reads (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    conversation_id uuid NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users (id),
    last_read_message_id uuid REFERENCES messages (id) ON DELETE SET NULL,
    last_read_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, conversation_id, user_id)
);

-- Unread counts across all of one user's conversations.
CREATE INDEX IF NOT EXISTS idx_message_reads_tenant_user
    ON message_reads (tenant_id, user_id, conversation_id);

CREATE TABLE IF NOT EXISTS message_attachments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    conversation_id uuid NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    message_id uuid REFERENCES messages (id) ON DELETE SET NULL,
    object_key text NOT NULL,
    content_type text NOT NULL,
    size_bytes bigint NOT NULL CHECK (size_bytes > 0),
    uploaded_by_user_id uuid NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, object_key),
    CHECK (char_length(content_type) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_message_attachments_message
    ON message_attachments (tenant_id, message_id, created_at ASC);
CREATE INDEX IF NOT EXISTS idx_message_attachments_conversation
    ON message_attachments (tenant_id, conversation_id, created_at ASC);

-- A block is one direction only: the blocker stops the blocked
-- user starting a direct conversation or sending them messages.
-- Existing group memberships are unaffected (service rule).
CREATE TABLE IF NOT EXISTS blocks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    blocked_by_user_id uuid NOT NULL REFERENCES users (id),
    blocked_user_id uuid NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, blocked_by_user_id, blocked_user_id),
    CHECK (blocked_by_user_id <> blocked_user_id)
);

CREATE INDEX IF NOT EXISTS idx_blocks_tenant_blocker
    ON blocks (tenant_id, blocked_by_user_id, blocked_user_id);

CREATE TABLE IF NOT EXISTS moderation_reports (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    conversation_id uuid NOT NULL REFERENCES conversations (id) ON DELETE CASCADE,
    message_id uuid NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    reporter_user_id uuid NOT NULL REFERENCES users (id),
    reason text NOT NULL
        CHECK (reason IN ('spam', 'harassment', 'inappropriate_content', 'other')),
    detail text,
    status text NOT NULL DEFAULT 'open'
        CHECK (status IN ('open', 'reviewed', 'actioned', 'dismissed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_moderation_reports_tenant_status
    ON moderation_reports (tenant_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_moderation_reports_message
    ON moderation_reports (message_id, created_at DESC);

-- Edit history is append-only: every edit inserts a row here
-- with the previous body; the message row keeps only the latest
-- body and edited_at. A deleted message keeps its history.
CREATE TABLE IF NOT EXISTS message_edits (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    message_id uuid NOT NULL REFERENCES messages (id) ON DELETE CASCADE,
    previous_body text NOT NULL,
    edited_by_user_id uuid NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_message_edits_message
    ON message_edits (tenant_id, message_id, created_at ASC);

-- Row-level security, defense in depth only, following 0008: the
-- query-boundary checks and the cross-tenant tests are the real
-- isolation guarantee. The application connects as the table
-- owner today, so these policies bite for a future non-owner app
-- role, not for the owner connection.
ALTER TABLE conversations ENABLE ROW LEVEL SECURITY;
ALTER TABLE conversation_members ENABLE ROW LEVEL SECURITY;
ALTER TABLE messages ENABLE ROW LEVEL SECURITY;
ALTER TABLE message_reactions ENABLE ROW LEVEL SECURITY;
ALTER TABLE message_reads ENABLE ROW LEVEL SECURITY;
ALTER TABLE message_attachments ENABLE ROW LEVEL SECURITY;
ALTER TABLE blocks ENABLE ROW LEVEL SECURITY;
ALTER TABLE moderation_reports ENABLE ROW LEVEL SECURITY;
ALTER TABLE message_edits ENABLE ROW LEVEL SECURITY;

CREATE POLICY conversations_tenant_isolation ON conversations
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY conversation_members_tenant_isolation ON conversation_members
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY messages_tenant_isolation ON messages
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY message_reactions_tenant_isolation ON message_reactions
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY message_reads_tenant_isolation ON message_reads
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY message_attachments_tenant_isolation ON message_attachments
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY blocks_tenant_isolation ON blocks
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY moderation_reports_tenant_isolation ON moderation_reports
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY message_edits_tenant_isolation ON message_edits
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
