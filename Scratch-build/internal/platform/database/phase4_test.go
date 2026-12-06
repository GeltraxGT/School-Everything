// Phase 4 schema tests against a real PostgreSQL. Skipped,
// never faked, when TEST_DATABASE_URL is unset (see testDB in
// repository_test.go). These tests prove the tables, columns,
// constraints, and RLS policies the hostel, library,
// transport, and facilities domains build on, and that tenant
// isolation holds at the query level.
package database

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

var phase4Tables = map[string][]string{
	"hostel_buildings":              {"id", "tenant_id", "campus_id", "name", "building_type", "address", "status", "created_at", "updated_at"},
	"hostel_blocks":                 {"id", "tenant_id", "building_id", "name", "status", "created_at", "updated_at"},
	"hostel_floors":                 {"id", "tenant_id", "block_id", "floor_number", "name", "status", "created_at", "updated_at"},
	"hostel_rooms":                  {"id", "tenant_id", "floor_id", "room_number", "room_type", "capacity", "status", "created_at", "updated_at"},
	"hostel_beds":                   {"id", "tenant_id", "room_id", "bed_number", "status", "created_at", "updated_at"},
	"hostel_applications":           {"id", "tenant_id", "student_id", "academic_year_id", "building_id", "preferred_room_type", "decision_note", "status", "created_at", "updated_at"},
	"hostel_allocations":            {"id", "tenant_id", "student_id", "bed_id", "building_id", "room_id", "academic_year_id", "check_in_at", "check_out_at", "status", "created_at", "updated_at"},
	"hostel_waitlist_entries":       {"id", "tenant_id", "student_id", "building_id", "preferred_room_type", "position", "status", "created_at", "updated_at"},
	"hostel_wardens":                {"id", "tenant_id", "user_id", "building_id", "role", "duty_phone", "status", "created_at", "updated_at"},
	"hostel_duty_rosters":           {"id", "tenant_id", "building_id", "warden_user_id", "duty_date", "shift", "notes", "created_at", "updated_at"},
	"hostel_out_passes":             {"id", "tenant_id", "student_id", "allocation_id", "reason", "leave_at", "expected_return_at", "actual_return_at", "approved_by_user_id", "guardian_approved", "status", "created_at", "updated_at"},
	"hostel_visitors":               {"id", "tenant_id", "student_id", "visitor_name", "visitor_phone", "relation", "visit_date", "purpose", "checked_in_at", "checked_out_at", "status", "created_at", "updated_at"},
	"hostel_mess_menus":             {"id", "tenant_id", "building_id", "menu_date", "meal", "items", "published", "created_at", "updated_at"},
	"hostel_meal_attendance":        {"id", "tenant_id", "menu_id", "student_id", "meal", "attended", "created_at", "updated_at"},
	"hostel_tickets":                {"id", "tenant_id", "student_id", "building_id", "room_id", "category", "title", "description", "priority", "status", "assigned_to_user_id", "created_at", "updated_at"},
	"hostel_roll_calls":             {"id", "tenant_id", "building_id", "roll_call_date", "session", "present_count", "absent_count", "marked_by_user_id", "status", "created_at", "updated_at"},
	"hostel_roll_call_records":      {"id", "tenant_id", "roll_call_id", "student_id", "status", "created_at", "updated_at"},
	"hostel_incidents":              {"id", "tenant_id", "building_id", "room_id", "student_id", "title", "description", "severity", "status", "restricted", "reported_by_user_id", "created_at", "updated_at"},
	"hostel_assets":                 {"id", "tenant_id", "building_id", "name", "category", "quantity", "condition", "location", "status", "created_at", "updated_at"},
	"hostel_stock_checks":           {"id", "tenant_id", "building_id", "checked_by_user_id", "check_date", "discrepancy_count", "notes", "created_at", "updated_at"},
	"library_catalogue_items":       {"id", "tenant_id", "title", "author", "isbn", "publisher", "language", "published_year", "category", "total_copies", "available_copies", "status", "created_at", "updated_at"},
	"library_copies":                {"id", "tenant_id", "catalogue_item_id", "barcode", "condition", "location", "status", "created_at", "updated_at"},
	"library_loans":                 {"id", "tenant_id", "copy_id", "student_id", "issued_at", "due_at", "returned_at", "status", "renewed_count", "created_at", "updated_at"},
	"library_reservations":          {"id", "tenant_id", "catalogue_item_id", "student_id", "status", "queue_position", "expires_at", "created_at", "updated_at"},
	"library_fines":                 {"id", "tenant_id", "student_id", "loan_id", "amount", "currency", "reason", "status", "finance_category", "finance_invoice_id", "created_at", "updated_at"},
	"transport_routes":              {"id", "tenant_id", "name", "code", "start_point", "end_point", "estimated_duration_minutes", "status", "created_at", "updated_at"},
	"transport_stops":               {"id", "tenant_id", "route_id", "name", "sequence", "latitude", "longitude", "pickup_time", "created_at", "updated_at"},
	"transport_vehicles":            {"id", "tenant_id", "registration_number", "vehicle_type", "fuel_type", "capacity", "status", "created_at", "updated_at"},
	"transport_vehicle_documents":   {"id", "tenant_id", "vehicle_id", "document_type", "document_number", "issued_at", "expires_at", "status", "created_at", "updated_at"},
	"transport_drivers":             {"id", "tenant_id", "user_id", "licence_number", "licence_expires_at", "phone", "status", "created_at", "updated_at"},
	"transport_attendants":          {"id", "tenant_id", "user_id", "phone", "status", "created_at", "updated_at"},
	"transport_assignments":         {"id", "tenant_id", "student_id", "route_id", "stop_id", "academic_year_id", "vehicle_id", "status", "pickup_status", "drop_status", "created_at", "updated_at"},
	"facilities":                    {"id", "tenant_id", "campus_id", "name", "facility_type", "capacity", "status", "created_at", "updated_at"},
	"facility_rooms":                {"id", "tenant_id", "facility_id", "name", "capacity", "status", "created_at", "updated_at"},
	"facility_bookings":             {"id", "tenant_id", "facility_id", "room_id", "booked_by_user_id", "purpose", "starts_at", "ends_at", "status", "created_at", "updated_at"},
	"facility_assets":               {"id", "tenant_id", "facility_id", "name", "category", "quantity", "condition", "location", "status", "created_at", "updated_at"},
	"facility_maintenance_requests": {"id", "tenant_id", "facility_id", "room_id", "title", "description", "priority", "status", "reported_by_user_id", "created_at", "updated_at"},
	"facility_stock_checks":         {"id", "tenant_id", "facility_id", "checked_by_user_id", "check_date", "discrepancy_count", "notes", "created_at", "updated_at"},
	"facility_audit_entries":        {"id", "tenant_id", "actor_user_id", "action", "facility_id", "booking_id", "detail", "created_at", "updated_at"},
}

// TestPhase4TablesExist proves all thirty-nine Phase 4 tables
// exist with every contract column, including tenant_id and
// the standard audit columns on each one.
func TestPhase4TablesExist(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	if len(phase4Tables) != 39 {
		t.Fatalf("phase4Tables lists %d tables, want 39", len(phase4Tables))
	}
	for table, columns := range phase4Tables {
		var exists bool
		err := db.Pool().QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM information_schema.tables
			 WHERE table_schema = 'public' AND table_name = $1)`, table).Scan(&exists)
		if err != nil {
			t.Fatalf("check table %s: %v", table, err)
		}
		if !exists {
			t.Errorf("Phase 4 table %s does not exist", table)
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
				t.Errorf("Phase 4 table %s has no %s column", table, column)
			}
		}
	}
}

// TestPhase4MigrationsRecorded proves migrations 0012 through
// 0015 applied and were recorded in schema_migrations.
func TestPhase4MigrationsRecorded(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	for _, version := range []int{12, 13, 14, 15} {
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

// TestPhase4RLSPoliciesExist proves RLS is enabled on every
// Phase 4 table and the tenant-scoped policy exists with a
// definition that reads app.current_tenant_id.
func TestPhase4RLSPoliciesExist(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	for table := range phase4Tables {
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

func seedPhase4User(t *testing.T, ctx context.Context, db *DB, suffix string) string {
	t.Helper()
	var id string
	err := db.Pool().QueryRow(ctx,
		`INSERT INTO users (email, password_hash, display_name)
		 VALUES ($1, 'phase4-test-hash', 'Phase4 Test')
		 RETURNING id::text`,
		"phase4-"+suffix+"@example.test").Scan(&id)
	if err != nil {
		t.Fatalf("seed Phase 4 user: %v", err)
	}
	return id
}

func seedPhase4Tenant(t *testing.T, ctx context.Context, db *DB, suffix string) string {
	t.Helper()
	var id string
	err := db.Pool().QueryRow(ctx,
		`INSERT INTO tenants (legal_name, type)
		 VALUES ($1, 'school') RETURNING id::text`,
		"Phase4 Test "+suffix).Scan(&id)
	if err != nil {
		t.Fatalf("seed Phase 4 tenant: %v", err)
	}
	return id
}

func seedPhase4Campus(t *testing.T, ctx context.Context, db *DB, tenant, suffix string) string {
	t.Helper()
	var id string
	err := db.Pool().QueryRow(ctx,
		`INSERT INTO campuses (tenant_id, name, code)
		 VALUES ($1::uuid, $2, $3) RETURNING id::text`,
		tenant, "Phase4 Campus "+suffix, "P4-"+suffix).Scan(&id)
	if err != nil {
		t.Fatalf("seed Phase 4 campus: %v", err)
	}
	return id
}

func seedPhase4Year(t *testing.T, ctx context.Context, db *DB, tenant string) string {
	t.Helper()
	var id string
	err := db.Pool().QueryRow(ctx,
		`INSERT INTO academic_years (tenant_id, name, starts_on, ends_on)
		 VALUES ($1::uuid, '2026-27', '2026-04-01', '2027-03-31')
		 RETURNING id::text`, tenant).Scan(&id)
	if err != nil {
		t.Fatalf("seed Phase 4 academic year: %v", err)
	}
	return id
}

func seedPhase4Student(t *testing.T, ctx context.Context, db *DB, tenant, yearID, suffix string) string {
	t.Helper()
	var id string
	err := db.Pool().QueryRow(ctx,
		`INSERT INTO students (tenant_id, admission_number, first_name, last_name,
			date_of_birth, structure_id, academic_year_id)
		 VALUES ($1::uuid, $2, 'Phase4', 'Student', '2015-01-01',
		 '88888888-8888-8888-8888-888888888888', $3::uuid)
		 RETURNING id::text`,
		tenant, "P4-"+suffix, yearID).Scan(&id)
	if err != nil {
		t.Fatalf("seed Phase 4 student: %v", err)
	}
	return id
}

func seedPhase4Bed(t *testing.T, ctx context.Context, db *DB, tenant, suffix string) (buildingID, roomID, bedID string) {
	t.Helper()
	var err error
	err = db.Pool().QueryRow(ctx,
		`INSERT INTO hostel_buildings (tenant_id, name, building_type)
		 VALUES ($1::uuid, $2, 'boys') RETURNING id::text`,
		tenant, "Phase4 Hall "+suffix).Scan(&buildingID)
	if err != nil {
		t.Fatalf("seed Phase 4 building: %v", err)
	}
	var blockID, floorID string
	err = db.Pool().QueryRow(ctx,
		`INSERT INTO hostel_blocks (tenant_id, building_id, name)
		 VALUES ($1::uuid, $2::uuid, 'A') RETURNING id::text`,
		tenant, buildingID).Scan(&blockID)
	if err != nil {
		t.Fatalf("seed Phase 4 block: %v", err)
	}
	err = db.Pool().QueryRow(ctx,
		`INSERT INTO hostel_floors (tenant_id, block_id, floor_number)
		 VALUES ($1::uuid, $2::uuid, 0) RETURNING id::text`,
		tenant, blockID).Scan(&floorID)
	if err != nil {
		t.Fatalf("seed Phase 4 floor: %v", err)
	}
	err = db.Pool().QueryRow(ctx,
		`INSERT INTO hostel_rooms (tenant_id, floor_id, room_number, room_type, capacity)
		 VALUES ($1::uuid, $2::uuid, '101', 'double', 2) RETURNING id::text`,
		tenant, floorID).Scan(&roomID)
	if err != nil {
		t.Fatalf("seed Phase 4 room: %v", err)
	}
	err = db.Pool().QueryRow(ctx,
		`INSERT INTO hostel_beds (tenant_id, room_id, bed_number)
		 VALUES ($1::uuid, $2::uuid, 'B1') RETURNING id::text`,
		tenant, roomID).Scan(&bedID)
	if err != nil {
		t.Fatalf("seed Phase 4 bed: %v", err)
	}
	return buildingID, roomID, bedID
}

// TestRLSPhase4TablesEnforceTenantScope forces RLS on one table
// per Phase 4 domain inside a transaction (rolled back, so the
// database is unchanged) and proves the tenant policies hide
// the other tenant's rows and reject a cross-tenant insert,
// while the current tenant's rows stay visible.
func TestRLSPhase4TablesEnforceTenantScope(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenantA := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	tenantB := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	for _, tc := range []struct {
		table, tenant, name string
	}{
		{"hostel_buildings", tenantA, "Hall A " + suffix},
		{"hostel_buildings", tenantB, "Hall B " + suffix},
		{"library_catalogue_items", tenantA, "Book A " + suffix},
		{"library_catalogue_items", tenantB, "Book B " + suffix},
		{"transport_routes", tenantA, "Route A " + suffix},
		{"transport_routes", tenantB, "Route B " + suffix},
	} {
		switch tc.table {
		case "hostel_buildings":
			_, err := db.Pool().Exec(ctx,
				`INSERT INTO hostel_buildings (tenant_id, name, building_type)
				 VALUES ($1::uuid, $2, 'boys')`, tc.tenant, tc.name)
			if err != nil {
				t.Fatalf("seed %s for %s: %v", tc.table, tc.tenant, err)
			}
		case "library_catalogue_items":
			_, err := db.Pool().Exec(ctx,
				`INSERT INTO library_catalogue_items (tenant_id, title, category, total_copies, available_copies)
				 VALUES ($1::uuid, $2, 'textbook', 1, 1)`, tc.tenant, tc.name)
			if err != nil {
				t.Fatalf("seed %s for %s: %v", tc.table, tc.tenant, err)
			}
		case "transport_routes":
			_, err := db.Pool().Exec(ctx,
				`INSERT INTO transport_routes (tenant_id, name, code, start_point, end_point)
				 VALUES ($1::uuid, $2, $3, 'Depot', 'School')`, tc.tenant, tc.name, "R-"+tc.tenant[:8])
			if err != nil {
				t.Fatalf("seed %s for %s: %v", tc.table, tc.tenant, err)
			}
		}
	}
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM hostel_buildings WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM library_catalogue_items WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM transport_routes WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
	})

	tx, err := db.Pool().Begin(ctx)
	if err != nil {
		t.Fatalf("begin RLS proof tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	for _, table := range []string{"hostel_buildings", "library_catalogue_items", "transport_routes", "facilities"} {
		if _, err := tx.Exec(ctx, fmt.Sprintf(
			`ALTER TABLE %s FORCE ROW LEVEL SECURITY`, table)); err != nil {
			t.Fatalf("force RLS on %s: %v", table, err)
		}
	}
	if _, err := tx.Exec(ctx,
		`SELECT set_config('app.current_tenant_id', $1, true)`, tenantA); err != nil {
		t.Fatalf("set tenant setting: %v", err)
	}
	countVisible := func(table, tenant string) int {
		var n int
		if err := tx.QueryRow(ctx, fmt.Sprintf(
			`SELECT count(*) FROM %s WHERE tenant_id = $1::uuid`, table), tenant).Scan(&n); err != nil {
			t.Fatalf("count %s for %s: %v", table, tenant, err)
		}
		return n
	}
	for _, table := range []string{"hostel_buildings", "library_catalogue_items", "transport_routes"} {
		if got := countVisible(table, tenantA); got != 1 {
			t.Errorf("tenant-a rows visible in %s = %d, want 1", table, got)
		}
		if got := countVisible(table, tenantB); got != 0 {
			t.Errorf("tenant-b rows visible in %s under tenant-a context = %d, want 0", table, got)
		}
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO hostel_buildings (tenant_id, name, building_type)
		 VALUES ($1::uuid, 'Cross-tenant hall', 'boys')`, tenantB); err == nil {
		t.Error("cross-tenant insert under tenant-a context: got nil error, want a policy violation")
	} else if !strings.Contains(err.Error(), "row-level security") {
		t.Errorf("cross-tenant insert error = %v, want a row-level security violation", err)
	}
}

// TestPhase4TenantIsolationQueries proves a query scoped to
// tenant A never returns tenant B rows, using plain tenant_id
// filters on the owner connection (the shape domain code
// uses), with no RLS forcing involved.
func TestPhase4TenantIsolationQueries(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenantA := "cccccccc-cccc-cccc-cccc-cccccccccccc"
	tenantB := "dddddddd-dddd-dddd-dddd-dddddddddddd"
	for i, tenant := range []string{tenantA, tenantA, tenantB} {
		if _, err := db.Pool().Exec(ctx,
			`INSERT INTO hostel_buildings (tenant_id, name, building_type)
			 VALUES ($1::uuid, $2, 'girls')`, tenant, fmt.Sprintf("Iso Hall %s %d", suffix, i)); err != nil {
			t.Fatalf("seed isolation building: %v", err)
		}
		if _, err := db.Pool().Exec(ctx,
			`INSERT INTO transport_routes (tenant_id, name, code, start_point, end_point)
			 VALUES ($1::uuid, $2, $3, 'Depot', 'School')`,
			tenant, fmt.Sprintf("Iso Route %s %d", suffix, i), fmt.Sprintf("ISO-%s-%d", suffix, i)); err != nil {
			t.Fatalf("seed isolation route: %v", err)
		}
	}
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM hostel_buildings WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM transport_routes WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
	})
	for _, table := range []string{"hostel_buildings", "transport_routes"} {
		var names []string
		rows, err := db.Pool().Query(ctx,
			fmt.Sprintf(`SELECT name FROM %s WHERE tenant_id = $1::uuid ORDER BY name`, table), tenantA)
		if err != nil {
			t.Fatalf("query %s for tenant-a: %v", table, err)
		}
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				t.Fatalf("scan %s row: %v", table, err)
			}
			names = append(names, name)
		}
		rows.Close()
		if len(names) != 2 {
			t.Errorf("tenant-a rows in %s = %d, want 2", table, len(names))
		}
		for _, name := range names {
			if strings.Contains(name, "Iso Route") && !strings.Contains(name, suffix) {
				t.Errorf("tenant-a query on %s returned a foreign row: %q", table, name)
			}
		}
	}
}

// TestPhase4TenantConsistentFKs proves a child row cannot name
// a parent from another tenant: the composite foreign keys
// reject a tenant-A application for a tenant-B student, while
// the same-tenant application inserts fine.
func TestPhase4TenantConsistentFKs(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenantA := seedPhase4Tenant(t, ctx, db, "fk-a-"+suffix)
	tenantB := seedPhase4Tenant(t, ctx, db, "fk-b-"+suffix)
	yearA := seedPhase4Year(t, ctx, db, tenantA)
	studentA := seedPhase4Student(t, ctx, db, tenantA, yearA, "fk-a-"+suffix)
	studentB := seedPhase4Student(t, ctx, db, tenantB, yearA, "fk-b-"+suffix)
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM hostel_applications WHERE tenant_id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM students WHERE id IN ($1::uuid, $2::uuid)`, studentA, studentB)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM academic_years WHERE id = $1::uuid`, yearA)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM tenants WHERE id IN ($1::uuid, $2::uuid)`, tenantA, tenantB)
	})
	_, err := db.Pool().Exec(ctx,
		`INSERT INTO hostel_applications (tenant_id, student_id, academic_year_id)
		 VALUES ($1::uuid, $2::uuid, $3::uuid)`, tenantA, studentB, yearA)
	if err == nil {
		t.Error("tenant-A application for a tenant-B student: got nil error, want a foreign key violation")
	} else if !strings.Contains(err.Error(), "violates foreign key") {
		t.Errorf("cross-tenant application error = %v, want a foreign key violation", err)
	}
	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO hostel_applications (tenant_id, student_id, academic_year_id)
		 VALUES ($1::uuid, $2::uuid, $3::uuid)`, tenantA, studentA, yearA); err != nil {
		t.Errorf("same-tenant application: %v, want nil", err)
	}
}

// TestPhase4OneActiveAllocationPerBed proves one active
// allocation per bed: a second active allocation for the same
// bed is rejected, and vacating the first frees the bed.
func TestPhase4OneActiveAllocationPerBed(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenant := seedPhase4Tenant(t, ctx, db, "bed-"+suffix)
	year := seedPhase4Year(t, ctx, db, tenant)
	student1 := seedPhase4Student(t, ctx, db, tenant, year, "bed1-"+suffix)
	student2 := seedPhase4Student(t, ctx, db, tenant, year, "bed2-"+suffix)
	buildingID, roomID, bedID := seedPhase4Bed(t, ctx, db, tenant, "bed-"+suffix)
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM hostel_allocations WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM hostel_beds WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM hostel_rooms WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM hostel_floors WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM hostel_blocks WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM hostel_buildings WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM students WHERE id IN ($1::uuid, $2::uuid)`, student1, student2)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM academic_years WHERE id = $1::uuid`, year)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM tenants WHERE id = $1::uuid`, tenant)
	})
	insert := func(student string) error {
		_, err := db.Pool().Exec(ctx,
			`INSERT INTO hostel_allocations
				(tenant_id, student_id, bed_id, building_id, room_id, academic_year_id)
			 VALUES ($1::uuid, $2::uuid, $3::uuid, $4::uuid, $5::uuid, $6::uuid)`,
			tenant, student, bedID, buildingID, roomID, year)
		return err
	}
	if err := insert(student1); err != nil {
		t.Fatalf("first active allocation: %v", err)
	}
	if err := insert(student2); err == nil {
		t.Error("second active allocation for the same bed: got nil error, want a unique violation")
	} else if !strings.Contains(err.Error(), "duplicate key") {
		t.Errorf("second active allocation error = %v, want a duplicate key violation", err)
	}
	if _, err := db.Pool().Exec(ctx,
		`UPDATE hostel_allocations SET status = 'vacated'
		  WHERE tenant_id = $1::uuid AND student_id = $2::uuid`,
		tenant, student1); err != nil {
		t.Fatalf("vacate first allocation: %v", err)
	}
	if err := insert(student2); err != nil {
		t.Errorf("active allocation after the bed was vacated: %v, want nil", err)
	}
}

// TestPhase4OneActiveLoanPerCopy proves one active loan per
// copy: a second loan is rejected while the first is active or
// overdue, and returning the first frees the copy.
func TestPhase4OneActiveLoanPerCopy(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenant := seedPhase4Tenant(t, ctx, db, "loan-"+suffix)
	year := seedPhase4Year(t, ctx, db, tenant)
	student1 := seedPhase4Student(t, ctx, db, tenant, year, "loan1-"+suffix)
	student2 := seedPhase4Student(t, ctx, db, tenant, year, "loan2-"+suffix)
	var itemID, copyID string
	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO library_catalogue_items (tenant_id, title, category, total_copies, available_copies)
		 VALUES ($1::uuid, 'Phase4 Book', 'textbook', 1, 1) RETURNING id::text`,
		tenant).Scan(&itemID); err != nil {
		t.Fatalf("seed catalogue item: %v", err)
	}
	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO library_copies (tenant_id, catalogue_item_id, barcode)
		 VALUES ($1::uuid, $2::uuid, $3) RETURNING id::text`,
		tenant, itemID, "BC-"+suffix).Scan(&copyID); err != nil {
		t.Fatalf("seed copy: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM library_loans WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM library_copies WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM library_catalogue_items WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM students WHERE id IN ($1::uuid, $2::uuid)`, student1, student2)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM academic_years WHERE id = $1::uuid`, year)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM tenants WHERE id = $1::uuid`, tenant)
	})
	insert := func(student string) error {
		_, err := db.Pool().Exec(ctx,
			`INSERT INTO library_loans (tenant_id, copy_id, student_id, issued_at, due_at)
			 VALUES ($1::uuid, $2::uuid, $3::uuid, now(), now() + interval '14 days')`,
			tenant, copyID, student)
		return err
	}
	if err := insert(student1); err != nil {
		t.Fatalf("first loan: %v", err)
	}
	if err := insert(student2); err == nil {
		t.Error("second active loan for the same copy: got nil error, want a unique violation")
	} else if !strings.Contains(err.Error(), "duplicate key") {
		t.Errorf("second loan error = %v, want a duplicate key violation", err)
	}
	if _, err := db.Pool().Exec(ctx,
		`UPDATE library_loans SET status = 'overdue'
		  WHERE tenant_id = $1::uuid AND student_id = $2::uuid`,
		tenant, student1); err != nil {
		t.Fatalf("mark first loan overdue: %v", err)
	}
	if err := insert(student2); err == nil {
		t.Error("loan for an overdue copy: got nil error, want a unique violation")
	}
	if _, err := db.Pool().Exec(ctx,
		`UPDATE library_loans SET status = 'returned', returned_at = now()
		  WHERE tenant_id = $1::uuid AND student_id = $2::uuid`,
		tenant, student1); err != nil {
		t.Fatalf("return first loan: %v", err)
	}
	if err := insert(student2); err != nil {
		t.Errorf("loan after the copy was returned: %v, want nil", err)
	}
}

// TestPhase4FacilityBookingOverlap proves one active booking
// per facility and time window: an overlapping requested
// booking is rejected, an adjacent booking and a booking in a
// different room are accepted, and a cancelled booking does
// not block the window.
func TestPhase4FacilityBookingOverlap(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenant := seedPhase4Tenant(t, ctx, db, "book-"+suffix)
	campus := seedPhase4Campus(t, ctx, db, tenant, "book-"+suffix)
	user := seedPhase4User(t, ctx, db, "book-"+suffix)
	var facilityID, roomAID, roomBID string
	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO facilities (tenant_id, campus_id, name, facility_type)
		 VALUES ($1::uuid, $2::uuid, 'Phase4 Hall', 'auditorium') RETURNING id::text`,
		tenant, campus).Scan(&facilityID); err != nil {
		t.Fatalf("seed facility: %v", err)
	}
	for _, room := range []struct {
		name string
		into *string
	}{{"Room A", &roomAID}, {"Room B", &roomBID}} {
		if err := db.Pool().QueryRow(ctx,
			`INSERT INTO facility_rooms (tenant_id, facility_id, name)
			 VALUES ($1::uuid, $2::uuid, $3) RETURNING id::text`,
			tenant, facilityID, room.name).Scan(room.into); err != nil {
			t.Fatalf("seed facility room %s: %v", room.name, err)
		}
	}
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM facility_bookings WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM facility_rooms WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM facilities WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM users WHERE id = $1::uuid`, user)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM campuses WHERE id = $1::uuid`, campus)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM tenants WHERE id = $1::uuid`, tenant)
	})
	book := func(room *string, starts, ends, status string) error {
		_, err := db.Pool().Exec(ctx,
			`INSERT INTO facility_bookings
				(tenant_id, facility_id, room_id, booked_by_user_id, purpose, starts_at, ends_at, status)
			 VALUES ($1::uuid, $2::uuid, $3, $4::uuid, 'Phase4 test', $5, $6, $7)`,
			tenant, facilityID, room, user, starts, ends, status)
		return err
	}
	day := "2027-01-15 "
	if err := book(&roomAID, day+"10:00", day+"12:00", "approved"); err != nil {
		t.Fatalf("first booking: %v", err)
	}
	if err := book(&roomAID, day+"11:00", day+"13:00", "requested"); err == nil {
		t.Error("overlapping booking in the same room: got nil error, want an overlap rejection")
	} else if !strings.Contains(err.Error(), "overlaps an existing booking") {
		t.Errorf("overlapping booking error = %v, want an overlap rejection", err)
	}
	if err := book(&roomAID, day+"12:00", day+"14:00", "requested"); err != nil {
		t.Errorf("adjacent booking starting at the first booking end: %v, want nil", err)
	}
	if err := book(&roomBID, day+"11:00", day+"13:00", "requested"); err != nil {
		t.Errorf("overlapping booking in a different room: %v, want nil", err)
	}
	if err := book(nil, day+"11:00", day+"13:00", "requested"); err == nil {
		t.Error("facility-wide overlapping booking: got nil error, want an overlap rejection")
	} else if !strings.Contains(err.Error(), "overlaps an existing booking") {
		t.Errorf("facility-wide booking error = %v, want an overlap rejection", err)
	}
	if err := book(&roomAID, day+"11:00", day+"13:00", "cancelled"); err != nil {
		t.Errorf("cancelled overlapping booking: %v, want nil (cancelled bookings never block)", err)
	}
}

// TestPhase4LibraryFineInvoiceStaysNull proves a fine carries
// no finance invoice until Phase 5 finance exists, and that no
// finance table was created by the Phase 4 migrations.
func TestPhase4LibraryFineInvoiceStaysNull(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenant := seedPhase4Tenant(t, ctx, db, "fine-"+suffix)
	year := seedPhase4Year(t, ctx, db, tenant)
	student := seedPhase4Student(t, ctx, db, tenant, year, "fine-"+suffix)
	var fineID string
	if err := db.Pool().QueryRow(ctx,
		`INSERT INTO library_fines (tenant_id, student_id, amount, currency, reason)
		 VALUES ($1::uuid, $2::uuid, 150.00, 'INR', 'overdue')
		 RETURNING id::text`, tenant, student).Scan(&fineID); err != nil {
		t.Fatalf("insert fine: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM library_fines WHERE tenant_id = $1::uuid`, tenant)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM students WHERE id = $1::uuid`, student)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM academic_years WHERE id = $1::uuid`, year)
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM tenants WHERE id = $1::uuid`, tenant)
	})
	var invoiceID *string
	if err := db.Pool().QueryRow(ctx,
		`SELECT finance_invoice_id FROM library_fines WHERE id = $1::uuid`,
		fineID).Scan(&invoiceID); err != nil {
		t.Fatalf("read fine: %v", err)
	}
	if invoiceID != nil {
		t.Errorf("finance_invoice_id = %q, want NULL until Phase 5 finance", *invoiceID)
	}
	for _, table := range []string{"finance_invoices", "finance_fee_categories", "finance_payments"} {
		var exists bool
		err := db.Pool().QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM information_schema.tables
			 WHERE table_schema = 'public' AND table_name = $1)`, table).Scan(&exists)
		if err != nil {
			t.Fatalf("check finance table %s: %v", table, err)
		}
		if exists {
			t.Errorf("Phase 4 created finance table %s; finance is Phase 5", table)
		}
	}
}

// TestPhase4TenantTxWithSettingScopesReads proves a tenant
// transaction that sets the RLS context sees its own hostel
// rows through the TenantTxWithSetting helper, the wiring
// domain code must use before RLS can bite.
func TestPhase4TenantTxWithSettingScopesReads(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	tenant := "eeeeeeee-eeee-eeee-eeee-eeeeeeeeeeee"
	if _, err := db.Pool().Exec(ctx,
		`INSERT INTO hostel_buildings (tenant_id, name, building_type)
		 VALUES ($1::uuid, $2, 'mixed')`, tenant, "Setting Hall "+suffix); err != nil {
		t.Fatalf("seed building: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.Pool().Exec(context.Background(),
			`DELETE FROM hostel_buildings WHERE tenant_id = $1::uuid`, tenant)
	})
	var seen string
	err := db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`SELECT name FROM hostel_buildings WHERE tenant_id = $1::uuid`, tenant).Scan(&seen)
	})
	if err != nil {
		t.Fatalf("TenantTxWithSetting read: %v", err)
	}
	if seen != "Setting Hall "+suffix {
		t.Errorf("building read inside tenant tx = %q, want %q", seen, "Setting Hall "+suffix)
	}
}
