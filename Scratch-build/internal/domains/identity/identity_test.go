// Unit tests: no database. They cover the password hash, the
// permission presets, and pagination parsing.
package identity

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestArgon2idRoundTrip(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$") {
		t.Fatalf("hash = %q, want $argon2id$v=19$ prefix", hash)
	}
	if hash == "correct horse battery staple" {
		t.Fatal("hash equals the plaintext password")
	}
	if !VerifyPassword("correct horse battery staple", hash) {
		t.Fatal("correct password did not verify")
	}
	if VerifyPassword("wrong password", hash) {
		t.Fatal("wrong password verified")
	}
	if VerifyPassword("correct horse battery staple", "not-a-hash") {
		t.Fatal("malformed stored hash verified")
	}
	if _, err := HashPassword(""); err == nil {
		t.Fatal("empty password hashed without error")
	}
}

func TestRolePermissions(t *testing.T) {
	admin := Membership{Roles: []RoleAssignment{
		{Role: "institution_administrator", ScopeType: "tenant", ScopeID: "t1"},
	}}
	if !HasPermission(admin, "identity.user.invite") {
		t.Error("institution administrator lacks identity.user.invite")
	}
	if !HasPermission(admin, "identity.session.revoke") {
		t.Error("institution administrator lacks identity.session.revoke")
	}
	teacher := Membership{Roles: []RoleAssignment{
		{Role: "teacher", ScopeType: "class", ScopeID: "c1"},
	}}
	if HasPermission(teacher, "identity.user.invite") {
		t.Error("teacher holds identity.user.invite")
	}
	if HasPermission(teacher, "identity.session.revoke") {
		t.Error("teacher holds identity.session.revoke")
	}
	unknown := Membership{Roles: []RoleAssignment{
		{Role: "made_up_role", ScopeType: "tenant", ScopeID: "t1"},
	}}
	if HasPermission(unknown, "identity.user.read") {
		t.Error("unknown role grants permissions (must fail closed)")
	}
	// Chat presets: the Phase 4 identity follow-up grants
	// communication.conversation.read and the own-use
	// notifications permissions to the seven roles that chat.
	for _, role := range []string{"institution_administrator", "academic_coordinator", "teacher", "class_teacher", "parent", "student", "hostel_warden"} {
		m := Membership{Roles: []RoleAssignment{{Role: role, ScopeType: "tenant", ScopeID: "t1"}}}
		for _, p := range []string{"communication.conversation.read", "notifications.inbox.read", "notifications.preferences.manage", "notifications.device.manage", "notifications.template.read"} {
			if !HasPermission(m, p) {
				t.Errorf("preset %q lacks %q", role, p)
			}
		}
	}
	// Roles outside the chat set hold none of the chat permissions.
	for _, role := range []string{"librarian", "accountant", "transport_manager", "auditor", "institution_owner"} {
		m := Membership{Roles: []RoleAssignment{{Role: role, ScopeType: "tenant", ScopeID: "t1"}}}
		if HasPermission(m, "communication.conversation.read") {
			t.Errorf("preset %q holds communication.conversation.read", role)
		}
	}
	explicit := Membership{Roles: []RoleAssignment{
		{Role: "custom", ScopeType: "tenant", ScopeID: "t1", Permissions: []string{"identity.user.read"}},
	}}
	if !HasPermission(explicit, "identity.user.read") {
		t.Error("explicit permissions on an assignment were ignored")
	}
	if HasPermission(explicit, "identity.user.invite") {
		t.Error("explicit permissions leaked a permission not listed")
	}
}

func TestValidateRoles(t *testing.T) {
	if err := validateRoles(nil); err == nil {
		t.Error("empty roles validated")
	}
	if err := validateRoles([]RoleAssignment{{Role: "teacher", ScopeType: "class"}}); err == nil {
		t.Error("assignment without scope_id validated")
	}
	if err := validateRoles([]RoleAssignment{{Role: "teacher", ScopeType: "planet", ScopeID: "x"}}); err == nil {
		t.Error("assignment with invalid scope_type validated")
	}
	if err := validateRoles([]RoleAssignment{{Role: "teacher", ScopeType: "class", ScopeID: "c1"}}); err != nil {
		t.Errorf("valid roles rejected: %v", err)
	}
}

func TestPaginate(t *testing.T) {
	m := paginate(1, 20, 0)
	if m.TotalPages != 0 || m.TotalItems != 0 {
		t.Errorf("empty paginate = %+v", m)
	}
	m = paginate(2, 20, 41)
	if m.TotalPages != 3 {
		t.Errorf("41 items at 20/page: total_pages = %d, want 3", m.TotalPages)
	}
}

func TestParsePagination(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/x?page=2&page_size=5", nil)
	page, size := parsePagination(req)
	if page != 2 || size != 5 {
		t.Errorf("page=%d size=%d, want 2 and 5", page, size)
	}
	req = httptest.NewRequest(http.MethodGet, "/x?page_size=500", nil)
	_, size = parsePagination(req)
	if size != 100 {
		t.Errorf("page_size=500 clamped to %d, want 100", size)
	}
	req = httptest.NewRequest(http.MethodGet, "/x", nil)
	page, size = parsePagination(req)
	if page != 1 || size != 20 {
		t.Errorf("defaults page=%d size=%d, want 1 and 20", page, size)
	}
}

func TestVerifyCSRF(t *testing.T) {
	svc := NewService(nil)
	auth := &AuthContext{Session: sessionRecord{CSRFTokenHash: hashToken("csrf-secret")}}
	if !svc.VerifyCSRF(auth, "csrf-secret") {
		t.Error("correct CSRF token rejected")
	}
	if svc.VerifyCSRF(auth, "wrong") {
		t.Error("wrong CSRF token accepted")
	}
	if svc.VerifyCSRF(auth, "") {
		t.Error("empty CSRF token accepted")
	}
}

func TestInvitationRejectsPlatformRoles(t *testing.T) {
	m := &Membership{TenantID: "t", Status: "active", Roles: []RoleAssignment{{Role: "institution_administrator", ScopeType: "tenant", ScopeID: "t"}}}
	if !HasPermission(*m, "identity.role.assign") || !HasPermission(*m, "identity.user.invite") {
		t.Fatal("institution_administrator preset lacks invite/assign; precondition changed")
	}
	auth := &AuthContext{ActiveMembership: m, Memberships: []Membership{*m}}
	_, _, err := (&Service{}).CreateInvitation(context.Background(), auth, InvitationCreateRequest{
		Email: "x@y.test", Roles: []RoleAssignment{{Role: "Platform_Owner", ScopeType: "tenant", ScopeID: "t"}},
	}, "")
	if err == nil || !strings.Contains(err.Error(), "platform roles") {
		t.Fatalf("platform_owner invitation: err = %v, want forbidden", err)
	}
}
