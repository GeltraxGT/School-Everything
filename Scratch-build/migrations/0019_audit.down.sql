-- 0019 down: drop the audit RLS policies, disable RLS,
-- drop the append-only triggers, and drop the audit tables in
-- reverse dependency order. The append_only_no_mutation
-- function itself is owned by 0017 and is dropped there.
-- Compensating rollback only; the migrator itself is up-only
-- (see docs/database/MIGRATION_CONVENTIONS.md). Run by hand
-- against a database that applied 0019.
DROP POLICY IF EXISTS audit_events_tenant_isolation ON audit_events;
DROP POLICY IF EXISTS app_log_entries_tenant_isolation ON app_log_entries;
DROP POLICY IF EXISTS audit_error_groups_tenant_isolation ON audit_error_groups;
DROP POLICY IF EXISTS audit_saved_searches_tenant_isolation ON audit_saved_searches;
DROP POLICY IF EXISTS audit_export_jobs_tenant_isolation ON audit_export_jobs;

ALTER TABLE audit_events DISABLE ROW LEVEL SECURITY;
ALTER TABLE app_log_entries DISABLE ROW LEVEL SECURITY;
ALTER TABLE audit_error_groups DISABLE ROW LEVEL SECURITY;
ALTER TABLE audit_saved_searches DISABLE ROW LEVEL SECURITY;
ALTER TABLE audit_export_jobs DISABLE ROW LEVEL SECURITY;

DROP TRIGGER IF EXISTS trg_audit_events_append_only ON audit_events;
DROP TRIGGER IF EXISTS trg_app_log_entries_append_only ON app_log_entries;
DROP TABLE IF EXISTS audit_export_jobs;
DROP TABLE IF EXISTS audit_saved_searches;
DROP TABLE IF EXISTS audit_error_groups;
DROP TABLE IF EXISTS app_log_entries;
DROP TABLE IF EXISTS audit_events;
