-- 0010 down: remove the RLS policies, disable RLS, drop the
-- notifications tables. Compensating rollback only; the migrator
-- itself is up-only (see docs/database/
-- MIGRATION_CONVENTIONS.md). Run by hand against a database that
-- applied 0010.
DROP POLICY IF EXISTS notifications_tenant_isolation ON notifications;
DROP POLICY IF EXISTS notification_preferences_tenant_isolation ON notification_preferences;
DROP POLICY IF EXISTS notification_templates_tenant_isolation ON notification_templates;
DROP POLICY IF EXISTS devices_tenant_isolation ON devices;
DROP POLICY IF EXISTS push_deliveries_tenant_isolation ON push_deliveries;

ALTER TABLE notifications DISABLE ROW LEVEL SECURITY;
ALTER TABLE notification_preferences DISABLE ROW LEVEL SECURITY;
ALTER TABLE notification_templates DISABLE ROW LEVEL SECURITY;
ALTER TABLE devices DISABLE ROW LEVEL SECURITY;
ALTER TABLE push_deliveries DISABLE ROW LEVEL SECURITY;

DROP TABLE IF EXISTS push_deliveries;
DROP TABLE IF EXISTS devices;
DROP TABLE IF EXISTS notification_templates;
DROP TABLE IF EXISTS notification_preferences;
DROP TABLE IF EXISTS notifications;
