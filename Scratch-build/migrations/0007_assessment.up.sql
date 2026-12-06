-- 0007: assessment-owned tables: grading schemes, assessments,
-- marks (one marks model, ADR-012), and mark correction history.
-- Owner: internal/domains/assessment. No other module writes to
-- these tables; other modules read assessment data through the
-- assessment interface, never by direct SQL.
--
-- Foreign keys exist only where the referenced table exists in
-- this branch: marks.assessment_id -> assessments, corrections to
-- marks, assessments.grading_scheme_id -> grading_schemes.
-- subject_id, structure_id, term_id, student_id, and
-- academic_year_id are UUID references to tables owned by other
-- Phase 2 domains (academics, students, institution) that do not
-- exist in this branch yet, so they carry no FK here; the owning
-- domains add them when their tables land. Tenant existence is
-- likewise not enforced by FK: no tenants table exists yet (see
-- 0002). Tenant isolation is enforced at the query boundary
-- (ADR-011), with RLS below as defense in depth.
--
-- Absent stays distinct from zero (ADR-012): a mark row carries a
-- status (present, absent, excused) and marks is NULL whenever the
-- status is not present. A present mark always carries a value.
CREATE TABLE IF NOT EXISTS grading_schemes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    name text NOT NULL,
    boundaries jsonb NOT NULL DEFAULT '[]'::jsonb,
    pass_percentage numeric NOT NULL CHECK (pass_percentage >= 0 AND pass_percentage <= 100),
    academic_year_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_grading_schemes_tenant
    ON grading_schemes (tenant_id);
CREATE INDEX IF NOT EXISTS idx_grading_schemes_tenant_year
    ON grading_schemes (tenant_id, academic_year_id);

CREATE TABLE IF NOT EXISTS assessments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    title text NOT NULL,
    kind text NOT NULL
        CHECK (kind IN ('test', 'exam', 'practical', 'internal')),
    subject_id uuid NOT NULL,
    structure_id uuid NOT NULL,
    term_id uuid,
    grading_scheme_id uuid REFERENCES grading_schemes (id),
    max_marks numeric NOT NULL CHECK (max_marks >= 0),
    weightage numeric CHECK (weightage IS NULL OR (weightage >= 0 AND weightage <= 100)),
    held_on date NOT NULL,
    status text NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'marks_open', 'moderated', 'approved', 'published', 'corrected')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_assessments_tenant
    ON assessments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_assessments_tenant_subject
    ON assessments (tenant_id, subject_id);
CREATE INDEX IF NOT EXISTS idx_assessments_tenant_structure
    ON assessments (tenant_id, structure_id);
CREATE INDEX IF NOT EXISTS idx_assessments_tenant_term
    ON assessments (tenant_id, term_id);
CREATE INDEX IF NOT EXISTS idx_assessments_tenant_status
    ON assessments (tenant_id, status);

CREATE TABLE IF NOT EXISTS marks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    assessment_id uuid NOT NULL REFERENCES assessments (id),
    student_id uuid NOT NULL,
    marks numeric CHECK (marks IS NULL OR marks >= 0),
    status text NOT NULL DEFAULT 'present'
        CHECK (status IN ('present', 'absent', 'excused')),
    grade text,
    moderated_by_user_id uuid,
    corrected boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, assessment_id, student_id),
    CHECK (status = 'present' OR marks IS NULL)
);

CREATE INDEX IF NOT EXISTS idx_marks_tenant_assessment
    ON marks (tenant_id, assessment_id);
CREATE INDEX IF NOT EXISTS idx_marks_tenant_student
    ON marks (tenant_id, student_id);

-- Correction history is append-only: every correction inserts a
-- row here and the previous value is never overwritten in place.
-- Marks are corrected only through the correction path; direct
-- marks updates after publication are rejected by the service.
CREATE TABLE IF NOT EXISTS mark_corrections (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    mark_id uuid NOT NULL REFERENCES marks (id),
    assessment_id uuid NOT NULL,
    student_id uuid NOT NULL,
    previous_marks numeric,
    previous_status text,
    new_marks numeric,
    new_status text NOT NULL,
    reason text NOT NULL,
    corrected_by_user_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_mark_corrections_tenant_mark
    ON mark_corrections (tenant_id, mark_id, created_at);

-- Row-level security, defense in depth only, following 0008: the
-- query-boundary checks and the cross-tenant tests are the real
-- isolation guarantee. The application connects as the table
-- owner today, so these policies bite for a future non-owner app
-- role, not for the owner connection.
ALTER TABLE grading_schemes ENABLE ROW LEVEL SECURITY;
ALTER TABLE assessments ENABLE ROW LEVEL SECURITY;
ALTER TABLE marks ENABLE ROW LEVEL SECURITY;
ALTER TABLE mark_corrections ENABLE ROW LEVEL SECURITY;

CREATE POLICY grading_schemes_tenant_isolation ON grading_schemes
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY assessments_tenant_isolation ON assessments
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY marks_tenant_isolation ON marks
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY mark_corrections_tenant_isolation ON mark_corrections
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
