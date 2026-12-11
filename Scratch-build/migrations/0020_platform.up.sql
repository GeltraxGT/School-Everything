-- 0020: platform-level tables (APP.md §4.3, §5.1): tenant entitlements,
-- tenant plans, the IP/user/tenant blocklist, and the operator audit trail.
-- Owner: internal/domains/platform. No other module writes to these tables;
-- the edge (internal/platform/edge) reads them through platform's Policy.
--
-- Platform-level, not tenant-scoped: rows span tenants, so there is no
-- tenant RLS; the platform service restricts access to operators.
-- A missing tenant_entitlements row means the module is enabled.
-- Expired and revoked blocks stay as history; the partial index serves
-- live lookups only.

CREATE TABLE IF NOT EXISTS tenant_entitlements (
    tenant_id uuid NOT NULL,
    module text NOT NULL,
    enabled boolean NOT NULL,
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by uuid,
    PRIMARY KEY (tenant_id, module),
    CHECK (char_length(module) <= 64)
);

CREATE TABLE IF NOT EXISTS tenant_plans (
    tenant_id uuid PRIMARY KEY,
    plan text NOT NULL DEFAULT 'standard'
        CHECK (plan IN ('free', 'standard', 'premium', 'enterprise')),
    max_students integer
        CHECK (max_students >= 0),
    max_staff integer
        CHECK (max_staff >= 0),
    notes text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by uuid
);

CREATE TABLE IF NOT EXISTS platform_blocks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    kind text NOT NULL
        CHECK (kind IN ('ip', 'user', 'tenant')),
    value text NOT NULL,
    reason text NOT NULL DEFAULT '',
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by uuid,
    revoked_at timestamptz,
    CHECK (char_length(value) <= 256),
    CHECK (char_length(reason) <= 512)
);

CREATE INDEX IF NOT EXISTS platform_blocks_live_idx
    ON platform_blocks (kind, value)
    WHERE revoked_at IS NULL;

CREATE TABLE IF NOT EXISTS platform_audit (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_user_id uuid NOT NULL,
    action text NOT NULL,
    target text NOT NULL,
    detail jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (char_length(action) <= 128),
    CHECK (char_length(target) <= 256)
);

CREATE INDEX IF NOT EXISTS platform_audit_created_at_idx
    ON platform_audit (created_at DESC);
