-- 0003: institution-owned tables.
-- Owner: internal/domains/institution. No other module writes to
-- these tables; other modules read tenant and configuration data
-- through the institution interface, never by direct SQL.
--
-- Tenants are the tenant registry (ADR-004). The foreign key from
-- identity memberships to tenants is added here, as 0002 announced:
-- memberships created before this migration named tenants that had
-- no registry row, so the migration first backfills one registry
-- row per distinct pre-existing membership tenant_id. A backfilled
-- row is marked honestly: legal_name records that it predates the
-- registry, type defaults to 'school' (unknown at backfill time;
-- correct it through the platform tenant flow), status 'active'
-- (the membership was already in use). A backfilled tenant also
-- gets a version-1 configuration row, as every tenant created
-- through POST /api/v1/institution/tenants does.
-- New memberships after this migration must name a tenant that
-- exists in the registry; identity tests that seed memberships
-- with random tenant UUIDs must create the tenant row first.
CREATE TABLE IF NOT EXISTS tenants (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    legal_name text NOT NULL,
    short_name text NOT NULL DEFAULT '',
    type text NOT NULL
        CHECK (type IN ('school', 'college', 'university', 'hostel')),
    status text NOT NULL DEFAULT 'pending_approval'
        CHECK (status IN ('pending_approval', 'active', 'suspended', 'closed')),
    address text NOT NULL DEFAULT '',
    contact_email text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid
);

-- One configuration record per tenant, versioned. sections holds
-- the eleven configuration sections from PRODUCT_SCOPE section 5
-- plus modules_enabled, as a JSON object keyed by section name.
CREATE TABLE IF NOT EXISTS tenant_configs (
    tenant_id uuid PRIMARY KEY REFERENCES tenants (id),
    config_version integer NOT NULL DEFAULT 1 CHECK (config_version >= 1),
    sections jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    updated_by_user_id uuid
);

-- Append-only audit history for configuration changes. One row per
-- accepted PATCH /api/v1/institution/config, written in the same
-- transaction as the change and the institution.config.changed
-- outbox event.
CREATE TABLE IF NOT EXISTS config_history (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id),
    config_version integer NOT NULL CHECK (config_version >= 1),
    actor_user_id uuid NOT NULL,
    changed_sections text[] NOT NULL DEFAULT '{}',
    workflow text NOT NULL DEFAULT 'tenant_config_update',
    changed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_config_history_tenant
    ON config_history (tenant_id, changed_at DESC, id DESC);

-- Campuses are scopes inside a tenant, never tenants of their own
-- (PRODUCT_SCOPE section 3). Code is unique within the tenant.
CREATE TABLE IF NOT EXISTS campuses (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    name text NOT NULL,
    code text NOT NULL,
    timezone text NOT NULL DEFAULT 'Asia/Kolkata',
    address text NOT NULL DEFAULT '',
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'inactive')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid,
    UNIQUE (tenant_id, code)
);

CREATE INDEX IF NOT EXISTS idx_campuses_tenant
    ON campuses (tenant_id, created_at ASC);

-- Academic years belong to a tenant and optionally to one campus
-- (NULL means all campuses). Date ranges must not overlap another
-- year for the same campus scope; the service enforces the overlap
-- rule because it spans the NULL-campus case, which a single
-- exclusion constraint cannot express plainly.
CREATE TABLE IF NOT EXISTS academic_years (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    campus_id uuid REFERENCES campuses (id),
    name text NOT NULL,
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    status text NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'active', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid,
    CHECK (ends_on >= starts_on)
);

CREATE INDEX IF NOT EXISTS idx_academic_years_tenant
    ON academic_years (tenant_id, starts_on ASC);

-- Terms belong to one academic year of one tenant. Term dates must
-- fall inside the year; the service enforces that, as it does the
-- closed-term read-only rule.
CREATE TABLE IF NOT EXISTS terms (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    academic_year_id uuid NOT NULL REFERENCES academic_years (id) ON DELETE CASCADE,
    name text NOT NULL,
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    status text NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'active', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid,
    CHECK (ends_on >= starts_on)
);

CREATE INDEX IF NOT EXISTS idx_terms_year
    ON terms (academic_year_id, starts_on ASC);
CREATE INDEX IF NOT EXISTS idx_terms_tenant
    ON terms (tenant_id, starts_on ASC);

-- Holidays belong to one academic year of one tenant and optionally
-- to one campus (NULL means all campuses). Holiday dates must fall
-- inside the year; the service enforces that.
CREATE TABLE IF NOT EXISTS holidays (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    academic_year_id uuid NOT NULL REFERENCES academic_years (id) ON DELETE CASCADE,
    campus_id uuid REFERENCES campuses (id),
    name text NOT NULL,
    starts_on date NOT NULL,
    ends_on date NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    created_by_user_id uuid,
    updated_by_user_id uuid,
    CHECK (ends_on >= starts_on)
);

CREATE INDEX IF NOT EXISTS idx_holidays_year
    ON holidays (academic_year_id, starts_on ASC);
CREATE INDEX IF NOT EXISTS idx_holidays_tenant
    ON holidays (tenant_id, starts_on ASC);

-- Backfill registry rows for tenants that predate the registry, so
-- the membership foreign key below can be added on a database that
-- already ran Phase 1. See the header comment: type is unknown and
-- defaults to 'school'; legal_name says so.
INSERT INTO tenants (id, legal_name, short_name, type, status)
SELECT DISTINCT tenant_id,
    'Unknown institution (pre-tenant-registry migration)',
    '', 'school', 'active'
FROM user_tenant_memberships
WHERE tenant_id NOT IN (SELECT id FROM tenants)
ON CONFLICT (id) DO NOTHING;

-- Every tenant gets a version-1 configuration row, including
-- backfilled tenants, so GET /api/v1/institution/config always
-- finds a row and PATCH always increments from a known version.
INSERT INTO tenant_configs (tenant_id, config_version, sections)
SELECT id, 1, '{}'::jsonb FROM tenants
ON CONFLICT (tenant_id) DO NOTHING;

-- The foreign key 0002 announced. Memberships name tenants; the
-- registry is now the authority for which tenant ids exist.
DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint
        WHERE conname = 'fk_memberships_tenant'
    ) THEN
        ALTER TABLE user_tenant_memberships
            ADD CONSTRAINT fk_memberships_tenant
            FOREIGN KEY (tenant_id) REFERENCES tenants (id);
    END IF;
END $$;

-- Row-level security, defense in depth only, following 0008. The
-- query-boundary checks in internal/platform/database and the
-- cross-tenant tests remain the real isolation guarantee; these
-- policies are a second net. The tenants table itself is the
-- platform registry: accounts are global and tenant access is
-- gated by memberships in the service layer, so its policy records
-- that intent explicitly, as users_global does in 0008.
ALTER TABLE tenants ENABLE ROW LEVEL SECURITY;
ALTER TABLE tenant_configs ENABLE ROW LEVEL SECURITY;
ALTER TABLE config_history ENABLE ROW LEVEL SECURITY;
ALTER TABLE campuses ENABLE ROW LEVEL SECURITY;
ALTER TABLE academic_years ENABLE ROW LEVEL SECURITY;
ALTER TABLE terms ENABLE ROW LEVEL SECURITY;
ALTER TABLE holidays ENABLE ROW LEVEL SECURITY;

CREATE POLICY tenants_global ON tenants
    USING (true)
    WITH CHECK (true);

CREATE POLICY tenant_configs_tenant_isolation ON tenant_configs
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY config_history_tenant_isolation ON config_history
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY campuses_tenant_isolation ON campuses
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY academic_years_tenant_isolation ON academic_years
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY terms_tenant_isolation ON terms
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));

CREATE POLICY holidays_tenant_isolation ON holidays
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
