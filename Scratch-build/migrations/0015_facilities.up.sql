-- 0015: facilities-owned tables: facilities, rooms,
-- bookings, assets, maintenance requests, stock checks, and
-- the audit trail.
-- Owner: internal/domains/facilities. No other module writes
-- to these tables; other modules read facilities data through
-- the facilities interface, never by direct SQL.
--
-- Contract: api/openapi/openapi.json v0.4.0-phase4, Facility*
-- schemas. Every contract field is a column; required contract
-- fields are NOT NULL. Status columns carry the initial state
-- as DEFAULT because create requests never supply a status.
-- The audit trail is append-only in intent: the service never
-- updates or deletes audit rows, but the table keeps the
-- standard audit columns so it matches every other table.
--
-- Tenant-consistent foreign keys, same shape as 0012: every FK
-- that names a parent with a tenant_id is composite on
-- (tenant_id, parent_id) against the parent's UNIQUE
-- (tenant_id, id). User references stay single-column FKs to
-- users (id): users are global and carry no tenant_id.
--
-- One active booking per facility and time window IS enforced
-- by the trigger below. A requested or approved booking
-- overlaps another requested or approved booking for the same
-- facility when their time ranges overlap and they name the
-- same room, or when either booking names no room (a
-- facility-wide booking blocks every room). Rejected,
-- cancelled, and completed bookings never block. The trigger
-- takes a transaction advisory lock on the facility first, so
-- two concurrent booking inserts for the same facility cannot
-- both pass the overlap check.
CREATE TABLE IF NOT EXISTS facilities (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    campus_id uuid NOT NULL,
    name text NOT NULL,
    facility_type text NOT NULL
        CHECK (facility_type IN ('room', 'lab', 'auditorium', 'sports_ground', 'library_hall', 'other')),
    capacity integer CHECK (capacity > 0),
    status text NOT NULL DEFAULT 'available'
        CHECK (status IN ('available', 'maintenance', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, campus_id) REFERENCES campuses (tenant_id, id),
    CHECK (char_length(name) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_facilities_tenant_campus
    ON facilities (tenant_id, campus_id);
CREATE INDEX IF NOT EXISTS idx_facilities_tenant_status
    ON facilities (tenant_id, status);

CREATE TABLE IF NOT EXISTS facility_rooms (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    facility_id uuid NOT NULL,
    name text NOT NULL,
    capacity integer CHECK (capacity > 0),
    status text NOT NULL DEFAULT 'available'
        CHECK (status IN ('available', 'maintenance', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, facility_id)
        REFERENCES facilities (tenant_id, id) ON DELETE CASCADE,
    CHECK (char_length(name) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_facility_rooms_tenant_facility
    ON facility_rooms (tenant_id, facility_id);

CREATE TABLE IF NOT EXISTS facility_bookings (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    facility_id uuid NOT NULL,
    room_id uuid,
    booked_by_user_id uuid NOT NULL REFERENCES users (id),
    purpose text NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    status text NOT NULL DEFAULT 'requested'
        CHECK (status IN ('requested', 'approved', 'rejected', 'cancelled', 'completed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, facility_id) REFERENCES facilities (tenant_id, id),
    FOREIGN KEY (tenant_id, room_id)
        REFERENCES facility_rooms (tenant_id, id) ON DELETE SET NULL,
    CHECK (char_length(purpose) <= 256),
    CHECK (ends_at > starts_at)
);

CREATE INDEX IF NOT EXISTS idx_facility_bookings_tenant_facility_window
    ON facility_bookings (tenant_id, facility_id, starts_at, ends_at);
CREATE INDEX IF NOT EXISTS idx_facility_bookings_tenant_user
    ON facility_bookings (tenant_id, booked_by_user_id);

CREATE OR REPLACE FUNCTION facility_booking_no_overlap()
RETURNS trigger AS $$
BEGIN
    IF NEW.status NOT IN ('requested', 'approved') THEN
        RETURN NEW;
    END IF;
    PERFORM pg_advisory_xact_lock(
        hashtext(NEW.tenant_id::text || ':' || NEW.facility_id::text));
    IF EXISTS (
        SELECT 1 FROM facility_bookings b
        WHERE b.tenant_id = NEW.tenant_id
          AND b.facility_id = NEW.facility_id
          AND b.id <> NEW.id
          AND b.status IN ('requested', 'approved')
          AND (NEW.room_id IS NULL OR b.room_id IS NULL OR b.room_id = NEW.room_id)
          AND tstzrange(b.starts_at, b.ends_at) && tstzrange(NEW.starts_at, NEW.ends_at)
    ) THEN
        RAISE EXCEPTION 'facility booking overlaps an existing booking';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_facility_booking_no_overlap ON facility_bookings;
CREATE TRIGGER trg_facility_booking_no_overlap
    BEFORE INSERT OR UPDATE ON facility_bookings
    FOR EACH ROW EXECUTE FUNCTION facility_booking_no_overlap();

CREATE TABLE IF NOT EXISTS facility_assets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    facility_id uuid NOT NULL,
    name text NOT NULL,
    category text NOT NULL
        CHECK (category IN ('equipment', 'furniture', 'lab_equipment', 'sports', 'other')),
    quantity integer NOT NULL CHECK (quantity >= 0),
    condition text NOT NULL DEFAULT 'good'
        CHECK (condition IN ('good', 'fair', 'poor', 'damaged')),
    location text,
    status text NOT NULL DEFAULT 'available'
        CHECK (status IN ('available', 'issued', 'maintenance', 'retired')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, facility_id)
        REFERENCES facilities (tenant_id, id) ON DELETE CASCADE,
    CHECK (char_length(name) <= 128),
    CHECK (location IS NULL OR char_length(location) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_facility_assets_tenant_facility
    ON facility_assets (tenant_id, facility_id);
CREATE INDEX IF NOT EXISTS idx_facility_assets_tenant_status
    ON facility_assets (tenant_id, status);

CREATE TABLE IF NOT EXISTS facility_maintenance_requests (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    facility_id uuid NOT NULL,
    room_id uuid,
    title text NOT NULL,
    description text NOT NULL,
    priority text NOT NULL DEFAULT 'medium'
        CHECK (priority IN ('low', 'medium', 'high', 'urgent')),
    status text NOT NULL DEFAULT 'open'
        CHECK (status IN ('open', 'triaged', 'in_progress', 'resolved', 'closed')),
    reported_by_user_id uuid NOT NULL REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, facility_id) REFERENCES facilities (tenant_id, id),
    FOREIGN KEY (tenant_id, room_id)
        REFERENCES facility_rooms (tenant_id, id) ON DELETE SET NULL,
    CHECK (char_length(title) <= 128),
    CHECK (char_length(description) <= 2048)
);

CREATE INDEX IF NOT EXISTS idx_facility_maintenance_tenant_facility
    ON facility_maintenance_requests (tenant_id, facility_id);
CREATE INDEX IF NOT EXISTS idx_facility_maintenance_tenant_status
    ON facility_maintenance_requests (tenant_id, status);

CREATE TABLE IF NOT EXISTS facility_stock_checks (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    facility_id uuid NOT NULL,
    checked_by_user_id uuid NOT NULL REFERENCES users (id),
    check_date date NOT NULL,
    discrepancy_count integer NOT NULL DEFAULT 0 CHECK (discrepancy_count >= 0),
    notes text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, facility_id) REFERENCES facilities (tenant_id, id),
    CHECK (notes IS NULL OR char_length(notes) <= 1024)
);

CREATE INDEX IF NOT EXISTS idx_facility_stock_checks_tenant_facility_date
    ON facility_stock_checks (tenant_id, facility_id, check_date);

CREATE TABLE IF NOT EXISTS facility_audit_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    actor_user_id uuid NOT NULL REFERENCES users (id),
    action text NOT NULL,
    facility_id uuid,
    booking_id uuid,
    detail text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, facility_id)
        REFERENCES facilities (tenant_id, id) ON DELETE SET NULL,
    FOREIGN KEY (tenant_id, booking_id)
        REFERENCES facility_bookings (tenant_id, id) ON DELETE SET NULL,
    CHECK (char_length(action) <= 64),
    CHECK (detail IS NULL OR char_length(detail) <= 1024)
);

CREATE INDEX IF NOT EXISTS idx_facility_audit_tenant_facility
    ON facility_audit_entries (tenant_id, facility_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_facility_audit_tenant_booking
    ON facility_audit_entries (tenant_id, booking_id);

-- Row-level security, defense in depth only, following 0008 and
-- 0009: the query-boundary checks and the cross-tenant tests are
-- the real isolation guarantee. The application connects as the
-- table owner today, so these policies bite for a future
-- non-owner app role, not for the owner connection.
ALTER TABLE facilities ENABLE ROW LEVEL SECURITY;
ALTER TABLE facility_rooms ENABLE ROW LEVEL SECURITY;
ALTER TABLE facility_bookings ENABLE ROW LEVEL SECURITY;
ALTER TABLE facility_assets ENABLE ROW LEVEL SECURITY;
ALTER TABLE facility_maintenance_requests ENABLE ROW LEVEL SECURITY;
ALTER TABLE facility_stock_checks ENABLE ROW LEVEL SECURITY;
ALTER TABLE facility_audit_entries ENABLE ROW LEVEL SECURITY;

CREATE POLICY facilities_tenant_isolation ON facilities
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY facility_rooms_tenant_isolation ON facility_rooms
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY facility_bookings_tenant_isolation ON facility_bookings
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY facility_assets_tenant_isolation ON facility_assets
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY facility_maintenance_requests_tenant_isolation ON facility_maintenance_requests
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY facility_stock_checks_tenant_isolation ON facility_stock_checks
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY facility_audit_entries_tenant_isolation ON facility_audit_entries
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
