-- 0008 down: remove the RLS policies, disable RLS, drop the relay
-- scheduling column and index. Compensating rollback only; the
-- migrator itself is up-only (see docs/database/
-- MIGRATION_CONVENTIONS.md). Run by hand against a database that
-- applied 0008.
DROP POLICY IF EXISTS users_global ON users;
DROP POLICY IF EXISTS memberships_tenant_isolation ON user_tenant_memberships;
DROP POLICY IF EXISTS invitations_tenant_isolation ON invitations;
DROP POLICY IF EXISTS outbox_tenant_isolation ON outbox_events;
DROP POLICY IF EXISTS sessions_tenant_isolation ON sessions;
DROP POLICY IF EXISTS refresh_tokens_tenant_isolation ON refresh_tokens;

ALTER TABLE users DISABLE ROW LEVEL SECURITY;
ALTER TABLE user_tenant_memberships DISABLE ROW LEVEL SECURITY;
ALTER TABLE sessions DISABLE ROW LEVEL SECURITY;
ALTER TABLE refresh_tokens DISABLE ROW LEVEL SECURITY;
ALTER TABLE invitations DISABLE ROW LEVEL SECURITY;
ALTER TABLE outbox_events DISABLE ROW LEVEL SECURITY;

DROP INDEX IF EXISTS idx_outbox_relay;

ALTER TABLE outbox_events DROP COLUMN IF EXISTS next_attempt_at;
