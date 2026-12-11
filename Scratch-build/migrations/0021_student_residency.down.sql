DROP INDEX IF EXISTS idx_students_tenant_residency;
ALTER TABLE students DROP CONSTRAINT IF EXISTS students_residency_check;
ALTER TABLE students DROP COLUMN IF EXISTS residency;
