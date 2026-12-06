-- 0004: academics-owned tables.
-- Owner: internal/domains/academics. No other module writes to these
-- tables; other modules read academics data through the academics
-- interface, never by direct SQL.
--
-- One structure model serves schools and higher education
-- (PRODUCT_SCOPE section 2.5, ADR-012): kind is a single enum
-- (grade, section, faculty, department, programme, course,
-- semester, batch). A school grade and a university programme are
-- rows in the same table, distinguished by kind and parentage.
--
-- KNOWN LIMITATIONS, same shape as migration 0002:
-- - tenant_id is a UUID column with NO foreign key to a tenants
--   table. The tenants table does not exist yet; the institution
--   owner adds it and the FK in its own migration.
-- - academic_year_id has NO foreign key: the academic_years table
--   does not exist yet (institution academic calendar, Phase 2).
--   The value is an opaque UUID supplied by the caller.
-- - campus_id has NO foreign key: the campuses table does not
--   exist yet (institution, Phase 1/2).
-- - roster_memberships.student_id has NO foreign key: the students
--   table does not exist yet (students domain, Phase 2). The value
--   is an opaque student UUID supplied by the caller.
-- - faculty_assignments.staff_user_id DOES reference users (id):
--   the users table exists (migration 0002), and the FK is the
--   check that an assignment names a real account, without the
--   academics domain reading identity tables.
CREATE TABLE IF NOT EXISTS academic_structures (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    kind text NOT NULL
        CHECK (kind IN ('grade', 'section', 'faculty', 'department', 'programme', 'course', 'semester', 'batch')),
    name text NOT NULL,
    code text NOT NULL,
    academic_year_id uuid NOT NULL,
    parent_id uuid REFERENCES academic_structures (id),
    campus_id uuid,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid,
    UNIQUE (tenant_id, code)
);

CREATE INDEX IF NOT EXISTS idx_structures_tenant_kind
    ON academic_structures (tenant_id, kind);
CREATE INDEX IF NOT EXISTS idx_structures_tenant_parent
    ON academic_structures (tenant_id, parent_id);
CREATE INDEX IF NOT EXISTS idx_structures_tenant_year
    ON academic_structures (tenant_id, academic_year_id);

CREATE TABLE IF NOT EXISTS subjects (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    name text NOT NULL,
    code text NOT NULL,
    credits integer CHECK (credits BETWEEN 0 AND 30),
    structure_id uuid REFERENCES academic_structures (id),
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid,
    UNIQUE (tenant_id, code)
);

CREATE INDEX IF NOT EXISTS idx_subjects_tenant_structure
    ON subjects (tenant_id, structure_id);

CREATE TABLE IF NOT EXISTS faculty_assignments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    staff_user_id uuid NOT NULL REFERENCES users (id),
    structure_id uuid NOT NULL REFERENCES academic_structures (id),
    subject_id uuid REFERENCES subjects (id),
    role text NOT NULL
        CHECK (role IN ('teacher', 'class_teacher', 'coordinator', 'assistant')),
    academic_year_id uuid NOT NULL,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid
);

-- One active assignment per staff member, structure, subject,
-- academic year, and role. NULLS NOT DISTINCT so a
-- whole-structure assignment (subject_id NULL) also dedupes.
CREATE UNIQUE INDEX IF NOT EXISTS idx_assignments_active_unique
    ON faculty_assignments (tenant_id, staff_user_id, structure_id, subject_id, academic_year_id, role)
    NULLS NOT DISTINCT
    WHERE status = 'active';

CREATE INDEX IF NOT EXISTS idx_assignments_tenant_structure
    ON faculty_assignments (tenant_id, structure_id);
CREATE INDEX IF NOT EXISTS idx_assignments_tenant_staff
    ON faculty_assignments (tenant_id, staff_user_id);

CREATE TABLE IF NOT EXISTS roster_memberships (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    structure_id uuid NOT NULL REFERENCES academic_structures (id),
    student_id uuid NOT NULL,
    academic_year_id uuid NOT NULL,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'removed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid,
    UNIQUE (tenant_id, structure_id, student_id, academic_year_id)
);

CREATE INDEX IF NOT EXISTS idx_roster_tenant_structure
    ON roster_memberships (tenant_id, structure_id, status);

-- Row-level security, defense in depth only, mirroring migration
-- 0008. The query-boundary tenant_id filters in the academics
-- service and the cross-tenant tests remain the real isolation
-- guarantee; these policies are a second net for a query that
-- forgets its filter. Same owner caveat as 0008: the role that
-- runs migrations owns these tables and bypasses RLS unless FORCE
-- ROW LEVEL SECURITY is set, so the policies bite for non-owner
-- roles today and for the application only once a non-owner app
-- role exists. See docs/database/RLS.md.
ALTER TABLE academic_structures ENABLE ROW LEVEL SECURITY;
ALTER TABLE subjects ENABLE ROW LEVEL SECURITY;
ALTER TABLE faculty_assignments ENABLE ROW LEVEL SECURITY;
ALTER TABLE roster_memberships ENABLE ROW LEVEL SECURITY;

CREATE POLICY structures_tenant_isolation ON academic_structures
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY subjects_tenant_isolation ON subjects
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY assignments_tenant_isolation ON faculty_assignments
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY roster_tenant_isolation ON roster_memberships
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
