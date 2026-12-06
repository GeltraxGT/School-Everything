-- 0012: hostel-owned tables: buildings, blocks, floors, rooms,
-- beds, applications, allocations, waitlist entries, wardens,
-- duty rosters, out-passes, visitors, mess menus, meal
-- attendance, tickets, roll-calls and their per-resident
-- records, incidents, assets, and stock checks.
-- Owner: internal/domains/hostel. No other module writes to
-- these tables; other modules read hostel data through the
-- hostel interface, never by direct SQL.
--
-- Contract: api/openapi/openapi.json v0.4.0-phase4, Hostel*
-- schemas. Every contract field is a column; required contract
-- fields are NOT NULL. Status columns carry the initial state
-- as DEFAULT because create requests never supply a status.
-- finance is not involved here: no finance table is referenced.
--
-- Tenant-consistent foreign keys: every FK that names a parent
-- with a tenant_id is composite on (tenant_id, parent_id)
-- against the parent's UNIQUE (tenant_id, id), so a child row
-- cannot name a parent from another tenant. Parents created
-- here carry UNIQUE (tenant_id, id) for exactly that purpose.
-- The three pre-existing parents (students, academic_years,
-- campuses) get an additive UNIQUE index on (tenant_id, id)
-- below; id is already a primary key, so the index cannot fail
-- on existing data and changes no other domain's behaviour.
-- User references stay single-column FKs to users (id): users
-- are global and carry no tenant_id (migration 0008).
--
-- Deliberately NOT enforced in the database, service rules:
-- room_number is unique within a building in the contract, but
-- a room names only its floor, so the database cannot express
-- building scope; the service checks it. An allocation names
-- bed, room, and building separately; the bed-in-room-in-
-- building chain is enforced link by link, not across the
-- three allocation columns at once. Waitlist positions are
-- service-managed queue order, not a database constraint.
-- One active allocation per bed IS enforced: the partial
-- unique index below.
CREATE UNIQUE INDEX IF NOT EXISTS idx_students_tenant_id
    ON students (tenant_id, id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_academic_years_tenant_id
    ON academic_years (tenant_id, id);
CREATE UNIQUE INDEX IF NOT EXISTS idx_campuses_tenant_id
    ON campuses (tenant_id, id);

CREATE TABLE IF NOT EXISTS hostel_buildings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    campus_id uuid,
    name text NOT NULL,
    building_type text NOT NULL
        CHECK (building_type IN ('boys', 'girls', 'mixed', 'staff')),
    address text,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'maintenance')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, campus_id) REFERENCES campuses (tenant_id, id),
    CHECK (char_length(name) <= 128),
    CHECK (address IS NULL OR char_length(address) <= 256)
);

CREATE INDEX IF NOT EXISTS idx_hostel_buildings_tenant_status
    ON hostel_buildings (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_hostel_buildings_tenant_campus
    ON hostel_buildings (tenant_id, campus_id);

CREATE TABLE IF NOT EXISTS hostel_blocks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    building_id uuid NOT NULL,
    name text NOT NULL,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'maintenance')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, building_id)
        REFERENCES hostel_buildings (tenant_id, id) ON DELETE CASCADE,
    CHECK (char_length(name) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_hostel_blocks_tenant_building
    ON hostel_blocks (tenant_id, building_id);

CREATE TABLE IF NOT EXISTS hostel_floors (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    block_id uuid NOT NULL,
    floor_number integer NOT NULL CHECK (floor_number >= 0),
    name text,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'maintenance')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, block_id, floor_number),
    FOREIGN KEY (tenant_id, block_id)
        REFERENCES hostel_blocks (tenant_id, id) ON DELETE CASCADE,
    CHECK (name IS NULL OR char_length(name) <= 64)
);

CREATE INDEX IF NOT EXISTS idx_hostel_floors_tenant_block
    ON hostel_floors (tenant_id, block_id);

CREATE TABLE IF NOT EXISTS hostel_rooms (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    floor_id uuid NOT NULL,
    room_number text NOT NULL,
    room_type text NOT NULL
        CHECK (room_type IN ('single', 'double', 'triple', 'dormitory', 'suite')),
    capacity integer NOT NULL CHECK (capacity > 0),
    status text NOT NULL DEFAULT 'available'
        CHECK (status IN ('available', 'occupied', 'maintenance', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, floor_id)
        REFERENCES hostel_floors (tenant_id, id) ON DELETE CASCADE,
    CHECK (char_length(room_number) <= 32)
);

CREATE INDEX IF NOT EXISTS idx_hostel_rooms_tenant_floor
    ON hostel_rooms (tenant_id, floor_id);
CREATE INDEX IF NOT EXISTS idx_hostel_rooms_tenant_status
    ON hostel_rooms (tenant_id, status);

CREATE TABLE IF NOT EXISTS hostel_beds (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    room_id uuid NOT NULL,
    bed_number text NOT NULL,
    status text NOT NULL DEFAULT 'available'
        CHECK (status IN ('available', 'occupied', 'reserved', 'maintenance', 'out_of_service')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, room_id, bed_number),
    FOREIGN KEY (tenant_id, room_id)
        REFERENCES hostel_rooms (tenant_id, id) ON DELETE CASCADE,
    CHECK (char_length(bed_number) <= 32)
);

CREATE INDEX IF NOT EXISTS idx_hostel_beds_tenant_room_status
    ON hostel_beds (tenant_id, room_id, status);

CREATE TABLE IF NOT EXISTS hostel_applications (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL,
    academic_year_id uuid NOT NULL,
    building_id uuid,
    preferred_room_type text
        CHECK (preferred_room_type IS NULL OR preferred_room_type IN ('single', 'double', 'triple', 'dormitory', 'suite')),
    decision_note text,
    status text NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'under_review', 'approved', 'rejected', 'withdrawn', 'waitlisted')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    FOREIGN KEY (tenant_id, academic_year_id) REFERENCES academic_years (tenant_id, id),
    FOREIGN KEY (tenant_id, building_id)
        REFERENCES hostel_buildings (tenant_id, id) ON DELETE SET NULL,
    CHECK (decision_note IS NULL OR char_length(decision_note) <= 512)
);

CREATE INDEX IF NOT EXISTS idx_hostel_applications_tenant_student
    ON hostel_applications (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_hostel_applications_tenant_status
    ON hostel_applications (tenant_id, status);

CREATE TABLE IF NOT EXISTS hostel_allocations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL,
    bed_id uuid NOT NULL,
    building_id uuid NOT NULL,
    room_id uuid NOT NULL,
    academic_year_id uuid NOT NULL,
    check_in_at timestamptz,
    check_out_at timestamptz,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'transferred', 'checked_out', 'vacated')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    FOREIGN KEY (tenant_id, bed_id) REFERENCES hostel_beds (tenant_id, id),
    FOREIGN KEY (tenant_id, building_id) REFERENCES hostel_buildings (tenant_id, id),
    FOREIGN KEY (tenant_id, room_id) REFERENCES hostel_rooms (tenant_id, id),
    FOREIGN KEY (tenant_id, academic_year_id) REFERENCES academic_years (tenant_id, id),
    CHECK (check_out_at IS NULL OR check_in_at IS NULL OR check_out_at >= check_in_at)
);

-- One active allocation per bed: a second active allocation
-- for the same bed is rejected; a vacated or transferred
-- allocation frees the bed for a new active one.
CREATE UNIQUE INDEX IF NOT EXISTS idx_hostel_allocations_one_active_bed
    ON hostel_allocations (tenant_id, bed_id) WHERE status = 'active';
CREATE INDEX IF NOT EXISTS idx_hostel_allocations_tenant_student
    ON hostel_allocations (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_hostel_allocations_tenant_status
    ON hostel_allocations (tenant_id, status);

CREATE TABLE IF NOT EXISTS hostel_waitlist_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL,
    building_id uuid,
    preferred_room_type text
        CHECK (preferred_room_type IS NULL OR preferred_room_type IN ('single', 'double', 'triple', 'dormitory', 'suite')),
    position integer NOT NULL CHECK (position >= 1),
    status text NOT NULL DEFAULT 'waiting'
        CHECK (status IN ('waiting', 'offered', 'allocated', 'expired', 'cancelled')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    FOREIGN KEY (tenant_id, building_id)
        REFERENCES hostel_buildings (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_hostel_waitlist_tenant_student
    ON hostel_waitlist_entries (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_hostel_waitlist_tenant_status_position
    ON hostel_waitlist_entries (tenant_id, status, position);

CREATE TABLE IF NOT EXISTS hostel_wardens (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    user_id uuid NOT NULL REFERENCES users (id),
    building_id uuid NOT NULL,
    role text NOT NULL
        CHECK (role IN ('warden', 'caretaker', 'assistant_warden')),
    duty_phone text,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, building_id) REFERENCES hostel_buildings (tenant_id, id),
    CHECK (duty_phone IS NULL OR char_length(duty_phone) <= 32)
);

CREATE INDEX IF NOT EXISTS idx_hostel_wardens_tenant_building
    ON hostel_wardens (tenant_id, building_id);
CREATE INDEX IF NOT EXISTS idx_hostel_wardens_tenant_user
    ON hostel_wardens (tenant_id, user_id);

CREATE TABLE IF NOT EXISTS hostel_duty_rosters (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    building_id uuid NOT NULL,
    warden_user_id uuid NOT NULL REFERENCES users (id),
    duty_date date NOT NULL,
    shift text NOT NULL
        CHECK (shift IN ('day', 'night', 'weekend')),
    notes text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, building_id) REFERENCES hostel_buildings (tenant_id, id),
    CHECK (notes IS NULL OR char_length(notes) <= 512)
);

CREATE INDEX IF NOT EXISTS idx_hostel_duty_rosters_tenant_building_date
    ON hostel_duty_rosters (tenant_id, building_id, duty_date);

CREATE TABLE IF NOT EXISTS hostel_out_passes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL,
    allocation_id uuid NOT NULL,
    reason text NOT NULL,
    leave_at timestamptz NOT NULL,
    expected_return_at timestamptz NOT NULL,
    actual_return_at timestamptz,
    approved_by_user_id uuid REFERENCES users (id),
    guardian_approved boolean,
    status text NOT NULL DEFAULT 'requested'
        CHECK (status IN ('requested', 'approved', 'rejected', 'returned', 'overdue', 'cancelled')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    FOREIGN KEY (tenant_id, allocation_id) REFERENCES hostel_allocations (tenant_id, id),
    CHECK (char_length(reason) <= 512),
    CHECK (expected_return_at > leave_at),
    CHECK (actual_return_at IS NULL OR actual_return_at >= leave_at)
);

CREATE INDEX IF NOT EXISTS idx_hostel_out_passes_tenant_student
    ON hostel_out_passes (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_hostel_out_passes_tenant_allocation
    ON hostel_out_passes (tenant_id, allocation_id);
CREATE INDEX IF NOT EXISTS idx_hostel_out_passes_tenant_status
    ON hostel_out_passes (tenant_id, status);

CREATE TABLE IF NOT EXISTS hostel_visitors (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL,
    visitor_name text NOT NULL,
    visitor_phone text,
    relation text,
    visit_date date NOT NULL,
    purpose text NOT NULL,
    checked_in_at timestamptz,
    checked_out_at timestamptz,
    status text NOT NULL DEFAULT 'registered'
        CHECK (status IN ('registered', 'approved', 'checked_in', 'checked_out', 'rejected')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    CHECK (char_length(visitor_name) <= 128),
    CHECK (visitor_phone IS NULL OR char_length(visitor_phone) <= 32),
    CHECK (relation IS NULL OR char_length(relation) <= 64),
    CHECK (char_length(purpose) <= 256),
    CHECK (checked_out_at IS NULL OR checked_in_at IS NULL OR checked_out_at >= checked_in_at)
);

CREATE INDEX IF NOT EXISTS idx_hostel_visitors_tenant_student
    ON hostel_visitors (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_hostel_visitors_tenant_date
    ON hostel_visitors (tenant_id, visit_date);

CREATE TABLE IF NOT EXISTS hostel_mess_menus (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    building_id uuid NOT NULL,
    menu_date date NOT NULL,
    meal text NOT NULL
        CHECK (meal IN ('breakfast', 'lunch', 'snacks', 'dinner')),
    items text[] NOT NULL DEFAULT '{}',
    published boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, building_id, menu_date, meal),
    FOREIGN KEY (tenant_id, building_id) REFERENCES hostel_buildings (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_hostel_mess_menus_tenant_building_date
    ON hostel_mess_menus (tenant_id, building_id, menu_date);

CREATE TABLE IF NOT EXISTS hostel_meal_attendance (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    menu_id uuid NOT NULL,
    student_id uuid NOT NULL,
    meal text NOT NULL
        CHECK (meal IN ('breakfast', 'lunch', 'snacks', 'dinner')),
    attended boolean NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, menu_id, student_id),
    FOREIGN KEY (tenant_id, menu_id)
        REFERENCES hostel_mess_menus (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_hostel_meal_attendance_tenant_menu
    ON hostel_meal_attendance (tenant_id, menu_id);

CREATE TABLE IF NOT EXISTS hostel_tickets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL,
    building_id uuid NOT NULL,
    room_id uuid,
    category text NOT NULL
        CHECK (category IN ('maintenance', 'plumbing', 'electrical', 'housekeeping', 'internet', 'other')),
    title text NOT NULL,
    description text NOT NULL,
    priority text NOT NULL DEFAULT 'medium'
        CHECK (priority IN ('low', 'medium', 'high', 'urgent')),
    status text NOT NULL DEFAULT 'open'
        CHECK (status IN ('open', 'triaged', 'in_progress', 'resolved', 'closed', 'escalated')),
    assigned_to_user_id uuid REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    FOREIGN KEY (tenant_id, building_id) REFERENCES hostel_buildings (tenant_id, id),
    FOREIGN KEY (tenant_id, room_id)
        REFERENCES hostel_rooms (tenant_id, id) ON DELETE SET NULL,
    CHECK (char_length(title) <= 128),
    CHECK (char_length(description) <= 1024)
);

CREATE INDEX IF NOT EXISTS idx_hostel_tickets_tenant_building
    ON hostel_tickets (tenant_id, building_id);
CREATE INDEX IF NOT EXISTS idx_hostel_tickets_tenant_student
    ON hostel_tickets (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_hostel_tickets_tenant_status
    ON hostel_tickets (tenant_id, status);

CREATE TABLE IF NOT EXISTS hostel_roll_calls (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    building_id uuid NOT NULL,
    roll_call_date date NOT NULL,
    session text NOT NULL
        CHECK (session IN ('morning', 'evening', 'night')),
    present_count integer NOT NULL DEFAULT 0 CHECK (present_count >= 0),
    absent_count integer NOT NULL DEFAULT 0 CHECK (absent_count >= 0),
    marked_by_user_id uuid REFERENCES users (id),
    status text NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, building_id, roll_call_date, session),
    FOREIGN KEY (tenant_id, building_id) REFERENCES hostel_buildings (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_hostel_roll_calls_tenant_building_date
    ON hostel_roll_calls (tenant_id, building_id, roll_call_date);

-- Per-resident roll-call records: the contract carries them as
-- the records array on a roll-call, so they live in their own
-- table, one row per resident per roll-call.
CREATE TABLE IF NOT EXISTS hostel_roll_call_records (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    roll_call_id uuid NOT NULL,
    student_id uuid NOT NULL,
    status text NOT NULL
        CHECK (status IN ('present', 'absent', 'on_leave')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, roll_call_id, student_id),
    FOREIGN KEY (tenant_id, roll_call_id)
        REFERENCES hostel_roll_calls (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_hostel_roll_call_records_tenant_roll_call
    ON hostel_roll_call_records (tenant_id, roll_call_id);

CREATE TABLE IF NOT EXISTS hostel_incidents (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    building_id uuid NOT NULL,
    room_id uuid,
    student_id uuid,
    title text NOT NULL,
    description text NOT NULL,
    severity text NOT NULL
        CHECK (severity IN ('low', 'medium', 'high', 'critical')),
    status text NOT NULL DEFAULT 'reported'
        CHECK (status IN ('reported', 'under_review', 'resolved', 'closed')),
    restricted boolean NOT NULL DEFAULT false,
    reported_by_user_id uuid NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, building_id) REFERENCES hostel_buildings (tenant_id, id),
    FOREIGN KEY (tenant_id, room_id)
        REFERENCES hostel_rooms (tenant_id, id) ON DELETE SET NULL,
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    CHECK (char_length(title) <= 128),
    CHECK (char_length(description) <= 2048)
);

CREATE INDEX IF NOT EXISTS idx_hostel_incidents_tenant_building
    ON hostel_incidents (tenant_id, building_id);
CREATE INDEX IF NOT EXISTS idx_hostel_incidents_tenant_status
    ON hostel_incidents (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_hostel_incidents_tenant_student
    ON hostel_incidents (tenant_id, student_id);

CREATE TABLE IF NOT EXISTS hostel_assets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    building_id uuid NOT NULL,
    name text NOT NULL,
    category text NOT NULL
        CHECK (category IN ('furniture', 'appliance', 'linen', 'kitchen', 'sports', 'other')),
    quantity integer NOT NULL CHECK (quantity >= 0),
    condition text NOT NULL DEFAULT 'good'
        CHECK (condition IN ('good', 'fair', 'poor', 'damaged')),
    location text,
    status text NOT NULL DEFAULT 'available'
        CHECK (status IN ('available', 'issued', 'maintenance', 'retired')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, building_id) REFERENCES hostel_buildings (tenant_id, id),
    CHECK (char_length(name) <= 128),
    CHECK (location IS NULL OR char_length(location) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_hostel_assets_tenant_building
    ON hostel_assets (tenant_id, building_id);
CREATE INDEX IF NOT EXISTS idx_hostel_assets_tenant_status
    ON hostel_assets (tenant_id, status);

CREATE TABLE IF NOT EXISTS hostel_stock_checks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    building_id uuid NOT NULL,
    checked_by_user_id uuid NOT NULL REFERENCES users (id),
    check_date date NOT NULL,
    discrepancy_count integer NOT NULL DEFAULT 0 CHECK (discrepancy_count >= 0),
    notes text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, building_id) REFERENCES hostel_buildings (tenant_id, id),
    CHECK (notes IS NULL OR char_length(notes) <= 1024)
);

CREATE INDEX IF NOT EXISTS idx_hostel_stock_checks_tenant_building_date
    ON hostel_stock_checks (tenant_id, building_id, check_date);

-- Row-level security, defense in depth only, following 0008 and
-- 0009: the query-boundary checks and the cross-tenant tests are
-- the real isolation guarantee. The application connects as the
-- table owner today, so these policies bite for a future
-- non-owner app role, not for the owner connection.
ALTER TABLE hostel_buildings ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_blocks ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_floors ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_rooms ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_beds ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_applications ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_allocations ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_waitlist_entries ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_wardens ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_duty_rosters ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_out_passes ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_visitors ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_mess_menus ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_meal_attendance ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_tickets ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_roll_calls ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_roll_call_records ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_incidents ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_assets ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_stock_checks ENABLE ROW LEVEL SECURITY;

CREATE POLICY hostel_buildings_tenant_isolation ON hostel_buildings
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_blocks_tenant_isolation ON hostel_blocks
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_floors_tenant_isolation ON hostel_floors
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_rooms_tenant_isolation ON hostel_rooms
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_beds_tenant_isolation ON hostel_beds
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_applications_tenant_isolation ON hostel_applications
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_allocations_tenant_isolation ON hostel_allocations
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_waitlist_entries_tenant_isolation ON hostel_waitlist_entries
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_wardens_tenant_isolation ON hostel_wardens
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_duty_rosters_tenant_isolation ON hostel_duty_rosters
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_out_passes_tenant_isolation ON hostel_out_passes
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_visitors_tenant_isolation ON hostel_visitors
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_mess_menus_tenant_isolation ON hostel_mess_menus
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_meal_attendance_tenant_isolation ON hostel_meal_attendance
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_tickets_tenant_isolation ON hostel_tickets
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_roll_calls_tenant_isolation ON hostel_roll_calls
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_roll_call_records_tenant_isolation ON hostel_roll_call_records
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_incidents_tenant_isolation ON hostel_incidents
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_assets_tenant_isolation ON hostel_assets
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY hostel_stock_checks_tenant_isolation ON hostel_stock_checks
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
