-- 0017: finance-owned tables on the single fee ledger
-- (ADR-012): fee heads, plans, schedules, invoices and their
-- lines, instalments, concessions, scholarships, payments,
-- receipts, refunds, waivers, ledger entries, fee reminders,
-- and overdue records.
-- Owner: internal/domains/finance. No other module writes to
-- these tables; other modules read finance data through the
-- finance interface, never by direct SQL.
--
-- Contract: api/openapi/openapi.json v0.5.0-phase5, Finance*
-- schemas (FeeHead, FeePlan, FeeSchedule, Invoice, InvoiceLine,
-- Instalment, Concession, Scholarship, Payment, Receipt, Refund,
-- Waiver, LedgerEntry, FeeReminder). Every contract field is a
-- column; required contract fields are NOT NULL. Status columns
-- carry the initial state as DEFAULT because create requests
-- never supply a status.
--
-- Money is integer minor units, never float: every amount is an
-- amount_minor bigint (paise for INR) plus a 3-char ISO 4217
-- currency column. Contract amounts are decimal in the API;
-- the service converts to minor units at the boundary. The one
-- exception is library_fines.amount, a numeric(12,2) column
-- created by Phase 4 migration 0013; that existing column is
-- left untouched (append-only migrations) and only its
-- finance_invoice_id link is wired here.
--
-- Idempotency: invoice create, payment record, and refund
-- request each carry an idempotency_key column with a partial
-- unique index on (tenant_id, idempotency_key) where the key is
-- not null, so replaying the same key returns the original row
-- instead of recording a second money movement. A null key
-- (no key supplied) never collides.
--
-- Receipt numbers and invoice numbers are unique per tenant:
-- UNIQUE (tenant_id, receipt_number) and UNIQUE (tenant_id,
-- invoice_number). The monotonic per-tenant receipt counter is
-- service-side (advisory lock plus max+1 under the tenant);
-- the unique constraint is the backstop that makes a double
-- issue fail instead of silently duplicating a number.
--
-- Invoice totals (total/paid/outstanding) are stored derived
-- totals on the invoice row, maintained by the service from
-- lines, payments, waivers, and concessions; they are never a
-- second source of truth beside the ledger. Balances are
-- derived from finance_ledger_entries, never stored as a
-- parallel snapshot (ADR-012). FinanceDashboard,
-- OutstandingBalance, and ReconciliationSummary are derived
-- read models with no table: they are computed from the ledger
-- and invoices at read time.
--
-- Ledger entries are append-only: the trigger below rejects
-- every UPDATE and DELETE, including from the table owner, so
-- append-only is a schema property, not a service convention.
-- finance_fee_reminders.template is a notification template
-- reference, never free text carrying amounts (contract).
--
-- Tenant-consistent foreign keys, same shape as 0012: every FK
-- that names a parent with a tenant_id is composite on
-- (tenant_id, parent_id) against the parent's UNIQUE
-- (tenant_id, id). User references stay single-column FKs to
-- users (id): users are global and carry no tenant_id.
-- finance_payments.receipt_id is a plain uuid with NO foreign
-- key: receipts reference payments, so a payment-to-receipt FK
-- would be circular; the service sets it when the receipt is
-- issued in the same transaction.
--
-- Library fines wiring: library_fines.finance_invoice_id was
-- created nullable by 0013 with no FK because no finance table
-- existed. It now gains the composite FK below, so a fine can
-- name only an invoice of its own tenant. No backfill: existing
-- fines keep finance_invoice_id NULL until a finance invoice
-- is raised for them. Hostel charges have no separate record:
-- the contract states a hostel charge line has source_type
-- hostel_charge and source_id of the allocation, so the invoice
-- line itself is the linkage and there is no hostel table to
-- wire a finance_invoice_id onto.
--
-- Deliberately NOT enforced in the database, service rules:
-- invoice line totals must sum to total_amount; paid_amount
-- must never exceed total_amount minus approved waivers and
-- concessions; a payment must not exceed the invoice
-- outstanding amount; a refund must not exceed the payment it
-- refunds. The service enforces these under a transaction
-- advisory lock on the invoice; the database cannot express
-- cross-row sums as a constraint.

-- Append-only guard, shared by the ledger here and by the
-- audit tables in 0019.
CREATE OR REPLACE FUNCTION append_only_no_mutation()
RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'table % is append-only', TG_TABLE_NAME;
    RETURN NULL;
END;
$$ LANGUAGE plpgsql;

CREATE TABLE IF NOT EXISTS finance_fee_heads (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    category text NOT NULL
        CHECK (category IN ('tuition', 'hostel', 'transport', 'examination', 'library', 'other')),
    code text NOT NULL,
    name text NOT NULL,
    description text,
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, code),
    CHECK (char_length(code) <= 64),
    CHECK (char_length(name) <= 128),
    CHECK (description IS NULL OR char_length(description) <= 512)
);

CREATE INDEX IF NOT EXISTS idx_finance_fee_heads_tenant_category
    ON finance_fee_heads (tenant_id, category);

CREATE TABLE IF NOT EXISTS finance_fee_plans (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    fee_head_id uuid NOT NULL,
    academic_year_id uuid NOT NULL,
    name text NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor >= 0),
    currency text NOT NULL,
    instalment_count integer NOT NULL DEFAULT 1 CHECK (instalment_count >= 1),
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, fee_head_id) REFERENCES finance_fee_heads (tenant_id, id),
    FOREIGN KEY (tenant_id, academic_year_id) REFERENCES academic_years (tenant_id, id),
    CHECK (char_length(currency) = 3),
    CHECK (char_length(name) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_finance_fee_plans_tenant_head
    ON finance_fee_plans (tenant_id, fee_head_id);
CREATE INDEX IF NOT EXISTS idx_finance_fee_plans_tenant_year
    ON finance_fee_plans (tenant_id, academic_year_id);

CREATE TABLE IF NOT EXISTS finance_fee_schedules (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    fee_plan_id uuid NOT NULL,
    name text NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor >= 0),
    currency text NOT NULL,
    due_date date NOT NULL,
    sequence integer NOT NULL CHECK (sequence >= 1),
    is_active boolean NOT NULL DEFAULT true,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, fee_plan_id, sequence),
    FOREIGN KEY (tenant_id, fee_plan_id) REFERENCES finance_fee_plans (tenant_id, id),
    CHECK (char_length(currency) = 3),
    CHECK (char_length(name) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_finance_fee_schedules_tenant_plan
    ON finance_fee_schedules (tenant_id, fee_plan_id, due_date);

CREATE TABLE IF NOT EXISTS finance_invoices (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL,
    academic_year_id uuid,
    fee_plan_id uuid,
    invoice_number text NOT NULL,
    status text NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'issued', 'partially_paid', 'paid', 'overdue', 'void')),
    total_amount_minor bigint NOT NULL DEFAULT 0 CHECK (total_amount_minor >= 0),
    paid_amount_minor bigint NOT NULL DEFAULT 0 CHECK (paid_amount_minor >= 0),
    outstanding_amount_minor bigint NOT NULL DEFAULT 0 CHECK (outstanding_amount_minor >= 0),
    currency text NOT NULL,
    due_date date NOT NULL,
    issued_at timestamptz,
    idempotency_key text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, invoice_number),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    FOREIGN KEY (tenant_id, academic_year_id) REFERENCES academic_years (tenant_id, id),
    FOREIGN KEY (tenant_id, fee_plan_id) REFERENCES finance_fee_plans (tenant_id, id),
    CHECK (char_length(currency) = 3),
    CHECK (char_length(invoice_number) <= 64),
    CHECK (idempotency_key IS NULL OR char_length(idempotency_key) <= 128)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_finance_invoices_idempotency
    ON finance_invoices (tenant_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_finance_invoices_tenant_student
    ON finance_invoices (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_finance_invoices_tenant_status_due
    ON finance_invoices (tenant_id, status, due_date);

CREATE TABLE IF NOT EXISTS finance_invoice_lines (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    invoice_id uuid NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor >= 0),
    currency text NOT NULL,
    description text NOT NULL,
    source_type text NOT NULL
        CHECK (source_type IN ('fee_head', 'fee_plan', 'library_fine', 'hostel_charge', 'transport_charge', 'examination_fee', 'other')),
    source_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, invoice_id) REFERENCES finance_invoices (tenant_id, id) ON DELETE CASCADE,
    CHECK (char_length(currency) = 3),
    CHECK (char_length(description) <= 256)
);

CREATE INDEX IF NOT EXISTS idx_finance_invoice_lines_tenant_invoice
    ON finance_invoice_lines (tenant_id, invoice_id);
CREATE INDEX IF NOT EXISTS idx_finance_invoice_lines_tenant_source
    ON finance_invoice_lines (tenant_id, source_type, source_id);

CREATE TABLE IF NOT EXISTS finance_instalments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    invoice_id uuid NOT NULL,
    student_id uuid NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor >= 0),
    currency text NOT NULL,
    due_date date NOT NULL,
    sequence integer NOT NULL CHECK (sequence >= 1),
    status text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'paid', 'overdue', 'waived')),
    paid_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, invoice_id, sequence),
    FOREIGN KEY (tenant_id, invoice_id) REFERENCES finance_invoices (tenant_id, id) ON DELETE CASCADE,
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    CHECK (char_length(currency) = 3),
    CHECK (paid_at IS NULL OR status = 'paid')
);

CREATE INDEX IF NOT EXISTS idx_finance_instalments_tenant_invoice
    ON finance_instalments (tenant_id, invoice_id);
CREATE INDEX IF NOT EXISTS idx_finance_instalments_tenant_student
    ON finance_instalments (tenant_id, student_id);

CREATE TABLE IF NOT EXISTS finance_concessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL,
    academic_year_id uuid NOT NULL,
    fee_head_id uuid,
    type text NOT NULL
        CHECK (type IN ('percentage_discount', 'fixed_discount', 'concession')),
    value_type text NOT NULL
        CHECK (value_type IN ('percentage', 'fixed_amount')),
    value_minor bigint CHECK (value_minor IS NULL OR value_minor >= 0),
    value_percent numeric(5, 2) CHECK (value_percent IS NULL OR (value_percent >= 0 AND value_percent <= 100)),
    reason text,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'revoked', 'expired')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    FOREIGN KEY (tenant_id, academic_year_id) REFERENCES academic_years (tenant_id, id),
    FOREIGN KEY (tenant_id, fee_head_id) REFERENCES finance_fee_heads (tenant_id, id),
    CHECK ((value_type = 'percentage' AND value_percent IS NOT NULL AND value_minor IS NULL)
        OR (value_type = 'fixed_amount' AND value_minor IS NOT NULL AND value_percent IS NULL)),
    CHECK (reason IS NULL OR char_length(reason) <= 512)
);

CREATE INDEX IF NOT EXISTS idx_finance_concessions_tenant_student
    ON finance_concessions (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_finance_concessions_tenant_status
    ON finance_concessions (tenant_id, status);

CREATE TABLE IF NOT EXISTS finance_scholarships (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    student_id uuid NOT NULL,
    academic_year_id uuid NOT NULL,
    name text NOT NULL,
    provider text,
    amount_minor bigint NOT NULL CHECK (amount_minor >= 0),
    currency text NOT NULL,
    status text NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'revoked', 'expired', 'completed')),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    FOREIGN KEY (tenant_id, academic_year_id) REFERENCES academic_years (tenant_id, id),
    CHECK (char_length(currency) = 3),
    CHECK (char_length(name) <= 128),
    CHECK (provider IS NULL OR char_length(provider) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_finance_scholarships_tenant_student
    ON finance_scholarships (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_finance_scholarships_tenant_status
    ON finance_scholarships (tenant_id, status);

CREATE TABLE IF NOT EXISTS finance_payments (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    invoice_id uuid NOT NULL,
    instalment_id uuid,
    student_id uuid NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    currency text NOT NULL,
    method text NOT NULL
        CHECK (method IN ('cash', 'bank_transfer', 'card', 'upi', 'cheque', 'gateway')),
    gateway_reference text,
    status text NOT NULL DEFAULT 'recorded'
        CHECK (status IN ('recorded', 'reconciled', 'reversed')),
    paid_at timestamptz NOT NULL DEFAULT now(),
    receipt_id uuid,
    recorded_by uuid REFERENCES users (id),
    idempotency_key text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, invoice_id) REFERENCES finance_invoices (tenant_id, id),
    FOREIGN KEY (tenant_id, instalment_id) REFERENCES finance_instalments (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    CHECK (char_length(currency) = 3),
    CHECK (gateway_reference IS NULL OR char_length(gateway_reference) <= 128),
    CHECK (idempotency_key IS NULL OR char_length(idempotency_key) <= 128)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_finance_payments_idempotency
    ON finance_payments (tenant_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_finance_payments_tenant_invoice
    ON finance_payments (tenant_id, invoice_id);
CREATE INDEX IF NOT EXISTS idx_finance_payments_tenant_student
    ON finance_payments (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_finance_payments_tenant_gateway_ref
    ON finance_payments (tenant_id, gateway_reference)
    WHERE gateway_reference IS NOT NULL;

CREATE TABLE IF NOT EXISTS finance_receipts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    payment_id uuid NOT NULL,
    invoice_id uuid NOT NULL,
    student_id uuid NOT NULL,
    receipt_number text NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    currency text NOT NULL,
    issued_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    UNIQUE (tenant_id, receipt_number),
    FOREIGN KEY (tenant_id, payment_id) REFERENCES finance_payments (tenant_id, id),
    FOREIGN KEY (tenant_id, invoice_id) REFERENCES finance_invoices (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    CHECK (char_length(currency) = 3),
    CHECK (char_length(receipt_number) <= 64)
);

CREATE INDEX IF NOT EXISTS idx_finance_receipts_tenant_payment
    ON finance_receipts (tenant_id, payment_id);
CREATE INDEX IF NOT EXISTS idx_finance_receipts_tenant_invoice
    ON finance_receipts (tenant_id, invoice_id);

CREATE TABLE IF NOT EXISTS finance_refunds (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    payment_id uuid NOT NULL,
    invoice_id uuid,
    student_id uuid NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    currency text NOT NULL,
    reason text NOT NULL,
    status text NOT NULL DEFAULT 'requested'
        CHECK (status IN ('requested', 'approved', 'rejected', 'processed')),
    decided_by uuid REFERENCES users (id),
    idempotency_key text,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, payment_id) REFERENCES finance_payments (tenant_id, id),
    FOREIGN KEY (tenant_id, invoice_id) REFERENCES finance_invoices (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    CHECK (char_length(currency) = 3),
    CHECK (char_length(reason) <= 512),
    CHECK (idempotency_key IS NULL OR char_length(idempotency_key) <= 128)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_finance_refunds_idempotency
    ON finance_refunds (tenant_id, idempotency_key)
    WHERE idempotency_key IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_finance_refunds_tenant_payment
    ON finance_refunds (tenant_id, payment_id);
CREATE INDEX IF NOT EXISTS idx_finance_refunds_tenant_status
    ON finance_refunds (tenant_id, status);

CREATE TABLE IF NOT EXISTS finance_waivers (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    invoice_id uuid NOT NULL,
    student_id uuid NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    currency text NOT NULL,
    reason text NOT NULL,
    status text NOT NULL DEFAULT 'requested'
        CHECK (status IN ('requested', 'approved', 'rejected')),
    decided_by uuid REFERENCES users (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, invoice_id) REFERENCES finance_invoices (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    CHECK (char_length(currency) = 3),
    CHECK (char_length(reason) <= 512)
);

CREATE INDEX IF NOT EXISTS idx_finance_waivers_tenant_invoice
    ON finance_waivers (tenant_id, invoice_id);
CREATE INDEX IF NOT EXISTS idx_finance_waivers_tenant_status
    ON finance_waivers (tenant_id, status);

-- Ledger entries are append-only: no updated_at column and the
-- trigger below rejects UPDATE and DELETE outright.
CREATE TABLE IF NOT EXISTS finance_ledger_entries (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    invoice_id uuid,
    student_id uuid,
    reference_id uuid,
    entry_type text NOT NULL
        CHECK (entry_type IN ('invoice_issued', 'payment_recorded', 'refund_approved', 'waiver_approved', 'concession_applied', 'fine_charged', 'hostel_charge', 'adjustment')),
    debit_amount_minor bigint NOT NULL DEFAULT 0 CHECK (debit_amount_minor >= 0),
    credit_amount_minor bigint NOT NULL DEFAULT 0 CHECK (credit_amount_minor >= 0),
    balance_after_minor bigint NOT NULL CHECK (balance_after_minor >= 0),
    currency text NOT NULL,
    description text,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, invoice_id) REFERENCES finance_invoices (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    CHECK (char_length(currency) = 3),
    CHECK (description IS NULL OR char_length(description) <= 512),
    CHECK (debit_amount_minor > 0 OR credit_amount_minor > 0)
);

CREATE INDEX IF NOT EXISTS idx_finance_ledger_tenant_student
    ON finance_ledger_entries (tenant_id, student_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_finance_ledger_tenant_invoice
    ON finance_ledger_entries (tenant_id, invoice_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_finance_ledger_tenant_type
    ON finance_ledger_entries (tenant_id, entry_type, created_at DESC);

DROP TRIGGER IF EXISTS trg_finance_ledger_entries_append_only ON finance_ledger_entries;
CREATE TRIGGER trg_finance_ledger_entries_append_only
    BEFORE UPDATE OR DELETE ON finance_ledger_entries
    FOR EACH ROW EXECUTE FUNCTION append_only_no_mutation();

CREATE TABLE IF NOT EXISTS finance_fee_reminders (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    invoice_id uuid NOT NULL,
    student_id uuid NOT NULL,
    channel text NOT NULL
        CHECK (channel IN ('in_app', 'email', 'sms', 'push')),
    template text,
    status text NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'sent', 'failed')),
    sent_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, invoice_id) REFERENCES finance_invoices (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    CHECK (template IS NULL OR char_length(template) <= 128)
);

CREATE INDEX IF NOT EXISTS idx_finance_fee_reminders_tenant_invoice
    ON finance_fee_reminders (tenant_id, invoice_id);
CREATE INDEX IF NOT EXISTS idx_finance_fee_reminders_tenant_status
    ON finance_fee_reminders (tenant_id, status);

-- Overdue records are the persisted /finance/overdue surface:
-- one open record per invoice, derived by the service from
-- invoices past due_date with outstanding_amount_minor > 0.
-- The partial unique index keeps at most one open record per
-- invoice; resolving it frees the invoice for a later overdue
-- record if it falls overdue again.
CREATE TABLE IF NOT EXISTS finance_overdue_records (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id uuid NOT NULL,
    invoice_id uuid NOT NULL,
    student_id uuid NOT NULL,
    amount_minor bigint NOT NULL CHECK (amount_minor > 0),
    currency text NOT NULL,
    due_date date NOT NULL,
    days_overdue integer NOT NULL DEFAULT 0 CHECK (days_overdue >= 0),
    status text NOT NULL DEFAULT 'open'
        CHECK (status IN ('open', 'resolved')),
    last_reminded_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, id),
    FOREIGN KEY (tenant_id, invoice_id) REFERENCES finance_invoices (tenant_id, id),
    FOREIGN KEY (tenant_id, student_id) REFERENCES students (tenant_id, id),
    CHECK (char_length(currency) = 3)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_finance_overdue_one_open
    ON finance_overdue_records (tenant_id, invoice_id)
    WHERE status = 'open';
CREATE INDEX IF NOT EXISTS idx_finance_overdue_tenant_student
    ON finance_overdue_records (tenant_id, student_id);
CREATE INDEX IF NOT EXISTS idx_finance_overdue_tenant_due
    ON finance_overdue_records (tenant_id, due_date) WHERE status = 'open';

-- Wire the Phase 4 library fine link: a fine may now name a
-- finance invoice, and only an invoice of its own tenant.
-- The column already exists and stays nullable with no backfill.
ALTER TABLE library_fines
    DROP CONSTRAINT IF EXISTS library_fines_finance_invoice_id_fk;
ALTER TABLE library_fines
    ADD CONSTRAINT library_fines_finance_invoice_id_fk
    FOREIGN KEY (tenant_id, finance_invoice_id)
    REFERENCES finance_invoices (tenant_id, id);

-- Row-level security, defense in depth only, following 0008 and
-- 0009: the query-boundary checks and the cross-tenant tests are
-- the real isolation guarantee. The application connects as the
-- table owner today, so these policies bite for a future
-- non-owner app role, not for the owner connection.
ALTER TABLE finance_fee_heads ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_fee_plans ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_fee_schedules ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_invoices ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_invoice_lines ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_instalments ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_concessions ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_scholarships ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_payments ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_receipts ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_refunds ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_waivers ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_ledger_entries ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_fee_reminders ENABLE ROW LEVEL SECURITY;
ALTER TABLE finance_overdue_records ENABLE ROW LEVEL SECURITY;

CREATE POLICY finance_fee_heads_tenant_isolation ON finance_fee_heads
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_fee_plans_tenant_isolation ON finance_fee_plans
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_fee_schedules_tenant_isolation ON finance_fee_schedules
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_invoices_tenant_isolation ON finance_invoices
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_invoice_lines_tenant_isolation ON finance_invoice_lines
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_instalments_tenant_isolation ON finance_instalments
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_concessions_tenant_isolation ON finance_concessions
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_scholarships_tenant_isolation ON finance_scholarships
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_payments_tenant_isolation ON finance_payments
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_receipts_tenant_isolation ON finance_receipts
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_refunds_tenant_isolation ON finance_refunds
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_waivers_tenant_isolation ON finance_waivers
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_ledger_entries_tenant_isolation ON finance_ledger_entries
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_fee_reminders_tenant_isolation ON finance_fee_reminders
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
CREATE POLICY finance_overdue_records_tenant_isolation ON finance_overdue_records
    USING (tenant_id::text = current_setting('app.current_tenant_id', true))
    WITH CHECK (tenant_id::text = current_setting('app.current_tenant_id', true));
