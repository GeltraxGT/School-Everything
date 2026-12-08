// Gap 3, option (i): the timetable read accepts either
// academics.timetable.manage or academics.structure.read, so a
// teacher-preset membership (structure.read, no manage) can list
// and get slots. Every write path still requires manage alone.
// Real-database tests; skipped, never faked, when
// TEST_DATABASE_URL is not set.
package timetable

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

func TestTeacherCanListOwnSlots(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, env.adminAEmail)
	teacher := env.login(t, env.teacherAEmail)
	otherStaff := newUUID()
	subject := newUUID()
	// Two Monday slots for the teacher, one Monday slot for
	// another staff member, all in tenant A.
	env.createSlot(t, admin, slotBody(newUUID(), subject, env.teacherA.ID, 1, "09:00", "10:00", "Room 1"))
	env.createSlot(t, admin, slotBody(newUUID(), subject, env.teacherA.ID, 1, "10:00", "11:00", "Room 2"))
	env.createSlot(t, admin, slotBody(newUUID(), subject, otherStaff, 1, "09:00", "10:00", "Room 3"))

	// The staff_user_id filter is respected: only the teacher's
	// own slots come back.
	res := env.do(t, http.MethodGet, "/api/v1/timetable?staff_user_id="+env.teacherA.ID+"&day_of_week=1", nil, teacher, false)
	if res.Code != http.StatusOK {
		t.Fatalf("teacher list own slots = %d: %s", res.Code, res.Body.String())
	}
	var list TimetableSlotListResponse
	if err := json.Unmarshal(res.Body.Bytes(), &list); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(list.Data) != 2 || list.Pagination.TotalItems != 2 {
		t.Fatalf("teacher own slots = %+v, want exactly the 2 teacher slots", list)
	}
	for _, s := range list.Data {
		if s.StaffUserID != env.teacherA.ID {
			t.Fatalf("listed slot staff = %q, want teacher %q", s.StaffUserID, env.teacherA.ID)
		}
	}
	// Filtering by another staff member returns only that
	// member's slot.
	res = env.do(t, http.MethodGet, "/api/v1/timetable?staff_user_id="+otherStaff, nil, teacher, false)
	if res.Code != http.StatusOK {
		t.Fatalf("teacher list other staff = %d: %s", res.Code, res.Body.String())
	}
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 || list.Data[0].StaffUserID != otherStaff {
		t.Fatalf("teacher list other staff = %+v, want the 1 other slot", list)
	}
	// No filter lists every tenant slot.
	res = env.do(t, http.MethodGet, "/api/v1/timetable", nil, teacher, false)
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if res.Code != http.StatusOK || len(list.Data) != 3 {
		t.Fatalf("teacher unfiltered list = %d %+v, want 200 with 3 slots", res.Code, list)
	}
}

func TestTeacherCanGetSlot(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, env.adminAEmail)
	teacher := env.login(t, env.teacherAEmail)
	slot := env.createSlot(t, admin, slotBody(newUUID(), newUUID(), env.teacherA.ID, 1, "09:00", "10:00", "Room 1"))

	res := env.do(t, http.MethodGet, "/api/v1/timetable/slots/"+slot.ID, nil, teacher, false)
	if res.Code != http.StatusOK {
		t.Fatalf("teacher get slot = %d: %s", res.Code, res.Body.String())
	}
	var got TimetableSlot
	if err := json.Unmarshal(res.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode slot: %v", err)
	}
	if got.ID != slot.ID || got.StaffUserID != env.teacherA.ID {
		t.Fatalf("teacher got slot = %+v, want slot %q for the teacher", got, slot.ID)
	}
}

func TestTeacherWritesStillForbidden(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, env.adminAEmail)
	teacher := env.login(t, env.teacherAEmail)
	slot := env.createSlot(t, admin, slotBody(newUUID(), newUUID(), env.teacherA.ID, 1, "09:00", "10:00", "Room 1"))
	body := slotBody(newUUID(), newUUID(), env.teacherA.ID, 1, "11:00", "12:00", "Room 4")

	// Create still requires manage.
	res := env.do(t, http.MethodPost, "/api/v1/timetable/slots", body, teacher, true)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" {
		t.Fatalf("teacher create slot = %d %s, want 403 identity.forbidden", res.Code, res.Body.String())
	}
	// Update still requires manage.
	res = env.do(t, http.MethodPatch, "/api/v1/timetable/slots/"+slot.ID,
		map[string]any{"room": "Room 9"}, teacher, true)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" {
		t.Fatalf("teacher update slot = %d %s, want 403 identity.forbidden", res.Code, res.Body.String())
	}
	// Delete still requires manage.
	res = env.do(t, http.MethodDelete, "/api/v1/timetable/slots/"+slot.ID, nil, teacher, true)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" {
		t.Fatalf("teacher delete slot = %d %s, want 403 identity.forbidden", res.Code, res.Body.String())
	}
	// Conflict check still requires manage.
	res = env.do(t, http.MethodPost, "/api/v1/timetable/conflicts",
		map[string]any{"structure_id": slot.StructureID, "staff_user_id": env.teacherA.ID,
			"day_of_week": 1, "starts_at": "09:30", "ends_at": "10:30", "room": "Room 1"}, teacher, true)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" {
		t.Fatalf("teacher conflict check = %d %s, want 403 identity.forbidden", res.Code, res.Body.String())
	}
	// Substitution create, list, and decide still require manage.
	free := newUUID()
	res = env.do(t, http.MethodPost, "/api/v1/timetable/substitutions",
		map[string]any{"slot_id": slot.ID, "absent_staff_user_id": env.teacherA.ID,
			"substitute_staff_user_id": free, "date": "2026-12-07"}, teacher, true)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" {
		t.Fatalf("teacher create substitution = %d %s, want 403 identity.forbidden", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/timetable/substitutions", nil, teacher, false)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" {
		t.Fatalf("teacher list substitutions = %d %s, want 403 identity.forbidden", res.Code, res.Body.String())
	}
	subRes := env.do(t, http.MethodPost, "/api/v1/timetable/substitutions",
		map[string]any{"slot_id": slot.ID, "absent_staff_user_id": env.teacherA.ID,
			"substitute_staff_user_id": free, "date": "2026-12-07"}, admin, true)
	if subRes.Code != http.StatusCreated {
		t.Fatalf("admin create substitution = %d: %s", subRes.Code, subRes.Body.String())
	}
	var sub Substitution
	_ = json.Unmarshal(subRes.Body.Bytes(), &sub)
	res = env.do(t, http.MethodPost, "/api/v1/timetable/substitutions/"+sub.ID+"/approve",
		map[string]any{"decision": "approved"}, teacher, true)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" {
		t.Fatalf("teacher decide substitution = %d %s, want 403 identity.forbidden", res.Code, res.Body.String())
	}
	// Nothing was written: the slot is unchanged and still listed.
	res = env.do(t, http.MethodGet, "/api/v1/timetable/slots/"+slot.ID, nil, admin, false)
	var got TimetableSlot
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if got.Room != "Room 1" || got.Status != "scheduled" {
		t.Fatalf("slot after refused teacher writes = %+v, want Room 1 scheduled", got)
	}
}

func TestAdminReadWriteUnchangedAfterGap3(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, env.adminAEmail)
	slot := env.createSlot(t, admin, slotBody(newUUID(), newUUID(), env.teacherA.ID, 1, "09:00", "10:00", "Room 1"))

	res := env.do(t, http.MethodGet, "/api/v1/timetable", nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("admin list slots = %d: %s", res.Code, res.Body.String())
	}
	var list TimetableSlotListResponse
	_ = json.Unmarshal(res.Body.Bytes(), &list)
	if len(list.Data) != 1 {
		t.Fatalf("admin list = %+v, want the 1 slot", list)
	}
	res = env.do(t, http.MethodGet, "/api/v1/timetable/slots/"+slot.ID, nil, admin, false)
	if res.Code != http.StatusOK {
		t.Fatalf("admin get slot = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodPatch, "/api/v1/timetable/slots/"+slot.ID,
		map[string]any{"room": "Room 9"}, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("admin update slot = %d: %s", res.Code, res.Body.String())
	}
	var got TimetableSlot
	_ = json.Unmarshal(res.Body.Bytes(), &got)
	if got.Room != "Room 9" {
		t.Fatalf("admin patched room = %q, want Room 9", got.Room)
	}
	res = env.do(t, http.MethodDelete, "/api/v1/timetable/slots/"+slot.ID, nil, admin, true)
	if res.Code != http.StatusOK {
		t.Fatalf("admin delete slot = %d: %s", res.Code, res.Body.String())
	}
	res = env.do(t, http.MethodGet, "/api/v1/timetable/slots/"+slot.ID, nil, admin, false)
	if res.Code != http.StatusNotFound {
		t.Fatalf("admin get deleted slot = %d, want 404", res.Code)
	}
}

// decodeErrorMessage returns the error message of a JSON error
// body, or the raw body when it is not one.
func decodeErrorMessage(t *testing.T, res *httptest.ResponseRecorder) string {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		return res.Body.String()
	}
	if e, ok := body["error"].(map[string]any); ok {
		if msg, ok := e["message"].(string); ok {
			return msg
		}
	}
	return res.Body.String()
}

// TestReadForbiddenNamesBothPermissions checks the either-permission
// read 403 names both permissions, matching the OpenAPI 403
// strings, while a write 403 still names manage alone.
func TestReadForbiddenNamesBothPermissions(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, env.adminAEmail)
	teacher := env.login(t, env.teacherAEmail)
	slot := env.createSlot(t, admin, slotBody(newUUID(), newUUID(), env.teacherA.ID, 1, "09:00", "10:00", "Room 1"))
	// A parent holds neither academics.timetable.manage nor
	// academics.structure.read.
	parentEmail := "parent-a-tt-" + newUUID()[:8] + "@example.test"
	seedUser(t, env.identitySvc, parentEmail, env.tenantA,
		[]identity.RoleAssignment{{Role: "parent", ScopeType: "tenant", ScopeID: env.tenantA}})
	parent := env.login(t, parentEmail)

	want := "Permission academics.timetable.manage or academics.structure.read is required."
	res := env.do(t, http.MethodGet, "/api/v1/timetable", nil, parent, false)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" ||
		decodeErrorMessage(t, res) != want {
		t.Fatalf("parent list slots = %d %s, want 403 identity.forbidden %q", res.Code, res.Body.String(), want)
	}
	res = env.do(t, http.MethodGet, "/api/v1/timetable/slots/"+slot.ID, nil, parent, false)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" ||
		decodeErrorMessage(t, res) != want {
		t.Fatalf("parent get slot = %d %s, want 403 identity.forbidden %q", res.Code, res.Body.String(), want)
	}
	// A write 403 still names manage alone.
	body := slotBody(newUUID(), newUUID(), env.teacherA.ID, 1, "11:00", "12:00", "Room 4")
	res = env.do(t, http.MethodPost, "/api/v1/timetable/slots", body, teacher, true)
	if res.Code != http.StatusForbidden || decodeError(t, res) != "identity.forbidden" ||
		decodeErrorMessage(t, res) != "Permission academics.timetable.manage is required." {
		t.Fatalf("teacher create slot = %d %s, want 403 identity.forbidden naming manage alone", res.Code, res.Body.String())
	}
}
