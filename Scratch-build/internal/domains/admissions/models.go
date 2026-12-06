// Data shapes for the admissions domain. It owns enquiries,
// applications, review and admission decisions, and enrollment.
// Enrollment creates the student record through the students
// domain interface (DOMAIN_MAP section 3.3): this package never
// writes to students tables directly. DTO field names and JSON
// shapes follow api/openapi/openapi.json exactly.
package admissions

import "time"

// PaginationMeta follows the contract PaginationMeta shape.
type PaginationMeta struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

// Application is one admission application.
type Application struct {
	ID                     string     `json:"id"`
	TenantID               string     `json:"tenant_id"`
	EnquiryID              *string    `json:"enquiry_id,omitempty"`
	ApplicantFirstName     string     `json:"applicant_first_name"`
	ApplicantLastName      string     `json:"applicant_last_name"`
	DateOfBirth            string     `json:"date_of_birth"`
	ApplyingForStructureID string     `json:"applying_for_structure_id"`
	AcademicYearID         string     `json:"academic_year_id"`
	Status                 string     `json:"status"`
	ReviewNotes            *string    `json:"review_notes,omitempty"`
	DecidedAt              *time.Time `json:"decided_at"`
	DecidedByUserID        *string    `json:"decided_by_user_id"`
	StudentID              *string    `json:"student_id"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

// ApplicationCreateRequest is the POST /admissions/applications body.
type ApplicationCreateRequest struct {
	ApplicantFirstName     string   `json:"applicant_first_name"`
	ApplicantLastName      string   `json:"applicant_last_name"`
	DateOfBirth            string   `json:"date_of_birth"`
	ApplyingForStructureID string   `json:"applying_for_structure_id"`
	AcademicYearID         string   `json:"academic_year_id"`
	EnquiryID              *string  `json:"enquiry_id,omitempty"`
	GuardianIDs            []string `json:"guardian_ids,omitempty"`
}

// ApplicationReviewRequest is the POST .../review body.
type ApplicationReviewRequest struct {
	Notes *string `json:"notes,omitempty"`
}

// ApplicationDecideRequest is the POST .../decide body.
type ApplicationDecideRequest struct {
	Decision string  `json:"decision"`
	Notes    *string `json:"notes,omitempty"`
}

// ApplicationEnrollRequest is the POST .../enroll body. With no
// student_id a new student record is created from the application;
// with one, that existing record is linked instead.
type ApplicationEnrollRequest struct {
	StudentID   *string  `json:"student_id,omitempty"`
	GuardianIDs []string `json:"guardian_ids,omitempty"`
}

// ApplicationListResponse is the GET /admissions/applications shape.
type ApplicationListResponse struct {
	Data       []Application  `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// Enquiry is one admission enquiry.
type Enquiry struct {
	ID                     string    `json:"id"`
	TenantID               string    `json:"tenant_id"`
	EnquirerName           string    `json:"enquirer_name"`
	EnquirerPhone          *string   `json:"enquirer_phone,omitempty"`
	ApplyingForStructureID string    `json:"applying_for_structure_id"`
	AcademicYearID         string    `json:"academic_year_id"`
	Notes                  *string   `json:"notes,omitempty"`
	Status                 string    `json:"status"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

// EnquiryCreateRequest is the POST /admissions/enquiries body.
type EnquiryCreateRequest struct {
	EnquirerName           string  `json:"enquirer_name"`
	EnquirerPhone          *string `json:"enquirer_phone,omitempty"`
	ApplyingForStructureID string  `json:"applying_for_structure_id"`
	AcademicYearID         string  `json:"academic_year_id"`
	Notes                  *string `json:"notes,omitempty"`
}

// EnquiryListResponse is the GET /admissions/enquiries shape.
type EnquiryListResponse struct {
	Data       []Enquiry      `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}
