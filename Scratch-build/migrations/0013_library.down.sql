-- 0013 down: remove the RLS policies, disable RLS, drop the
-- library tables. Compensating rollback only; the migrator
-- itself is up-only (see docs/database/
-- MIGRATION_CONVENTIONS.md). Run by hand against a database
-- that applied 0013.
DROP POLICY IF EXISTS library_catalogue_items_tenant_isolation ON library_catalogue_items;
DROP POLICY IF EXISTS library_copies_tenant_isolation ON library_copies;
DROP POLICY IF EXISTS library_loans_tenant_isolation ON library_loans;
DROP POLICY IF EXISTS library_reservations_tenant_isolation ON library_reservations;
DROP POLICY IF EXISTS library_fines_tenant_isolation ON library_fines;

ALTER TABLE library_catalogue_items DISABLE ROW LEVEL SECURITY;
ALTER TABLE library_copies DISABLE ROW LEVEL SECURITY;
ALTER TABLE library_loans DISABLE ROW LEVEL SECURITY;
ALTER TABLE library_reservations DISABLE ROW LEVEL SECURITY;
ALTER TABLE library_fines DISABLE ROW LEVEL SECURITY;

DROP TABLE IF EXISTS library_fines;
DROP TABLE IF EXISTS library_reservations;
DROP TABLE IF EXISTS library_loans;
DROP TABLE IF EXISTS library_copies;
DROP TABLE IF EXISTS library_catalogue_items;
