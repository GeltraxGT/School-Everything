-- 0006: timetable and attendance tables.
-- Owners: internal/domains/timetable (timetable_slots,
-- timetable_substitutions) and internal/domains/attendance
-- (attendance_sessions, attendance_records,
-- attendance_corrections). No other module writes to these tables.
--
-- Foreign keys exist only where the referenced table exists in
-- this migration or an earlier one. structure_id, subject_id,
-- staff_user_id, student_id, and academic_year_id reference
-- academics / students / identity concepts whose tables do not
-- exist yet (no tenants table, no academics tables, no students
-- tables at this version), so they are plain UUID columns until
-- those owners land and add the keys. timetable_slot_id,
-- session_id, and slot_id do reference tables created here, so
-- they carry foreign keys.
--
-- starts_at / ends_at are HH:MM text, not time columns: the
-- contract types them as HH:MM strings, and zero-padded HH:MM
-- text orders and overlaps exactly like clock time. A CHECK keeps
-- the shape valid.
CREATE TABLE IF NOT EXISTS timetable_slots (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    structure_id uuid NOT NULL,
    subject_id uuid NOT NULL,
    staff_user_id uuid NOT NULL,
    day_of_week integer NOT NULL CHECK (day_of_week BETWEEN 1 AND 7),
    starts_at text NOT NULL CHECK (starts_at ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
    ends_at text NOT NULL CHECK (ends_at ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
    room text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'scheduled'
        CHECK (status IN ('scheduled', 'cancelled', 'substituted')),
    term_id uuid,
    academic_year_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid,
    CHECK (starts_at < ends_at)
);

CREATE INDEX IF NOT EXISTS idx_timetable_slots_tenant_day_teacher
    ON timetable_slots (tenant_id, day_of_week, staff_user_id);
CREATE INDEX IF NOT EXISTS idx_timetable_slots_tenant_day_room
    ON timetable_slots (tenant_id, day_of_week, room);
CREATE INDEX IF NOT EXISTS idx_timetable_slots_tenant_structure
    ON timetable_slots (tenant_id, structure_id, day_of_week);
CREATE INDEX IF NOT EXISTS idx_timetable_slots_tenant_year
    ON timetable_slots (tenant_id, academic_year_id);

CREATE TABLE IF NOT EXISTS timetable_substitutions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    slot_id uuid NOT NULL REFERENCES timetable_slots (id) ON DELETE CASCADE,
    absent_staff_user_id uuid NOT NULL,
    substitute_staff_user_id uuid NOT NULL,
    date date NOT NULL,
    status text NOT NULL DEFAULT 'requested'
        CHECK (status IN ('requested', 'approved', 'rejected')),
    approved_by_user_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid
);

CREATE INDEX IF NOT EXISTS idx_substitutions_tenant_status_date
    ON timetable_substitutions (tenant_id, status, date);
CREATE INDEX IF NOT EXISTS idx_substitutions_slot_date
    ON timetable_substitutions (slot_id, date);

CREATE TABLE IF NOT EXISTS attendance_sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    structure_id uuid NOT NULL,
    timetable_slot_id uuid REFERENCES timetable_slots (id) ON DELETE SET NULL,
    date date NOT NULL,
    starts_at text NOT NULL CHECK (starts_at ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$'),
    status text NOT NULL DEFAULT 'scheduled'
        CHECK (status IN ('scheduled', 'open', 'closed')),
    marked_by_user_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid
);

CREATE INDEX IF NOT EXISTS idx_attendance_sessions_tenant_structure_date
    ON attendance_sessions (tenant_id, structure_id, date);
CREATE INDEX IF NOT EXISTS idx_attendance_sessions_tenant_date
    ON attendance_sessions (tenant_id, date);
-- One session per slot per date, and one session per structure
-- per date per start time.
CREATE UNIQUE INDEX IF NOT EXISTS idx_attendance_sessions_slot_date_unique
    ON attendance_sessions (tenant_id, timetable_slot_id, date)
    WHERE timetable_slot_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_attendance_sessions_structure_date_time_unique
    ON attendance_sessions (tenant_id, structure_id, date, starts_at);

CREATE TABLE IF NOT EXISTS attendance_records (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    session_id uuid NOT NULL REFERENCES attendance_sessions (id) ON DELETE CASCADE,
    student_id uuid NOT NULL,
    status text NOT NULL
        CHECK (status IN ('present', 'absent', 'late', 'excused')),
    note text NOT NULL DEFAULT '',
    marked_by_user_id uuid,
    marked_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (session_id, student_id)
);

CREATE INDEX IF NOT EXISTS idx_attendance_records_tenant_student
    ON attendance_records (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_attendance_records_session
    ON attendance_records (session_id);

CREATE TABLE IF NOT EXISTS attendance_corrections (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    session_id uuid NOT NULL REFERENCES attendance_sessions (id) ON DELETE CASCADE,
    student_id uuid NOT NULL,
    requested_status text NOT NULL
        CHECK (requested_status IN ('present', 'absent', 'late', 'excused')),
    reason text NOT NULL,
    status text NOT NULL DEFAULT 'requested'
        CHECK (status IN ('requested', 'approved', 'rejected')),
    requested_by_user_id uuid NOT NULL,
    decided_by_user_id uuid,
    decided_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_attendance_corrections_tenant_status
    ON attendance_corrections (tenant_id, status, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_attendance_corrections_session_student
    ON attendance_corrections (session_id, student_id);
-- At most one pending correction per student per session.
CREATE UNIQUE INDEX IF NOT EXISTS idx_attendance_corrections_pending_unique
    ON attendance_corrections (session_id, student_id)
    WHERE status = 'requested';

-- Row-level security, defense in depth only, following migration
-- 0008: the query-boundary checks and the cross-tenant tests are
-- the real isolation guarantee. The application connects as the
-- table owner today, so these policies bite a future non-owner
-- app role, not the owner.
ALTER TABLE timetable_slots ENABLE ROW LEVEL SECURITY;
ALTER TABLE timetable_substitutions ENABLE ROW LEVEL SECURITY;
ALTER TABLE attendance_sessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE attendance_records ENABLE ROW LEVEL SECURITY;
ALTER TABLE attendance_corrections ENABLE ROW LEVEL SECURITY;

CREATE POLICY timetable_slots_tenant_isolation ON timetable_slots
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY timetable_substitutions_tenant_isolation ON timetable_substitutions
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY attendance_sessions_tenant_isolation ON attendance_sessions
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY attendance_records_tenant_isolation ON attendance_records
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY attendance_corrections_tenant_isolation ON attendance_corrections
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
