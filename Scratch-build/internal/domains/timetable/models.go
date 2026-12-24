// Package timetable owns timetable slots, room and lab allocations
// for academic slots, substitution records, and conflict detection.
// It follows api/openapi/openapi.json version 0.2.0-phase2 and the
// timetable events in api/events/.
//
// Tenant resolution comes from the authenticated session, never
// from a header or a request field (ADR-011). Every query filters
// on tenant_id at the repository boundary. A slot either performs
// its effect or returns an error, never placeholder success
// (ADR-013).
//
// Conflict scope: teacher, room, and structure (section) overlap
// on the same day of week at overlapping HH:MM times, inside one
// tenant. Cancelled slots do not conflict. The check is not scoped
// by academic year or term, because the contract conflict-check
// request carries no academic year or term field.
package timetable

import "time"

// TimetableSlot is one recurring weekly slot, per the contract
// TimetableSlot schema. starts_at and ends_at are HH:MM text.
type TimetableSlot struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	StructureID    string    `json:"structure_id"`
	SubjectID      string    `json:"subject_id"`
	StaffUserID    string    `json:"staff_user_id"`
	DayOfWeek      int       `json:"day_of_week"`
	StartsAt       string    `json:"starts_at"`
	EndsAt         string    `json:"ends_at"`
	Room           string    `json:"room"`
	Status         string    `json:"status"`
	TermID         *string   `json:"term_id"`
	AcademicYearID string    `json:"academic_year_id"`
}

// PaginationMeta follows the contract PaginationMeta shape.
type PaginationMeta struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

// TimetableSlotListResponse is the GET /api/v1/timetable shape.
type TimetableSlotListResponse struct {
	Data       []TimetableSlot `json:"data"`
	Pagination PaginationMeta  `json:"pagination"`
}

// StudentTimetableSlot is one weekly period of a student's class.
// It carries names, not staff or subject ids: the reader is a
// parent or student, who may not look those ids up.
type StudentTimetableSlot struct {
	ID          string `json:"id"`
	DayOfWeek   int    `json:"day_of_week"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
	SubjectName string `json:"subject_name"`
	TeacherName string `json:"teacher_name"`
	Room        string `json:"room"`
}

// StudentTimetableResponse is the
// GET /api/v1/timetable/students/{studentId} shape.
type StudentTimetableResponse struct {
	StudentID string                 `json:"student_id"`
	ClassName string                 `json:"class_name"`
	Data      []StudentTimetableSlot `json:"data"`
}

// TimetableSlotCreateRequest is the POST /api/v1/timetable/slots body.
type TimetableSlotCreateRequest struct {
	StructureID    string  `json:"structure_id"`
	SubjectID      string  `json:"subject_id"`
	StaffUserID    string  `json:"staff_user_id"`
	DayOfWeek      int     `json:"day_of_week"`
	StartsAt       string  `json:"starts_at"`
	EndsAt         string  `json:"ends_at"`
	Room           string  `json:"room,omitempty"`
	TermID         *string `json:"term_id,omitempty"`
	AcademicYearID string  `json:"academic_year_id"`
}

// TimetableSlotUpdateRequest is the PATCH slot body. Only the
// allowlisted fields here are updatable; id, tenant_id,
// structure_id, and academic_year_id are never updatable.
type TimetableSlotUpdateRequest struct {
	DayOfWeek   *int    `json:"day_of_week,omitempty"`
	StartsAt    *string `json:"starts_at,omitempty"`
	EndsAt      *string `json:"ends_at,omitempty"`
	Room        *string `json:"room,omitempty"`
	StaffUserID *string `json:"staff_user_id,omitempty"`
	SubjectID   *string `json:"subject_id,omitempty"`
	Status      *string `json:"status,omitempty"`
}

// TimetableConflict is one detected conflict, per the contract.
type TimetableConflict struct {
	ConflictType string  `json:"conflict_type"`
	Message      string  `json:"message"`
	SlotID       *string `json:"slot_id,omitempty"`
}

// TimetableConflictCheckRequest is the POST /timetable/conflicts body.
type TimetableConflictCheckRequest struct {
	StructureID   string  `json:"structure_id"`
	StaffUserID   string  `json:"staff_user_id"`
	DayOfWeek     int     `json:"day_of_week"`
	StartsAt      string  `json:"starts_at"`
	EndsAt        string  `json:"ends_at"`
	Room          string  `json:"room,omitempty"`
	ExcludeSlotID *string `json:"exclude_slot_id,omitempty"`
}

// TimetableConflictListResponse is the conflict check result.
type TimetableConflictListResponse struct {
	Data        []TimetableConflict `json:"data"`
	HasConflict bool                `json:"has_conflict"`
}

// Substitution is one substitution record, per the contract.
type Substitution struct {
	ID                    string    `json:"id"`
	TenantID              string    `json:"tenant_id"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
	SlotID                string    `json:"slot_id"`
	AbsentStaffUserID     string    `json:"absent_staff_user_id"`
	SubstituteStaffUserID string    `json:"substitute_staff_user_id"`
	Date                  string    `json:"date"`
	Status                string    `json:"status"`
	ApprovedByUserID      *string   `json:"approved_by_user_id"`
}

// SubstitutionListResponse is the GET substitutions shape.
type SubstitutionListResponse struct {
	Data       []Substitution `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// SubstitutionCreateRequest is the POST substitutions body.
type SubstitutionCreateRequest struct {
	SlotID                string `json:"slot_id"`
	AbsentStaffUserID     string `json:"absent_staff_user_id"`
	SubstituteStaffUserID string `json:"substitute_staff_user_id"`
	Date                  string `json:"date"`
}

// SubstitutionApproveRequest is the approve/reject body.
type SubstitutionApproveRequest struct {
	Decision string `json:"decision"`
}
