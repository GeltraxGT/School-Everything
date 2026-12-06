// Data shapes for the facilities domain. DTO field names and JSON
// shapes follow api/openapi/openapi.json exactly (Phase 4,
// Facilities tag, v0.4.0-phase4). The tenant comes from the
// session, never from a request field (ADR-011). Date-only fields
// are YYYY-MM-DD strings, per the contract.
package facilities

import (
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// Facility is one facility on a campus.
type Facility struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	CampusID     string    `json:"campus_id"`
	Name         string    `json:"name"`
	FacilityType string    `json:"facility_type"`
	Capacity     *int      `json:"capacity"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// FacilityCreateRequest is the POST /facilities body.
type FacilityCreateRequest struct {
	CampusID     string `json:"campus_id"`
	Name         string `json:"name"`
	FacilityType string `json:"facility_type"`
	Capacity     *int   `json:"capacity,omitempty"`
}

// FacilityUpdateRequest is the PATCH /facilities/{id} body.
type FacilityUpdateRequest struct {
	Name         *string `json:"name,omitempty"`
	FacilityType *string `json:"facility_type,omitempty"`
	Capacity     *int    `json:"capacity,omitempty"`
	Status       *string `json:"status,omitempty"`
}

// FacilityListResponse is the GET /facilities shape.
type FacilityListResponse struct {
	Data       []Facility              `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// FacilityRoom is one room inside a facility.
type FacilityRoom struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	FacilityID string    `json:"facility_id"`
	Name       string    `json:"name"`
	Capacity   *int      `json:"capacity"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// FacilityRoomCreateRequest is the POST /facilities/rooms body.
type FacilityRoomCreateRequest struct {
	FacilityID string `json:"facility_id"`
	Name       string `json:"name"`
	Capacity   int    `json:"capacity"`
}

// FacilityRoomUpdateRequest is the PATCH /facilities/rooms/{id} body.
type FacilityRoomUpdateRequest struct {
	Name     *string `json:"name,omitempty"`
	Capacity *int    `json:"capacity,omitempty"`
	Status   *string `json:"status,omitempty"`
}

// FacilityRoomListResponse is the GET /facilities/rooms shape.
type FacilityRoomListResponse struct {
	Data       []FacilityRoom          `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// FacilityBooking is one booking of a facility, optionally of
// one of its rooms.
type FacilityBooking struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	FacilityID     string    `json:"facility_id"`
	RoomID         *string   `json:"room_id"`
	BookedByUserID string    `json:"booked_by_user_id"`
	Purpose        string    `json:"purpose"`
	StartsAt       time.Time `json:"starts_at"`
	EndsAt         time.Time `json:"ends_at"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// FacilityBookingCreateRequest is the POST /facilities/bookings body.
// The booker is the session user, never a request field.
type FacilityBookingCreateRequest struct {
	FacilityID string    `json:"facility_id"`
	RoomID     *string   `json:"room_id,omitempty"`
	Purpose    string    `json:"purpose"`
	StartsAt   time.Time `json:"starts_at"`
	EndsAt     time.Time `json:"ends_at"`
}

// FacilityBookingUpdateRequest is the PATCH /facilities/bookings/{id} body.
type FacilityBookingUpdateRequest struct {
	Purpose  *string    `json:"purpose,omitempty"`
	StartsAt *time.Time `json:"starts_at,omitempty"`
	EndsAt   *time.Time `json:"ends_at,omitempty"`
}

// FacilityBookingApproveRequest is the POST .../bookings/{id}/approve body.
type FacilityBookingApproveRequest struct {
	DecisionNote *string `json:"decision_note,omitempty"`
}

// FacilityBookingListResponse is the GET /facilities/bookings shape.
type FacilityBookingListResponse struct {
	Data       []FacilityBooking       `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// FacilityAsset is one inventory asset in a facility. Issuing and
// returning an asset are status changes through PATCH: issued
// means out, available means back.
type FacilityAsset struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	FacilityID string    `json:"facility_id"`
	Name       string    `json:"name"`
	Category   string    `json:"category"`
	Quantity   int       `json:"quantity"`
	Condition  string    `json:"condition"`
	Location   *string   `json:"location"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// FacilityAssetCreateRequest is the POST /facilities/inventory body.
type FacilityAssetCreateRequest struct {
	FacilityID string `json:"facility_id"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	Quantity   int    `json:"quantity"`
}

// FacilityAssetUpdateRequest is the PATCH /facilities/inventory/{id} body.
type FacilityAssetUpdateRequest struct {
	Condition *string `json:"condition,omitempty"`
	Location  *string `json:"location,omitempty"`
	Quantity  *int    `json:"quantity,omitempty"`
	Status    *string `json:"status,omitempty"`
}

// FacilityAssetListResponse is the GET /facilities/inventory shape.
type FacilityAssetListResponse struct {
	Data       []FacilityAsset         `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// FacilityMaintenanceRequest is one maintenance request.
type FacilityMaintenanceRequest struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	FacilityID       string    `json:"facility_id"`
	RoomID           *string   `json:"room_id"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	Priority         string    `json:"priority"`
	Status           string    `json:"status"`
	ReportedByUserID string    `json:"reported_by_user_id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// FacilityMaintenanceRequestCreateRequest is the POST /facilities/maintenance body.
// The reporter is the session user, never a request field.
type FacilityMaintenanceRequestCreateRequest struct {
	FacilityID  string  `json:"facility_id"`
	RoomID      *string `json:"room_id,omitempty"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Priority    string  `json:"priority"`
}

// FacilityMaintenanceRequestUpdateRequest is the PATCH .../maintenance/{id} body.
type FacilityMaintenanceRequestUpdateRequest struct {
	Priority *string `json:"priority,omitempty"`
	Status   *string `json:"status,omitempty"`
}

// FacilityMaintenanceRequestListResponse is the GET /facilities/maintenance shape.
type FacilityMaintenanceRequestListResponse struct {
	Data       []FacilityMaintenanceRequest `json:"data"`
	Pagination identity.PaginationMeta      `json:"pagination"`
}

// FacilityStockCheck is one inventory stock check. The contract
// create request carries no discrepancy count, so a new check
// starts at zero.
type FacilityStockCheck struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	FacilityID       string    `json:"facility_id"`
	CheckedByUserID  string    `json:"checked_by_user_id"`
	CheckDate        string    `json:"check_date"`
	DiscrepancyCount int       `json:"discrepancy_count"`
	Notes            *string   `json:"notes"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// FacilityStockCheckCreateRequest is the POST /facilities/stock-checks body.
// The checker is the session user, never a request field.
type FacilityStockCheckCreateRequest struct {
	FacilityID string  `json:"facility_id"`
	CheckDate  string  `json:"check_date"`
	Notes      *string `json:"notes,omitempty"`
}

// FacilityStockCheckListResponse is the GET /facilities/stock-checks shape.
type FacilityStockCheckListResponse struct {
	Data       []FacilityStockCheck    `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// FacilityAuditEntry is one audit trail row. The service writes
// one for every booking and inventory change; rows are never
// updated or deleted by this domain.
type FacilityAuditEntry struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	ActorUserID string    `json:"actor_user_id"`
	Action      string    `json:"action"`
	FacilityID  *string   `json:"facility_id"`
	BookingID   *string   `json:"booking_id"`
	Detail      *string   `json:"detail"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// FacilityAuditEntryListResponse is the GET /facilities/audit-trail shape.
type FacilityAuditEntryListResponse struct {
	Data       []FacilityAuditEntry    `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}
