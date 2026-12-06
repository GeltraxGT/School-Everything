// HTTP handlers for the hostel flows: applications, allocations,
// waitlist, out-passes, visitors, mess, tickets, roll-calls,
// incidents, inventory, and stock checks.
package hostel

import (
	"net/http"
)

// ---- applications ----

func (h *handler) createApplication(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelApplicationCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	a, err := h.svc.CreateApplication(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (h *handler) listApplications(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListApplications(r.Context(), auth, r.URL.Query().Get("status"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getApplication(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	a, err := h.svc.GetApplication(r.Context(), auth, r.PathValue("applicationId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handler) approveApplication(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelApplicationDecideRequest
	if !decodeBody(w, r, &req) {
		return
	}
	a, err := h.svc.ApproveApplication(r.Context(), auth, r.PathValue("applicationId"), req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handler) rejectApplication(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelApplicationDecideRequest
	if !decodeBody(w, r, &req) {
		return
	}
	a, err := h.svc.RejectApplication(r.Context(), auth, r.PathValue("applicationId"), req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handler) withdrawApplication(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	a, err := h.svc.WithdrawApplication(r.Context(), auth, r.PathValue("applicationId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

// ---- allocations ----

func (h *handler) createAllocation(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelAllocationCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	a, err := h.svc.CreateAllocation(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (h *handler) listAllocations(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListAllocations(r.Context(), auth, r.URL.Query().Get("status"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getAllocation(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	a, err := h.svc.GetAllocation(r.Context(), auth, r.PathValue("allocationId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handler) checkInAllocation(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	a, err := h.svc.CheckInAllocation(r.Context(), auth, r.PathValue("allocationId"), correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handler) checkOutAllocation(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	a, err := h.svc.CheckOutAllocation(r.Context(), auth, r.PathValue("allocationId"), correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handler) transferAllocation(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelAllocationTransferRequest
	if !decodeBody(w, r, &req) {
		return
	}
	a, err := h.svc.TransferAllocation(r.Context(), auth, r.PathValue("allocationId"), req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handler) vacateAllocation(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	a, err := h.svc.VacateAllocation(r.Context(), auth, r.PathValue("allocationId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

// ---- waitlist ----

func (h *handler) createWaitlistEntry(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelWaitlistEntryCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	e, err := h.svc.CreateWaitlistEntry(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

func (h *handler) listWaitlistEntries(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListWaitlistEntries(r.Context(), auth, r.URL.Query().Get("status"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getWaitlistEntry(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	e, err := h.svc.GetWaitlistEntry(r.Context(), auth, r.PathValue("waitlistId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (h *handler) cancelWaitlistEntry(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	e, err := h.svc.CancelWaitlistEntry(r.Context(), auth, r.PathValue("waitlistId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

// ---- out-passes ----

func (h *handler) createOutPass(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelOutPassCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	o, err := h.svc.CreateOutPass(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, o)
}

func (h *handler) listOutPasses(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListOutPasses(r.Context(), auth, r.URL.Query().Get("status"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getOutPass(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	o, err := h.svc.GetOutPass(r.Context(), auth, r.PathValue("outPassId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (h *handler) approveOutPass(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelOutPassDecideRequest
	if !decodeBody(w, r, &req) {
		return
	}
	o, err := h.svc.ApproveOutPass(r.Context(), auth, r.PathValue("outPassId"), req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (h *handler) rejectOutPass(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelOutPassDecideRequest
	if !decodeBody(w, r, &req) {
		return
	}
	o, err := h.svc.RejectOutPass(r.Context(), auth, r.PathValue("outPassId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

func (h *handler) returnOutPass(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	o, err := h.svc.ConfirmOutPassReturn(r.Context(), auth, r.PathValue("outPassId"), correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, o)
}

// ---- visitors ----

func (h *handler) createVisitor(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelVisitorCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	v, err := h.svc.RegisterVisitor(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

func (h *handler) listVisitors(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListVisitors(r.Context(), auth, r.URL.Query().Get("status"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getVisitor(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	v, err := h.svc.GetVisitor(r.Context(), auth, r.PathValue("visitorId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (h *handler) checkInVisitor(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	v, err := h.svc.CheckInVisitor(r.Context(), auth, r.PathValue("visitorId"), correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (h *handler) checkOutVisitor(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	v, err := h.svc.CheckOutVisitor(r.Context(), auth, r.PathValue("visitorId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

// ---- mess ----

func (h *handler) createMessMenu(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelMessMenuCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	m, err := h.svc.CreateMessMenu(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (h *handler) listMessMenus(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListMessMenus(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getMessMenu(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	m, err := h.svc.GetMessMenu(r.Context(), auth, r.PathValue("menuId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (h *handler) createMealAttendance(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelMealAttendanceCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	m, err := h.svc.CreateMealAttendance(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (h *handler) listMealAttendance(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListMealAttendance(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// ---- tickets ----

func (h *handler) createTicket(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelTicketCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	t, err := h.svc.CreateTicket(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (h *handler) listTickets(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListTickets(r.Context(), auth, r.URL.Query().Get("status"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getTicket(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	t, err := h.svc.GetTicket(r.Context(), auth, r.PathValue("ticketId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *handler) updateTicket(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelTicketUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	t, err := h.svc.UpdateTicket(r.Context(), auth, r.PathValue("ticketId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *handler) triageTicket(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelTicketTriageRequest
	if !decodeBody(w, r, &req) {
		return
	}
	t, err := h.svc.TriageTicket(r.Context(), auth, r.PathValue("ticketId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

func (h *handler) resolveTicket(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	t, err := h.svc.ResolveTicket(r.Context(), auth, r.PathValue("ticketId"), correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, t)
}

// ---- roll-calls ----

func (h *handler) createRollCall(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelRollCallCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	rc, err := h.svc.CreateRollCall(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rc)
}

func (h *handler) listRollCalls(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListRollCalls(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getRollCall(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	rc, err := h.svc.GetRollCall(r.Context(), auth, r.PathValue("rollCallId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rc)
}

// ---- incidents ----

func (h *handler) createIncident(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelIncidentCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	in, err := h.svc.CreateIncident(r.Context(), auth, req, correlationID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, in)
}

func (h *handler) listIncidents(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListIncidents(r.Context(), auth, r.URL.Query().Get("restricted"), page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getIncident(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	in, err := h.svc.GetIncident(r.Context(), auth, r.PathValue("incidentId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, in)
}

func (h *handler) updateIncident(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelIncidentUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	in, err := h.svc.UpdateIncident(r.Context(), auth, r.PathValue("incidentId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, in)
}

// ---- inventory ----

func (h *handler) createAsset(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelAssetCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	a, err := h.svc.CreateAsset(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, a)
}

func (h *handler) listAssets(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListAssets(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *handler) getAsset(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	a, err := h.svc.GetAsset(r.Context(), auth, r.PathValue("assetId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handler) updateAsset(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelAssetUpdateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	a, err := h.svc.UpdateAsset(r.Context(), auth, r.PathValue("assetId"), req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handler) issueAsset(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	a, err := h.svc.IssueAsset(r.Context(), auth, r.PathValue("assetId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (h *handler) returnAsset(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	a, err := h.svc.ReturnAsset(r.Context(), auth, r.PathValue("assetId"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

// ---- stock checks ----

func (h *handler) createStockCheck(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	if !h.requireCSRF(w, r, auth) {
		return
	}
	var req HostelStockCheckCreateRequest
	if !decodeBody(w, r, &req) {
		return
	}
	c, err := h.svc.CreateStockCheck(r.Context(), auth, req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (h *handler) listStockChecks(w http.ResponseWriter, r *http.Request) {
	auth := h.requireAuth(w, r)
	if auth == nil {
		return
	}
	page, pageSize := parsePagination(r)
	res, err := h.svc.ListStockChecks(r.Context(), auth, page, pageSize)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
