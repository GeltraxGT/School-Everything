// End-to-end tests for the library domain (Phase 4, U7) against
// a real PostgreSQL database and the full HTTP surface, with the
// identity module registered alongside the three campus modules.
// Skipped, never faked, when TEST_DATABASE_URL is not set. The
// shared campus test environment lives here and is reused by the
// transport and facilities test files in this package.
package tests_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/facilities"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/library"
	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/transport"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/httpserver"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
)

// campusAllPerms is the explicit grant for the campus test
// administrator: every library, transport, and facilities
// permission the end-to-end flows need, so the flows test the
// domains, not the identity role presets (which do not yet carry
// these permissions).
func campusAllPerms() []string {
	return []string{
		"library.catalogue.read", "library.catalogue.manage",
		"library.circulation.read", "library.circulation.manage",
		"library.fine.read",
		"transport.route.read", "transport.route.manage",
		"transport.vehicle.read", "transport.vehicle.manage",
		"transport.driver.manage",
		"transport.assignment.read", "transport.assignment.manage",
		"transport.trip.manage",
		"facilities.read", "facilities.booking.read", "facilities.booking.manage",
		"facilities.inventory.manage",
		"facilities.maintenance.read", "facilities.maintenance.manage",
		"audit.read",
	}
}

// campusReadPerms is the read-only grant: no manage permission.
func campusReadPerms() []string {
	return []string{
		"library.catalogue.read", "library.circulation.read", "library.fine.read",
		"transport.route.read", "transport.vehicle.read", "transport.assignment.read",
		"facilities.read", "facilities.booking.read", "facilities.maintenance.read",
		"audit.read",
	}
}

// campusEnv is one test server plus the seeded users, tenants,
// campus, academic year, and student the campus flows need.
type campusEnv struct {
	db       *database.DB
	handler  http.Handler
	ident    *identity.Service
	lib      *library.Service
	trans    *transport.Service
	fac      *facilities.Service
	tenantA  string
	tenantB  string
	campusA  string
	yearA    string
	studentA string
	adminA   *client
	readerA  *client
	adminB   *client
	users    map[string]string
}

func newCampusEnv(t *testing.T) *campusEnv {
	t.Helper()
	db := testDB(t)
	ident := identity.NewService(db)
	libSvc := library.NewService(db, ident)
	transSvc := transport.NewService(db, ident)
	facSvc := facilities.NewService(db, ident)
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(ident))
	reg.Register(library.ModuleWithService(libSvc))
	reg.Register(transport.ModuleWithService(transSvc))
	reg.Register(facilities.ModuleWithService(facSvc))
	env := &campusEnv{db: db, handler: httpserver.New(slog.New(slog.NewTextHandler(io.Discard, nil)), reg, db.Health),
		ident: ident, lib: libSvc, trans: transSvc, fac: facSvc,
		tenantA: testUUID(), tenantB: testUUID(), users: map[string]string{}}
	ensureTenant(t, db, env.tenantA, "school")
	ensureTenant(t, db, env.tenantB, "school")
	if _, err := db.Pool().Exec(context.Background(),
		`TRUNCATE library_catalogue_items, library_copies, library_loans,
			library_reservations, library_fines,
			transport_routes, transport_stops, transport_vehicles,
			transport_vehicle_documents, transport_drivers, transport_attendants,
			transport_assignments,
			facilities, facility_rooms, facility_bookings, facility_assets,
			facility_maintenance_requests, facility_stock_checks, facility_audit_entries
			RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate campus tables: %v", err)
	}
	seed := func(email, tenant string, role string, perms []string) *client {
		ctx := context.Background()
		u, err := ident.CreateUser(ctx, email, "test-only-password", "Test User")
		if err != nil {
			t.Fatalf("seed user %s: %v", email, err)
		}
		env.users[email] = u.ID
		roles := []identity.RoleAssignment{{Role: role, ScopeType: "tenant", ScopeID: tenant, Permissions: perms}}
		if _, err := ident.CreateMembership(ctx, u.ID, tenant, roles, u.ID); err != nil {
			t.Fatalf("seed membership %s: %v", email, err)
		}
		return env.login(t, email)
	}
	env.adminA = seed("campus-admin-a@example.test", env.tenantA, "librarian", campusAllPerms())
	env.readerA = seed("campus-reader-a@example.test", env.tenantA, "teacher", campusReadPerms())
	env.adminB = seed("campus-admin-b@example.test", env.tenantB, "librarian", campusAllPerms())
	seed("campus-driver-a@example.test", env.tenantA, "teacher", nil)
	env.campusA = campusSeedCampus(t, db, env.tenantA, "CAMP-A")
	env.yearA = campusSeedYear(t, db, env.tenantA)
	env.studentA = campusSeedStudent(t, db, env.tenantA, env.yearA, "CAMP-A-1")
	return env
}

func campusSeedCampus(t *testing.T, db *database.DB, tenant, suffix string) string {
	t.Helper()
	var id string
	err := db.Pool().QueryRow(context.Background(),
		`INSERT INTO campuses (tenant_id, name, code)
		 VALUES ($1::uuid, $2, $3) RETURNING id::text`,
		tenant, "Campus "+suffix, suffix).Scan(&id)
	if err != nil {
		t.Fatalf("seed campus: %v", err)
	}
	return id
}

func campusSeedYear(t *testing.T, db *database.DB, tenant string) string {
	t.Helper()
	var id string
	err := db.Pool().QueryRow(context.Background(),
		`INSERT INTO academic_years (tenant_id, name, starts_on, ends_on)
		 VALUES ($1::uuid, '2026-27', '2026-04-01', '2027-03-31')
		 RETURNING id::text`, tenant).Scan(&id)
	if err != nil {
		t.Fatalf("seed academic year: %v", err)
	}
	return id
}

func campusSeedStudent(t *testing.T, db *database.DB, tenant, yearID, suffix string) string {
	t.Helper()
	var id string
	err := db.Pool().QueryRow(context.Background(),
		`INSERT INTO students (tenant_id, admission_number, first_name, last_name,
			date_of_birth, structure_id, academic_year_id)
		 VALUES ($1::uuid, $2, 'Campus', 'Student', '2015-01-01',
		 '88888888-8888-8888-8888-888888888888', $3::uuid)
		 RETURNING id::text`,
		tenant, suffix, yearID).Scan(&id)
	if err != nil {
		t.Fatalf("seed student: %v", err)
	}
	return id
}

func (env *campusEnv) do(t *testing.T, method, path string, body any, c *client, csrf bool) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		rdr = bytes.NewReader(raw)
	}
	req := httptest.NewRequest(method, path, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c != nil {
		if c.session != nil {
			req.AddCookie(c.session)
		}
		if csrf {
			req.Header.Set(identity.CSRFHeader, c.csrf)
		}
	}
	res := httptest.NewRecorder()
	env.handler.ServeHTTP(res, req)
	return res
}

func (env *campusEnv) login(t *testing.T, email string) *client {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/identity/auth/login",
		map[string]any{"identifier": email, "password": "test-only-password", "device_label": "test-device"}, nil, false)
	if res.Code != http.StatusOK {
		t.Fatalf("login %s: status %d, body %s", email, res.Code, res.Body.String())
	}
	var lr identity.LoginResponse
	if err := json.Unmarshal(res.Body.Bytes(), &lr); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	c := &client{csrf: lr.CSRFToken}
	for _, ck := range res.Result().Cookies() {
		if ck.Name == identity.CookieName {
			c.session = ck
		}
	}
	if c.session == nil || c.session.Value == "" {
		t.Fatal("login set no session cookie")
	}
	return c
}

// authContext loads the AuthContext for a logged-in client, for
// service-level calls such as RecordFine and MarkOverdue.
func (env *campusEnv) authContext(t *testing.T, c *client) *identity.AuthContext {
	t.Helper()
	auth, err := env.ident.LoadSession(context.Background(), c.session.Value)
	if err != nil {
		t.Fatalf("load session: %v", err)
	}
	return auth
}

func (env *campusEnv) outboxCount(t *testing.T, tenant, eventType string) int {
	t.Helper()
	var n int
	if err := env.db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = $2`,
		tenant, eventType).Scan(&n); err != nil {
		t.Fatalf("count %s events: %v", eventType, err)
	}
	return n
}

// ---- library helpers ----

func (env *campusEnv) mustItem(t *testing.T, c *client, title, category string) library.CatalogueItem {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/library/catalogue",
		map[string]any{"title": title, "author": "Test Author", "category": category}, c, true)
	mustStatus(t, res, http.StatusCreated, "create catalogue item")
	return decodeInto[library.CatalogueItem](t, res, "catalogue item")
}

func (env *campusEnv) mustCopy(t *testing.T, c *client, itemID, barcode string) library.Copy {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/library/copies",
		map[string]any{"catalogue_item_id": itemID, "barcode": barcode}, c, true)
	mustStatus(t, res, http.StatusCreated, "create copy")
	return decodeInto[library.Copy](t, res, "copy")
}

func (env *campusEnv) mustLoan(t *testing.T, c *client, copyID, studentID string, due time.Time) library.Loan {
	t.Helper()
	res := env.do(t, http.MethodPost, "/api/v1/library/loans",
		map[string]any{"copy_id": copyID, "student_id": studentID, "due_at": due.Format(time.RFC3339)}, c, true)
	mustStatus(t, res, http.StatusCreated, "issue loan")
	return decodeInto[library.Loan](t, res, "loan")
}

func TestLibraryCatalogueAndCopies(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA

	item := env.mustItem(t, admin, "Pattern-First Go", "textbook")
	if item.TotalCopies != 0 || item.AvailableCopies != 0 || item.Status != "active" {
		t.Fatalf("item = %+v, want zero copies and active status", item)
	}
	cp := env.mustCopy(t, admin, item.ID, "BC-0001")
	if cp.Status != "available" || cp.Condition != "good" {
		t.Fatalf("copy = %+v, want available and good", cp)
	}
	got := decodeInto[library.CatalogueItem](t,
		env.do(t, http.MethodGet, "/api/v1/library/catalogue/"+item.ID, nil, admin, false), "catalogue item")
	if got.TotalCopies != 1 || got.AvailableCopies != 1 {
		t.Fatalf("item after copy = %+v, want total 1 available 1", got)
	}

	// Duplicate barcode is 409.
	res := env.do(t, http.MethodPost, "/api/v1/library/copies",
		map[string]any{"catalogue_item_id": item.ID, "barcode": "BC-0001"}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "library.copy_exists" {
		t.Fatalf("duplicate barcode = %d %s, want 409 library.copy_exists", res.Code, res.Body.String())
	}

	// Search finds by title; a miss finds nothing.
	list := decodeInto[library.CatalogueItemListResponse](t,
		env.do(t, http.MethodGet, "/api/v1/library/catalogue?q=Pattern-First", nil, admin, false), "catalogue list")
	if len(list.Data) != 1 || list.Data[0].ID != item.ID {
		t.Fatalf("search Pattern-First = %d items, want 1", len(list.Data))
	}
	list = decodeInto[library.CatalogueItemListResponse](t,
		env.do(t, http.MethodGet, "/api/v1/library/catalogue?q=NoSuchTitle", nil, admin, false), "catalogue list")
	if len(list.Data) != 0 {
		t.Fatalf("search NoSuchTitle = %d items, want 0", len(list.Data))
	}

	// Update archives the item.
	updated := decodeInto[library.CatalogueItem](t,
		env.do(t, http.MethodPatch, "/api/v1/library/catalogue/"+item.ID,
			map[string]any{"status": "archived"}, admin, true), "catalogue item")
	if updated.Status != "archived" {
		t.Fatalf("updated status = %s, want archived", updated.Status)
	}

	// Cross-tenant read is 404; unauthenticated is 401; a reader
	// without manage permission is 403 on create.
	res = env.do(t, http.MethodGet, "/api/v1/library/catalogue/"+item.ID, nil, env.adminB, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant get = %d, want 404: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/library/catalogue", nil, nil, false)
	if res.Code != http.StatusUnauthorized {
		t.Fatalf("unauthenticated list = %d, want 401", res.Code)
	}
	res = env.do(t, http.MethodPost, "/api/v1/library/catalogue",
		map[string]any{"title": "Nope", "author": "Nope", "category": "fiction"}, env.readerA, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("reader create = %d, want 403", res.Code)
	}

	// Bad category is 400.
	res = env.do(t, http.MethodPost, "/api/v1/library/catalogue",
		map[string]any{"title": "Bad", "author": "Bad", "category": "comic"}, admin, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("bad category = %d, want 400", res.Code)
	}
}

func TestLibraryIssueReturnFlow(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA
	item := env.mustItem(t, admin, "Go In Practice", "reference")
	cp := env.mustCopy(t, admin, item.ID, "BC-1001")
	due := time.Now().UTC().Add(14 * 24 * time.Hour)

	loan := env.mustLoan(t, admin, cp.ID, env.studentA, due)
	if loan.Status != "active" || loan.RenewedCount != 0 {
		t.Fatalf("loan = %+v, want active with 0 renewals", loan)
	}
	if env.outboxCount(t, env.tenantA, "library.item.issued") != 1 {
		t.Fatalf("issued events = %d, want 1", env.outboxCount(t, env.tenantA, "library.item.issued"))
	}
	gotCopy := decodeInto[library.Copy](t,
		env.do(t, http.MethodGet, "/api/v1/library/copies/"+cp.ID, nil, admin, false), "copy")
	if gotCopy.Status != "on_loan" {
		t.Fatalf("copy after issue = %s, want on_loan", gotCopy.Status)
	}
	gotItem := decodeInto[library.CatalogueItem](t,
		env.do(t, http.MethodGet, "/api/v1/library/catalogue/"+item.ID, nil, admin, false), "catalogue item")
	if gotItem.AvailableCopies != 0 {
		t.Fatalf("available after issue = %d, want 0", gotItem.AvailableCopies)
	}

	// A second issue of the same copy is the contract's 409.
	res := env.do(t, http.MethodPost, "/api/v1/library/loans",
		map[string]any{"copy_id": cp.ID, "student_id": env.studentA, "due_at": due.Format(time.RFC3339)}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "library.copy_unavailable" {
		t.Fatalf("second issue = %d %s, want 409 library.copy_unavailable", res.Code, res.Body.String())
	}

	// Renew extends the due date and counts the renewal.
	renewed := decodeInto[library.Loan](t,
		env.do(t, http.MethodPost, "/api/v1/library/loans/"+loan.ID+"/renew",
			map[string]any{"due_at": due.Add(7 * 24 * time.Hour).Format(time.RFC3339)}, admin, true), "loan")
	if renewed.Status != "renewed" || renewed.RenewedCount != 1 {
		t.Fatalf("renewed = %+v, want renewed with count 1", renewed)
	}

	// Return frees the copy and emits the event.
	returned := decodeInto[library.Loan](t,
		env.do(t, http.MethodPost, "/api/v1/library/loans/"+loan.ID+"/return", nil, admin, true), "loan")
	if returned.Status != "returned" || returned.ReturnedAt == nil {
		t.Fatalf("returned = %+v, want returned with a return time", returned)
	}
	if env.outboxCount(t, env.tenantA, "library.item.returned") != 1 {
		t.Fatalf("returned events = %d, want 1", env.outboxCount(t, env.tenantA, "library.item.returned"))
	}
	gotCopy = decodeInto[library.Copy](t,
		env.do(t, http.MethodGet, "/api/v1/library/copies/"+cp.ID, nil, admin, false), "copy")
	if gotCopy.Status != "available" {
		t.Fatalf("copy after return = %s, want available", gotCopy.Status)
	}

	// A returned loan can be issued again, and a second return is 409.
	env.mustLoan(t, admin, cp.ID, env.studentA, due)
	res = env.do(t, http.MethodPost, "/api/v1/library/loans/"+loan.ID+"/return", nil, admin, true)
	if res.Code != http.StatusConflict {
		t.Fatalf("second return = %d, want 409", res.Code)
	}

	// A reader may read loans but not issue them.
	res = env.do(t, http.MethodPost, "/api/v1/library/loans",
		map[string]any{"copy_id": cp.ID, "student_id": env.studentA, "due_at": due.Format(time.RFC3339)}, env.readerA, true)
	if res.Code != http.StatusForbidden {
		t.Fatalf("reader issue = %d, want 403", res.Code)
	}
}

func TestLibraryOverdueAndFines(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA
	item := env.mustItem(t, admin, "Overdue Book", "fiction")
	cp := env.mustCopy(t, admin, item.ID, "BC-2001")
	loan := env.mustLoan(t, admin, cp.ID, env.studentA, time.Now().UTC().Add(7*24*time.Hour))
	// Age the loan in place: issued five days ago, due two days
	// ago. The API cannot create an already-overdue loan (the
	// database requires due_at >= issued_at at issue time), so
	// the test moves a live loan into the past instead.
	if _, err := env.db.Pool().Exec(context.Background(),
		`UPDATE library_loans SET issued_at = now() - interval '5 days',
			due_at = now() - interval '2 days' WHERE id = $1`, loan.ID); err != nil {
		t.Fatalf("age loan: %v", err)
	}

	// The overdue list shows it as of today.
	overdue := decodeInto[library.LoanListResponse](t,
		env.do(t, http.MethodGet, "/api/v1/library/overdue", nil, admin, false), "overdue list")
	if len(overdue.Data) != 1 || overdue.Data[0].ID != loan.ID {
		t.Fatalf("overdue = %d items, want the 1 past-due loan", len(overdue.Data))
	}
	// As of a date before the due date, nothing is overdue.
	overdue = decodeInto[library.LoanListResponse](t,
		env.do(t, http.MethodGet, "/api/v1/library/overdue?as_of=2020-01-01", nil, admin, false), "overdue list")
	if len(overdue.Data) != 0 {
		t.Fatalf("overdue as of 2020 = %d items, want 0", len(overdue.Data))
	}

	// MarkOverdue flips the loan and emits the event.
	marked, err := env.lib.MarkOverdue(context.Background(), env.authContext(t, admin), time.Now().UTC(), "")
	if err != nil {
		t.Fatalf("MarkOverdue: %v", err)
	}
	if marked != 1 {
		t.Fatalf("marked = %d, want 1", marked)
	}
	if env.outboxCount(t, env.tenantA, "library.item.overdue") != 1 {
		t.Fatalf("overdue events = %d, want 1", env.outboxCount(t, env.tenantA, "library.item.overdue"))
	}
	got := decodeInto[library.Loan](t,
		env.do(t, http.MethodGet, "/api/v1/library/loans/"+loan.ID, nil, admin, false), "loan")
	if got.Status != "overdue" {
		t.Fatalf("loan status after marking = %s, want overdue", got.Status)
	}

	// A fine records with a null finance invoice id.
	loanID := loan.ID
	fine, err := env.lib.RecordFine(context.Background(), env.authContext(t, admin),
		library.FineCreateRequest{StudentID: env.studentA, LoanID: &loanID, Amount: 50, Currency: "INR", Reason: "overdue"}, "")
	if err != nil {
		t.Fatalf("RecordFine: %v", err)
	}
	if fine.FinanceInvoiceID != nil {
		t.Fatalf("fine invoice id = %v, want nil (Phase 5 stub)", fine.FinanceInvoiceID)
	}
	if fine.Status != "unpaid" || fine.FinanceCategory != "library_fines" {
		t.Fatalf("fine = %+v, want unpaid library_fines", fine)
	}
	if env.outboxCount(t, env.tenantA, "library.fine.recorded") != 1 {
		t.Fatalf("fine events = %d, want 1", env.outboxCount(t, env.tenantA, "library.fine.recorded"))
	}
	fines := decodeInto[library.FineListResponse](t,
		env.do(t, http.MethodGet, "/api/v1/library/fines", nil, admin, false), "fine list")
	if len(fines.Data) != 1 || fines.Data[0].ID != fine.ID {
		t.Fatalf("fines = %d items, want the 1 recorded fine", len(fines.Data))
	}
}

func TestLibraryReservations(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA
	item := env.mustItem(t, admin, "Reserved Book", "journal")
	otherStudent := campusSeedStudent(t, env.db, env.tenantA, env.yearA, "CAMP-A-2")

	mustReservation := func(studentID string) library.Reservation {
		t.Helper()
		res := env.do(t, http.MethodPost, "/api/v1/library/reservations",
			map[string]any{"catalogue_item_id": item.ID, "student_id": studentID}, admin, true)
		mustStatus(t, res, http.StatusCreated, "create reservation")
		return decodeInto[library.Reservation](t, res, "reservation")
	}
	first := mustReservation(env.studentA)
	if first.QueuePosition != 1 || first.Status != "active" {
		t.Fatalf("first reservation = %+v, want queue 1 active", first)
	}
	second := mustReservation(otherStudent)
	if second.QueuePosition != 2 {
		t.Fatalf("second reservation queue = %d, want 2", second.QueuePosition)
	}
	if env.outboxCount(t, env.tenantA, "library.reservation.created") != 2 {
		t.Fatalf("reservation events = %d, want 2", env.outboxCount(t, env.tenantA, "library.reservation.created"))
	}

	// A duplicate active reservation for the same student and item is 409.
	res := env.do(t, http.MethodPost, "/api/v1/library/reservations",
		map[string]any{"catalogue_item_id": item.ID, "student_id": env.studentA}, admin, true)
	if res.Code != http.StatusConflict || decodeError(t, res) != "library.reservation_exists" {
		t.Fatalf("duplicate reservation = %d %s, want 409 library.reservation_exists", res.Code, res.Body.String())
	}

	// Cancel frees the student to reserve again.
	cancelled := decodeInto[library.Reservation](t,
		env.do(t, http.MethodPost, "/api/v1/library/reservations/"+first.ID+"/cancel", nil, admin, true), "reservation")
	if cancelled.Status != "cancelled" {
		t.Fatalf("cancelled status = %s, want cancelled", cancelled.Status)
	}
	again := mustReservation(env.studentA)
	if again.QueuePosition != 3 {
		t.Fatalf("re-reservation queue = %d, want 3 (one active ahead at 2)", again.QueuePosition)
	}

	// Fulfil issues the copy to the student and closes the reservation.
	cp := env.mustCopy(t, admin, item.ID, "BC-3001")
	fulfilled := decodeInto[library.Reservation](t,
		env.do(t, http.MethodPost, "/api/v1/library/reservations/"+second.ID+"/fulfil",
			map[string]any{"copy_id": cp.ID}, admin, true), "reservation")
	if fulfilled.Status != "fulfilled" {
		t.Fatalf("fulfilled status = %s, want fulfilled", fulfilled.Status)
	}
	if env.outboxCount(t, env.tenantA, "library.item.issued") != 1 {
		t.Fatalf("issued events after fulfil = %d, want 1", env.outboxCount(t, env.tenantA, "library.item.issued"))
	}

	// Fulfilling with a copy of another item is 400.
	otherItem := env.mustItem(t, admin, "Other Book", "magazine")
	otherCopy := env.mustCopy(t, admin, otherItem.ID, "BC-3002")
	res = env.do(t, http.MethodPost, "/api/v1/library/reservations/"+again.ID+"/fulfil",
		map[string]any{"copy_id": otherCopy.ID}, admin, true)
	if res.Code != http.StatusBadRequest {
		t.Fatalf("fulfil with wrong-item copy = %d, want 400", res.Code)
	}
}

func TestLibraryTenantIsolation(t *testing.T) {
	env := newCampusEnv(t)
	admin := env.adminA
	item := env.mustItem(t, admin, "Tenant Book", "digital")
	cp := env.mustCopy(t, admin, item.ID, "BC-4001")
	loan := env.mustLoan(t, admin, cp.ID, env.studentA, time.Now().UTC().Add(7*24*time.Hour))

	// Tenant B sees nothing of tenant A: 404 on singles, empty lists.
	for _, path := range []string{
		"/api/v1/library/catalogue/" + item.ID,
		"/api/v1/library/copies/" + cp.ID,
		"/api/v1/library/loans/" + loan.ID,
	} {
		res := env.do(t, http.MethodGet, path, nil, env.adminB, false)
		if res.Code != http.StatusNotFound {
			t.Fatalf("cross-tenant GET %s = %d, want 404", path, res.Code)
		}
	}
	for _, path := range []string{"/api/v1/library/catalogue", "/api/v1/library/loans", "/api/v1/library/fines"} {
		res := env.do(t, http.MethodGet, path, nil, env.adminB, false)
		if res.Code != http.StatusOK {
			t.Fatalf("cross-tenant list %s = %d, want 200", path, res.Code)
		}
		var body struct {
			Pagination struct {
				TotalItems int `json:"total_items"`
			} `json:"pagination"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode list %s: %v", path, err)
		}
		if body.Pagination.TotalItems != 0 {
			t.Fatalf("cross-tenant list %s total = %d, want 0", path, body.Pagination.TotalItems)
		}
	}
	// A cross-tenant issue is 404, not a leak or a 500.
	res := env.do(t, http.MethodPost, "/api/v1/library/loans",
		map[string]any{"copy_id": cp.ID, "student_id": env.studentA, "due_at": time.Now().UTC().Add(7 * 24 * time.Hour).Format(time.RFC3339)}, env.adminB, true)
	if res.Code != http.StatusNotFound {
		t.Fatalf("cross-tenant issue = %d, want 404: %s", res.Code, res.Body.String())
	}
}
