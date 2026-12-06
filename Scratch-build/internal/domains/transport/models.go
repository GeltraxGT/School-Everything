// Data shapes for the transport domain. DTO field names and JSON
// shapes follow api/openapi/openapi.json exactly (Phase 4,
// Transport tag, v0.4.0-phase4). The tenant comes from the
// session, never from a request field (ADR-011). Date-only fields
// are YYYY-MM-DD strings, per the contract.
package transport

import (
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// Route is one transport route.
type Route struct {
	ID                       string    `json:"id"`
	TenantID                 string    `json:"tenant_id"`
	Name                     string    `json:"name"`
	Code                     string    `json:"code"`
	StartPoint               string    `json:"start_point"`
	EndPoint                 string    `json:"end_point"`
	EstimatedDurationMinutes *int      `json:"estimated_duration_minutes"`
	Status                   string    `json:"status"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
}

// RouteCreateRequest is the POST /transport/routes body.
type RouteCreateRequest struct {
	Name                     string `json:"name"`
	Code                     string `json:"code"`
	StartPoint               string `json:"start_point"`
	EndPoint                 string `json:"end_point"`
	EstimatedDurationMinutes *int   `json:"estimated_duration_minutes,omitempty"`
}

// RouteUpdateRequest is the PATCH /transport/routes/{id} body.
type RouteUpdateRequest struct {
	Name                     *string `json:"name,omitempty"`
	StartPoint               *string `json:"start_point,omitempty"`
	EndPoint                 *string `json:"end_point,omitempty"`
	EstimatedDurationMinutes *int    `json:"estimated_duration_minutes,omitempty"`
	Status                   *string `json:"status,omitempty"`
}

// RouteListResponse is the GET /transport/routes shape.
type RouteListResponse struct {
	Data       []Route                 `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// Stop is one stop on a route, in sequence order.
type Stop struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	RouteID    string    `json:"route_id"`
	Name       string    `json:"name"`
	Sequence   int       `json:"sequence"`
	Latitude   *float64  `json:"latitude"`
	Longitude  *float64  `json:"longitude"`
	PickupTime *string   `json:"pickup_time"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// StopCreateRequest is the POST /transport/routes/{id}/stops body.
type StopCreateRequest struct {
	RouteID    string   `json:"route_id"`
	Name       string   `json:"name"`
	Sequence   int      `json:"sequence"`
	Latitude   *float64 `json:"latitude,omitempty"`
	Longitude  *float64 `json:"longitude,omitempty"`
	PickupTime *string  `json:"pickup_time,omitempty"`
}

// StopUpdateRequest is the PATCH /transport/stops/{id} body.
type StopUpdateRequest struct {
	Name       *string  `json:"name,omitempty"`
	Sequence   *int     `json:"sequence,omitempty"`
	Latitude   *float64 `json:"latitude,omitempty"`
	Longitude  *float64 `json:"longitude,omitempty"`
	PickupTime *string  `json:"pickup_time,omitempty"`
}

// StopListResponse is the GET .../stops shape.
type StopListResponse struct {
	Data       []Stop                  `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// Vehicle is one vehicle.
type Vehicle struct {
	ID                 string    `json:"id"`
	TenantID           string    `json:"tenant_id"`
	RegistrationNumber string    `json:"registration_number"`
	VehicleType        string    `json:"vehicle_type"`
	FuelType           *string   `json:"fuel_type"`
	Capacity           int       `json:"capacity"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// VehicleCreateRequest is the POST /transport/vehicles body.
type VehicleCreateRequest struct {
	RegistrationNumber string  `json:"registration_number"`
	VehicleType        string  `json:"vehicle_type"`
	FuelType           *string `json:"fuel_type,omitempty"`
	Capacity           int     `json:"capacity"`
}

// VehicleUpdateRequest is the PATCH /transport/vehicles/{id} body.
type VehicleUpdateRequest struct {
	Capacity *int    `json:"capacity,omitempty"`
	FuelType *string `json:"fuel_type,omitempty"`
	Status   *string `json:"status,omitempty"`
}

// VehicleListResponse is the GET /transport/vehicles shape.
type VehicleListResponse struct {
	Data       []Vehicle               `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// VehicleDocument is one document for a vehicle.
type VehicleDocument struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	VehicleID      string    `json:"vehicle_id"`
	DocumentType   string    `json:"document_type"`
	DocumentNumber string    `json:"document_number"`
	IssuedAt       *string   `json:"issued_at"`
	ExpiresAt      string    `json:"expires_at"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// VehicleDocumentCreateRequest is the POST .../vehicles/{id}/documents body.
type VehicleDocumentCreateRequest struct {
	VehicleID      string  `json:"vehicle_id"`
	DocumentType   string  `json:"document_type"`
	DocumentNumber string  `json:"document_number"`
	IssuedAt       *string `json:"issued_at,omitempty"`
	ExpiresAt      string  `json:"expires_at"`
}

// VehicleDocumentListResponse is the GET .../documents shape and
// the GET /transport/maintenance-reminders shape.
type VehicleDocumentListResponse struct {
	Data       []VehicleDocument       `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// Driver is one driver, linked to a global user.
type Driver struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	UserID           string    `json:"user_id"`
	LicenceNumber    string    `json:"licence_number"`
	LicenceExpiresAt string    `json:"licence_expires_at"`
	Phone            *string   `json:"phone"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// DriverCreateRequest is the POST /transport/drivers body.
type DriverCreateRequest struct {
	UserID           string  `json:"user_id"`
	LicenceNumber    string  `json:"licence_number"`
	LicenceExpiresAt string  `json:"licence_expires_at"`
	Phone            *string `json:"phone,omitempty"`
}

// DriverUpdateRequest is the PATCH /transport/drivers/{id} body.
type DriverUpdateRequest struct {
	LicenceNumber    *string `json:"licence_number,omitempty"`
	LicenceExpiresAt *string `json:"licence_expires_at,omitempty"`
	Phone            *string `json:"phone,omitempty"`
	Status           *string `json:"status,omitempty"`
}

// DriverListResponse is the GET /transport/drivers shape.
type DriverListResponse struct {
	Data       []Driver                `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// Attendant is one attendant, linked to a global user.
type Attendant struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	UserID    string    `json:"user_id"`
	Phone     *string   `json:"phone"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// AttendantCreateRequest is the POST /transport/attendants body.
type AttendantCreateRequest struct {
	UserID string  `json:"user_id"`
	Phone  *string `json:"phone,omitempty"`
}

// AttendantUpdateRequest is the PATCH /transport/attendants/{id} body.
type AttendantUpdateRequest struct {
	Phone  *string `json:"phone,omitempty"`
	Status *string `json:"status,omitempty"`
}

// AttendantListResponse is the GET /transport/attendants shape.
type AttendantListResponse struct {
	Data       []Attendant             `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// Assignment maps a student to a route and stop for one academic
// year. A trip is a pickup or drop leg of an assignment; its
// latest state lives here as PickupStatus and DropStatus, per
// migration 0014. There is no separate trips table.
type Assignment struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	StudentID      string    `json:"student_id"`
	RouteID        string    `json:"route_id"`
	StopID         string    `json:"stop_id"`
	AcademicYearID string    `json:"academic_year_id"`
	VehicleID      *string   `json:"vehicle_id"`
	Status         string    `json:"status"`
	PickupStatus   string    `json:"pickup_status"`
	DropStatus     string    `json:"drop_status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// AssignmentCreateRequest is the POST /transport/assignments body.
type AssignmentCreateRequest struct {
	StudentID      string `json:"student_id"`
	RouteID        string `json:"route_id"`
	StopID         string `json:"stop_id"`
	AcademicYearID string `json:"academic_year_id"`
}

// AssignmentUpdateRequest is the PATCH /transport/assignments/{id} body.
type AssignmentUpdateRequest struct {
	RouteID   *string `json:"route_id,omitempty"`
	StopID    *string `json:"stop_id,omitempty"`
	VehicleID *string `json:"vehicle_id,omitempty"`
	Status    *string `json:"status,omitempty"`
}

// AssignmentListResponse is the GET /transport/assignments shape.
type AssignmentListResponse struct {
	Data       []Assignment            `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// PickupRequest is the POST .../assignments/{id}/pickup body.
type PickupRequest struct {
	Status     string     `json:"status"`
	RecordedAt *time.Time `json:"recorded_at,omitempty"`
}

// DropRequest is the POST .../assignments/{id}/drop body.
type DropRequest struct {
	Status     string     `json:"status"`
	RecordedAt *time.Time `json:"recorded_at,omitempty"`
}
