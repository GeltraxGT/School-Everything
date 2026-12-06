-- 0005: people domain tables (students, guardians, admissions).
-- Owner: internal/domains/students + internal/domains/admissions.
-- No other module writes to these tables.
--
-- Tenant scope: every tenant-owned table carries tenant_id. The
-- tenants table does not exist yet (institution owner adds it), so
-- tenant_id has no foreign key here, matching migration 0002.
-- structure_id, academic_year_id and campus_id likewise have no
-- foreign keys: the academics and institution tables that will own
-- them do not exist yet. They are opaque UUIDs until those owners
-- land; the application validates their shape only.
--
-- students.application_id and admissions_applications.student_id
-- reference each other, so both foreign keys are added by ALTER
-- TABLE after all tables exist.
CREATE TABLE IF NOT EXISTS admissions_enquiries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    enquirer_name text NOT NULL,
    enquirer_phone text,
    applying_for_structure_id uuid NOT NULL,
    academic_year_id uuid NOT NULL,
    notes text,
    status text NOT NULL DEFAULT 'open'
        CHECK (status IN ('open', 'converted', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid
);

CREATE INDEX IF NOT EXISTS idx_enquiries_tenant_status
    ON admissions_enquiries (tenant_id, status);

CREATE TABLE IF NOT EXISTS admissions_applications (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    enquiry_id uuid REFERENCES admissions_enquiries (id) ON DELETE SET NULL,
    applicant_first_name text NOT NULL,
    applicant_last_name text NOT NULL,
    date_of_birth date NOT NULL,
    applying_for_structure_id uuid NOT NULL,
    academic_year_id uuid NOT NULL,
    status text NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'under_review', 'accepted', 'rejected', 'enrolled', 'withdrawn')),
    review_notes text,
    decided_at timestamptz,
    decided_by_user_id uuid,
    student_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid
);

CREATE INDEX IF NOT EXISTS idx_applications_tenant_status
    ON admissions_applications (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_applications_tenant_year
    ON admissions_applications (tenant_id, academic_year_id);

CREATE TABLE IF NOT EXISTS students (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    user_id uuid REFERENCES users (id) ON DELETE SET NULL,
    application_id uuid,
    admission_number text NOT NULL,
    first_name text NOT NULL,
    last_name text NOT NULL,
    date_of_birth date NOT NULL,
    structure_id uuid NOT NULL,
    academic_year_id uuid NOT NULL,
    campus_id uuid,
    roll_number text,
    enrollment_status text NOT NULL DEFAULT 'enrolled'
        CHECK (enrollment_status IN ('enrolled', 'transferred', 'promoted', 'withdrawn', 'alumni')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid,
    UNIQUE (tenant_id, admission_number)
);

CREATE INDEX IF NOT EXISTS idx_students_tenant_status
    ON students (tenant_id, enrollment_status);
CREATE INDEX IF NOT EXISTS idx_students_tenant_structure
    ON students (tenant_id, structure_id);
CREATE INDEX IF NOT EXISTS idx_students_tenant_year
    ON students (tenant_id, academic_year_id);
CREATE INDEX IF NOT EXISTS idx_students_user
    ON students (user_id);

CREATE TABLE IF NOT EXISTS guardians (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    user_id uuid REFERENCES users (id) ON DELETE SET NULL,
    first_name text NOT NULL,
    last_name text NOT NULL,
    email text,
    phone text,
    emergency_priority integer CHECK (emergency_priority BETWEEN 1 AND 5),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid
);

CREATE INDEX IF NOT EXISTS idx_guardians_tenant
    ON guardians (tenant_id);
CREATE INDEX IF NOT EXISTS idx_guardians_user
    ON guardians (user_id);

-- One row links one guardian to one student, so a parent linked to
-- several children has one row per child, and a student may have
-- several guardians. relationship_type is single-valued per pair.
CREATE TABLE IF NOT EXISTS guardian_relationships (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    guardian_id uuid NOT NULL REFERENCES guardians (id) ON DELETE CASCADE,
    student_id uuid NOT NULL REFERENCES students (id) ON DELETE CASCADE,
    relationship_type text NOT NULL
        CHECK (relationship_type IN ('father', 'mother', 'guardian', 'other')),
    verified boolean NOT NULL DEFAULT false,
    verified_at timestamptz,
    verified_by_user_id uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid,
    UNIQUE (tenant_id, guardian_id, student_id)
);

CREATE INDEX IF NOT EXISTS idx_relationships_tenant_student
    ON guardian_relationships (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_relationships_tenant_guardian
    ON guardian_relationships (tenant_id, guardian_id);

CREATE TABLE IF NOT EXISTS student_consents (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL REFERENCES students (id) ON DELETE CASCADE,
    consent_type text NOT NULL
        CHECK (consent_type IN ('photo_use', 'data_processing', 'field_trip', 'medical_care', 'communication')),
    granted boolean NOT NULL,
    granted_at timestamptz NOT NULL DEFAULT now(),
    granted_by_guardian_id uuid REFERENCES guardians (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid,
    UNIQUE (tenant_id, student_id, consent_type)
);

CREATE INDEX IF NOT EXISTS idx_consents_tenant_student
    ON student_consents (tenant_id, student_id);

-- Guardians named on an application, linked as relationships only
-- when the applicant enrolls and a student record exists.
CREATE TABLE IF NOT EXISTS application_guardians (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    application_id uuid NOT NULL REFERENCES admissions_applications (id) ON DELETE CASCADE,
    guardian_id uuid NOT NULL REFERENCES guardians (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, application_id, guardian_id)
);

CREATE INDEX IF NOT EXISTS idx_application_guardians_application
    ON application_guardians (tenant_id, application_id);

-- Audit trail for promote, transfer, and withdraw moves. Student
-- rows are never deleted on withdrawal; this table records why a
-- status changed and when it takes effect.
CREATE TABLE IF NOT EXISTS student_status_changes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL REFERENCES students (id) ON DELETE CASCADE,
    change_type text NOT NULL
        CHECK (change_type IN ('promoted', 'transferred', 'withdrawn')),
    from_structure_id uuid,
    to_structure_id uuid,
    to_academic_year_id uuid,
    effective_on date NOT NULL,
    reason text,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid
);

CREATE INDEX IF NOT EXISTS idx_status_changes_tenant_student
    ON student_status_changes (tenant_id, student_id);

-- Mutual references between students and applications, added
-- after both tables exist.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'fk_students_application_id'
    ) THEN
        ALTER TABLE students
            ADD CONSTRAINT fk_students_application_id
            FOREIGN KEY (application_id) REFERENCES admissions_applications (id)
            ON DELETE SET NULL;
    END IF;
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'fk_applications_student_id'
    ) THEN
        ALTER TABLE admissions_applications
            ADD CONSTRAINT fk_applications_student_id
            FOREIGN KEY (student_id) REFERENCES students (id)
            ON DELETE SET NULL;
    END IF;
END $$;
