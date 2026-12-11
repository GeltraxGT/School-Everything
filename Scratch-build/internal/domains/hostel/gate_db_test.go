package hostel

import (
	"net/http"
	"testing"
	"time"
)

func gateMove(t *testing.T, env *testEnv, c *client, student, dir, clientID string, extra map[string]any) (int, GateMovement) {
	t.Helper()
	body := map[string]any{"student_id": student, "direction": dir, "client_movement_id": clientID}
	for k, v := range extra {
		body[k] = v
	}
	res := env.do(t, http.MethodPost, "/api/v1/hostel/gate-movements", body, c, true)
	var g GateMovement
	if res.Code < 300 {
		mustDecode(t, res, &g)
	}
	return res.Code, g
}

func TestHostelGateInOut(t *testing.T) {
	env := newTestEnv(t)
	admin := env.login(t, "admin-a@example.test")
	st := env.seedStructure(t, admin, 2)
	al := env.seedAllocation(t, admin, "s1", st.bed1)
	s1, s2 := env.students["s1"], env.students["s2"]

	// Day scholar: no out-pass needed; an offline replay is not a duplicate row.
	if code, _ := gateMove(t, env, admin, s2, "out", "dev1-1", nil); code != http.StatusCreated {
		t.Fatalf("day scholar out = %d, want 201", code)
	}
	code, replay := gateMove(t, env, admin, s2, "out", "dev1-1", nil)
	if code != http.StatusOK || replay.StudentID != s2 {
		t.Fatalf("replay = %d %+v, want 200 with the original movement", code, replay)
	}
	if code, _ := gateMove(t, env, admin, s1, "out", "dev1-1", nil); code != http.StatusConflict {
		t.Fatalf("reusing a client id for another student = %d, want 409", code)
	}

	// Hosteller: leaving needs an approved out-pass.
	if code, _ := gateMove(t, env, admin, s1, "out", "dev1-2", nil); code != http.StatusConflict {
		t.Fatalf("hosteller out without out-pass = %d, want 409", code)
	}
	now := time.Now().UTC()
	res := env.do(t, http.MethodPost, "/api/v1/hostel/out-passes", map[string]any{
		"student_id": s1, "allocation_id": al.ID, "reason": "home",
		"leave_at": now.Add(-time.Hour).Format(time.RFC3339), "expected_return_at": now.Add(5 * time.Hour).Format(time.RFC3339),
	}, admin, true)
	mustStatus(t, res, http.StatusCreated, "create out-pass")
	var o HostelOutPass
	mustDecode(t, res, &o)
	mustStatus(t, env.do(t, http.MethodPost, "/api/v1/hostel/out-passes/"+o.ID+"/approve", map[string]any{"guardian_approved": true}, admin, true), http.StatusOK, "approve")

	code, out := gateMove(t, env, admin, s1, "out", "dev1-3", nil)
	if code != http.StatusCreated || out.OutPassID == nil || *out.OutPassID != o.ID {
		t.Fatalf("hosteller out = %d %+v, want 201 on out-pass %s", code, out, o.ID)
	}
	if code, _ := gateMove(t, env, admin, s1, "out", "dev1-4", nil); code != http.StatusConflict {
		t.Fatalf("double out = %d, want 409 gate_state_conflict", code)
	}
	var pres PresenceResponse
	mustDecode(t, env.do(t, http.MethodGet, "/api/v1/hostel/presence", nil, admin, false), &pres)
	if len(pres.Out) != 2 || pres.Out[1].StudentID != s1 || pres.Out[1].Overdue {
		t.Fatalf("presence = %+v, want s2 then s1 out, not overdue", pres.Out)
	}

	// Offline batch: s1 returns, plus a replayed scan; results keep request order.
	var batch GateMovementBatchResponse
	res = env.do(t, http.MethodPost, "/api/v1/hostel/gate-movements/batch", map[string]any{"movements": []map[string]any{
		{"student_id": s1, "direction": "in", "client_movement_id": "dev1-5", "client_recorded_at": now.Format(time.RFC3339)},
		{"student_id": s2, "direction": "out", "client_movement_id": "dev1-1", "client_recorded_at": now.Add(-time.Hour).Format(time.RFC3339)},
	}}, admin, true)
	mustStatus(t, res, http.StatusOK, "batch")
	mustDecode(t, res, &batch)
	if batch.Results[0].Status != "created" || batch.Results[1].Status != "duplicate" {
		t.Fatalf("batch = %+v, want created then duplicate", batch.Results)
	}
	if m := batch.Results[0].Movement; m.Late || m.OutPassID == nil || *m.OutPassID != o.ID {
		t.Fatalf("return movement = %+v, want on-time on the out-pass", m)
	}
	mustDecode(t, env.do(t, http.MethodGet, "/api/v1/hostel/out-passes/"+o.ID, nil, admin, false), &o)
	if o.Status != "returned" || o.ActualReturnAt == nil {
		t.Fatalf("out-pass after gate in = %+v, want returned", o)
	}
	if n := outboxCount(t, env, env.tenantA, "hostel.student.gate_moved"); n != 3 {
		t.Fatalf("gate_moved events = %d, want 3 (replays emit nothing)", n)
	}

	var list GateMovementListResponse
	mustDecode(t, env.do(t, http.MethodGet, "/api/v1/hostel/gate-movements?student_id="+s1, nil, admin, false), &list)
	if len(list.Data) != 2 || list.Data[0].Direction != "in" {
		t.Fatalf("s1 history = %+v, want in then out", list.Data)
	}
	mustStatus(t, env.do(t, http.MethodGet, "/api/v1/hostel/gate-movements?from=yesterday", nil, admin, false), http.StatusBadRequest, "bad from")
}
