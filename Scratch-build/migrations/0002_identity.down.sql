-- 0002 down migration. Local development and test resets only.
-- The runner never executes .down.sql files; production rollbacks
-- are compensating migrations. See docs/database/MIGRATION_CONVENTIONS.md.
DROP TABLE IF EXISTS invitations;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS user_tenant_memberships;
DROP TABLE IF EXISTS users;
