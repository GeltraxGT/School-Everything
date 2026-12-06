-- 0014: transport-owned tables: routes, stops, vehicles,
-- vehicle documents, drivers, attendants, and student-route
-- assignments.
-- Owner: internal/domains/transport. No other module writes to
-- these tables; other modules read transport data through the
-- transport interface, never by direct SQL.
--
-- Contract: api/openapi/openapi.json v0.4.0-phase4, Transport*
-- schemas. Every contract field is a column; required contract
-- fields are NOT NULL. Status columns carry the initial state
-- as DEFAULT because create requests never supply a status.
--
-- There is no separate trips table in the contract: a trip is
-- a pickup or drop leg of an assignment
-- (transport.trip.status.changed names assignment_id and leg),
-- and its latest state lives on the assignment row as
-- pickup_status and drop_status. Maintenance reminders are
-- derived from vehicle document expiry dates; no table holds
-- them.
--
-- Tenant-consistent foreign keys, same shape as 0012: every FK
-- that names a parent with a tenant_id is composite on
-- (tenant_id, parent_id) against the parent's UNIQUE
-- (tenant_id, id). User references stay single-column FKs to
-- users (id): users are global and carry no tenant_id.
--
-- Deliberately NOT enforced in the database, service rule: an
-- assignment's stop must belong to its route. The composite
-- FKs prove the stop and the route share the assignment's
-- tenant; the stop-on-route link itself is a service check.
CREATE TABLE IF NOT EXISTS transport_routes (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    name text NOT NULL,
    code text NOT NULL,
    start_point text NOT NULL,
    end_point text NOT NULL,
    estimated_duration_minutes integer CHECK (estimated_duration_minutes > 0),
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, code),
    CHECK (char_length(name) <= 128),
    CHECK (char_length(code) <= 32),
    CHECK (char_length(start_point) <= 128),
    CHECK (char_length(end_point) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_transport_routes_tenant_status
    ON transport_routes (tenant_id, status);

CREATE TABLE IF NOT EXISTS transport_stops (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    route_id uuid NOT NULL,
    name text NOT NULL,
    sequence integer NOT NULL CHECK (sequence >= 1),
    latitude double precision,
    longitude double precision,
    pickup_time text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, route_id, sequence),
    FOREIGN KEY (tenant_id, route_id)
        REFERENCES transport_routes (tenant_id, id) ON DELETE CASCADE,
    CHECK (char_length(name) <= 128),
    CHECK (pickup_time IS NULL OR pickup_time ~ '^[0-9]{2}:[0-9]{2}$')
);

CREATE INDEX IF NOT EXISTS idx_transport_stops_tenant_route
    ON transport_stops (tenant_id, route_id, sequence);

CREATE TABLE IF NOT EXISTS transport_vehicles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    registration_number text NOT NULL,
    vehicle_type text NOT NULL
        CHECK (vehicle_type IN ('bus', 'van', 'car')),
    fuel_type text
        CHECK (fuel_type IS NULL OR fuel_type IN ('diesel', 'petrol', 'electric', 'cng')),
    capacity integer NOT NULL CHECK (capacity > 0),
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'maintenance', 'retired')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, registration_number),
    CHECK (char_length(registration_number) <= 32)
);

CREATE INDEX IF NOT EXISTS idx_transport_vehicles_tenant_status
    ON transport_vehicles (tenant_id, status);

CREATE TABLE IF NOT EXISTS transport_vehicle_documents (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    vehicle_id uuid NOT NULL,
    document_type text NOT NULL
        CHECK (document_type IN ('registration', 'insurance', 'fitness', 'permit', 'pollution')),
    document_number text NOT NULL,
    issued_at date,
    expires_at date NOT NULL,
    status text NOT NULL DEFAULT 'valid'
        CHECK (status IN ('valid', 'expiring', 'expired')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, vehicle_id)
        REFERENCES transport_vehicles (tenant_id, id) ON DELETE CASCADE,
    CHECK (char_length(document_number) <= 64),
    CHECK (issued_at IS NULL OR expires_at >= issued_at)
);

CREATE INDEX IF NOT EXISTS idx_transport_vehicle_documents_tenant_vehicle
    ON transport_vehicle_documents (tenant_id, vehicle_id);
CREATE INDEX IF NOT EXISTS idx_transport_vehicle_documents_tenant_expires
    ON transport_vehicle_documents (tenant_id, expires_at) WHERE status <> 'expired';

CREATE TABLE IF NOT EXISTS transport_drivers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    user_id uuid NOT NULL REFERENCES users (id),
    licence_number text NOT NULL,
    licence_expires_at date NOT NULL,
    phone text,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive', 'suspended')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, user_id),
    CHECK (char_length(licence_number) <= 64),
    CHECK (phone IS NULL OR char_length(phone) <= 32)
);

CREATE INDEX IF NOT EXISTS idx_transport_drivers_tenant_status
    ON transport_drivers (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_transport_drivers_tenant_licence_expires
    ON transport_drivers (tenant_id, licence_expires_at);

CREATE TABLE IF NOT EXISTS transport_attendants (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    user_id uuid NOT NULL REFERENCES users (id),
    phone text,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, user_id),
    CHECK (phone IS NULL OR char_length(phone) <= 32)
);

CREATE INDEX IF NOT EXISTS idx_transport_attendants_tenant_status
    ON transport_attendants (tenant_id, status);

CREATE TABLE IF NOT EXISTS transport_assignments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL,
    route_id uuid NOT NULL,
    stop_id uuid NOT NULL,
    academic_year_id uuid NOT NULL,
    vehicle_id uuid,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'cancelled', 'completed')),
    pickup_status text NOT NULL DEFAULT 'pending'
        CHECK (pickup_status IN ('pending', 'picked_up', 'absent', 'not_applicable')),
    drop_status text NOT NULL DEFAULT 'pending'
        CHECK (drop_status IN ('pending', 'dropped', 'absent', 'not_applicable')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    FOREIGN KEY (tenant_id, route_id) REFERENCES transport_routes (tenant_id, id),
    FOREIGN KEY (tenant_id, stop_id) REFERENCES transport_stops (tenant_id, id),
    FOREIGN KEY (tenant_id, academic_year_id) REFERENCES academic_years (tenant_id, id),
    FOREIGN KEY (tenant_id, vehicle_id)
        REFERENCES transport_vehicles (tenant_id, id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_transport_assignments_tenant_student
    ON transport_assignments (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_transport_assignments_tenant_route
    ON transport_assignments (tenant_id, route_id);
CREATE INDEX IF NOT EXISTS idx_transport_assignments_tenant_status
    ON transport_assignments (tenant_id, status);

-- Row-level security, defense in depth only, following 0008 and
-- 0009: the query-boundary checks and the cross-tenant tests are
-- the real isolation guarantee. The application connects as the
-- table owner today, so these policies bite for a future
-- non-owner app role, not for the owner connection.
ALTER TABLE transport_routes ENABLE ROW LEVEL SECURITY;
ALTER TABLE transport_stops ENABLE ROW LEVEL SECURITY;
ALTER TABLE transport_vehicles ENABLE ROW LEVEL SECURITY;
ALTER TABLE transport_vehicle_documents ENABLE ROW LEVEL SECURITY;
ALTER TABLE transport_drivers ENABLE ROW LEVEL SECURITY;
ALTER TABLE transport_attendants ENABLE ROW LEVEL SECURITY;
ALTER TABLE transport_assignments ENABLE ROW LEVEL SECURITY;

CREATE POLICY transport_routes_tenant_isolation ON transport_routes
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY transport_stops_tenant_isolation ON transport_stops
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY transport_vehicles_tenant_isolation ON transport_vehicles
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY transport_vehicle_documents_tenant_isolation ON transport_vehicle_documents
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY transport_drivers_tenant_isolation ON transport_drivers
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY transport_attendants_tenant_isolation ON transport_attendants
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY transport_assignments_tenant_isolation ON transport_assignments
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
