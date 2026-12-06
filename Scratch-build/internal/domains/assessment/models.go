// Data shapes for the assessment domain. DTO field names and JSON
// shapes follow api/openapi/openapi.json exactly. One marks model
// covers teacher-created tests and formal exams (ADR-012): kind
// distinguishes them, the storage and lifecycle are shared. Absent
// stays distinct from zero: a Mark carries a status (present,
// absent, excused) and Marks is nil whenever the status is not
// present.
package assessment

import (
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// AssessmentStatus values. The lifecycle is draft -> marks_open ->
// moderated -> approved -> published; a correction after
// publication moves a published assessment to corrected.
const (
	StatusDraft     = "draft"
	StatusMarksOpen = "marks_open"
	StatusModerated = "moderated"
	StatusApproved  = "approved"
	StatusPublished = "published"
	StatusCorrected = "corrected"
)

// MarkStatus values. Excused is a stored state for a mark excused
// from the assessment; entry and correction requests express
// present/absent only, and excused is set by a future
// attendance-driven excuse flow.
const (
	MarkPresent = "present"
	MarkAbsent  = "absent"
	MarkExcused = "excused"
)

// AssessmentKind values. Teacher-created tests and formal exams
// share this one model; kind is a label, not a second system.
const (
	KindTest      = "test"
	KindExam      = "exam"
	KindPractical = "practical"
	KindInternal  = "internal"
)

// GradeBoundary is one grade boundary inside a grading scheme.
type GradeBoundary struct {
	Grade         string  `json:"grade"`
	MinPercentage float64 `json:"min_percentage"`
	MaxPercentage float64 `json:"max_percentage"`
}

// GradingScheme is a tenant grading scheme.
type GradingScheme struct {
	ID             string          `json:"id"`
	TenantID       string          `json:"tenant_id"`
	Name           string          `json:"name"`
	Boundaries     []GradeBoundary `json:"boundaries"`
	PassPercentage float64         `json:"pass_percentage"`
	AcademicYearID string          `json:"academic_year_id"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// GradingSchemeCreateRequest is the POST /grading-schemes body.
type GradingSchemeCreateRequest struct {
	Name           string          `json:"name"`
	Boundaries     []GradeBoundary `json:"boundaries"`
	PassPercentage float64         `json:"pass_percentage"`
	AcademicYearID string          `json:"academic_year_id"`
}

// GradingSchemeListResponse is the GET /grading-schemes shape.
type GradingSchemeListResponse struct {
	Data       []GradingScheme         `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// Assessment is one test or exam on the single marks model.
type Assessment struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	Title           string    `json:"title"`
	Kind            string    `json:"kind"`
	SubjectID       string    `json:"subject_id"`
	StructureID     string    `json:"structure_id"`
	TermID          *string   `json:"term_id"`
	GradingSchemeID *string   `json:"grading_scheme_id,omitempty"`
	MaxMarks        float64   `json:"max_marks"`
	Weightage       *float64  `json:"weightage,omitempty"`
	HeldOn          string    `json:"held_on"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// AssessmentCreateRequest is the POST /assessments body.
type AssessmentCreateRequest struct {
	Title           string   `json:"title"`
	Kind            string   `json:"kind"`
	SubjectID       string   `json:"subject_id"`
	StructureID     string   `json:"structure_id"`
	TermID          *string  `json:"term_id,omitempty"`
	GradingSchemeID *string  `json:"grading_scheme_id,omitempty"`
	MaxMarks        float64  `json:"max_marks"`
	Weightage       *float64 `json:"weightage,omitempty"`
	HeldOn          string   `json:"held_on"`
}

// AssessmentUpdateRequest is the PATCH /assessments/{id} body.
// Allowlisted fields only: id, tenant_id, kind, subject_id, and
// structure_id are never updatable here.
type AssessmentUpdateRequest struct {
	Title     *string  `json:"title,omitempty"`
	HeldOn    *string  `json:"held_on,omitempty"`
	MaxMarks  *float64 `json:"max_marks,omitempty"`
	Weightage *float64 `json:"weightage,omitempty"`
	Status    *string  `json:"status,omitempty"`
}

// AssessmentListResponse is the GET /assessments shape.
type AssessmentListResponse struct {
	Data       []Assessment            `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// MarkEntry is one entry in a marks-entry request.
type MarkEntry struct {
	StudentID string   `json:"student_id"`
	Marks     *float64 `json:"marks,omitempty"`
	Absent    bool     `json:"absent,omitempty"`
}

// MarkEntryRequest is the POST /assessments/{id}/marks body.
// Resubmitting replaces the assessment marks for the students
// listed; one entry per student.
type MarkEntryRequest struct {
	Marks []MarkEntry `json:"marks"`
}

// Mark is one student's mark for one assessment. Marks is nil
// when the student was absent or excused, never zero for absence.
type Mark struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenant_id"`
	AssessmentID      string    `json:"assessment_id"`
	StudentID         string    `json:"student_id"`
	Marks             *float64  `json:"marks"`
	Absent            bool      `json:"absent"`
	Grade             *string   `json:"grade"`
	ModeratedByUserID *string   `json:"moderated_by_user_id"`
	Corrected         bool      `json:"corrected"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// MarkListResponse is the GET /assessments/{id}/marks shape.
type MarkListResponse struct {
	Data       []Mark                  `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// MarkCorrectRequest is the POST /marks/{id}/correct body. The
// previous value stays in the correction history; the mark is
// flagged corrected.
type MarkCorrectRequest struct {
	Marks  *float64 `json:"marks,omitempty"`
	Absent bool     `json:"absent,omitempty"`
	Reason string   `json:"reason"`
}

// MarkCorrection is one row of correction history.
type MarkCorrection struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenant_id"`
	MarkID            string    `json:"mark_id"`
	AssessmentID      string    `json:"assessment_id"`
	StudentID         string    `json:"student_id"`
	PreviousMarks     *float64  `json:"previous_marks"`
	PreviousStatus    string    `json:"previous_status"`
	NewMarks          *float64  `json:"new_marks"`
	NewStatus         string    `json:"new_status"`
	Reason            string    `json:"reason"`
	CorrectedByUserID string    `json:"corrected_by_user_id"`
	CreatedAt         time.Time `json:"created_at"`
}

// ReportCard is one student's card for one term. Only published
// assessments appear. Rank is competition rank within the
// structure for the term: ties share a rank.
type ReportCard struct {
	StudentID         string   `json:"student_id"`
	TermID            string   `json:"term_id"`
	Assessments       []Mark   `json:"assessments"`
	OverallPercentage *float64 `json:"overall_percentage"`
	OverallGrade      *string  `json:"overall_grade"`
	Rank              *int     `json:"rank"`
}

// ReportCardListResponse is the GET /report-cards shape.
type ReportCardListResponse struct {
	Data       []ReportCard            `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// TranscriptAssessment is one published assessment on a transcript.
type TranscriptAssessment struct {
	AssessmentID string   `json:"assessment_id"`
	SubjectID    string   `json:"subject_id"`
	Title        string   `json:"title"`
	MaxMarks     float64  `json:"max_marks"`
	Marks        *float64 `json:"marks"`
	Grade        *string  `json:"grade"`
	Absent       bool     `json:"absent"`
}

// Transcript is one student's transcript for one academic year.
// Only published assessments appear; unpublished marks are never
// exposed here.
type Transcript struct {
	StudentID         string                 `json:"student_id"`
	AcademicYearID    string                 `json:"academic_year_id"`
	Assessments       []TranscriptAssessment `json:"assessments"`
	OverallPercentage *float64               `json:"overall_percentage"`
	OverallGrade      *string                `json:"overall_grade"`
}
