-- 0004 down: remove the academics tables. Compensating rollback
-- only; the migrator itself is up-only (see docs/database/
-- MIGRATION_CONVENTIONS.md). Run by hand against a database that
-- applied 0004.
DROP POLICY IF EXISTS roster_tenant_isolation ON roster_memberships;
DROP POLICY IF EXISTS assignments_tenant_isolation ON faculty_assignments;
DROP POLICY IF EXISTS subjects_tenant_isolation ON subjects;
DROP POLICY IF EXISTS structures_tenant_isolation ON academic_structures;

ALTER TABLE roster_memberships DISABLE ROW LEVEL SECURITY;
ALTER TABLE faculty_assignments DISABLE ROW LEVEL SECURITY;
ALTER TABLE subjects DISABLE ROW LEVEL SECURITY;
ALTER TABLE academic_structures DISABLE ROW LEVEL SECURITY;

DROP TABLE IF EXISTS roster_memberships;
DROP TABLE IF EXISTS faculty_assignments;
DROP TABLE IF EXISTS subjects;
DROP TABLE IF EXISTS academic_structures;
