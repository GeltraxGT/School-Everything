-- 0017 down: drop the finance RLS policies, disable RLS,
-- drop the library fine invoice link, drop the finance tables
-- in reverse dependency order, and drop the append-only guard
-- function created here (0019 drops its own triggers first).
-- Compensating rollback only; the migrator itself is up-only
-- (see docs/database/MIGRATION_CONVENTIONS.md). Run by hand
-- against a database that applied 0017.
DROP POLICY IF EXISTS finance_fee_heads_tenant_isolation ON finance_fee_heads;
DROP POLICY IF EXISTS finance_fee_plans_tenant_isolation ON finance_fee_plans;
DROP POLICY IF EXISTS finance_fee_schedules_tenant_isolation ON finance_fee_schedules;
DROP POLICY IF EXISTS finance_invoices_tenant_isolation ON finance_invoices;
DROP POLICY IF EXISTS finance_invoice_lines_tenant_isolation ON finance_invoice_lines;
DROP POLICY IF EXISTS finance_instalments_tenant_isolation ON finance_instalments;
DROP POLICY IF EXISTS finance_concessions_tenant_isolation ON finance_concessions;
DROP POLICY IF EXISTS finance_scholarships_tenant_isolation ON finance_scholarships;
DROP POLICY IF EXISTS finance_payments_tenant_isolation ON finance_payments;
DROP POLICY IF EXISTS finance_receipts_tenant_isolation ON finance_receipts;
DROP POLICY IF EXISTS finance_refunds_tenant_isolation ON finance_refunds;
DROP POLICY IF EXISTS finance_waivers_tenant_isolation ON finance_waivers;
DROP POLICY IF EXISTS finance_ledger_entries_tenant_isolation ON finance_ledger_entries;
DROP POLICY IF EXISTS finance_fee_reminders_tenant_isolation ON finance_fee_reminders;
DROP POLICY IF EXISTS finance_overdue_records_tenant_isolation ON finance_overdue_records;

ALTER TABLE finance_fee_heads DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_fee_plans DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_fee_schedules DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_invoices DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_invoice_lines DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_instalments DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_concessions DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_scholarships DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_payments DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_receipts DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_refunds DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_waivers DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_ledger_entries DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_fee_reminders DISABLE ROW LEVEL SECURITY;
ALTER TABLE finance_overdue_records DISABLE ROW LEVEL SECURITY;

ALTER TABLE library_fines
    DROP CONSTRAINT IF EXISTS library_fines_finance_invoice_id_fk;

DROP TRIGGER IF EXISTS trg_finance_ledger_entries_append_only ON finance_ledger_entries;
DROP TABLE IF EXISTS finance_overdue_records;
DROP TABLE IF EXISTS finance_fee_reminders;
DROP TABLE IF EXISTS finance_ledger_entries;
DROP TABLE IF EXISTS finance_waivers;
DROP TABLE IF EXISTS finance_refunds;
DROP TABLE IF EXISTS finance_receipts;
DROP TABLE IF EXISTS finance_payments;
DROP TABLE IF EXISTS finance_scholarships;
DROP TABLE IF EXISTS finance_concessions;
DROP TABLE IF EXISTS finance_instalments;
DROP TABLE IF EXISTS finance_invoice_lines;
DROP TABLE IF EXISTS finance_invoices;
DROP TABLE IF EXISTS finance_fee_schedules;
DROP TABLE IF EXISTS finance_fee_plans;
DROP TABLE IF EXISTS finance_fee_heads;

DROP FUNCTION IF EXISTS append_only_no_mutation();
