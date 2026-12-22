package identity

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestStaffAndInviteLinks(t *testing.T) {
	env := newTestEnv(t)
	admin, teacher, adminB := env.login(t, "admin-a@example.test"), env.login(t, "teacher-a@example.test"), env.login(t, "admin-b@example.test")
	want := func(name string, code int, c *client, method, path string, body any) []byte {
		t.Helper()
		res := env.do(t, method, "/api/v1/identity/"+path, body, c, method != http.MethodGet)
		if res.Code != code {
			t.Fatalf("%s = %d, want %d: %s", name, res.Code, code, res.Body.String())
		}
		return res.Body.Bytes()
	}
	var created invitationCreated
	decode := func(raw []byte, dst any) {
		t.Helper()
		if err := json.Unmarshal(raw, dst); err != nil {
			t.Fatal(err)
		}
	}

	// A link for a new email works once; the list never shows it.
	decode(want("invite", 201, admin, "POST", "invitations", map[string]any{"email": "w@example.test", "roles": teacherRoles(env.tenantA)}), &created)
	if created.AcceptToken == "" {
		t.Fatal("the inviter got no link")
	}
	if raw := string(want("list", 200, admin, "GET", "invitations", nil)); strings.Contains(raw, created.AcceptToken) || strings.Contains(raw, "accept_token") {
		t.Fatal("the invitation list leaks the token")
	}

	// An existing account is never entered with a new password.
	decode(want("invite existing", 201, admin, "POST", "invitations", map[string]any{"email": "admin-b@example.test", "roles": teacherRoles(env.tenantA)}), &created)
	want("takeover", 401, nil, "POST", "invitations/"+created.AcceptToken+"/accept", map[string]any{"password": "chosen-by-attacker"})
	want("owner accepts", 200, nil, "POST", "invitations/"+created.AcceptToken+"/accept", map[string]any{"password": "test-only-password"})
	want("already a member", 409, admin, "POST", "invitations", map[string]any{"email": "teacher-a@example.test", "roles": adminRoles(env.tenantA)})

	// Only an administrator of this school manages its staff.
	want("teacher lists staff", 403, teacher, "GET", "users", nil)
	want("teacher edits staff", 403, teacher, "PATCH", "users/"+env.adminA.ID, map[string]any{"status": "suspended"})
	want("other school", 404, adminB, "PATCH", "users/"+env.teacherA.ID, map[string]any{"status": "suspended"})
	want("own account", 409, admin, "PATCH", "users/"+env.adminA.ID, map[string]any{"status": "suspended"})
	want("platform role", 403, admin, "PATCH", "users/"+env.teacherA.ID, map[string]any{"roles": []RoleAssignment{{Role: "Platform-Owner", ScopeType: "tenant", ScopeID: env.tenantA}}})

	// Removing access ends open sessions; restoring lets them back in.
	want("suspend", 200, admin, "PATCH", "users/"+env.teacherA.ID, map[string]any{"status": "suspended"})
	want("old session", 401, teacher, "GET", "auth/me", nil)
	var list StaffListResponse
	decode(want("removed list", 200, admin, "GET", "users?status=suspended", nil), &list)
	if len(list.Data) != 1 || list.Data[0].ID != env.teacherA.ID {
		t.Fatalf("removed staff = %+v, want the teacher", list.Data)
	}
	want("restore", 200, admin, "PATCH", "users/"+env.teacherA.ID, map[string]any{"status": "active"})
	env.login(t, "teacher-a@example.test")
}
