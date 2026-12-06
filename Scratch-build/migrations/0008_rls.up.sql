-- 0008: outbox retry scheduling + row-level security (defense in depth).
-- Owner: internal/platform/database. No business logic changes.
--
-- next_attempt_at lets the relay worker retry a failed delivery with
-- backoff instead of hammering it: a failed row is invisible to the
-- claim query until its next attempt time. NULL means immediately
-- eligible, which is also the state of every row written before
-- this migration.
ALTER TABLE outbox_events
    ADD COLUMN IF NOT EXISTS next_attempt_at timestamptz;

-- Relay claim scan: pending rows whose next attempt is due, oldest first.
CREATE INDEX IF NOT EXISTS idx_outbox_relay
    ON outbox_events (status, next_attempt_at, occurred_at, id);

-- Row-level security, defense in depth only. The query-boundary
-- checks in internal/platform/database (tenant.go) and the
-- cross-tenant tests remain the real isolation guarantee; these
-- policies are a second net for a query that forgets its filter.
--
-- Tenant scope is read from the session setting
-- app.current_tenant_id, which the application must set per tenant
-- operation before RLS can bite (see docs/database/RLS.md). The
-- policies below are written against that setting so they are
-- correct the day a non-owner app role is provisioned.
--
-- OWNER CAVEAT, stated plainly: the role that runs migrations owns
-- these tables, and a table owner bypasses RLS unless FORCE ROW
-- LEVEL SECURITY is set. Today the application connects as the
-- owner, so these policies do not restrict the application itself.
-- They bite for any non-owner role (a future app role, a read-only
-- analyst role) and under FORCE RLS. See docs/database/RLS.md for
-- what must change before they bite the application, and
-- internal/platform/database/rls_test.go for the proof that the
-- policy logic itself enforces tenant scope when it is enforced.
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
ALTER TABLE user_tenant_memberships ENABLE ROW LEVEL SECURITY;
ALTER TABLE sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE refresh_tokens ENABLE ROW LEVEL SECURITY;
ALTER TABLE invitations ENABLE ROW LEVEL SECURITY;
ALTER TABLE outbox_events ENABLE ROW LEVEL SECURITY;

-- users has no tenant_id: accounts are global, and tenant access is
-- gated by memberships in the service layer. The policy records
-- that intent explicitly instead of leaving the table policy-less
-- (an RLS-enabled table with no policy denies everything to
-- non-owner roles, which would lock a future app role out of login).
CREATE POLICY users_global ON users
    USING (true)
    WITH CHECK (true);

-- Tenant-owned rows: visible only inside their own tenant context.
CREATE POLICY memberships_tenant_isolation ON user_tenant_memberships
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY invitations_tenant_isolation ON invitations
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY outbox_tenant_isolation ON outbox_events
    USING (tenant_id = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id = current_setting('app.current_tenant_id', true));

-- Sessions and refresh tokens carry a tenant only after tenant
-- selection (ADR-011): a fresh session has tenant_id NULL. NULL
-- rows stay visible so login and tenant selection keep working;
-- once a tenant is set, the row is scoped to it.
CREATE POLICY sessions_tenant_isolation ON sessions
    USING (tenant_id IS NULL OR tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id IS NULL OR tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY refresh_tokens_tenant_isolation ON refresh_tokens
    USING (tenant_id IS NULL OR tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id IS NULL OR tenant_id::text = current_setting('app.current_tenant_id', true));
