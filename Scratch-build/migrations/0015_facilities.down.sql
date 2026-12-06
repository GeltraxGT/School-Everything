-- 0015 down: remove the RLS policies, disable RLS, drop the
-- overlap trigger and function, drop the facilities tables.
-- Compensating rollback only; the migrator itself is up-only
-- (see docs/database/MIGRATION_CONVENTIONS.md). Run by hand
-- against a database that applied 0015.
DROP POLICY IF EXISTS facilities_tenant_isolation ON facilities;
DROP POLICY IF EXISTS facility_rooms_tenant_isolation ON facility_rooms;
DROP POLICY IF EXISTS facility_bookings_tenant_isolation ON facility_bookings;
DROP POLICY IF EXISTS facility_assets_tenant_isolation ON facility_assets;
DROP POLICY IF EXISTS facility_maintenance_requests_tenant_isolation ON facility_maintenance_requests;
DROP POLICY IF EXISTS facility_stock_checks_tenant_isolation ON facility_stock_checks;
DROP POLICY IF EXISTS facility_audit_entries_tenant_isolation ON facility_audit_entries;

ALTER TABLE facilities DISABLE ROW LEVEL SECURITY;
ALTER TABLE facility_rooms DISABLE ROW LEVEL SECURITY;
ALTER TABLE facility_bookings DISABLE ROW LEVEL SECURITY;
ALTER TABLE facility_assets DISABLE ROW LEVEL SECURITY;
ALTER TABLE facility_maintenance_requests DISABLE ROW LEVEL SECURITY;
ALTER TABLE facility_stock_checks DISABLE ROW LEVEL SECURITY;
ALTER TABLE facility_audit_entries DISABLE ROW LEVEL SECURITY;

DROP TRIGGER IF EXISTS trg_facility_booking_no_overlap ON facility_bookings;
DROP FUNCTION IF EXISTS facility_booking_no_overlap();

DROP TABLE IF EXISTS facility_audit_entries;
DROP TABLE IF EXISTS facility_stock_checks;
DROP TABLE IF EXISTS facility_maintenance_requests;
DROP TABLE IF EXISTS facility_assets;
DROP TABLE IF EXISTS facility_bookings;
DROP TABLE IF EXISTS facility_rooms;
DROP TABLE IF EXISTS facilities;
