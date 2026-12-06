// Unit tests: no database. They cover date handling, the
// year/term status lifecycle, and the permission presets this
// domain adds on top of identity's table.
package institution

import (
	"encoding/json"
	"testing"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

func TestDateJSONRoundTrip(t *testing.T) {
	raw := []byte(`"2026-04-01"`)
	var d Date
	if err := json.Unmarshal(raw, &d); err != nil {
		t.Fatalf("unmarshal date: %v", err)
	}
	if d.String() != "2026-04-01" {
		t.Fatalf("date = %q, want 2026-04-01", d.String())
	}
	out, err := json.Marshal(d)
	if err != nil {
		t.Fatalf("marshal date: %v", err)
	}
	if string(out) != `"2026-04-01"` {
		t.Fatalf("marshalled date = %s, want \"2026-04-01\"", out)
	}
	var bad Date
	if err := json.Unmarshal([]byte(`"2026-04-01T00:00:00Z"`), &bad); err == nil {
		t.Error("timestamp accepted as a date")
	}
	if err := json.Unmarshal([]byte(`"01-04-2026"`), &bad); err == nil {
		t.Error("DD-MM-YYYY accepted as a date")
	}
	if err := json.Unmarshal([]byte(`"2026-02-30"`), &bad); err == nil {
		t.Error("impossible date 2026-02-30 accepted")
	}
}

func TestStatusTransitions(t *testing.T) {
	if !validStatusTransition("draft", "active") {
		t.Error("draft to active rejected")
	}
	if !validStatusTransition("draft", "closed") {
		t.Error("draft to closed rejected")
	}
	if !validStatusTransition("active", "closed") {
		t.Error("active to closed rejected")
	}
	if validStatusTransition("active", "draft") {
		t.Error("active to draft accepted")
	}
	if validStatusTransition("closed", "active") {
		t.Error("closed to active accepted")
	}
	if validStatusTransition("closed", "draft") {
		t.Error("closed to draft accepted")
	}
	if validStatusTransition("draft", "suspended") {
		t.Error("draft to suspended accepted")
	}
}

func membershipWithRole(role string) identity.Membership {
	return identity.Membership{Roles: []identity.RoleAssignment{
		{Role: role, ScopeType: "tenant", ScopeID: "t1"},
	}}
}

func TestHasPermissionInstitutionPresets(t *testing.T) {
	// PRODUCT_SCOPE section 4.3: every staff role reads the
	// institution profile; only the owner and the administrator
	// manage profile, configuration, and campuses.
	for _, role := range []string{"teacher", "academic_coordinator", "accountant", "librarian", "hostel_warden"} {
		m := membershipWithRole(role)
		if !hasPermission(m, "institution.profile.read") {
			t.Errorf("%s lacks institution.profile.read", role)
		}
		if hasPermission(m, "institution.config.manage") {
			t.Errorf("%s holds institution.config.manage", role)
		}
		if hasPermission(m, "institution.profile.manage") {
			t.Errorf("%s holds institution.profile.manage", role)
		}
	}
	admin := membershipWithRole("institution_administrator")
	for _, perm := range []string{"institution.profile.read", "institution.profile.manage",
		"institution.config.manage", "institution.campus.manage", "institution.audit.read"} {
		if !hasPermission(admin, perm) {
			t.Errorf("institution administrator lacks %s", perm)
		}
	}
	auditor := membershipWithRole("auditor")
	if !hasPermission(auditor, "institution.audit.read") {
		t.Error("auditor lacks institution.audit.read")
	}
	if hasPermission(auditor, "institution.config.manage") {
		t.Error("auditor holds institution.config.manage")
	}
	student := membershipWithRole("student")
	if hasPermission(student, "institution.profile.read") {
		t.Error("student holds institution.profile.read")
	}
	unknown := membershipWithRole("made_up_role")
	if hasPermission(unknown, "institution.profile.read") {
		t.Error("unknown role grants permissions (must fail closed)")
	}
	explicit := identity.Membership{Roles: []identity.RoleAssignment{
		{Role: "custom", ScopeType: "tenant", ScopeID: "t1",
			Permissions: []string{"institution.profile.read"}},
	}}
	if !hasPermission(explicit, "institution.profile.read") {
		t.Error("explicit permissions on an assignment were ignored")
	}
	if hasPermission(explicit, "institution.config.manage") {
		t.Error("explicit permissions leaked a permission not listed")
	}
}

func TestPaginate(t *testing.T) {
	p := paginate(2, 20, 45)
	if p.TotalPages != 3 || p.TotalItems != 45 || p.Page != 2 || p.PageSize != 20 {
		t.Fatalf("paginate = %+v, want page 2 of 3, 45 items", p)
	}
	p = paginate(1, 20, 0)
	if p.TotalPages != 0 {
		t.Fatalf("empty paginate total_pages = %d, want 0", p.TotalPages)
	}
}
