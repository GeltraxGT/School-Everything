-- 0012 down: remove the RLS policies, disable RLS, drop the
-- hostel tables, and drop the supporting (tenant_id, id)
-- indexes on students, academic_years, and campuses.
-- Compensating rollback only; the migrator itself is up-only
-- (see docs/database/MIGRATION_CONVENTIONS.md). Run by hand
-- against a database that applied 0012.
DROP POLICY IF EXISTS hostel_buildings_tenant_isolation ON hostel_buildings;
DROP POLICY IF EXISTS hostel_blocks_tenant_isolation ON hostel_blocks;
DROP POLICY IF EXISTS hostel_floors_tenant_isolation ON hostel_floors;
DROP POLICY IF EXISTS hostel_rooms_tenant_isolation ON hostel_rooms;
DROP POLICY IF EXISTS hostel_beds_tenant_isolation ON hostel_beds;
DROP POLICY IF EXISTS hostel_applications_tenant_isolation ON hostel_applications;
DROP POLICY IF EXISTS hostel_allocations_tenant_isolation ON hostel_allocations;
DROP POLICY IF EXISTS hostel_waitlist_entries_tenant_isolation ON hostel_waitlist_entries;
DROP POLICY IF EXISTS hostel_wardens_tenant_isolation ON hostel_wardens;
DROP POLICY IF EXISTS hostel_duty_rosters_tenant_isolation ON hostel_duty_rosters;
DROP POLICY IF EXISTS hostel_out_passes_tenant_isolation ON hostel_out_passes;
DROP POLICY IF EXISTS hostel_visitors_tenant_isolation ON hostel_visitors;
DROP POLICY IF EXISTS hostel_mess_menus_tenant_isolation ON hostel_mess_menus;
DROP POLICY IF EXISTS hostel_meal_attendance_tenant_isolation ON hostel_meal_attendance;
DROP POLICY IF EXISTS hostel_tickets_tenant_isolation ON hostel_tickets;
DROP POLICY IF EXISTS hostel_roll_calls_tenant_isolation ON hostel_roll_calls;
DROP POLICY IF EXISTS hostel_roll_call_records_tenant_isolation ON hostel_roll_call_records;
DROP POLICY IF EXISTS hostel_incidents_tenant_isolation ON hostel_incidents;
DROP POLICY IF EXISTS hostel_assets_tenant_isolation ON hostel_assets;
DROP POLICY IF EXISTS hostel_stock_checks_tenant_isolation ON hostel_stock_checks;

ALTER TABLE hostel_buildings DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_blocks DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_floors DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_rooms DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_beds DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_applications DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_allocations DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_waitlist_entries DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_wardens DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_duty_rosters DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_out_passes DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_visitors DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_mess_menus DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_meal_attendance DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_tickets DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_roll_calls DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_roll_call_records DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_incidents DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_assets DISABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_stock_checks DISABLE ROW LEVEL SECURITY;

DROP TABLE IF EXISTS hostel_stock_checks;
DROP TABLE IF EXISTS hostel_assets;
DROP TABLE IF EXISTS hostel_incidents;
DROP TABLE IF EXISTS hostel_roll_call_records;
DROP TABLE IF EXISTS hostel_roll_calls;
DROP TABLE IF EXISTS hostel_tickets;
DROP TABLE IF EXISTS hostel_meal_attendance;
DROP TABLE IF EXISTS hostel_mess_menus;
DROP TABLE IF EXISTS hostel_visitors;
DROP TABLE IF EXISTS hostel_out_passes;
DROP TABLE IF EXISTS hostel_duty_rosters;
DROP TABLE IF EXISTS hostel_wardens;
DROP TABLE IF EXISTS hostel_waitlist_entries;
DROP TABLE IF EXISTS hostel_allocations;
DROP TABLE IF EXISTS hostel_applications;
DROP TABLE IF EXISTS hostel_beds;
DROP TABLE IF EXISTS hostel_rooms;
DROP TABLE IF EXISTS hostel_floors;
DROP TABLE IF EXISTS hostel_blocks;
DROP TABLE IF EXISTS hostel_buildings;

DROP INDEX IF EXISTS idx_students_tenant_id;
DROP INDEX IF EXISTS idx_academic_years_tenant_id;
DROP INDEX IF EXISTS idx_campuses_tenant_id;
