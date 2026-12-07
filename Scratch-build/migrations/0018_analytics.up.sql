-- 0018: analytics-owned tables: saved report definitions,
-- their runs, scheduled reports, and export jobs.
-- Owner: internal/domains/analytics. No other module writes to
-- these tables; analytics is an event sink that consumes events
-- from every domain and never owns domain data.
--
-- Contract: api/openapi/openapi.json v0.5.0-phase5,
-- ReportDefinition, ReportRun, ScheduledReport, ExportJob
-- schemas. Every contract field is a column; required contract
-- fields are NOT NULL. Status columns carry the initial state
-- as DEFAULT because create requests never supply a status.
-- Dashboard summaries (FinanceDashboard and the other
-- /analytics/dashboard/* responses) are derived read models
-- with no table: they are computed from the finance ledger and
-- domain tables at read time. Report filters and saved-search
-- queries are jsonb; the service validates their shape.
-- Export format is CSV only in this contract; PDF is out of
-- scope, so no PDF path is stored.
--
-- Tenant-consistent foreign keys, same shape as 0012: every FK
-- that names a parent with a tenant_id is composite on
-- (tenant_id, parent_id) against the parent's UNIQUE
-- (tenant_id, id). User references stay single-column FKs to
-- users (id): users are global and carry no tenant_id.
-- analytics_export_jobs.report_id is nullable: an export may
-- cover a scope directly with no report definition behind it.
-- recipients on a scheduled report are user ids stored as a
-- uuid array; membership is checked by the service at run time.

CREATE TABLE IF NOT EXISTS analytics_report_definitions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    name text NOT NULL,
    scope text NOT NULL
        CHECK (scope IN ('enrollment', 'attendance', 'academic', 'finance', 'hostel', 'operational')),
    format text NOT NULL DEFAULT 'csv'
        CHECK (format IN ('csv', 'json')),
    filters jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_by uuid REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    CHECK (char_length(name) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_analytics_reports_tenant_scope
    ON analytics_report_definitions (tenant_id, scope);

CREATE TABLE IF NOT EXISTS analytics_report_runs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    report_id uuid NOT NULL,
    status text NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'running', 'succeeded', 'failed')),
    row_count integer CHECK (row_count IS NULL OR row_count >= 0),
    error text,
    started_at timestamptz,
    finished_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, report_id) REFERENCES analytics_report_definitions (tenant_id, id) ON DELETE CASCADE,
    CHECK (error IS NULL OR char_length(error) <= 1024),
    CHECK (finished_at IS NULL OR started_at IS NULL OR finished_at >= started_at)
);

CREATE INDEX IF NOT EXISTS idx_analytics_report_runs_tenant_report
    ON analytics_report_runs (tenant_id, report_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_analytics_report_runs_tenant_status
    ON analytics_report_runs (tenant_id, status);

CREATE TABLE IF NOT EXISTS analytics_scheduled_reports (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    report_id uuid NOT NULL,
    name text NOT NULL,
    cadence text NOT NULL
        CHECK (cadence IN ('daily', 'weekly', 'monthly')),
    is_active boolean NOT NULL DEFAULT true,
    next_run_at timestamptz NOT NULL,
    recipients uuid[] NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, report_id) REFERENCES analytics_report_definitions (tenant_id, id) ON DELETE CASCADE,
    CHECK (char_length(name) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_analytics_scheduled_tenant_next_run
    ON analytics_scheduled_reports (tenant_id, next_run_at) WHERE is_active;

CREATE TABLE IF NOT EXISTS analytics_export_jobs (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    report_id uuid,
    scope text NOT NULL
        CHECK (scope IN ('enrollment', 'attendance', 'academic', 'finance', 'hostel', 'audit', 'operational')),
    format text NOT NULL DEFAULT 'csv'
        CHECK (format IN ('csv')),
    status text NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'running', 'succeeded', 'failed')),
    download_url text,
    file_size_bytes bigint CHECK (file_size_bytes IS NULL OR file_size_bytes >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, report_id) REFERENCES analytics_report_definitions (tenant_id, id) ON DELETE SET NULL,
    CHECK (download_url IS NULL OR char_length(download_url) <= 1024)
);

CREATE INDEX IF NOT EXISTS idx_analytics_exports_tenant_scope
    ON analytics_export_jobs (tenant_id, scope, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_analytics_exports_tenant_status
    ON analytics_export_jobs (tenant_id, status);

-- Row-level security, defense in depth only, following 0008 and
-- 0009: the query-boundary checks and the cross-tenant tests are
-- the real isolation guarantee. The application connects as the
-- table owner today, so these policies bite for a future
-- non-owner app role, not for the owner connection.
ALTER TABLE analytics_report_definitions ENABLE ROW LEVEL SECURITY;
ALTER TABLE analytics_report_runs ENABLE ROW LEVEL SECURITY;
ALTER TABLE analytics_scheduled_reports ENABLE ROW LEVEL SECURITY;
ALTER TABLE analytics_export_jobs ENABLE ROW LEVEL SECURITY;

CREATE POLICY analytics_report_definitions_tenant_isolation ON analytics_report_definitions
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY analytics_report_runs_tenant_isolation ON analytics_report_runs
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY analytics_scheduled_reports_tenant_isolation ON analytics_scheduled_reports
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY analytics_export_jobs_tenant_isolation ON analytics_export_jobs
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
