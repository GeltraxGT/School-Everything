-- down:
-- 0020 down: drop the platform-level tables in reverse dependency
-- order. These tables are platform-owned, not tenant-scoped, so there
-- is no RLS policy or append-only trigger to undo here; the tables
-- themselves carry the whole schema. Compensating rollback only; the
-- migrator itself is up-only (see docs/database/MIGRATION_CONVENTIONS.md).
-- Run by hand against a database that applied 0020.

DROP TABLE IF EXISTS platform_audit;
DROP TABLE IF EXISTS platform_blocks;
DROP TABLE IF EXISTS tenant_plans;
DROP TABLE IF EXISTS tenant_entitlements;
