-- 0014 down: remove the RLS policies, disable RLS, drop the
-- transport tables. Compensating rollback only; the migrator
-- itself is up-only (see docs/database/
-- MIGRATION_CONVENTIONS.md). Run by hand against a database
-- that applied 0014.
DROP POLICY IF EXISTS transport_routes_tenant_isolation ON transport_routes;
DROP POLICY IF EXISTS transport_stops_tenant_isolation ON transport_stops;
DROP POLICY IF EXISTS transport_vehicles_tenant_isolation ON transport_vehicles;
DROP POLICY IF EXISTS transport_vehicle_documents_tenant_isolation ON transport_vehicle_documents;
DROP POLICY IF EXISTS transport_drivers_tenant_isolation ON transport_drivers;
DROP POLICY IF EXISTS transport_attendants_tenant_isolation ON transport_attendants;
DROP POLICY IF EXISTS transport_assignments_tenant_isolation ON transport_assignments;

ALTER TABLE transport_routes DISABLE ROW LEVEL SECURITY;
ALTER TABLE transport_stops DISABLE ROW LEVEL SECURITY;
ALTER TABLE transport_vehicles DISABLE ROW LEVEL SECURITY;
ALTER TABLE transport_vehicle_documents DISABLE ROW LEVEL SECURITY;
ALTER TABLE transport_drivers DISABLE ROW LEVEL SECURITY;
ALTER TABLE transport_attendants DISABLE ROW LEVEL SECURITY;
ALTER TABLE transport_assignments DISABLE ROW LEVEL SECURITY;

DROP TABLE IF EXISTS transport_assignments;
DROP TABLE IF EXISTS transport_attendants;
DROP TABLE IF EXISTS transport_drivers;
DROP TABLE IF EXISTS transport_vehicle_documents;
DROP TABLE IF EXISTS transport_vehicles;
DROP TABLE IF EXISTS transport_stops;
DROP TABLE IF EXISTS transport_routes;
