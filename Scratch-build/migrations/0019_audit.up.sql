-- 0019: audit-owned tables: append-only audit events,
-- application log records, error groups, saved searches, and
-- audit export jobs.
-- Owner: internal/domains/audit. No other module writes to
-- these tables; audit is an event sink that consumes events
-- from every domain. The log analyzer UI is the read surface
-- for these tables.
--
-- Contract: api/openapi/openapi.json v0.5.0-phase5, AuditEvent,
-- AppLogEntry, ErrorGroup, SavedSearch, AuditExportJob schemas.
-- Every contract field is a column; required contract fields
-- are NOT NULL. Audit events never contain secrets, passwords,
-- tokens, or message contents; details is jsonb context only.
--
-- Append-only: audit_events and app_log_entries carry the
-- trigger below (function append_only_no_mutation, created in
-- 0017), which rejects every UPDATE and DELETE, including from
-- the table owner, so append-only is a schema property, not a
-- service convention. They carry no updated_at column.
-- audit_error_groups is NOT append-only: it is the derived
-- grouping view of log entries, updated as occurrences arrive
-- (occurrence_count, last_seen, sample_correlation_id change),
-- so it keeps updated_at and no trigger. audit_export_jobs
-- record safe CSV exports of audit events or app logs; the
-- export itself is recorded in the audit trail by the service.
-- Export format is CSV only in this contract; PDF is out of
-- scope, so no PDF path is stored.
--
-- app_log_entries.tenant_id is nullable: entries without a
-- tenant are platform-level. Logs are written by the platform,
-- never by clients; there is no public log-ingestion write
-- endpoint, so this table has no create path from the API.
-- audit_saved_searches.query is jsonb filter values; the
-- service validates their shape. Error groups are unique per
-- (tenant_id, module, error_code).
--
-- Tenant-consistent foreign keys, same shape as 0012. User
-- references stay single-column FKs to users (id): users are
-- global and carry no tenant_id. audit_events.actor_id is a
-- plain uuid with no FK: the actor may be a system or support
-- actor, not a user row.

CREATE TABLE IF NOT EXISTS audit_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    domain text NOT NULL,
    action text NOT NULL,
    actor_id uuid,
    actor_type text NOT NULL DEFAULT 'user'
        CHECK (actor_type IN ('user', 'system', 'support')),
    resource_type text,
    resource_id uuid,
    workflow text,
    details jsonb NOT NULL DEFAULT '{}'::jsonb,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    CHECK (char_length(domain) <= 64),
    CHECK (char_length(action) <= 128),
    CHECK (resource_type IS NULL OR char_length(resource_type) <= 64),
    CHECK (workflow IS NULL OR char_length(workflow) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_audit_events_tenant_domain_time
    ON audit_events (tenant_id, domain, occurred_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_events_tenant_action_time
    ON audit_events (tenant_id, action, occurred_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_events_tenant_resource
    ON audit_events (tenant_id, resource_type, resource_id);
CREATE INDEX IF NOT EXISTS idx_audit_events_tenant_actor
    ON audit_events (tenant_id, actor_id, occurred_at DESC);

DROP TRIGGER IF EXISTS trg_audit_events_append_only ON audit_events;
CREATE TRIGGER trg_audit_events_append_only
    BEFORE UPDATE OR DELETE ON audit_events
    FOR EACH ROW EXECUTE FUNCTION append_only_no_mutation();

CREATE TABLE IF NOT EXISTS app_log_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid,
    module text NOT NULL,
    operation text NOT NULL,
    severity text NOT NULL
        CHECK (severity IN ('debug', 'info', 'warn', 'error')),
    message text NOT NULL,
    correlation_id text NOT NULL,
    actor_id uuid,
    duration_ms integer CHECK (duration_ms IS NULL OR duration_ms >= 0),
    error_code text,
    occurred_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    CHECK (char_length(module) <= 64),
    CHECK (char_length(operation) <= 128),
    CHECK (char_length(message) <= 2048),
    CHECK (char_length(correlation_id) <= 128),
    CHECK (error_code IS NULL OR char_length(error_code) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_app_log_entries_tenant_time
    ON app_log_entries (tenant_id, occurred_at DESC);
CREATE INDEX IF NOT EXISTS idx_app_log_entries_tenant_module_severity
    ON app_log_entries (tenant_id, module, severity, occurred_at DESC);
CREATE INDEX IF NOT EXISTS idx_app_log_entries_correlation
    ON app_log_entries (correlation_id, occurred_at DESC);
CREATE INDEX IF NOT EXISTS idx_app_log_entries_tenant_error
    ON app_log_entries (tenant_id, error_code, occurred_at DESC)
    WHERE error_code IS NOT NULL;

DROP TRIGGER IF EXISTS trg_app_log_entries_append_only ON app_log_entries;
CREATE TRIGGER trg_app_log_entries_append_only
    BEFORE UPDATE OR DELETE ON app_log_entries
    FOR EACH ROW EXECUTE FUNCTION append_only_no_mutation();

CREATE TABLE IF NOT EXISTS audit_error_groups (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    module text NOT NULL,
    error_code text NOT NULL,
    message text,
    occurrence_count integer NOT NULL DEFAULT 0 CHECK (occurrence_count >= 0),
    first_seen timestamptz NOT NULL DEFAULT now(),
    last_seen timestamptz NOT NULL DEFAULT now(),
    sample_correlation_id text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, module, error_code),
    CHECK (char_length(module) <= 64),
    CHECK (char_length(error_code) <= 128),
    CHECK (message IS NULL OR char_length(message) <= 512),
    CHECK (sample_correlation_id IS NULL OR char_length(sample_correlation_id) <= 128),
    CHECK (last_seen >= first_seen)
);

CREATE INDEX IF NOT EXISTS idx_audit_error_groups_tenant_last_seen
    ON audit_error_groups (tenant_id, last_seen DESC);

CREATE TABLE IF NOT EXISTS audit_saved_searches (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    owner_id uuid NOT NULL REFERENCES users (id),
    name text NOT NULL,
    query jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    CHECK (char_length(name) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_audit_saved_searches_tenant_owner
    ON audit_saved_searches (tenant_id, owner_id);

CREATE TABLE IF NOT EXISTS audit_export_jobs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    scope text NOT NULL
        CHECK (scope IN ('audit_events', 'app_logs')),
    format text NOT NULL DEFAULT 'csv'
        CHECK (format IN ('csv')),
    status text NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'running', 'succeeded', 'failed')),
    record_count integer CHECK (record_count IS NULL OR record_count >= 0),
    download_url text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    CHECK (download_url IS NULL OR char_length(download_url) <= 1024)
);

CREATE INDEX IF NOT EXISTS idx_audit_export_jobs_tenant_scope
    ON audit_export_jobs (tenant_id, scope, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_export_jobs_tenant_status
    ON audit_export_jobs (tenant_id, status);

-- Row-level security, defense in depth only, following 0008 and
-- 0009: the query-boundary checks and the cross-tenant tests are
-- the real isolation guarantee. The application connects as the
-- table owner today, so these policies bite for a future
-- non-owner app role, not for the owner connection.
ALTER TABLE audit_events ENABLE ROW LEVEL SECURITY;
ALTER TABLE app_log_entries ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_error_groups ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_saved_searches ENABLE ROW LEVEL SECURITY;
ALTER TABLE audit_export_jobs ENABLE ROW LEVEL SECURITY;

CREATE POLICY audit_events_tenant_isolation ON audit_events
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY app_log_entries_tenant_isolation ON app_log_entries
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY audit_error_groups_tenant_isolation ON audit_error_groups
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY audit_saved_searches_tenant_isolation ON audit_saved_searches
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY audit_export_jobs_tenant_isolation ON audit_export_jobs
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
