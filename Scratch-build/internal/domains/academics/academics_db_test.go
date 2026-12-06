// Real-database tests for the academics slice. Skipped, never
// faked, when TEST_DATABASE_URL is not set. Every test runs against
// a truncated schema, so tests are independent of each other.
// Service tests use fabricated AuthContexts (the service takes the
// resolved session as input); HTTP tests log in through the real
// identity module, so the session, CSRF, and permission paths are
// exercised end to end.
package academics

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/registry"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
)

func testDB(t *testing.T) *database.DB {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("BLOCKED: TEST_DATABASE_URL is not set; no test PostgreSQL is provisioned (see docs/database/POSTGRES_SETUP.md)")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// Schema isolation (U9 flake fix): this package runs its test
	// database in its own schema, following the assessment
	// package's precedent. Other packages TRUNCATE the shared
	// identity tables at every test setup, so sharing the public
	// schema makes parallel `go test ./...` delete this package's
	// seeded users and outbox rows mid-test. A dedicated schema
	// removes the shared tables entirely: migrations, seeds,
	// truncates, and outbox rows all live in academics_test, and nothing
	// here touches public. The service itself is unchanged:
	// unqualified table names resolve through the pool's
	// search_path.
	raw, err := pgxpool.New(ctx, dsn)
	if err != nil {
		{
			t.Fatalf("connect to test PostgreSQL: %v", err)
		}
	}
	if _, err := raw.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS academics_test"); err != nil {
		{
			raw.Close()
			t.Fatalf("create academics_test schema: %v", err)
		}
	}
	raw.Close()
	sep := "?"
	if strings.Contains(dsn, "?") {
		{
			sep = "&"
		}
	}
	scopedDSN := dsn + sep + "search_path=academics_test"
	db, err := database.NewFromDSN(ctx, scopedDSN)
	if err != nil {
		t.Fatalf("connect to test PostgreSQL: %v", err)
	}
	t.Cleanup(db.Close)
	mig, err := database.NewMigrator(db, os.DirFS("../../.."), "migrations")
	if err != nil {
		t.Fatalf("NewMigrator: %v", err)
	}
	if _, err := mig.Migrate(ctx); err != nil {
		t.Fatalf("Migrate: %v", err)
	}
	if _, err := db.Pool().Exec(ctx,
		`TRUNCATE roster_memberships, faculty_assignments, subjects, academic_structures,
		 refresh_tokens, sessions, invitations, user_tenant_memberships, users, outbox_events
		 RESTART IDENTITY CASCADE`); err != nil {
		t.Fatalf("truncate academics tables: %v", err)
	}
	return db
}

func allPerms() []string {
	return []string{permStructureManage, permStructureRead, permStudentRead}
}

// authFor builds a resolved session for one tenant. perms are
// explicit, so permission checks do not depend on identity role
// presets. role is the preset name, used only when perms is empty.
func authFor(tenant, userID, role string, perms []string) *identity.AuthContext {
	m := identity.Membership{
		ID: uuidString(), UserID: userID, TenantID: tenant, Status: "active",
		Roles: []identity.RoleAssignment{{
			Role: role, ScopeType: "tenant", ScopeID: tenant, Permissions: perms,
		}},
	}
	return &identity.AuthContext{
		User:             identity.User{ID: userID, Status: "active"},
		Memberships:      []identity.Membership{m},
		ActiveMembership: &m,
	}
}

func adminAuth(tenant string) *identity.AuthContext {
	return authFor(tenant, uuidString(), "institution_administrator", allPerms())
}

func readerAuth(tenant string) *identity.AuthContext {
	return authFor(tenant, uuidString(), "teacher", []string{permStructureRead})
}

func rosterReaderAuth(tenant string) *identity.AuthContext {
	return authFor(tenant, uuidString(), "teacher", []string{permStudentRead})
}

func noPermAuth(tenant string) *identity.AuthContext {
	// Unknown role, not "teacher": the teacher preset now holds
	// the Phase 2 read permissions (PRODUCT_SCOPE section 4.3),
	// so a bare teacher no longer has no permissions. An unknown
	// role grants nothing (fail closed).
	return authFor(tenant, uuidString(), "made_up_role", nil)
}

func noTenantAuth() *identity.AuthContext {
	return &identity.AuthContext{User: identity.User{ID: uuidString(), Status: "active"}}
}

func strptr(s string) *string { return &s }
func intptr(n int) *int       { return &n }

func mustCreateStructure(t *testing.T, svc *Service, auth *identity.AuthContext, kind, name, code string, parentID *string) *AcademicStructure {
	t.Helper()
	st, err := svc.CreateStructure(context.Background(), auth,
		AcademicStructureCreateRequest{
			Kind: kind, Name: name, Code: code,
			AcademicYearID: uuidString(), ParentID: parentID,
		}, "test-correlation")
	if err != nil {
		t.Fatalf("create structure %s: %v", code, err)
	}
	return st
}

func errCode(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		return appErr.Code
	}
	return "non-app-error: " + err.Error()
}

func errStatus(t *testing.T, err error) int {
	t.Helper()
	var appErr *apperrors.AppError
	if errors.As(err, &appErr) {
		return appErr.Status
	}
	return 0
}

func outboxCount(t *testing.T, db *database.DB, tenant, eventType string) int {
	t.Helper()
	var n int
	if err := db.Pool().QueryRow(context.Background(),
		`SELECT count(*) FROM outbox_events WHERE tenant_id = $1 AND event_type = $2`,
		tenant, eventType).Scan(&n); err != nil {
		t.Fatalf("count outbox events: %v", err)
	}
	return n
}

func outboxPayloads(t *testing.T, db *database.DB, tenant, eventType string) []map[string]any {
	t.Helper()
	rows, err := db.Pool().Query(context.Background(),
		`SELECT payload FROM outbox_events WHERE tenant_id = $1 AND event_type = $2 ORDER BY occurred_at ASC`,
		tenant, eventType)
	if err != nil {
		t.Fatalf("read outbox events: %v", err)
	}
	defer rows.Close()
	var out []map[string]any
	for rows.Next() {
		var raw []byte
		if err := rows.Scan(&raw); err != nil {
			t.Fatalf("scan outbox payload: %v", err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("decode outbox payload: %v", err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read outbox events: %v", err)
	}
	return out
}

func TestStructuresCRUDAndIsolation(t *testing.T) {
	db := testDB(t)
	svc := NewService(db.Pool(), nil)
	ctx := context.Background()
	tenantA, tenantB := uuidString(), uuidString()
	adminA, adminB := adminAuth(tenantA), adminAuth(tenantB)

	// One model covers school and higher education kinds.
	grade := mustCreateStructure(t, svc, adminA, "grade", "Grade 8", "G8", nil)
	section := mustCreateStructure(t, svc, adminA, "section", "Section A", "G8-A", &grade.ID)
	programme := mustCreateStructure(t, svc, adminA, "programme", "BSc Computer Science", "BSC-CS", nil)
	if section.ParentID == nil || *section.ParentID != grade.ID {
		t.Fatalf("section parent_id = %v, want %s", section.ParentID, grade.ID)
	}
	if grade.Status != "active" || grade.TenantID != tenantA {
		t.Fatalf("grade status/tenant = %s/%s", grade.Status, grade.TenantID)
	}

	// Same code in another tenant is fine; same tenant is a 409.
	if _, err := svc.CreateStructure(ctx, adminB,
		AcademicStructureCreateRequest{Kind: "grade", Name: "Grade 8", Code: "G8", AcademicYearID: uuidString()}, "c"); err != nil {
		t.Fatalf("same code in another tenant: %v", err)
	}
	_, err := svc.CreateStructure(ctx, adminA,
		AcademicStructureCreateRequest{Kind: "grade", Name: "Grade 8 copy", Code: "G8", AcademicYearID: uuidString()}, "c")
	if errCode(t, err) != "academics.structure_code_in_use" || errStatus(t, err) != 409 {
		t.Fatalf("duplicate code: err %v, want 409 academics.structure_code_in_use", err)
	}

	// Invalid kind and bad year are 400.
	_, err = svc.CreateStructure(ctx, adminA,
		AcademicStructureCreateRequest{Kind: "house", Name: "X", Code: "X1", AcademicYearID: uuidString()}, "c")
	if errCode(t, err) != "academics.validation_failed" {
		t.Fatalf("invalid kind: err %v, want academics.validation_failed", err)
	}
	_, err = svc.CreateStructure(ctx, adminA,
		AcademicStructureCreateRequest{Kind: "grade", Name: "X", Code: "X2", AcademicYearID: "not-a-uuid"}, "c")
	if errCode(t, err) != "academics.validation_failed" {
		t.Fatalf("invalid year: err %v, want academics.validation_failed", err)
	}

	// Parent in another tenant does not exist here.
	otherGrade := mustCreateStructure(t, svc, adminB, "grade", "Grade 9", "G9", nil)
	_, err = svc.CreateStructure(ctx, adminA,
		AcademicStructureCreateRequest{Kind: "section", Name: "S", Code: "G9-A", AcademicYearID: uuidString(), ParentID: &otherGrade.ID}, "c")
	if errCode(t, err) != "academics.not_found" {
		t.Fatalf("cross-tenant parent: err %v, want academics.not_found", err)
	}

	// Get: own tenant reads, other tenant gets 404, never 403.
	got, err := svc.GetStructure(ctx, adminA, grade.ID)
	if err != nil || got.Code != "G8" {
		t.Fatalf("get own structure: %v %+v", err, got)
	}
	if _, err := svc.GetStructure(ctx, adminB, grade.ID); errCode(t, err) != "academics.not_found" {
		t.Fatalf("cross-tenant get: err %v, want academics.not_found", err)
	}

	// List filters and pagination.
	list, err := svc.ListStructures(ctx, adminA, "section", "", "", 1, 20)
	if err != nil || len(list.Data) != 1 || list.Data[0].ID != section.ID {
		t.Fatalf("list kind=section: err %v, data %+v", err, list.Data)
	}
	list, err = svc.ListStructures(ctx, adminA, "", "", grade.ID, 1, 20)
	if err != nil || len(list.Data) != 1 {
		t.Fatalf("list parent_id: err %v, data %+v", err, list.Data)
	}
	list, err = svc.ListStructures(ctx, adminA, "", "", "", 1, 2)
	if err != nil || list.Pagination.TotalItems != 3 || list.Pagination.TotalPages != 2 || len(list.Data) != 2 {
		t.Fatalf("list page 1: err %v, pagination %+v, len %d", err, list.Pagination, len(list.Data))
	}
	list, err = svc.ListStructures(ctx, adminA, "", "", "", 2, 2)
	if err != nil || len(list.Data) != 1 {
		t.Fatalf("list page 2: err %v, len %d", err, len(list.Data))
	}
	list, err = svc.ListStructures(ctx, adminB, "", "", "", 1, 20)
	if err != nil {
		t.Fatalf("list tenant B: %v", err)
	}
	for _, st := range list.Data {
		if st.TenantID == tenantA {
			t.Fatalf("tenant B list leaked tenant A structure %s", st.ID)
		}
	}

	// Update allowlist: name, code, status change; kind is not a
	// field of the update request at all, so it cannot move.
	updated, err := svc.UpdateStructure(ctx, adminA, programme.ID,
		AcademicStructureUpdateRequest{Name: strptr("BSc CS"), Status: strptr("inactive")}, "c2")
	if err != nil || updated.Name != "BSc CS" || updated.Status != "inactive" || updated.Kind != "programme" {
		t.Fatalf("update: err %v, updated %+v", err, updated)
	}
	// Code conflict on update is a 409.
	_, err = svc.UpdateStructure(ctx, adminA, programme.ID,
		AcademicStructureUpdateRequest{Code: strptr("G8")}, "c2")
	if errCode(t, err) != "academics.structure_code_in_use" {
		t.Fatalf("update code conflict: err %v, want academics.structure_code_in_use", err)
	}
	// No-op update returns the current record and emits no event.
	before := outboxCount(t, db, tenantA, "academics.structure.changed")
	noop, err := svc.UpdateStructure(ctx, adminA, programme.ID, AcademicStructureUpdateRequest{}, "c2")
	if err != nil || noop.Name != "BSc CS" {
		t.Fatalf("no-op update: err %v, record %+v", err, noop)
	}
	if outboxCount(t, db, tenantA, "academics.structure.changed") != before {
		t.Fatalf("no-op update emitted a structure.changed event")
	}
	// Cross-tenant update is 404.
	_, err = svc.UpdateStructure(ctx, adminB, grade.ID,
		AcademicStructureUpdateRequest{Name: strptr("Hijack")}, "c2")
	if errCode(t, err) != "academics.not_found" {
		t.Fatalf("cross-tenant update: err %v, want academics.not_found", err)
	}

	// Permissions: a reader reads but cannot write; a user with no
	// academics permission cannot read; no active tenant is 403.
	reader := readerAuth(tenantA)
	if _, err := svc.ListStructures(ctx, reader, "", "", "", 1, 20); err != nil {
		t.Fatalf("reader list: %v", err)
	}
	if _, err := svc.CreateStructure(ctx, reader,
		AcademicStructureCreateRequest{Kind: "grade", Name: "X", Code: "X9", AcademicYearID: uuidString()}, "c"); errCode(t, err) != "identity.forbidden" {
		t.Fatalf("reader create: err %v, want identity.forbidden", err)
	}
	if _, err := svc.ListStructures(ctx, noPermAuth(tenantA), "", "", "", 1, 20); errCode(t, err) != "identity.forbidden" {
		t.Fatalf("no-permission list: err %v, want identity.forbidden", err)
	}
	if _, err := svc.ListStructures(ctx, noTenantAuth(), "", "", "", 1, 20); errCode(t, err) != "identity.forbidden" {
		t.Fatalf("no-tenant list: err %v, want identity.forbidden", err)
	}
}

func TestSubjects(t *testing.T) {
	db := testDB(t)
	svc := NewService(db.Pool(), nil)
	ctx := context.Background()
	tenantA, tenantB := uuidString(), uuidString()
	adminA, adminB := adminAuth(tenantA), adminAuth(tenantB)

	grade := mustCreateStructure(t, svc, adminA, "grade", "Grade 8", "G8", nil)
	sub, err := svc.CreateSubject(ctx, adminA,
		SubjectCreateRequest{Name: "Mathematics", Code: "MATH-8", StructureID: &grade.ID})
	if err != nil {
		t.Fatalf("create subject: %v", err)
	}
	if sub.Status != "active" || sub.StructureID == nil || *sub.StructureID != grade.ID || sub.Credits != nil {
		t.Fatalf("subject shape: %+v", sub)
	}
	// Higher-education course with credits, tenant-wide.
	course, err := svc.CreateSubject(ctx, adminA,
		SubjectCreateRequest{Name: "Data Structures", Code: "CS-201", Credits: intptr(4)})
	if err != nil || course.Credits == nil || *course.Credits != 4 || course.StructureID != nil {
		t.Fatalf("create course: err %v, course %+v", err, course)
	}
	// Credits out of range, duplicate code, and a structure from
	// another tenant are rejected.
	_, err = svc.CreateSubject(ctx, adminA, SubjectCreateRequest{Name: "X", Code: "X-1", Credits: intptr(31)})
	if errCode(t, err) != "academics.validation_failed" {
		t.Fatalf("credits 31: err %v, want academics.validation_failed", err)
	}
	_, err = svc.CreateSubject(ctx, adminA, SubjectCreateRequest{Name: "Maths copy", Code: "MATH-8"})
	if errCode(t, err) != "academics.subject_code_in_use" || errStatus(t, err) != 409 {
		t.Fatalf("duplicate subject code: err %v, want 409 academics.subject_code_in_use", err)
	}
	otherGrade := mustCreateStructure(t, svc, adminB, "grade", "Grade 8", "G8", nil)
	_, err = svc.CreateSubject(ctx, adminA, SubjectCreateRequest{Name: "X", Code: "X-2", StructureID: &otherGrade.ID})
	if errCode(t, err) != "academics.not_found" {
		t.Fatalf("cross-tenant subject structure: err %v, want academics.not_found", err)
	}

	// Get and list, with tenant isolation.
	got, err := svc.GetSubject(ctx, adminA, sub.ID)
	if err != nil || got.Code != "MATH-8" {
		t.Fatalf("get subject: %v %+v", err, got)
	}
	if _, err := svc.GetSubject(ctx, adminB, sub.ID); errCode(t, err) != "academics.not_found" {
		t.Fatalf("cross-tenant get subject: err %v, want academics.not_found", err)
	}
	list, err := svc.ListSubjects(ctx, adminA, grade.ID, 1, 20)
	if err != nil || len(list.Data) != 1 || list.Data[0].ID != sub.ID {
		t.Fatalf("list subjects by structure: err %v, data %+v", err, list.Data)
	}
	list, err = svc.ListSubjects(ctx, adminA, "", 1, 20)
	if err != nil || len(list.Data) != 2 {
		t.Fatalf("list all subjects: err %v, len %d", err, len(list.Data))
	}
	list, err = svc.ListSubjects(ctx, adminB, "", 1, 20)
	if err != nil || len(list.Data) != 0 {
		t.Fatalf("tenant B subject list: err %v, len %d", err, len(list.Data))
	}
	// Reader reads, cannot create.
	if _, err := svc.ListSubjects(ctx, readerAuth(tenantA), "", 1, 20); err != nil {
		t.Fatalf("reader list subjects: %v", err)
	}
	if _, err := svc.CreateSubject(ctx, readerAuth(tenantA), SubjectCreateRequest{Name: "X", Code: "X-3"}); errCode(t, err) != "identity.forbidden" {
		t.Fatalf("reader create subject: err %v, want identity.forbidden", err)
	}
}

func TestAssignments(t *testing.T) {
	db := testDB(t)
	svc := NewService(db.Pool(), nil)
	ctx := context.Background()
	tenantA, tenantB := uuidString(), uuidString()
	adminA, adminB := adminAuth(tenantA), adminAuth(tenantB)
	idSvc := identity.NewService(db)

	// Staff accounts are real users; the FK enforces existence.
	staffA, err := idSvc.CreateUser(ctx, "staff-a@example.test", "test-only-password", "Staff A")
	if err != nil {
		t.Fatalf("seed staff user: %v", err)
	}
	grade := mustCreateStructure(t, svc, adminA, "grade", "Grade 8", "G8", nil)
	sub, err := svc.CreateSubject(ctx, adminA, SubjectCreateRequest{Name: "Mathematics", Code: "MATH-8", StructureID: &grade.ID})
	if err != nil {
		t.Fatalf("seed subject: %v", err)
	}
	year := uuidString()
	a, err := svc.CreateAssignment(ctx, adminA,
		FacultyAssignmentCreateRequest{StaffUserID: staffA.ID, StructureID: grade.ID, SubjectID: &sub.ID, Role: "teacher", AcademicYearID: year}, "c")
	if err != nil {
		t.Fatalf("create assignment: %v", err)
	}
	if a.Status != "active" || a.SubjectID == nil || *a.SubjectID != sub.ID {
		t.Fatalf("assignment shape: %+v", a)
	}
	// Whole-structure assignment (no subject) is a different row.
	whole, err := svc.CreateAssignment(ctx, adminA,
		FacultyAssignmentCreateRequest{StaffUserID: staffA.ID, StructureID: grade.ID, Role: "class_teacher", AcademicYearID: year}, "c")
	if err != nil || whole.SubjectID != nil {
		t.Fatalf("whole-structure assignment: err %v, assignment %+v", err, whole)
	}
	// Exact duplicate of an active assignment is a 409.
	_, err = svc.CreateAssignment(ctx, adminA,
		FacultyAssignmentCreateRequest{StaffUserID: staffA.ID, StructureID: grade.ID, SubjectID: &sub.ID, Role: "teacher", AcademicYearID: year}, "c")
	if errCode(t, err) != "academics.assignment_exists" || errStatus(t, err) != 409 {
		t.Fatalf("duplicate assignment: err %v, want 409 academics.assignment_exists", err)
	}
	// Unknown staff account fails the FK check as a 400.
	_, err = svc.CreateAssignment(ctx, adminA,
		FacultyAssignmentCreateRequest{StaffUserID: uuidString(), StructureID: grade.ID, Role: "teacher", AcademicYearID: year}, "c")
	if errCode(t, err) != "academics.validation_failed" {
		t.Fatalf("unknown staff: err %v, want academics.validation_failed", err)
	}
	// Bad role is a 400.
	_, err = svc.CreateAssignment(ctx, adminA,
		FacultyAssignmentCreateRequest{StaffUserID: staffA.ID, StructureID: grade.ID, Role: "head", AcademicYearID: year}, "c")
	if errCode(t, err) != "academics.validation_failed" {
		t.Fatalf("bad role: err %v, want academics.validation_failed", err)
	}
	// Structure or subject from another tenant is 404.
	otherGrade := mustCreateStructure(t, svc, adminB, "grade", "Grade 8", "G8", nil)
	_, err = svc.CreateAssignment(ctx, adminA,
		FacultyAssignmentCreateRequest{StaffUserID: staffA.ID, StructureID: otherGrade.ID, Role: "teacher", AcademicYearID: year}, "c")
	if errCode(t, err) != "academics.not_found" {
		t.Fatalf("cross-tenant assignment structure: err %v, want academics.not_found", err)
	}
	otherSub, err := svc.CreateSubject(ctx, adminB, SubjectCreateRequest{Name: "Other", Code: "OTH-1"})
	if err != nil {
		t.Fatalf("seed other subject: %v", err)
	}
	_, err = svc.CreateAssignment(ctx, adminA,
		FacultyAssignmentCreateRequest{StaffUserID: staffA.ID, StructureID: grade.ID, SubjectID: &otherSub.ID, Role: "teacher", AcademicYearID: year}, "c")
	if errCode(t, err) != "academics.not_found" {
		t.Fatalf("cross-tenant assignment subject: err %v, want academics.not_found", err)
	}

	// List filters and tenant isolation.
	list, err := svc.ListAssignments(ctx, adminA, grade.ID, "", 1, 20)
	if err != nil || len(list.Data) != 2 {
		t.Fatalf("list assignments by structure: err %v, len %d", err, len(list.Data))
	}
	list, err = svc.ListAssignments(ctx, adminA, "", staffA.ID, 1, 20)
	if err != nil || len(list.Data) != 2 {
		t.Fatalf("list assignments by staff: err %v, len %d", err, len(list.Data))
	}
	list, err = svc.ListAssignments(ctx, adminB, "", "", 1, 20)
	if err != nil || len(list.Data) != 0 {
		t.Fatalf("tenant B assignment list: err %v, len %d", err, len(list.Data))
	}
}

func TestRoster(t *testing.T) {
	db := testDB(t)
	svc := NewService(db.Pool(), nil)
	ctx := context.Background()
	tenantA, tenantB := uuidString(), uuidString()
	adminA, adminB := adminAuth(tenantA), adminAuth(tenantB)

	grade := mustCreateStructure(t, svc, adminA, "grade", "Grade 8", "G8", nil)
	s1, s2, s3 := uuidString(), uuidString(), uuidString()
	added, err := svc.AddRoster(ctx, adminA, grade.ID, RosterAddRequest{StudentIDs: []string{s1, s2}}, "c")
	if err != nil {
		t.Fatalf("add roster: %v", err)
	}
	if len(added.Data) != 2 || added.Data[0].AcademicYearID != grade.AcademicYearID || added.Data[0].Status != "active" {
		t.Fatalf("roster add response: %+v", added)
	}
	// Re-adding an active student is a no-op for that student and
	// adds only the new one; the response still lists both.
	added, err = svc.AddRoster(ctx, adminA, grade.ID, RosterAddRequest{StudentIDs: []string{s1, s3}}, "c")
	if err != nil || len(added.Data) != 2 {
		t.Fatalf("re-add roster: err %v, data %+v", err, added.Data)
	}
	list, err := svc.ListRoster(ctx, adminA, grade.ID, 1, 20)
	if err != nil || len(list.Data) != 3 || list.Pagination.TotalItems != 3 {
		t.Fatalf("list roster: err %v, list %+v", err, list)
	}
	// A removed membership reactivates on re-add.
	if _, err := db.Pool().Exec(ctx,
		`UPDATE roster_memberships SET status = 'removed' WHERE tenant_id = $1 AND student_id = $2`,
		tenantA, s3); err != nil {
		t.Fatalf("mark removed: %v", err)
	}
	list, err = svc.ListRoster(ctx, adminA, grade.ID, 1, 20)
	if err != nil || len(list.Data) != 2 {
		t.Fatalf("list after removal: err %v, len %d", err, len(list.Data))
	}
	if _, err := svc.AddRoster(ctx, adminA, grade.ID, RosterAddRequest{StudentIDs: []string{s3}}, "c"); err != nil {
		t.Fatalf("reactivate roster: %v", err)
	}
	list, err = svc.ListRoster(ctx, adminA, grade.ID, 1, 20)
	if err != nil || len(list.Data) != 3 {
		t.Fatalf("list after reactivate: err %v, len %d", err, len(list.Data))
	}
	// Empty and malformed requests are 400.
	if _, err := svc.AddRoster(ctx, adminA, grade.ID, RosterAddRequest{StudentIDs: []string{}}, "c"); errCode(t, err) != "academics.validation_failed" {
		t.Fatalf("empty roster add: err %v, want academics.validation_failed", err)
	}
	if _, err := svc.AddRoster(ctx, adminA, grade.ID, RosterAddRequest{StudentIDs: []string{"not-a-uuid"}}, "c"); errCode(t, err) != "academics.validation_failed" {
		t.Fatalf("bad student id: err %v, want academics.validation_failed", err)
	}
	// Cross-tenant structure is 404 for both read and write.
	otherGrade := mustCreateStructure(t, svc, adminB, "grade", "Grade 8", "G8", nil)
	if _, err := svc.ListRoster(ctx, adminA, otherGrade.ID, 1, 20); errCode(t, err) != "academics.not_found" {
		t.Fatalf("cross-tenant roster list: err %v, want academics.not_found", err)
	}
	if _, err := svc.AddRoster(ctx, adminA, otherGrade.ID, RosterAddRequest{StudentIDs: []string{s1}}, "c"); errCode(t, err) != "academics.not_found" {
		t.Fatalf("cross-tenant roster add: err %v, want academics.not_found", err)
	}
	// A teacher with students.record.read lists the roster but
	// cannot add to it; a user with neither permission gets 403.
	if _, err := svc.ListRoster(ctx, rosterReaderAuth(tenantA), grade.ID, 1, 20); err != nil {
		t.Fatalf("roster reader list: %v", err)
	}
	if _, err := svc.AddRoster(ctx, rosterReaderAuth(tenantA), grade.ID, RosterAddRequest{StudentIDs: []string{s1}}, "c"); errCode(t, err) != "identity.forbidden" {
		t.Fatalf("roster reader add: err %v, want identity.forbidden", err)
	}
	if _, err := svc.ListRoster(ctx, noPermAuth(tenantA), grade.ID, 1, 20); errCode(t, err) != "identity.forbidden" {
		t.Fatalf("no-permission roster list: err %v, want identity.forbidden", err)
	}
}

func TestAcademicsEventsInOutbox(t *testing.T) {
	db := testDB(t)
	svc := NewService(db.Pool(), nil)
	ctx := context.Background()
	tenant := uuidString()
	admin := adminAuth(tenant)
	idSvc := identity.NewService(db)
	staff, err := idSvc.CreateUser(ctx, "staff-ev@example.test", "test-only-password", "Staff EV")
	if err != nil {
		t.Fatalf("seed staff user: %v", err)
	}

	grade := mustCreateStructure(t, svc, admin, "grade", "Grade 8", "G8", nil)
	payloads := outboxPayloads(t, db, tenant, "academics.structure.changed")
	if len(payloads) != 1 || payloads[0]["structure_id"] != grade.ID || payloads[0]["kind"] != "grade" || payloads[0]["change"] != "created" {
		t.Fatalf("structure.created event payloads: %+v", payloads)
	}
	if _, err := svc.UpdateStructure(ctx, admin, grade.ID,
		AcademicStructureUpdateRequest{Name: strptr("Grade Eight")}, "corr-2"); err != nil {
		t.Fatalf("update for event: %v", err)
	}
	payloads = outboxPayloads(t, db, tenant, "academics.structure.changed")
	if len(payloads) != 2 || payloads[1]["change"] != "updated" {
		t.Fatalf("structure.updated event payloads: %+v", payloads)
	}

	year := uuidString()
	if _, err := svc.CreateAssignment(ctx, admin,
		FacultyAssignmentCreateRequest{StaffUserID: staff.ID, StructureID: grade.ID, Role: "teacher", AcademicYearID: year}, "corr-3"); err != nil {
		t.Fatalf("assignment for event: %v", err)
	}
	payloads = outboxPayloads(t, db, tenant, "academics.assignment.created")
	if len(payloads) != 1 || payloads[0]["staff_user_id"] != staff.ID || payloads[0]["structure_id"] != grade.ID || payloads[0]["academic_year_id"] != year {
		t.Fatalf("assignment.created event payloads: %+v", payloads)
	}
	if _, ok := payloads[0]["assignment_id"]; !ok {
		t.Fatalf("assignment.created event has no assignment_id: %+v", payloads[0])
	}

	s1 := uuidString()
	if _, err := svc.AddRoster(ctx, admin, grade.ID, RosterAddRequest{StudentIDs: []string{s1}}, "corr-4"); err != nil {
		t.Fatalf("roster for event: %v", err)
	}
	payloads = outboxPayloads(t, db, tenant, "academics.roster.changed")
	if len(payloads) != 1 || payloads[0]["structure_id"] != grade.ID || payloads[0]["change"] != "added" || payloads[0]["academic_year_id"] != grade.AcademicYearID {
		t.Fatalf("roster.changed event payloads: %+v", payloads)
	}
	ids, ok := payloads[0]["student_ids"].([]any)
	if !ok || len(ids) != 1 || ids[0] != s1 {
		t.Fatalf("roster.changed student_ids: %v", payloads[0]["student_ids"])
	}
	// Re-adding the same active student changes nothing, so no
	// second roster event is emitted.
	if _, err := svc.AddRoster(ctx, admin, grade.ID, RosterAddRequest{StudentIDs: []string{s1}}, "corr-5"); err != nil {
		t.Fatalf("roster no-op re-add: %v", err)
	}
	if n := outboxCount(t, db, tenant, "academics.roster.changed"); n != 1 {
		t.Fatalf("roster.changed events = %d, want 1 after no-op re-add", n)
	}
}

// --- HTTP surface ---

type httpTestEnv struct {
	handler http.Handler
	idSvc   *identity.Service
	db      *database.DB
	tenantA string
	tenantB string
}

type httpClient struct {
	session *http.Cookie
	csrf    string
}

func newHTTPTestEnv(t *testing.T) *httpTestEnv {
	t.Helper()
	db := testDB(t)
	idSvc := identity.NewService(db)
	acSvc := NewService(db.Pool(), idSvc)
	reg := &registry.Registry{}
	reg.Register(identity.ModuleWithService(idSvc))
	reg.Register(ModuleWithService(acSvc))
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	return &httpTestEnv{handler: mux, idSvc: idSvc, db: db, tenantA: uuidString(), tenantB: uuidString()}
}

func (env *httpTestEnv) do(t *testing.T, method, path string, body any, c *httpClient, csrf bool) *httptest.ResponseRecorder {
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

// ensureTenant inserts the tenant registry row the membership FK
// (migration 0003) requires. Test tenants are random UUIDs with no
// registry row; without this the FK rejects the membership seed.
// ON CONFLICT is a no-op guard for repeated seeding of one tenant.
func ensureTenant(t *testing.T, db *database.DB, tenant string) {
	t.Helper()
	if _, err := db.Pool().Exec(context.Background(),
		`INSERT INTO tenants (id, legal_name, type, status) VALUES ($1::uuid, 'Test Tenant', 'school', 'active') ON CONFLICT (id) DO NOTHING`, tenant); err != nil {
		t.Fatalf("seed tenant %s: %v", tenant, err)
	}
}

// loginAs seeds a fresh admin user in tenant, logs in over HTTP,
// and returns the session client. Seeding per login keeps the
// client valid even if another package's test truncated the
// identity tables between tests.
func (env *httpTestEnv) loginAs(t *testing.T, tenant string) *httpClient {
	t.Helper()
	ensureTenant(t, env.db, tenant)
	email := "admin-" + uuidString()[:8] + "@example.test"
	u, err := env.idSvc.CreateUser(context.Background(), email, "test-only-password", "Admin")
	if err != nil {
		t.Fatalf("seed admin user: %v", err)
	}
	perms := []string{permStructureManage, permStructureRead, permStudentRead}
	if _, err := env.idSvc.CreateMembership(context.Background(), u.ID, tenant,
		[]identity.RoleAssignment{{Role: "institution_administrator", ScopeType: "tenant", ScopeID: tenant, Permissions: perms}}, u.ID); err != nil {
		t.Fatalf("seed admin membership: %v", err)
	}
	res := env.do(t, http.MethodPost, "/api/v1/identity/auth/login",
		map[string]any{"identifier": email, "password": "test-only-password", "device_label": "test-device"}, nil, false)
	if res.Code != http.StatusOK {
		t.Fatalf("login %s: status %d, body %s", email, res.Code, res.Body.String())
	}
	var lr identity.LoginResponse
	if err := json.Unmarshal(res.Body.Bytes(), &lr); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	c := &httpClient{csrf: lr.CSRFToken}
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

func decodeErrCode(t *testing.T, res *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		return res.Body.String()
	}
	if e, ok := body["error"].(map[string]any); ok {
		if code, ok := e["code"].(string); ok {
			return code
		}
	}
	return res.Body.String()
}

func TestHTTPAcademicsEndpoints(t *testing.T) {
	env := newHTTPTestEnv(t)
	year := uuidString()

	// Unauthenticated is 401 with the identity code.
	res := env.do(t, http.MethodGet, "/api/v1/academics/structures", nil, nil, false)
	if res.Code != http.StatusUnauthorized || decodeErrCode(t, res) != "identity.unauthenticated" {
		t.Fatalf("unauthenticated list: %d %s", res.Code, res.Body.String())
	}

	admin := env.loginAs(t, env.tenantA)
	// Unsafe request without a CSRF token is 403.
	res = env.do(t, http.MethodPost, "/api/v1/academics/structures",
		map[string]any{"kind": "grade", "name": "Grade 8", "code": "G8", "academic_year_id": year}, admin, false)
	if res.Code != http.StatusForbidden || decodeErrCode(t, res) != "identity.csrf_invalid" {
		t.Fatalf("missing CSRF: %d %s", res.Code, res.Body.String())
	}
	// Create, get, patch, and list over HTTP.
	res = env.do(t, http.MethodPost, "/api/v1/academics/structures",
		map[string]any{"kind": "grade", "name": "Grade 8", "code": "G8", "academic_year_id": year}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("HTTP create structure: %d %s", res.Code, res.Body.String())
	}
	var grade AcademicStructure
	if err := json.Unmarshal(res.Body.Bytes(), &grade); err != nil {
		t.Fatalf("decode created structure: %v", err)
	}
	res = env.do(t, http.MethodGet, "/api/v1/academics/structures/"+grade.ID, nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("HTTP get structure: %d %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPatch, "/api/v1/academics/structures/"+grade.ID,
		map[string]any{"name": "Grade Eight"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("HTTP patch structure: %d %s", res.Code, res.Body.String())
	}
	var patched AcademicStructure
	if err := json.Unmarshal(res.Body.Bytes(), &patched); err != nil || patched.Name != "Grade Eight" {
		t.Fatalf("decode patched structure: %v %+v", err, patched)
	}
	// A PATCH naming kind is rejected: kind is not an allowlisted
	// update field, and the decoder rejects unknown fields.
	res = env.do(t, http.MethodPatch, "/api/v1/academics/structures/"+grade.ID,
		map[string]any{"kind": "section"}, admin, true)
	if res.Code != http.StatusBadRequest || decodeErrCode(t, res) != "academics.validation_failed" {
		t.Fatalf("HTTP patch kind: %d %s", res.Code, res.Body.String())
	}
	// Subjects and roster over HTTP.
	res = env.do(t, http.MethodPost, "/api/v1/academics/subjects",
		map[string]any{"name": "Mathematics", "code": "MATH-8", "structure_id": grade.ID}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("HTTP create subject: %d %s", res.Code, res.Body.String())
	}
	var sub Subject
	if err := json.Unmarshal(res.Body.Bytes(), &sub); err != nil {
		t.Fatalf("decode created subject: %v", err)
	}
	res = env.do(t, http.MethodGet, "/api/v1/academics/subjects/"+sub.ID, nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("HTTP get subject: %d %s", res.Code, res.Body.String())
	}
	studentID := uuidString()
	res = env.do(t, http.MethodPost, "/api/v1/academics/structures/"+grade.ID+"/roster",
		map[string]any{"student_ids": []string{studentID}}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("HTTP add roster: %d %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/academics/structures/"+grade.ID+"/roster", nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("HTTP list roster: %d %s", res.Code, res.Body.String())
	}
	var roster RosterListResponse
	if err := json.Unmarshal(res.Body.Bytes(), &roster); err != nil || len(roster.Data) != 1 || roster.Data[0].StudentID != studentID {
		t.Fatalf("decode roster: %v %+v", err, roster)
	}
	// Assignments over HTTP: the staff account must exist.
	staff, err := env.idSvc.CreateUser(context.Background(), "staff-http@example.test", "test-only-password", "Staff")
	if err != nil {
		t.Fatalf("seed staff user: %v", err)
	}
	res = env.do(t, http.MethodPost, "/api/v1/academics/assignments",
		map[string]any{"staff_user_id": staff.ID, "structure_id": grade.ID, "subject_id": sub.ID, "role": "teacher", "academic_year_id": year}, admin, true)
	if res.Code != http.StatusCreated {
		t.Fatalf("HTTP create assignment: %d %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/academics/assignments?structure_id="+grade.ID, nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("HTTP list assignments: %d %s", res.Code, res.Body.String())
	}
	var assigns FacultyAssignmentListResponse
	if err := json.Unmarshal(res.Body.Bytes(), &assigns); err != nil || len(assigns.Data) != 1 {
		t.Fatalf("decode assignments: %v %+v", err, assigns)
	}
	// Cross-tenant: an admin of tenant B reads the tenant A
	// structure as not found.
	adminB := env.loginAs(t, env.tenantB)
	res = env.do(t, http.MethodGet, "/api/v1/academics/structures/"+grade.ID, nil, adminB, false)
	if res.Code != http.StatusNotFound || decodeErrCode(t, res) != "academics.not_found" {
		t.Fatalf("cross-tenant HTTP get: %d %s", res.Code, res.Body.String())
	}
}

func TestModuleWithoutDatabaseReturns503(t *testing.T) {
	if os.Getenv("DATABASE_URL") != "" {
		t.Skip("DATABASE_URL is set; the no-database probe cannot run")
	}
	reg := &registry.Registry{}
	reg.Register(Module())
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/academics/structures", nil)
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable || decodeErrCode(t, res) != "academics.database_unavailable" {
		t.Fatalf("list without database: %d %s", res.Code, res.Body.String())
	}
}

func TestModuleWithDBWithoutAuthReturns503(t *testing.T) {
	db := testDB(t)
	reg := &registry.Registry{}
	reg.Register(ModuleWithDB(db.Pool()))
	mux := http.NewServeMux()
	for _, m := range reg.Modules() {
		m.Routes(mux)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/academics/structures", nil)
	res := httptest.NewRecorder()
	mux.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable || decodeErrCode(t, res) != "academics.auth_unavailable" {
		t.Fatalf("list with pool but no auth: %d %s", res.Code, res.Body.String())
	}
}
