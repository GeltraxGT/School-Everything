-- 0002: identity-owned tables.
-- Owner: internal/domains/identity. No other module writes to these
-- tables; other modules read identity data through the identity
-- interface, never by direct SQL.
--
-- KNOWN LIMITATION: tenant_id is a UUID column with NO foreign key
-- to a tenants table. The tenants table does not exist yet; the
-- institution owner adds it and the FK in its own migration. Until
-- then tenant existence is not enforced by the database; membership
-- creation only requires that the caller hold a membership in the
-- tenant (for invitations) or that the invitation names it.
CREATE TABLE IF NOT EXISTS users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL,
    password_hash text NOT NULL,
    display_name text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'invited', 'deactivated')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_lower
    ON users (lower(email));

CREATE TABLE IF NOT EXISTS user_tenant_memberships (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id),
    tenant_id uuid NOT NULL,
    roles jsonb NOT NULL DEFAULT '[]'::jsonb,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'suspended')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid,
    UNIQUE (user_id, tenant_id)
);

CREATE INDEX IF NOT EXISTS idx_memberships_user
    ON user_tenant_memberships (user_id);
CREATE INDEX IF NOT EXISTS idx_memberships_tenant
    ON user_tenant_memberships (tenant_id);

CREATE TABLE IF NOT EXISTS sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id),
    tenant_id uuid,
    token_hash text NOT NULL UNIQUE,
    csrf_token_hash text NOT NULL,
    device_label text NOT NULL DEFAULT '',
    expires_at timestamptz NOT NULL,
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_tenant
    ON sessions (user_id, tenant_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires
    ON sessions (expires_at);

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    session_id uuid NOT NULL REFERENCES sessions (id),
    user_id uuid NOT NULL REFERENCES users (id),
    tenant_id uuid,
    token_hash text NOT NULL UNIQUE,
    family_id uuid NOT NULL,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    replaced_by_token_id uuid REFERENCES refresh_tokens (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_family
    ON refresh_tokens (family_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_session
    ON refresh_tokens (session_id);

CREATE TABLE IF NOT EXISTS invitations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    email text NOT NULL,
    display_name text NOT NULL DEFAULT '',
    roles jsonb NOT NULL DEFAULT '[]'::jsonb,
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'accepted', 'cancelled', 'expired')),
    token_hash text NOT NULL UNIQUE,
    expires_at timestamptz NOT NULL,
    invited_by_user_id uuid,
    accepted_user_id uuid REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid
);

-- One pending invitation per email per tenant. A table UNIQUE
-- constraint cannot carry the lower(email) expression, so this is
-- a partial unique index; the 409 on duplicate comes from its
-- violation. Terminal states are not constrained, so a user can be
-- re-invited after a cancel or an accept.
CREATE UNIQUE INDEX IF NOT EXISTS idx_invitations_pending_email
    ON invitations (tenant_id, lower(email))
    WHERE status = 'pending';

-- Pending-invitation lookup for one tenant, newest first.
CREATE INDEX IF NOT EXISTS idx_invitations_tenant_status
    ON invitations (tenant_id, status, created_at DESC);
