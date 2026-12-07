-- 0018 down: drop the analytics RLS policies, disable RLS,
-- and drop the analytics tables in reverse dependency order.
-- Compensating rollback only; the migrator itself is up-only
-- (see docs/database/MIGRATION_CONVENTIONS.md). Run by hand
-- against a database that applied 0018.
DROP POLICY IF EXISTS analytics_report_definitions_tenant_isolation ON analytics_report_definitions;
DROP POLICY IF EXISTS analytics_report_runs_tenant_isolation ON analytics_report_runs;
DROP POLICY IF EXISTS analytics_scheduled_reports_tenant_isolation ON analytics_scheduled_reports;
DROP POLICY IF EXISTS analytics_export_jobs_tenant_isolation ON analytics_export_jobs;

ALTER TABLE analytics_report_definitions DISABLE ROW LEVEL SECURITY;
ALTER TABLE analytics_report_runs DISABLE ROW LEVEL SECURITY;
ALTER TABLE analytics_scheduled_reports DISABLE ROW LEVEL SECURITY;
ALTER TABLE analytics_export_jobs DISABLE ROW LEVEL SECURITY;
DROP TABLE IF EXISTS analytics_export_jobs;
DROP TABLE IF EXISTS analytics_scheduled_reports;
DROP TABLE IF EXISTS analytics_report_runs;
DROP TABLE IF EXISTS analytics_report_definitions;
