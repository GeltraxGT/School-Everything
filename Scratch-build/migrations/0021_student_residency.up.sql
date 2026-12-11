-- 0021: day scholar vs hosteller (APP.md §1, G7).
-- Owner: internal/domains/students. Existing rows default to day_scholar.
ALTER TABLE students
    ADD COLUMN IF NOT EXISTS residency text NOT NULL DEFAULT 'day_scholar';

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'students_residency_check') THEN
        ALTER TABLE students ADD CONSTRAINT students_residency_check
            CHECK (residency IN ('day_scholar', 'hosteller'));
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_students_tenant_residency
    ON students (tenant_id, residency);
