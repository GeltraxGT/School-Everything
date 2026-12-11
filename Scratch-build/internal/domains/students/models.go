// Data shapes for the students domain, which also owns guardians
// in this slice: the brief gives this unit the students and
// admissions paths only, and guardians live with the students they
// link to. DTO field names and JSON shapes follow
// api/openapi/openapi.json exactly; database columns are the same
// shapes plus audit metadata. A guardian may link to several
// children and a student may have several guardians; the link is
// one GuardianRelationship row per guardian-student pair.
package students

import "time"

// PaginationMeta follows the contract PaginationMeta shape.
type PaginationMeta struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalItems int `json:"total_items"`
	TotalPages int `json:"total_pages"`
}

// Student is one enrolled student record.
type Student struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	UserID           *string   `json:"user_id,omitempty"`
	ApplicationID    *string   `json:"application_id,omitempty"`
	AdmissionNumber  string    `json:"admission_number"`
	FirstName        string    `json:"first_name"`
	LastName         string    `json:"last_name"`
	DateOfBirth      string    `json:"date_of_birth"`
	StructureID      string    `json:"structure_id"`
	AcademicYearID   string    `json:"academic_year_id"`
	CampusID         *string   `json:"campus_id,omitempty"`
	RollNumber       *string   `json:"roll_number,omitempty"`
	EnrollmentStatus string    `json:"enrollment_status"`
	Residency        string    `json:"residency"` // day_scholar | hosteller
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// StudentCreateRequest is the POST /students body.
type StudentCreateRequest struct {
	FirstName       string   `json:"first_name"`
	LastName        string   `json:"last_name"`
	DateOfBirth     string   `json:"date_of_birth"`
	AdmissionNumber string   `json:"admission_number"`
	StructureID     string   `json:"structure_id"`
	AcademicYearID  string   `json:"academic_year_id"`
	CampusID        *string  `json:"campus_id,omitempty"`
	UserID          *string  `json:"user_id,omitempty"`
	ApplicationID   *string  `json:"application_id,omitempty"`
	GuardianIDs     []string `json:"guardian_ids,omitempty"`
	Residency       *string  `json:"residency,omitempty"` // default day_scholar
}

// StudentUpdateRequest is the PATCH /students/{id} body. Only the
// allowlisted fields may change here; id, tenant_id,
// admission_number, and enrollment_status are never updatable
// through it. Pointers distinguish an omitted field from an
// explicitly empty one; an empty campus_id clears the campus.
type StudentUpdateRequest struct {
	FirstName   *string `json:"first_name,omitempty"`
	LastName    *string `json:"last_name,omitempty"`
	CampusID    *string `json:"campus_id,omitempty"`
	RollNumber  *string `json:"roll_number,omitempty"`
	StructureID *string `json:"structure_id,omitempty"`
	Residency   *string `json:"residency,omitempty"`
}

// StudentFilter narrows GET /students. Empty fields do not filter.
type StudentFilter struct {
	StructureID      string
	AcademicYearID   string
	EnrollmentStatus string
	Residency        string
}

// StudentListResponse is the GET /students shape.
type StudentListResponse struct {
	Data       []Student      `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// StudentConsent is one consent record for a student.
type StudentConsent struct {
	ID                  string    `json:"id"`
	TenantID            string    `json:"tenant_id"`
	StudentID           string    `json:"student_id"`
	ConsentType         string    `json:"consent_type"`
	Granted             bool      `json:"granted"`
	GrantedAt           time.Time `json:"granted_at"`
	GrantedByGuardianID *string   `json:"granted_by_guardian_id,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// StudentConsentUpdateRequest is the PATCH /students/{id}/consent
// body. Granted is a pointer because false is a meaningful value,
// not an omission.
type StudentConsentUpdateRequest struct {
	ConsentType string  `json:"consent_type"`
	Granted     *bool   `json:"granted"`
	GuardianID  *string `json:"guardian_id,omitempty"`
}

// StudentConsentListResponse is the GET /students/{id}/consent shape.
type StudentConsentListResponse struct {
	Data       []StudentConsent `json:"data"`
	Pagination PaginationMeta   `json:"pagination"`
}

// StudentPromoteRequest is the POST /students/{id}/promote body.
type StudentPromoteRequest struct {
	ToStructureID    string `json:"to_structure_id"`
	ToAcademicYearID string `json:"to_academic_year_id"`
	EffectiveOn      string `json:"effective_on"`
}

// StudentTransferRequest is the POST /students/{id}/transfer body.
type StudentTransferRequest struct {
	ToStructureID string  `json:"to_structure_id"`
	ToCampusID    *string `json:"to_campus_id,omitempty"`
	Reason        string  `json:"reason"`
	EffectiveOn   string  `json:"effective_on"`
}

// StudentWithdrawRequest is the POST /students/{id}/withdraw body.
type StudentWithdrawRequest struct {
	Reason      string `json:"reason"`
	EffectiveOn string `json:"effective_on"`
}

// Guardian is one guardian profile.
type Guardian struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenant_id"`
	UserID            *string   `json:"user_id,omitempty"`
	FirstName         string    `json:"first_name"`
	LastName          string    `json:"last_name"`
	Email             *string   `json:"email,omitempty"`
	Phone             *string   `json:"phone,omitempty"`
	EmergencyPriority *int      `json:"emergency_priority,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// GuardianCreateRequest is the POST /guardians body.
type GuardianCreateRequest struct {
	FirstName         string  `json:"first_name"`
	LastName          string  `json:"last_name"`
	Email             *string `json:"email,omitempty"`
	Phone             *string `json:"phone,omitempty"`
	EmergencyPriority *int    `json:"emergency_priority,omitempty"`
	UserID            *string `json:"user_id,omitempty"`
}

// GuardianUpdateRequest is the PATCH /guardians/{id} body.
// Pointers distinguish omission from an explicit value; an empty
// email or phone clears it, and emergency_priority 0 is rejected
// by validation rather than treated as a clear.
type GuardianUpdateRequest struct {
	FirstName         *string `json:"first_name,omitempty"`
	LastName          *string `json:"last_name,omitempty"`
	Email             *string `json:"email,omitempty"`
	Phone             *string `json:"phone,omitempty"`
	EmergencyPriority *int    `json:"emergency_priority,omitempty"`
}

// GuardianListResponse is the GET /guardians shape.
type GuardianListResponse struct {
	Data       []Guardian     `json:"data"`
	Pagination PaginationMeta `json:"pagination"`
}

// GuardianRelationship is one guardian-student link. FirstName,
// LastName, Email, and Phone are embedded from the guardian profile
// by the student-guardians list only; the other relationship
// endpoints return the link without them.
type GuardianRelationship struct {
	ID               string     `json:"id"`
	TenantID         string     `json:"tenant_id"`
	GuardianID       string     `json:"guardian_id"`
	StudentID        string     `json:"student_id"`
	RelationshipType string     `json:"relationship_type"`
	Verified         bool       `json:"verified"`
	VerifiedAt       *time.Time `json:"verified_at"`
	VerifiedByUserID *string    `json:"verified_by_user_id"`
	FirstName        string     `json:"first_name,omitempty"`
	LastName         string     `json:"last_name,omitempty"`
	Email            *string    `json:"email,omitempty"`
	Phone            *string    `json:"phone,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

// GuardianRelationshipCreateRequest is the POST
// /guardians/{id}/relationships body.
type GuardianRelationshipCreateRequest struct {
	StudentID        string `json:"student_id"`
	RelationshipType string `json:"relationship_type"`
}

// GuardianRelationshipListResponse is the GET
// /students/{id}/guardians shape.
type GuardianRelationshipListResponse struct {
	Data       []GuardianRelationship `json:"data"`
	Pagination PaginationMeta         `json:"pagination"`
}

// GuardianRelationshipVerifyRequest is the POST
// /guardians/relationships/{id}/verify body. Verified is a pointer
// because false is a meaningful value, not an omission.
type GuardianRelationshipVerifyRequest struct {
	Verified *bool `json:"verified"`
}
