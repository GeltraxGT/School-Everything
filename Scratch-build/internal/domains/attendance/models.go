// Package attendance owns attendance sessions, student attendance
// records, summaries, and correction requests with approval trails.
// It follows api/openapi/openapi.json version 0.2.0-phase2 and the
// attendance events in api/events/.
//
// Tenant resolution comes from the authenticated session, never
// from a header or a request field (ADR-011). Every query filters
// on tenant_id at the repository boundary. Corrections never edit
// a record directly: approval applies them, and the approval trail
// is stored (ADR-013).
//
// Sessions are tied to timetable slots where one exists. The
// attendance service never reads timetable tables directly; it
// validates a slot reference through the timetable service
// interface when one is wired. Without a roster (academics is a
// sibling Phase 2 unit) a summary counts only sessions where the
// student has a record: a missing record is distinct from absent,
// per the contract, so unmarked sessions are not counted.
package attendance

import "time"

// AttendanceSession is one attendance session, per the contract.
type AttendanceSession struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	StructureID     string    `json:"structure_id"`
	TimetableSlotID *string   `json:"timetable_slot_id"`
	Date            string    `json:"date"`
	StartsAt        string    `json:"starts_at"`
	Status          string    `json:"status"`
	MarkedByUserID  *string   `json:"marked_by_user_id"`
}

// PaginationMeta follows the contract PaginationMeta shape.
type PaginationMeta struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

// AttendanceSessionListResponse is the GET sessions shape.
type AttendanceSessionListResponse struct {
	Data       []AttendanceSession `json:"data"`
	Pagination PaginationMeta      `json:"pagination"`
}

// AttendanceSessionCreateRequest is the POST sessions body.
type AttendanceSessionCreateRequest struct {
	StructureID     string  `json:"structure_id"`
	TimetableSlotID *string `json:"timetable_slot_id,omitempty"`
	Date            string  `json:"date"`
	StartsAt        string  `json:"starts_at"`
}

// AttendanceRecord is one student's record in a session.
type AttendanceRecord struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	SessionID      string    `json:"session_id"`
	StudentID      string    `json:"student_id"`
	Status         string    `json:"status"`
	Note           string    `json:"note,omitempty"`
	MarkedByUserID *string   `json:"marked_by_user_id"`
	MarkedAt       time.Time `json:"marked_at"`
}

// AttendanceRecordListResponse is the mark and records shape.
type AttendanceRecordListResponse struct {
	Data       []AttendanceRecord `json:"data"`
	Pagination PaginationMeta     `json:"pagination"`
}

// AttendanceMarkRecord is one record inside a mark request.
type AttendanceMarkRecord struct {
	StudentID string `json:"student_id"`
	Status    string `json:"status"`
	Note      string `json:"note,omitempty"`
}

// AttendanceMarkRequest is the POST mark body. Resubmitting
// replaces the session marks.
type AttendanceMarkRequest struct {
	Records []AttendanceMarkRecord `json:"records"`
}

// AttendanceSummary is the derived per-student summary. Percentages
// are derived from records, never stored.
type AttendanceSummary struct {
	StudentID            string   `json:"student_id"`
	From                 string   `json:"from"`
	To                   string   `json:"to"`
	TotalSessions        int      `json:"total_sessions"`
	Present              int      `json:"present"`
	Absent               int      `json:"absent"`
	Late                 int      `json:"late"`
	Excused              int      `json:"excused"`
	AttendancePercentage *float64 `json:"attendance_percentage"`
}

// AttendanceCorrection is one correction request, per the contract.
type AttendanceCorrection struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenant_id"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
	SessionID         string    `json:"session_id"`
	StudentID         string    `json:"student_id"`
	RequestedStatus   string    `json:"requested_status"`
	Reason            string    `json:"reason"`
	Status            string    `json:"status"`
	RequestedByUserID string    `json:"requested_by_user_id"`
	DecidedByUserID   *string   `json:"decided_by_user_id"`
}

// AttendanceCorrectionListResponse is the GET corrections shape.
type AttendanceCorrectionListResponse struct {
	Data       []AttendanceCorrection `json:"data"`
	Pagination PaginationMeta         `json:"pagination"`
}

// AttendanceCorrectionCreateRequest is the POST corrections body.
type AttendanceCorrectionCreateRequest struct {
	SessionID       string `json:"session_id"`
	StudentID       string `json:"student_id"`
	RequestedStatus string `json:"requested_status"`
	Reason          string `json:"reason"`
}

// AttendanceCorrectionApproveRequest is the approve/reject body.
type AttendanceCorrectionApproveRequest struct {
	Decision string `json:"decision"`
}
