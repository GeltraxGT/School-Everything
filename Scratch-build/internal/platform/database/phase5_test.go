// Phase 5 schema tests against a real PostgreSQL. Skipped,
// never faked, when TEST_DATABASE_URL is unset (see testDB in
// repository_test.go). These tests prove the tables, columns,
// constraints, and RLS policies the finance, analytics, and
// audit/log-analyzer domains build on: integer minor-unit
// money, idempotency keys, tenant-consistent invoice links
// from library fines, and append-only audit and ledger rows.
package database

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

var phase5Tables = map[string][]string{
	"finance_fee_heads":            {"id", "tenant_id", "category", "code", "name", "description", "is_active", "created_at", "updated_at"},
	"finance_fee_plans":            {"id", "tenant_id", "fee_head_id", "academic_year_id", "name", "amount_minor", "currency", "instalment_count", "is_active", "created_at", "updated_at"},
	"finance_fee_schedules":        {"id", "tenant_id", "fee_plan_id", "name", "amount_minor", "currency", "due_date", "sequence", "is_active", "created_at", "updated_at"},
	"finance_invoices":             {"id", "tenant_id", "student_id", "academic_year_id", "fee_plan_id", "invoice_number", "status", "total_amount_minor", "paid_amount_minor", "outstanding_amount_minor", "currency", "due_date", "issued_at", "idempotency_key", "created_at", "updated_at"},
	"finance_invoice_lines":        {"id", "tenant_id", "invoice_id", "amount_minor", "currency", "description", "source_type", "source_id", "created_at", "updated_at"},
	"finance_instalments":          {"id", "tenant_id", "invoice_id", "student_id", "amount_minor", "currency", "due_date", "sequence", "status", "paid_at", "created_at", "updated_at"},
	"finance_concessions":          {"id", "tenant_id", "student_id", "academic_year_id", "fee_head_id", "type", "value_type", "value_minor", "value_percent", "reason", "status", "created_at", "updated_at"},
	"finance_scholarships":         {"id", "tenant_id", "student_id", "academic_year_id", "name", "provider", "amount_minor", "currency", "status", "created_at", "updated_at"},
	"finance_payments":             {"id", "tenant_id", "invoice_id", "instalment_id", "student_id", "amount_minor", "currency", "method", "gateway_reference", "status", "paid_at", "receipt_id", "recorded_by", "idempotency_key", "created_at", "updated_at"},
	"finance_receipts":             {"id", "tenant_id", "payment_id", "invoice_id", "student_id", "receipt_number", "amount_minor", "currency", "issued_at", "created_at"},
	"finance_refunds":              {"id", "tenant_id", "payment_id", "invoice_id", "student_id", "amount_minor", "currency", "reason", "status", "decided_by", "idempotency_key", "created_at", "updated_at"},
	"finance_waivers":              {"id", "tenant_id", "invoice_id", "student_id", "amount_minor", "currency", "reason", "status", "decided_by", "created_at", "updated_at"},
	"finance_ledger_entries":       {"id", "tenant_id", "invoice_id", "student_id", "reference_id", "entry_type", "debit_amount_minor", "credit_amount_minor", "balance_after_minor", "currency", "description", "created_at"},
	"finance_fee_reminders":        {"id", "tenant_id", "invoice_id", "student_id", "channel", "template", "status", "sent_at", "created_at", "updated_at"},
	"finance_overdue_records":      {"id", "tenant_id", "invoice_id", "student_id", "amount_minor", "currency", "due_date", "days_overdue", "status", "last_reminded_at", "created_at", "updated_at"},
	"analytics_report_definitions": {"id", "tenant_id", "name", "scope", "format", "filters", "created_by", "created_at", "updated_at"},
	"analytics_report_runs":        {"id", "tenant_id", "report_id", "status", "row_count", "error", "started_at", "finished_at", "created_at", "updated_at"},
	"analytics_scheduled_reports":  {"id", "tenant_id", "report_id", "name", "cadence", "is_active", "next_run_at", "recipients", "created_at", "updated_at"},
	"analytics_export_jobs":        {"id", "tenant_id", "report_id", "scope", "format", "status", "download_url", "file_size_bytes", "created_at", "updated_at"},
	"audit_events":                 {"id", "tenant_id", "domain", "action", "actor_id", "actor_type", "resource_type", "resource_id", "workflow", "details", "occurred_at"},
	"app_log_entries":              {"id", "tenant_id", "module", "operation", "severity", "message", "correlation_id", "actor_id", "duration_ms", "error_code", "occurred_at"},
	"audit_error_groups":           {"id", "tenant_id", "module", "error_code", "message", "occurrence_count", "first_seen", "last_seen", "sample_correlation_id", "created_at", "updated_at"},
	"audit_saved_searches":         {"id", "tenant_id", "owner_id", "name", "query", "created_at", "updated_at"},
	"audit_export_jobs":            {"id", "tenant_id", "scope", "format", "status", "record_count", "download_url", "created_at", "updated_at"},
}

// TestPhase5TablesExist proves all twenty-four Phase 5 tables
// exist with every contract column, including tenant_id.
func TestPhase5TablesExist(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	if len(phase5Tables) != 24 {
		t.Fatalf("phase5Tables lists %d tables, want 24", len(phase5Tables))
	}
	for table, columns := range phase5Tables {
		var exists bool
		err := db.Pool().QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM information_schema.tables
			 WHERE table_schema = 'public' AND table_name = $1)`, table).Scan(&exists)
		if err != nil {
			t.Fatalf("check table %s: %v", table, err)
		}
		if !exists {
			t.Errorf("Phase 5 table %s does not exist", table)
			continue
		}
		for _, column := range columns {
			var hasColumn bool
			err := db.Pool().QueryRow(ctx,
				`SELECT EXISTS (SELECT 1 FROM information_schema.columns
				 WHERE table_schema = 'public' AND table_name = $1
				 AND column_name = $2)`, table, column).Scan(&hasColumn)
			if err != nil {
				t.Fatalf("check column %s.%s: %v", table, column, err)
			}
			if !hasColumn {
				t.Errorf("Phase 5 table %s has no %s column", table, column)
			}
		}
	}
}

// TestPhase5MigrationsRecorded proves migrations 0017 through
// 0019 applied and were recorded in schema_migrations.
func TestPhase5MigrationsRecorded(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	for _, version := range []int{17, 18, 19} {
		var recorded bool
		err := db.Pool().QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`,
			version).Scan(&recorded)
		if err != nil {
			t.Fatalf("check schema_migrations for %d: %v", version, err)
		}
		if !recorded {
			t.Errorf("migration %04d is not recorded in schema_migrations", version)
		}
	}
}

// TestPhase5RLSPoliciesExist proves RLS is enabled on every
// Phase 5 table and the tenant-scoped policy exists with a
// definition that reads app.current_tenant_id.
func TestPhase5RLSPoliciesExist(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	for table := range phase5Tables {
		var enabled bool
		err := db.Pool().QueryRow(ctx,
			`SELECT relrowsecurity FROM pg_class
			 WHERE relname = $1 AND relnamespace = 'public'::regnamespace`, table).Scan(&enabled)
		if err != nil {
			t.Fatalf("read relrowsecurity for %s: %v", table, err)
		}
		if !enabled {
			t.Errorf("RLS is not enabled on %s", table)
		}
		policy := table + "_tenant_isolation"
		var def string
		err = db.Pool().QueryRow(ctx,
			`SELECT pg_get_expr(polqual, polrelid) || ' / ' ||
				coalesce(pg_get_expr(polwithcheck, polrelid), '')
			 FROM pg_policy WHERE polname = $1
			 AND polrelid = to_regclass($2)`, policy, "public."+table).Scan(&def)
		if err != nil {
			t.Fatalf("read policy %s on %s: %v", policy, table, err)
		}
		if !strings.Contains(def, "app.current_tenant_id") {
			t.Errorf("policy %s on %s does not reference app.current_tenant_id: %q", policy, table, def)
		}
	}
}

// TestPhase5MoneyIsIntegerMinorUnits proves money columns are
// bigint minor units, never float or numeric, and that a stored
// value round-trips exactly.
func TestPhase5MoneyIsIntegerMinorUnits(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	for _, tc := range []struct{ table, column string }{
		{"finance_fee_plans", "amount_minor"},
		{"finance_fee_schedules", "amount_minor"},
		{"finance_invoices", "total_amount_minor"},
		{"finance_invoice_lines", "amount_minor"},
		{"finance_instalments", "amount_minor"},
		{"finance_payments", "amount_minor"},
		{"finance_receipts", "amount_minor"},
		{"finance_refunds", "amount_minor"},
		{"finance_waivers", "amount_minor"},
		{"finance_ledger_entries", "debit_amount_minor"},
		{"finance_ledger_entries", "credit_amount_minor"},
		{"finance_ledger_entries", "balance_after_minor"},
		{"finance_scholarships", "amount_minor"},
		{"finance_overdue_records", "amount_minor"},
	} {
		var dataType string
		err := db.Pool().QueryRow(ctx,
			`SELECT data_type FROM information_schema.columns
			 WHERE table_schema = 'public' AND table_name = $1
			 AND column_name = $2`, tc.table, tc.column).Scan(&dataType)
		if err != nil {
			t.Fatalf("read type of %s.%s: %v", tc.table, tc.column, err)
		}
		if dataType != "bigint" {
			t.Errorf("%s.%s is %s, want bigint minor units", tc.table, tc.column, dataType)
		}
	}
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenant := seedPhase4Tenant(t, ctx, db, "money-"+suffix)
	year := seedPhase4Year(t, ctx, db, tenant)
	student := seedPhase4Student(t, ctx, db, tenant, year, "money-"+suffix)
	var total int64
	err := db.Pool().QueryRow(ctx,
		`INSERT INTO finance_invoices
			(tenant_id, student_id, invoice_number, total_amount_minor,
			 outstanding_amount_minor, currency, due_date)
		 VALUES ($1::uuid, $2::uuid, $3, 123456, 123456, 'INR', '2027-03-31')
		 RETURNING total_amount_minor`,
		tenant, student, "INV-MONEY-"+suffix).Scan(&total)
	if err != nil {
		t.Fatalf("insert invoice: %v", err)
	}
	if total != 123456 {
		t.Errorf("stored total = %d, want 123456 minor units exactly", total)
	}
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM finance_invoices WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM students WHERE id = $1::uuid`, student)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM academic_years WHERE id = $1::uuid`, year)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM tenants WHERE id = $1::uuid`, tenant)
	})
}

func seedPhase5Invoice(t *testing.T, ctx context.Context, db *DB, tenant, student, number, key string, total int64) string {
	t.Helper()
	var idempotencyKey any
	if key != "" {
		idempotencyKey = key
	}
	var id string
	err := db.Pool().QueryRow(ctx,
		`INSERT INTO finance_invoices
			(tenant_id, student_id, invoice_number, total_amount_minor,
			 outstanding_amount_minor, currency, due_date, idempotency_key)
		 VALUES ($1::uuid, $2::uuid, $3, $4, $4, 'INR', '2027-03-31', $5)
		 RETURNING id::text`,
		tenant, student, number, total, idempotencyKey).Scan(&id)
	if err != nil {
		t.Fatalf("seed Phase 5 invoice %s: %v", number, err)
	}
	return id
}

func seedPhase5Payment(t *testing.T, ctx context.Context, db *DB, tenant, invoiceID, student, key string, amount int64) string {
	t.Helper()
	var idempotencyKey any
	if key != "" {
		idempotencyKey = key
	}
	var id string
	err := db.Pool().QueryRow(ctx,
		`INSERT INTO finance_payments
			(tenant_id, invoice_id, student_id, amount_minor, currency, method, idempotency_key)
		 VALUES ($1::uuid, $2::uuid, $3::uuid, $4, 'INR', 'upi', $5)
		 RETURNING id::text`,
		tenant, invoiceID, student, amount, idempotencyKey).Scan(&id)
	if err != nil {
		t.Fatalf("seed Phase 5 payment: %v", err)
	}
	return id
}

// TestPhase5IdempotencyUnique proves a replayed idempotency
// key with a different payload is rejected for invoice create,
// payment record, and refund request, while a null key never
// collides.
func TestPhase5IdempotencyUnique(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenant := seedPhase4Tenant(t, ctx, db, "idem-"+suffix)
	year := seedPhase4Year(t, ctx, db, tenant)
	student := seedPhase4Student(t, ctx, db, tenant, year, "idem-"+suffix)
	invoiceID := seedPhase5Invoice(t, ctx, db, tenant, student, "INV-IDEM-"+suffix, "idem-inv-"+suffix, 100000)
	paymentID := seedPhase5Payment(t, ctx, db, tenant, invoiceID, student, "idem-pay-"+suffix, 50000)
	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO finance_refunds
			(tenant_id, payment_id, invoice_id, student_id, amount_minor, currency, reason, idempotency_key)
		 VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 10000, 'INR', 'duplicate charge', $5)`,
		tenant, paymentID, invoiceID, student, "idem-ref-"+suffix); err != nil {
		t.Fatalf("seed refund: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM finance_refunds WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM finance_payments WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM finance_invoices WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM students WHERE id = $1::uuid`, student)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM academic_years WHERE id = $1::uuid`, year)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM tenants WHERE id = $1::uuid`, tenant)
	})
	replay := func(sql string, args ...any) error {
		_, err := db.Pool().Exec(ctx, sql, args...)
		return err
	}
	if err := replay(
		`INSERT INTO finance_invoices
			(tenant_id, student_id, invoice_number, total_amount_minor,
			 outstanding_amount_minor, currency, due_date, idempotency_key)
		 VALUES ($1::uuid, $2::uuid, $3, 999999, 999999, 'INR', '2027-03-31', $4)`,
		tenant, student, "INV-IDEM-REPLAY-"+suffix, "idem-inv-"+suffix); err == nil {
		t.Error("replayed invoice idempotency key with a different total: got nil error, want a unique violation")
	} else if !strings.Contains(err.Error(), "duplicate key") {
		t.Errorf("replayed invoice key error = %v, want a duplicate key violation", err)
	}
	if err := replay(
		`INSERT INTO finance_payments
			(tenant_id, invoice_id, student_id, amount_minor, currency, method, idempotency_key)
		 VALUES ($1::uuid, $2::uuid, $3::uuid, 777, 'INR', 'cash', $4)`,
		tenant, invoiceID, student, "idem-pay-"+suffix); err == nil {
		t.Error("replayed payment idempotency key with a different amount: got nil error, want a unique violation")
	} else if !strings.Contains(err.Error(), "duplicate key") {
		t.Errorf("replayed payment key error = %v, want a duplicate key violation", err)
	}
	if err := replay(
		`INSERT INTO finance_refunds
			(tenant_id, payment_id, invoice_id, student_id, amount_minor, currency, reason, idempotency_key)
		 VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, 555, 'INR', 'different reason', $5)`,
		tenant, paymentID, invoiceID, student, "idem-ref-"+suffix); err == nil {
		t.Error("replayed refund idempotency key with a different amount: got nil error, want a unique violation")
	} else if !strings.Contains(err.Error(), "duplicate key") {
		t.Errorf("replayed refund key error = %v, want a duplicate key violation", err)
	}
	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO finance_invoices
			(tenant_id, student_id, invoice_number, total_amount_minor,
			 outstanding_amount_minor, currency, due_date)
		 VALUES ($1::uuid, $2::uuid, $3, 100, 100, 'INR', '2027-03-31')`,
		tenant, student, "INV-NULLKEY-"+suffix); err != nil {
		t.Errorf("second invoice with a null idempotency key: %v, want nil (null keys never collide)", err)
	}
}

// TestPhase5FinanceInvoiceFKRejectsCrossTenant proves the
// library fine link is tenant-scoped: a fine cannot name an
// invoice from another tenant, while the same-tenant link
// inserts fine. The FK is composite on (tenant_id,
// finance_invoice_id) against finance_invoices (tenant_id,
// id), so the database rejects the cross-tenant link even
// though the invoice id alone exists.
func TestPhase5FinanceInvoiceFKRejectsCrossTenant(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenantA := seedPhase4Tenant(t, ctx, db, "fk-a-"+suffix)
	tenantB := seedPhase4Tenant(t, ctx, db, "fk-b-"+suffix)
	yearA := seedPhase4Year(t, ctx, db, tenantA)
	yearB := seedPhase4Year(t, ctx, db, tenantB)
	studentA := seedPhase4Student(t, ctx, db, tenantA, yearA, "fk-a-"+suffix)
	studentB := seedPhase4Student(t, ctx, db, tenantB, yearB, "fk-b-"+suffix)
	invoiceA := seedPhase5Invoice(t, ctx, db, tenantA, studentA, "INV-FK-"+suffix, "", 100000)
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM library_fines WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM finance_invoices WHERE tenant_id = $1::uuid`, tenantA)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM students WHERE id IN ($1::uuid, $2::uuid)`, studentA, studentB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM academic_years WHERE id IN ($1::uuid, $2::uuid)`, yearA, yearB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM tenants WHERE id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
	})
	_, err := db.Pool().Exec(ctx,
		`INSERT INTO library_fines (tenant_id, student_id, amount, currency, reason, finance_invoice_id)
		 VALUES ($1::uuid, $2::uuid, 150.00, 'INR', 'overdue', $3::uuid)`,
		tenantB, studentB, invoiceA)
	if err == nil {
		t.Error("tenant-B fine naming a tenant-A invoice: got nil error, want a foreign key violation")
	} else if !strings.Contains(err.Error(), "violates foreign key") {
		t.Errorf("cross-tenant fine link error = %v, want a foreign key violation", err)
	}
	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO library_fines (tenant_id, student_id, amount, currency, reason, finance_invoice_id)
		 VALUES ($1::uuid, $2::uuid, 150.00, 'INR', 'overdue', $3::uuid)`,
		tenantA, studentA, invoiceA); err != nil {
		t.Errorf("same-tenant fine link: %v, want nil", err)
	}
}

// TestPhase5TenantIsolationQueries proves a query scoped to
// tenant A never returns tenant B rows on a Phase 5 table,
// using plain tenant_id filters on the owner connection (the
// shape domain code uses), with no RLS forcing involved.
func TestPhase5TenantIsolationQueries(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenantA := "11111111-1111-1111-1111-111111111111"
	tenantB := "22222222-2222-2222-2222-222222222222"
	for i, tenant := range []string{tenantA, tenantA, tenantB} {
		if _, err := db.Pool().Exec(ctx,
			`INSERT INTO finance_fee_heads (tenant_id, category, code, name)
			 VALUES ($1::uuid, 'tuition', $2, $3)`,
			tenant, fmt.Sprintf("TUITION-%s-%d", suffix, i), fmt.Sprintf("Head %s %d", suffix, i)); err != nil {
			t.Fatalf("seed fee head: %v", err)
		}
	}
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM finance_fee_heads WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
	})
	var names []string
	rows, err := db.Pool().Query(ctx,
		`SELECT name FROM finance_fee_heads WHERE tenant_id = $1::uuid ORDER BY name`, tenantA)
	if err != nil {
		t.Fatalf("query fee heads for tenant-a: %v", err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan fee head row: %v", err)
		}
		names = append(names, name)
	}
	rows.Close()
	if len(names) != 2 {
		t.Errorf("tenant-a fee heads = %d, want 2", len(names))
	}
}

// TestPhase5AppendOnly proves audit events, ledger entries,
// and application log entries reject UPDATE and DELETE: the
// append-only trigger raises for every mutation attempt, so
// append-only is a schema property. Rows inserted here are
// left in place (they cannot be deleted by design) under
// unique tenant ids on a disposable test database.
func TestPhase5AppendOnly(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenant := "33333333-3333-3333-3333-333333333333"
	var auditID, ledgerID, logID string
	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO audit_events (tenant_id, domain, action)
		 VALUES ($1::uuid, 'finance', 'finance.payment.recorded')
		 RETURNING id::text`, tenant).Scan(&auditID); err != nil {
		t.Fatalf("insert audit event: %v", err)
	}
	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO finance_ledger_entries
			(tenant_id, entry_type, debit_amount_minor, balance_after_minor, currency)
		 VALUES ($1::uuid, 'invoice_issued', 100000, 100000, 'INR')
		 RETURNING id::text`, tenant).Scan(&ledgerID); err != nil {
		t.Fatalf("insert ledger entry: %v", err)
	}
	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO app_log_entries
			(tenant_id, module, operation, severity, message, correlation_id)
		 VALUES ($1::uuid, 'finance', 'finance.payment.recorded', 'info', $2, $3)
		 RETURNING id::text`, tenant, "Phase5 append-only probe "+suffix, "corr-"+suffix).Scan(&logID); err != nil {
		t.Fatalf("insert app log entry: %v", err)
	}
	for _, tc := range []struct {
		table, set string
		id         string
	}{
		{"audit_events", "action = 'finance.payment.reversed'", auditID},
		{"finance_ledger_entries", "description = 'mutated'", ledgerID},
		{"app_log_entries", "message = 'mutated'", logID},
	} {
		if _, err := db.Pool().Exec(ctx,
			fmt.Sprintf(`UPDATE %s SET %s WHERE id = $1::uuid`, tc.table, tc.set), tc.id); err == nil {
			t.Errorf("UPDATE on %s: got nil error, want an append-only rejection", tc.table)
		} else if !strings.Contains(err.Error(), "append-only") {
			t.Errorf("UPDATE on %s error = %v, want an append-only rejection", tc.table, err)
		}
		if _, err := db.Pool().Exec(ctx,
			fmt.Sprintf(`DELETE FROM %s WHERE id = $1::uuid`, tc.table), tc.id); err == nil {
			t.Errorf("DELETE on %s: got nil error, want an append-only rejection", tc.table)
		} else if !strings.Contains(err.Error(), "append-only") {
			t.Errorf("DELETE on %s error = %v, want an append-only rejection", tc.table, err)
		}
	}
}

// TestPhase5InvoiceLineage proves an invoice line can carry a
// library_fine source and a hostel_charge source naming an
// allocation, and that a receipt number is unique per tenant
// but reusable across tenants.
func TestPhase5InvoiceLineage(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenantA := seedPhase4Tenant(t, ctx, db, "lin-a-"+suffix)
	tenantB := seedPhase4Tenant(t, ctx, db, "lin-b-"+suffix)
	yearA := seedPhase4Year(t, ctx, db, tenantA)
	yearB := seedPhase4Year(t, ctx, db, tenantB)
	studentA := seedPhase4Student(t, ctx, db, tenantA, yearA, "lin-a-"+suffix)
	studentB := seedPhase4Student(t, ctx, db, tenantB, yearB, "lin-b-"+suffix)
	invoiceA := seedPhase5Invoice(t, ctx, db, tenantA, studentA, "INV-LIN-A-"+suffix, "", 100000)
	invoiceB := seedPhase5Invoice(t, ctx, db, tenantB, studentB, "INV-LIN-B-"+suffix, "", 100000)
	paymentA := seedPhase5Payment(t, ctx, db, tenantA, invoiceA, studentA, "", 50000)
	paymentB := seedPhase5Payment(t, ctx, db, tenantB, invoiceB, studentB, "", 50000)
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM finance_receipts WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM finance_invoice_lines WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM finance_payments WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM finance_invoices WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM students WHERE id IN ($1::uuid, $2::uuid)`, studentA, studentB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM academic_years WHERE id IN ($1::uuid, $2::uuid)`, yearA, yearB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM tenants WHERE id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
	})
	fineID := "44444444-4444-4444-4444-444444444444"
	allocationID := "55555555-5555-5555-5555-555555555555"
	for _, line := range []struct{ sourceType, sourceID string }{
		{"library_fine", fineID},
		{"hostel_charge", allocationID},
	} {
		if _, err := db.Pool().Exec(ctx,
			`INSERT INTO finance_invoice_lines
				(tenant_id, invoice_id, amount_minor, currency, description, source_type, source_id)
			 VALUES ($1::uuid, $2::uuid, 15000, 'INR', 'Phase5 lineage probe', $3, $4::uuid)`,
			tenantA, invoiceA, line.sourceType, line.sourceID); err != nil {
			t.Fatalf("insert %s invoice line: %v", line.sourceType, err)
		}
	}
	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO finance_receipts
			(tenant_id, payment_id, invoice_id, student_id, receipt_number, amount_minor, currency)
		 VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, 50000, 'INR')`,
		tenantA, paymentA, invoiceA, studentA, "RCPT-"+suffix); err != nil {
		t.Fatalf("insert receipt for tenant-a: %v", err)
	}
	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO finance_receipts
			(tenant_id, payment_id, invoice_id, student_id, receipt_number, amount_minor, currency)
		 VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, 50000, 'INR')`,
		tenantB, paymentB, invoiceB, studentB, "RCPT-"+suffix); err != nil {
		t.Errorf("same receipt number in another tenant: %v, want nil (numbers are per-tenant)", err)
	}
	paymentA2 := seedPhase5Payment(t, ctx, db, tenantA, invoiceA, studentA, "", 10000)
	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO finance_receipts
			(tenant_id, payment_id, invoice_id, student_id, receipt_number, amount_minor, currency)
		 VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5, 10000, 'INR')`,
		tenantA, paymentA2, invoiceA, studentA, "RCPT-"+suffix); err == nil {
		t.Error("duplicate receipt number in the same tenant: got nil error, want a unique violation")
	} else if !strings.Contains(err.Error(), "duplicate key") {
		t.Errorf("duplicate receipt number error = %v, want a duplicate key violation", err)
	}
}

// TestPhase5OneOpenOverduePerInvoice proves at most one open
// overdue record exists per invoice, and resolving it frees
// the invoice for a later overdue record.
func TestPhase5OneOpenOverduePerInvoice(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenant := seedPhase4Tenant(t, ctx, db, "ovd-"+suffix)
	year := seedPhase4Year(t, ctx, db, tenant)
	student := seedPhase4Student(t, ctx, db, tenant, year, "ovd-"+suffix)
	invoiceID := seedPhase5Invoice(t, ctx, db, tenant, student, "INV-OVD-"+suffix, "", 100000)
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM finance_overdue_records WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM finance_invoices WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM students WHERE id = $1::uuid`, student)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM academic_years WHERE id = $1::uuid`, year)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM tenants WHERE id = $1::uuid`, tenant)
	})
	insert := func() error {
		_, err := db.Pool().Exec(ctx,
			`INSERT INTO finance_overdue_records
				(tenant_id, invoice_id, student_id, amount_minor, currency, due_date, days_overdue)
			 VALUES ($1::uuid, $2::uuid, $3::uuid, 100000, 'INR', '2027-03-31', 5)`,
			tenant, invoiceID, student)
		return err
	}
	if err := insert(); err != nil {
		t.Fatalf("first open overdue record: %v", err)
	}
	if err := insert(); err == nil {
		t.Error("second open overdue record for the same invoice: got nil error, want a unique violation")
	} else if !strings.Contains(err.Error(), "duplicate key") {
		t.Errorf("second open overdue record error = %v, want a duplicate key violation", err)
	}
	if _, err := db.Pool().Exec(ctx,
		`UPDATE finance_overdue_records SET status = 'resolved'
		  WHERE tenant_id = $1::uuid AND invoice_id = $2::uuid`,
		tenant, invoiceID); err != nil {
		t.Fatalf("resolve overdue record: %v", err)
	}
	if err := insert(); err != nil {
		t.Errorf("open overdue record after the first was resolved: %v, want nil", err)
	}
}
