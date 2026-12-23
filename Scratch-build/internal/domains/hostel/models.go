// Data shapes for the hostel domain. DTO field names and JSON
// shapes follow api/openapi/openapi.json exactly (Phase 4,
// Hostel tag). Dates (menu_date, roll_call_date, visit_date,
// duty_date, check_date) are YYYY-MM-DD strings: the contract
// types them format date, and the database stores them as date.
package hostel

import (
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// HostelBuilding is one hostel building.
type HostelBuilding struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	CampusID     *string   `json:"campus_id"`
	Name         string    `json:"name"`
	BuildingType string    `json:"building_type"`
	Address      *string   `json:"address"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// HostelBuildingCreateRequest is the POST /hostel/buildings body.
type HostelBuildingCreateRequest struct {
	CampusID     string `json:"campus_id,omitempty"`
	Name         string `json:"name"`
	BuildingType string `json:"building_type"`
	Address      string `json:"address,omitempty"`
	// Optional: create numbered rooms and beds with the hostel.
	Floors        int `json:"floors,omitempty"`
	RoomsPerFloor int `json:"rooms_per_floor,omitempty"`
	BedsPerRoom   int `json:"beds_per_room,omitempty"`
}

// HostelBuildingUpdateRequest is the PATCH /hostel/buildings/{id} body.
type HostelBuildingUpdateRequest struct {
	Name         *string `json:"name,omitempty"`
	BuildingType *string `json:"building_type,omitempty"`
	Address      *string `json:"address,omitempty"`
	Status       *string `json:"status,omitempty"`
}

// HostelBuildingListResponse is the GET /hostel/buildings shape.
type HostelBuildingListResponse struct {
	Data       []HostelBuilding        `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelBlock is one block inside a building.
type HostelBlock struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	BuildingID string    `json:"building_id"`
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// HostelBlockCreateRequest is the POST /hostel/buildings/{id}/blocks body.
type HostelBlockCreateRequest struct {
	BuildingID string `json:"building_id"`
	Name       string `json:"name"`
}

// HostelBlockUpdateRequest is the PATCH /hostel/blocks/{id} body.
type HostelBlockUpdateRequest struct {
	Name   *string `json:"name,omitempty"`
	Status *string `json:"status,omitempty"`
}

// HostelBlockListResponse is the GET /hostel/buildings/{id}/blocks shape.
type HostelBlockListResponse struct {
	Data       []HostelBlock           `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelFloor is one floor inside a block.
type HostelFloor struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	BlockID     string    `json:"block_id"`
	FloorNumber int       `json:"floor_number"`
	Name        *string   `json:"name"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// HostelFloorCreateRequest is the POST /hostel/blocks/{id}/floors body.
type HostelFloorCreateRequest struct {
	BlockID     string `json:"block_id"`
	FloorNumber int    `json:"floor_number"`
}

// HostelFloorUpdateRequest is the PATCH /hostel/floors/{id} body.
type HostelFloorUpdateRequest struct {
	Name   *string `json:"name,omitempty"`
	Status *string `json:"status,omitempty"`
}

// HostelFloorListResponse is the GET /hostel/blocks/{id}/floors shape.
type HostelFloorListResponse struct {
	Data       []HostelFloor           `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelRoom is one room on a floor.
type HostelRoom struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	FloorID    string    `json:"floor_id"`
	RoomNumber string    `json:"room_number"`
	RoomType   string    `json:"room_type"`
	Capacity   int       `json:"capacity"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// HostelRoomCreateRequest is the POST /hostel/floors/{id}/rooms body.
type HostelRoomCreateRequest struct {
	FloorID    string `json:"floor_id"`
	RoomNumber string `json:"room_number"`
	RoomType   string `json:"room_type"`
	Capacity   int    `json:"capacity"`
}

// HostelRoomUpdateRequest is the PATCH /hostel/rooms/{id} body.
type HostelRoomUpdateRequest struct {
	RoomType *string `json:"room_type,omitempty"`
	Capacity *int    `json:"capacity,omitempty"`
	Status   *string `json:"status,omitempty"`
}

// HostelRoomListResponse is the GET /hostel/floors/{id}/rooms shape.
type HostelRoomListResponse struct {
	Data       []HostelRoom            `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelBed is one bed in a room.
type HostelBed struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	RoomID    string    `json:"room_id"`
	BedNumber string    `json:"bed_number"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// HostelBedCreateRequest is the POST /hostel/rooms/{id}/beds body.
type HostelBedCreateRequest struct {
	RoomID    string `json:"room_id"`
	BedNumber string `json:"bed_number"`
}

// HostelBedUpdateRequest is the PATCH /hostel/beds/{id} body.
type HostelBedUpdateRequest struct {
	Status *string `json:"status,omitempty"`
}

// HostelBedListResponse is the GET /hostel/rooms/{id}/beds shape.
type HostelBedListResponse struct {
	Data       []HostelBed             `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelApplication is one hostel application.
type HostelApplication struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenant_id"`
	StudentID         string    `json:"student_id"`
	AcademicYearID    string    `json:"academic_year_id"`
	BuildingID        *string   `json:"building_id"`
	PreferredRoomType *string   `json:"preferred_room_type"`
	DecisionNote      *string   `json:"decision_note"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// HostelApplicationCreateRequest is the POST /hostel/applications body.
type HostelApplicationCreateRequest struct {
	StudentID         string `json:"student_id"`
	AcademicYearID    string `json:"academic_year_id"`
	BuildingID        string `json:"building_id,omitempty"`
	PreferredRoomType string `json:"preferred_room_type,omitempty"`
}

// HostelApplicationDecideRequest is the approve/reject body.
type HostelApplicationDecideRequest struct {
	DecisionNote string `json:"decision_note,omitempty"`
}

// HostelApplicationListResponse is the GET /hostel/applications shape.
type HostelApplicationListResponse struct {
	Data       []HostelApplication     `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelAllocation is one resident allocation.
type HostelAllocation struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"tenant_id"`
	StudentID      string     `json:"student_id"`
	BedID          string     `json:"bed_id"`
	BuildingID     string     `json:"building_id"`
	RoomID         string     `json:"room_id"`
	AcademicYearID string     `json:"academic_year_id"`
	CheckInAt      *time.Time `json:"check_in_at"`
	CheckOutAt     *time.Time `json:"check_out_at"`
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// HostelAllocationCreateRequest is the POST /hostel/allocations body.
type HostelAllocationCreateRequest struct {
	StudentID      string `json:"student_id"`
	BedID          string `json:"bed_id"`
	AcademicYearID string `json:"academic_year_id"`
	// Direct gives a bed without a request: the approved application
	// is recorded in the same step. Needs hostel.application.create.
	Direct bool `json:"direct,omitempty"`
}

// HostelAllocationTransferRequest is the POST .../transfer body.
type HostelAllocationTransferRequest struct {
	Reason  string `json:"reason,omitempty"`
	ToBedID string `json:"to_bed_id"`
}

// HostelAllocationListResponse is the GET /hostel/allocations shape.
type HostelAllocationListResponse struct {
	Data       []HostelAllocation      `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelWaitlistEntry is one waitlist entry. Position is
// service-managed queue order, not a database constraint.
type HostelWaitlistEntry struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenant_id"`
	StudentID         string    `json:"student_id"`
	BuildingID        *string   `json:"building_id"`
	PreferredRoomType *string   `json:"preferred_room_type"`
	Position          int       `json:"position"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// HostelWaitlistEntryCreateRequest is the POST /hostel/waitlist body.
type HostelWaitlistEntryCreateRequest struct {
	StudentID         string `json:"student_id"`
	BuildingID        string `json:"building_id,omitempty"`
	PreferredRoomType string `json:"preferred_room_type,omitempty"`
}

// HostelWaitlistEntryListResponse is the GET /hostel/waitlist shape.
type HostelWaitlistEntryListResponse struct {
	Data       []HostelWaitlistEntry   `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelWarden is one warden or caretaker assignment.
type HostelWarden struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	UserID     string    `json:"user_id"`
	BuildingID string    `json:"building_id"`
	Role       string    `json:"role"`
	DutyPhone  *string   `json:"duty_phone"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// HostelWardenCreateRequest is the POST /hostel/wardens body.
type HostelWardenCreateRequest struct {
	UserID     string `json:"user_id"`
	BuildingID string `json:"building_id"`
	Role       string `json:"role"`
}

// HostelWardenUpdateRequest is the PATCH /hostel/wardens/{id} body.
type HostelWardenUpdateRequest struct {
	DutyPhone *string `json:"duty_phone,omitempty"`
	Role      *string `json:"role,omitempty"`
	Status    *string `json:"status,omitempty"`
}

// HostelWardenListResponse is the GET /hostel/wardens shape.
type HostelWardenListResponse struct {
	Data       []HostelWarden          `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelDutyRoster is one warden duty roster row.
type HostelDutyRoster struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	BuildingID   string    `json:"building_id"`
	WardenUserID string    `json:"warden_user_id"`
	DutyDate     string    `json:"duty_date"`
	Shift        string    `json:"shift"`
	Notes        *string   `json:"notes"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// HostelDutyRosterCreateRequest is the POST /hostel/duty-rosters body.
type HostelDutyRosterCreateRequest struct {
	BuildingID   string `json:"building_id"`
	WardenUserID string `json:"warden_user_id"`
	DutyDate     string `json:"duty_date"`
	Shift        string `json:"shift"`
}

// HostelDutyRosterListResponse is the GET /hostel/duty-rosters shape.
type HostelDutyRosterListResponse struct {
	Data       []HostelDutyRoster      `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelOutPass is one out-pass or leave request.
type HostelOutPass struct {
	ID               string     `json:"id"`
	TenantID         string     `json:"tenant_id"`
	StudentID        string     `json:"student_id"`
	AllocationID     string     `json:"allocation_id"`
	Reason           string     `json:"reason"`
	LeaveAt          time.Time  `json:"leave_at"`
	ExpectedReturnAt time.Time  `json:"expected_return_at"`
	ActualReturnAt   *time.Time `json:"actual_return_at"`
	ApprovedByUserID *string    `json:"approved_by_user_id"`
	GuardianApproved *bool      `json:"guardian_approved"`
	Status           string     `json:"status"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// HostelOutPassCreateRequest is the POST /hostel/out-passes body.
type HostelOutPassCreateRequest struct {
	StudentID        string    `json:"student_id"`
	AllocationID     string    `json:"allocation_id"`
	Reason           string    `json:"reason"`
	LeaveAt          time.Time `json:"leave_at"`
	ExpectedReturnAt time.Time `json:"expected_return_at"`
}

// HostelOutPassDecideRequest is the approve/reject body. The
// decision_note has no column on the out-pass row and is accepted
// and ignored; guardian_approved is recorded where the tenant
// requires guardian approval.
type HostelOutPassDecideRequest struct {
	DecisionNote     string `json:"decision_note,omitempty"`
	GuardianApproved *bool  `json:"guardian_approved,omitempty"`
}

// HostelOutPassListResponse is the GET /hostel/out-passes shape.
type HostelOutPassListResponse struct {
	Data       []HostelOutPass         `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelVisitor is one visitor record.
type HostelVisitor struct {
	ID           string     `json:"id"`
	TenantID     string     `json:"tenant_id"`
	StudentID    string     `json:"student_id"`
	VisitorName  string     `json:"visitor_name"`
	VisitorPhone *string    `json:"visitor_phone"`
	Relation     *string    `json:"relation"`
	VisitDate    string     `json:"visit_date"`
	Purpose      string     `json:"purpose"`
	CheckedInAt  *time.Time `json:"checked_in_at"`
	CheckedOutAt *time.Time `json:"checked_out_at"`
	Status       string     `json:"status"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// HostelVisitorCreateRequest is the POST /hostel/visitors body.
type HostelVisitorCreateRequest struct {
	StudentID    string `json:"student_id"`
	VisitorName  string `json:"visitor_name"`
	VisitorPhone string `json:"visitor_phone,omitempty"`
	Relation     string `json:"relation,omitempty"`
	VisitDate    string `json:"visit_date"`
	Purpose      string `json:"purpose"`
}

// HostelVisitorListResponse is the GET /hostel/visitors shape.
type HostelVisitorListResponse struct {
	Data       []HostelVisitor         `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelMessMenu is one mess menu for a building, date, and meal.
type HostelMessMenu struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	BuildingID string    `json:"building_id"`
	MenuDate   string    `json:"menu_date"`
	Meal       string    `json:"meal"`
	Items      []string  `json:"items"`
	Published  bool      `json:"published"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// HostelMessMenuCreateRequest is the POST /hostel/mess/menus body.
type HostelMessMenuCreateRequest struct {
	BuildingID string   `json:"building_id"`
	MenuDate   string   `json:"menu_date"`
	Meal       string   `json:"meal"`
	Items      []string `json:"items"`
}

// HostelMessMenuListResponse is the GET /hostel/mess/menus shape.
type HostelMessMenuListResponse struct {
	Data       []HostelMessMenu        `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelMealAttendance is one meal attendance mark.
type HostelMealAttendance struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	MenuID    string    `json:"menu_id"`
	StudentID string    `json:"student_id"`
	Meal      string    `json:"meal"`
	Attended  bool      `json:"attended"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// HostelMealAttendanceCreateRequest is the POST /hostel/mess/meal-attendance body.
type HostelMealAttendanceCreateRequest struct {
	MenuID    string `json:"menu_id"`
	StudentID string `json:"student_id"`
	Meal      string `json:"meal"`
	Attended  bool   `json:"attended"`
}

// HostelMealAttendanceListResponse is the GET /hostel/mess/meal-attendance shape.
type HostelMealAttendanceListResponse struct {
	Data       []HostelMealAttendance  `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelTicket is one maintenance or complaint ticket.
type HostelTicket struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	StudentID        string    `json:"student_id"`
	BuildingID       string    `json:"building_id"`
	RoomID           *string   `json:"room_id"`
	Category         string    `json:"category"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	Priority         string    `json:"priority"`
	Status           string    `json:"status"`
	AssignedToUserID *string   `json:"assigned_to_user_id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// HostelTicketCreateRequest is the POST /hostel/tickets body.
type HostelTicketCreateRequest struct {
	StudentID   string `json:"student_id"`
	BuildingID  string `json:"building_id"`
	RoomID      string `json:"room_id,omitempty"`
	Category    string `json:"category"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority,omitempty"`
}

// HostelTicketUpdateRequest is the PATCH /hostel/tickets/{id} body.
type HostelTicketUpdateRequest struct {
	AssignedToUserID *string `json:"assigned_to_user_id,omitempty"`
	Priority         *string `json:"priority,omitempty"`
	Status           *string `json:"status,omitempty"`
}

// HostelTicketTriageRequest is the POST .../triage body.
type HostelTicketTriageRequest struct {
	AssignedToUserID string `json:"assigned_to_user_id,omitempty"`
	Priority         string `json:"priority,omitempty"`
}

// HostelTicketListResponse is the GET /hostel/tickets shape.
type HostelTicketListResponse struct {
	Data       []HostelTicket          `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelRollCallRecord is one per-resident roll-call mark.
type HostelRollCallRecord struct {
	StudentID string `json:"student_id"`
	Status    string `json:"status"`
}

// HostelRollCall is one roll-call for a building, date, and session.
type HostelRollCall struct {
	ID             string                 `json:"id"`
	TenantID       string                 `json:"tenant_id"`
	BuildingID     string                 `json:"building_id"`
	RollCallDate   string                 `json:"roll_call_date"`
	Session        string                 `json:"session"`
	PresentCount   int                    `json:"present_count"`
	AbsentCount    int                    `json:"absent_count"`
	MarkedByUserID *string                `json:"marked_by_user_id"`
	Status         string                 `json:"status"`
	Records        []HostelRollCallRecord `json:"records"`
	CreatedAt      time.Time              `json:"created_at"`
	UpdatedAt      time.Time              `json:"updated_at"`
}

// HostelRollCallCreateRequest is the POST /hostel/roll-calls body.
type HostelRollCallCreateRequest struct {
	BuildingID   string                 `json:"building_id"`
	RollCallDate string                 `json:"roll_call_date"`
	Session      string                 `json:"session"`
	Records      []HostelRollCallRecord `json:"records,omitempty"`
}

// HostelRollCallListResponse is the GET /hostel/roll-calls shape.
type HostelRollCallListResponse struct {
	Data       []HostelRollCall        `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelIncident is one incident report.
type HostelIncident struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	BuildingID       string    `json:"building_id"`
	RoomID           *string   `json:"room_id"`
	StudentID        *string   `json:"student_id"`
	Title            string    `json:"title"`
	Description      string    `json:"description"`
	Severity         string    `json:"severity"`
	Status           string    `json:"status"`
	Restricted       bool      `json:"restricted"`
	ReportedByUserID string    `json:"reported_by_user_id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// HostelIncidentCreateRequest is the POST /hostel/incidents body.
type HostelIncidentCreateRequest struct {
	BuildingID  string `json:"building_id"`
	RoomID      string `json:"room_id,omitempty"`
	StudentID   string `json:"student_id,omitempty"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Severity    string `json:"severity"`
	Restricted  *bool  `json:"restricted,omitempty"`
}

// HostelIncidentUpdateRequest is the PATCH /hostel/incidents/{id} body.
type HostelIncidentUpdateRequest struct {
	Severity *string `json:"severity,omitempty"`
	Status   *string `json:"status,omitempty"`
}

// HostelIncidentListResponse is the GET /hostel/incidents shape.
type HostelIncidentListResponse struct {
	Data       []HostelIncident        `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelAsset is one hostel inventory asset.
type HostelAsset struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	BuildingID string    `json:"building_id"`
	Name       string    `json:"name"`
	Category   string    `json:"category"`
	Quantity   int       `json:"quantity"`
	Condition  string    `json:"condition"`
	Location   *string   `json:"location"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// HostelAssetCreateRequest is the POST /hostel/inventory body.
type HostelAssetCreateRequest struct {
	BuildingID string `json:"building_id"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	Quantity   int    `json:"quantity"`
}

// HostelAssetUpdateRequest is the PATCH /hostel/inventory/{id} body.
type HostelAssetUpdateRequest struct {
	Condition *string `json:"condition,omitempty"`
	Location  *string `json:"location,omitempty"`
	Quantity  *int    `json:"quantity,omitempty"`
	Status    *string `json:"status,omitempty"`
}

// HostelAssetListResponse is the GET /hostel/inventory shape.
type HostelAssetListResponse struct {
	Data       []HostelAsset           `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// HostelStockCheck is one inventory stock check.
type HostelStockCheck struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	BuildingID       string    `json:"building_id"`
	CheckedByUserID  string    `json:"checked_by_user_id"`
	CheckDate        string    `json:"check_date"`
	DiscrepancyCount int       `json:"discrepancy_count"`
	Notes            *string   `json:"notes"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// HostelStockCheckCreateRequest is the POST /hostel/stock-checks body.
type HostelStockCheckCreateRequest struct {
	BuildingID string `json:"building_id"`
	CheckDate  string `json:"check_date"`
	Notes      string `json:"notes,omitempty"`
}

// HostelStockCheckListResponse is the GET /hostel/stock-checks shape.
type HostelStockCheckListResponse struct {
	Data       []HostelStockCheck      `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}
