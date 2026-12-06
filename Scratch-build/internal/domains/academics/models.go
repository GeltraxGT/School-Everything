// Data shapes for the academics domain. DTO field names and JSON
// shapes follow api/openapi/openapi.json exactly; the database
// columns are the same shapes plus audit metadata.
//
// One structure model serves schools and higher education
// (PRODUCT_SCOPE section 2.5): kind is a single enum (grade,
// section, faculty, department, programme, course, semester,
// batch). A school grade and a university programme are rows in
// the same table, distinguished by kind and parentage, never by
// separate models.
package academics

import "time"

// StructureKind values from the contract. Schools use grade and
// section; higher education uses the rest.
const (
	KindGrade      = "grade"
	KindSection    = "section"
	KindFaculty    = "faculty"
	KindDepartment = "department"
	KindProgramme  = "programme"
	KindCourse     = "course"
	KindSemester   = "semester"
	KindBatch      = "batch"
)

// ValidKinds is the contract structure-kind enum, in contract order.
var ValidKinds = []string{
	KindGrade, KindSection, KindFaculty, KindDepartment,
	KindProgramme, KindCourse, KindSemester, KindBatch,
}

// AssignmentRole values from the contract.
const (
	RoleTeacher      = "teacher"
	RoleClassTeacher = "class_teacher"
	RoleCoordinator  = "coordinator"
	RoleAssistant    = "assistant"
)

// ValidAssignmentRoles is the contract assignment-role enum.
var ValidAssignmentRoles = []string{
	RoleTeacher, RoleClassTeacher, RoleCoordinator, RoleAssistant,
}

// AcademicStructure is one node of the tenant's academic tree: a
// grade, a section, a faculty, a department, a programme, a
// course, a semester, or a batch.
type AcademicStructure struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	Kind           string    `json:"kind"`
	Name           string    `json:"name"`
	Code           string    `json:"code"`
	AcademicYearID string    `json:"academic_year_id"`
	ParentID       *string   `json:"parent_id"`
	CampusID       *string   `json:"campus_id"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// AcademicStructureCreateRequest is the POST /structures body.
type AcademicStructureCreateRequest struct {
	Kind           string  `json:"kind"`
	Name           string  `json:"name"`
	Code           string  `json:"code"`
	AcademicYearID string  `json:"academic_year_id"`
	ParentID       *string `json:"parent_id,omitempty"`
	CampusID       *string `json:"campus_id,omitempty"`
}

// AcademicStructureUpdateRequest is the PATCH /structures body.
// Only name, code, and status are allowlisted: id, tenant_id,
// kind, and parent_id are never updatable here. Pointer fields
// distinguish an absent field from an empty one.
type AcademicStructureUpdateRequest struct {
	Name   *string `json:"name,omitempty"`
	Code   *string `json:"code,omitempty"`
	Status *string `json:"status,omitempty"`
}

// AcademicStructureListResponse is the GET /structures shape.
type AcademicStructureListResponse struct {
	Data       []AcademicStructure `json:"data"`
	Pagination PaginationMeta      `json:"pagination"`
}

// Subject is one entry of the tenant's subject and course
// catalogue. Credits are set for higher-education courses and
// null for school subjects.
type Subject struct {
	ID          string    `json:"id"`
	TenantID    string    `json:"tenant_id"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Credits     *int      `json:"credits"`
	StructureID *string   `json:"structure_id"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// SubjectCreateRequest is the POST /subjects body.
type SubjectCreateRequest struct {
	Name        string  `json:"name"`
	Code        string  `json:"code"`
	Credits     *int    `json:"credits,omitempty"`
	StructureID *string `json:"structure_id,omitempty"`
}

// SubjectListResponse is the GET /subjects shape.
type SubjectListResponse struct {
	Data       []Subject      `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// FacultyAssignment assigns one staff account to a structure and
// optionally one subject, for one academic year.
type FacultyAssignment struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	StaffUserID    string    `json:"staff_user_id"`
	StructureID    string    `json:"structure_id"`
	SubjectID      *string   `json:"subject_id"`
	Role           string    `json:"role"`
	AcademicYearID string    `json:"academic_year_id"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// FacultyAssignmentCreateRequest is the POST /assignments body.
type FacultyAssignmentCreateRequest struct {
	StaffUserID    string  `json:"staff_user_id"`
	StructureID    string  `json:"structure_id"`
	SubjectID      *string `json:"subject_id,omitempty"`
	Role           string  `json:"role"`
	AcademicYearID string  `json:"academic_year_id"`
}

// FacultyAssignmentListResponse is the GET /assignments shape.
type FacultyAssignmentListResponse struct {
	Data       []FacultyAssignment `json:"data"`
	Pagination PaginationMeta      `json:"pagination"`
}

// RosterEntry is one student's membership of a structure roster
// for one academic year. The year is inherited from the structure:
// the roster-add request carries no academic year of its own.
type RosterEntry struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"tenant_id"`
	StructureID    string    `json:"structure_id"`
	StudentID      string    `json:"student_id"`
	AcademicYearID string    `json:"academic_year_id"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// RosterAddRequest is the POST /structures/{id}/roster body.
type RosterAddRequest struct {
	StudentIDs []string `json:"student_ids"`
}

// RosterListResponse is the roster GET and POST shape.
type RosterListResponse struct {
	Data       []RosterEntry  `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// PaginationMeta follows the contract PaginationMeta shape.
type PaginationMeta struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}
