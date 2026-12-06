// Data shapes for the library domain. DTO field names and JSON
// shapes follow api/openapi/openapi.json exactly (Phase 4,
// Library tag, v0.4.0-phase4). The tenant comes from the session,
// never from a request field (ADR-011).
package library

import (
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// Catalogue categories, per the contract and migration 0013.
const (
	CategoryTextbook   = "textbook"
	CategoryReference  = "reference"
	CategoryFiction    = "fiction"
	CategoryNonFiction = "non_fiction"
	CategoryJournal    = "journal"
	CategoryMagazine   = "magazine"
	CategoryDigital    = "digital"
	CategoryOther      = "other"
)

// CatalogueItem is one catalogue entry. TotalCopies and
// AvailableCopies are maintained by the service: creating a copy
// raises both, issuing a loan lowers available, returning a loan
// raises it again. Create requests carry no copy counts.
type CatalogueItem struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	Title           string    `json:"title"`
	Author          *string   `json:"author"`
	ISBN            *string   `json:"isbn"`
	Publisher       *string   `json:"publisher"`
	Language        *string   `json:"language"`
	PublishedYear   *int      `json:"published_year"`
	Category        string    `json:"category"`
	TotalCopies     int       `json:"total_copies"`
	AvailableCopies int       `json:"available_copies"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// CatalogueItemCreateRequest is the POST /library/catalogue body.
type CatalogueItemCreateRequest struct {
	Title         string `json:"title"`
	Author        string `json:"author"`
	ISBN          string `json:"isbn,omitempty"`
	Publisher     string `json:"publisher,omitempty"`
	Language      string `json:"language,omitempty"`
	PublishedYear *int   `json:"published_year,omitempty"`
	Category      string `json:"category"`
}

// CatalogueItemUpdateRequest is the PATCH /library/catalogue/{id} body.
type CatalogueItemUpdateRequest struct {
	Author        *string `json:"author,omitempty"`
	Category      *string `json:"category,omitempty"`
	Language      *string `json:"language,omitempty"`
	PublishedYear *int    `json:"published_year,omitempty"`
	Publisher     *string `json:"publisher,omitempty"`
	Status        *string `json:"status,omitempty"`
}

// CatalogueItemListResponse is the GET /library/catalogue shape.
type CatalogueItemListResponse struct {
	Data       []CatalogueItem         `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// Copy is one physical copy of a catalogue item.
type Copy struct {
	ID              string    `json:"id"`
	TenantID        string    `json:"tenant_id"`
	CatalogueItemID string    `json:"catalogue_item_id"`
	Barcode         string    `json:"barcode"`
	Condition       string    `json:"condition"`
	Location        *string   `json:"location"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// CopyCreateRequest is the POST /library/copies body.
type CopyCreateRequest struct {
	CatalogueItemID string  `json:"catalogue_item_id"`
	Barcode         string  `json:"barcode"`
	Condition       *string `json:"condition,omitempty"`
	Location        *string `json:"location,omitempty"`
}

// CopyUpdateRequest is the PATCH /library/copies/{id} body.
type CopyUpdateRequest struct {
	Condition *string `json:"condition,omitempty"`
	Location  *string `json:"location,omitempty"`
	Status    *string `json:"status,omitempty"`
}

// CopyListResponse is the GET /library/copies shape.
type CopyListResponse struct {
	Data       []Copy                  `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// Loan is one issue of a copy to a student. IssuedAt is set by
// the server at issue time; DueAt comes from the create request.
type Loan struct {
	ID           string     `json:"id"`
	TenantID     string     `json:"tenant_id"`
	CopyID       string     `json:"copy_id"`
	StudentID    string     `json:"student_id"`
	IssuedAt     time.Time  `json:"issued_at"`
	DueAt        time.Time  `json:"due_at"`
	ReturnedAt   *time.Time `json:"returned_at"`
	Status       string     `json:"status"`
	RenewedCount int        `json:"renewed_count"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// LoanCreateRequest is the POST /library/loans body.
type LoanCreateRequest struct {
	CopyID    string    `json:"copy_id"`
	StudentID string    `json:"student_id"`
	DueAt     time.Time `json:"due_at"`
}

// LoanRenewRequest is the POST /library/loans/{id}/renew body.
type LoanRenewRequest struct {
	DueAt time.Time `json:"due_at"`
}

// LoanListResponse is the GET /library/loans and /library/overdue shape.
type LoanListResponse struct {
	Data       []Loan                  `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// Reservation is one queue entry for a catalogue item.
type Reservation struct {
	ID              string     `json:"id"`
	TenantID        string     `json:"tenant_id"`
	CatalogueItemID string     `json:"catalogue_item_id"`
	StudentID       string     `json:"student_id"`
	Status          string     `json:"status"`
	QueuePosition   int        `json:"queue_position"`
	ExpiresAt       *time.Time `json:"expires_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// ReservationCreateRequest is the POST /library/reservations body.
type ReservationCreateRequest struct {
	CatalogueItemID string `json:"catalogue_item_id"`
	StudentID       string `json:"student_id"`
}

// ReservationFulfilRequest is the POST .../reservations/{id}/fulfil body.
type ReservationFulfilRequest struct {
	CopyID string `json:"copy_id"`
}

// ReservationListResponse is the GET /library/reservations shape.
type ReservationListResponse struct {
	Data       []Reservation           `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// Fine is one recorded fine. FinanceInvoiceID stays nil until a
// finance invoice exists in Phase 5; the column carries no
// foreign key and this domain never creates finance rows.
type Fine struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenant_id"`
	StudentID        string    `json:"student_id"`
	LoanID           *string   `json:"loan_id"`
	Amount           float64   `json:"amount"`
	Currency         string    `json:"currency"`
	Reason           string    `json:"reason"`
	Status           string    `json:"status"`
	FinanceCategory  string    `json:"finance_category"`
	FinanceInvoiceID *string   `json:"finance_invoice_id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// FineCreateRequest records a fine. There is no POST /fines
// endpoint in the contract; the service exposes RecordFine for
// overdue and damage handling and for tests.
type FineCreateRequest struct {
	StudentID string  `json:"student_id"`
	LoanID    *string `json:"loan_id,omitempty"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Reason    string  `json:"reason"`
}

// FineListResponse is the GET /library/fines shape.
type FineListResponse struct {
	Data       []Fine                  `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}
