-- 0022: hostel gate in/out movements. Owner: internal/domains/hostel.
--
-- One row per gate movement recorded at the hostel gate by a warden or
-- gate staff member for a resident student. Movements are idempotent:
-- (tenant_id, client_movement_id) is UNIQUE, so a mobile client that
-- replays a queued movement never creates a second row. direction is
-- 'in' or 'out'; late marks a return after the out-pass expected
-- return time. out_pass_id is the approved out-pass the movement
-- belongs to, when one applies; it is null for day scholars and for
-- overridden departures.
--
-- Event: api/events/hostel.student.gate_moved.json.
--
-- Tenant-consistent foreign keys, same shape as 0012: students and
-- hostel_out_passes are referenced by (tenant_id, id) so a movement can
-- never point at another tenant's row. recorded_by_user_id stays a
-- single-column FK to users (id): users are global and carry no
-- tenant_id.
--
-- Gate movements are never edited or deleted by the service. There is
-- no updated_at column: the row is written once, at the gate.
--
-- RLS: tenants are isolated by the app.current_tenant_id setting that
-- the platform sets per transaction; FORCE applies the policy to the
-- table owner too, exactly like the 0012 hostel tables.

CREATE TABLE IF NOT EXISTS hostel_gate_movements (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL,
    direction text NOT NULL CHECK (direction IN ('in', 'out')),
    out_pass_id uuid,
    client_movement_id text NOT NULL,
    client_recorded_at timestamptz,
    recorded_at timestamptz NOT NULL DEFAULT now(),
    recorded_by_user_id uuid NOT NULL REFERENCES users (id),
    late boolean NOT NULL DEFAULT false,
    override_reason text,
    note text,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, client_movement_id),
    CHECK (char_length(client_movement_id) BETWEEN 1 AND 64),
    CHECK (override_reason IS NULL OR char_length(override_reason) <= 500),
    CHECK (note IS NULL OR char_length(note) <= 500),
    FOREIGN KEY (tenant_id, student_id)
        REFERENCES students (tenant_id, id),
    FOREIGN KEY (tenant_id, out_pass_id)
        REFERENCES hostel_out_passes (tenant_id, id)
);

-- Per-student gate history, newest first: the state check and the list
-- endpoint both read this path.
CREATE INDEX IF NOT EXISTS idx_hostel_gate_movements_student_recorded
    ON hostel_gate_movements (tenant_id, student_id, recorded_at DESC);

-- Tenant-wide movement feed, newest first: the log analyzer read path.
CREATE INDEX IF NOT EXISTS idx_hostel_gate_movements_tenant_recorded
    ON hostel_gate_movements (tenant_id, recorded_at DESC);

ALTER TABLE hostel_gate_movements ENABLE ROW LEVEL SECURITY;
ALTER TABLE hostel_gate_movements FORCE ROW LEVEL SECURITY;

CREATE POLICY hostel_gate_movements_tenant_isolation ON hostel_gate_movements
    USING (tenant_id = current_setting('app.current_tenant_id', true)::uuid)
    WITH CHECK (tenant_id = current_setting('app.current_tenant_id', true)::uuid);
