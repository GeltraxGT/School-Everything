-- 0003 down migration. Local development and test resets only.
-- The runner never executes .down.sql files; production rollbacks
-- are compensating migrations. See docs/database/MIGRATION_CONVENTIONS.md.
-- Drops the membership foreign key first: without it, dropping the
-- tenants table would fail while memberships still reference it.
ALTER TABLE user_tenant_memberships DROP CONSTRAINT IF EXISTS fk_memberships_tenant;
DROP TABLE IF EXISTS holidays;
DROP TABLE IF EXISTS terms;
DROP TABLE IF EXISTS academic_years;
DROP TABLE IF EXISTS campuses;
DROP TABLE IF EXISTS config_history;
DROP TABLE IF EXISTS tenant_configs;
DROP TABLE IF EXISTS tenants;
