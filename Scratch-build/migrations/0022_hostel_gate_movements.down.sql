-- 0022 down: drop the gate movement RLS policy, disable RLS, and drop
-- the table. Compensating rollback only; the migrator itself is up-only
-- (see docs/database/MIGRATION_CONVENTIONS.md). Run by hand against a
-- database that applied 0022.

DROP POLICY IF EXISTS hostel_gate_movements_tenant_isolation ON hostel_gate_movements;

ALTER TABLE hostel_gate_movements DISABLE ROW LEVEL SECURITY;

DROP TABLE IF EXISTS hostel_gate_movements;
