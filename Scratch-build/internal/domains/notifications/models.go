// Data shapes for the notifications domain. DTO field names and
// JSON shapes follow api/openapi/openapi.json exactly. The contract
// Notification, DeviceRegistration, NotificationPreferences, and
// NotificationTemplate schemas carry no tenant_id (and no template
// version): tenant scope and the template version live on the
// internal rows only, tagged json:"-", and never leave the server
// in a response body.
//
// One notification record with a lifecycle: the inbox row is the
// source of truth for what a user has seen. Push payloads carry
// only minimal content (title, and body only when lock-screen
// privacy is full); delivery is never guaranteed and clients
// reconcile the inbox with the backend (DOMAIN_MAP section 3.12,
// ADR-007).
package notifications

import (
	"encoding/json"
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// Notification categories, per the contract and migration 0010.
const (
	CategoryMessage      = "message"
	CategoryAssessment   = "assessment"
	CategoryAttendance   = "attendance"
	CategoryAdmissions   = "admissions"
	CategoryFinance      = "finance"
	CategoryAnnouncement = "announcement"
	CategorySystem       = "system"
)

// ValidCategories is every notification category.
var ValidCategories = []string{
	CategoryMessage, CategoryAssessment, CategoryAttendance,
	CategoryAdmissions, CategoryFinance, CategoryAnnouncement,
	CategorySystem,
}

// Delivery channels. in_app is the inbox row itself; push goes
// through the push adapter; email and sms go through their adapter
// interfaces only (no provider is wired in this slice).
const (
	ChannelPush  = "push"
	ChannelInApp = "in_app"
	ChannelEmail = "email"
	ChannelSMS   = "sms"
)

// ValidChannels is every delivery channel.
var ValidChannels = []string{ChannelPush, ChannelInApp, ChannelEmail, ChannelSMS}

// Delivery statuses. queued means recorded but not yet attempted;
// sent means handed to a delivery adapter; delivered means the
// adapter confirmed delivery; failed means all retries were
// exhausted and the record is visible as a dead letter.
const (
	DeliveryQueued    = "queued"
	DeliverySent      = "sent"
	DeliveryDelivered = "delivered"
	DeliveryFailed    = "failed"
)

// Lock-screen privacy values.
const (
	PrivacyMinimal = "minimal"
	PrivacyFull    = "full"
)

// Device platforms.
const (
	PlatformAndroid = "android"
	PlatformIOS     = "ios"
	PlatformWeb     = "web"
)

// MaxDeliveryAttempts bounds push retries. A delivery that fails
// this many times is terminal: the notification becomes a dead
// letter (delivery_status failed) and a
// notifications.delivery.failed event is published. No silent drops.
const MaxDeliveryAttempts = 3

// Notification is one notification record with a lifecycle.
type Notification struct {
	ID                  string         `json:"id"`
	TenantID            string         `json:"-"`
	UserID              string         `json:"user_id"`
	Category            string         `json:"category"`
	Title               string         `json:"title"`
	Body                string         `json:"body"`
	Data                map[string]any `json:"-"`
	DeepLink            *string        `json:"deep_link"`
	RelatedResourceType *string        `json:"related_resource_type"`
	RelatedResourceID   *string        `json:"related_resource_id"`
	DeliveryStatus      string         `json:"delivery_status"`
	DedupKey            *string        `json:"-"`
	IsRead              bool           `json:"is_read"`
	ReadAt              *time.Time     `json:"read_at"`
	CreatedAt           time.Time      `json:"created_at"`
}

// NotificationListResponse is the GET /notifications/inbox shape.
type NotificationListResponse struct {
	Data       []Notification          `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// NotificationCreateRequest is the internal create shape other
// domains use to send a notification. There is no HTTP create
// endpoint in the contract: notifications are created by domain
// events (assessment publication, attendance escalation, and so
// on) through this service, never by a client POST.
type NotificationCreateRequest struct {
	UserID              string         `json:"user_id"`
	Category            string         `json:"category"`
	Title               string         `json:"title"`
	Body                string         `json:"body"`
	Data                map[string]any `json:"data,omitempty"`
	DeepLink            *string        `json:"deep_link,omitempty"`
	RelatedResourceType *string        `json:"related_resource_type,omitempty"`
	RelatedResourceID   *string        `json:"related_resource_id,omitempty"`
	// DedupKey makes a retried send store once: the same key for
	// the same tenant, user, and category returns the stored row.
	DedupKey *string `json:"dedup_key,omitempty"`
	// Channels defaults to in_app + push. Email and sms are
	// attempted only when listed here, through adapter interfaces
	// with no provider wired.
	Channels []string `json:"channels,omitempty"`
	// TemplateKey renders title/body from a template instead of
	// using Title/Body directly. Locale selects a localized
	// variant when the template has one.
	TemplateKey string            `json:"template_key,omitempty"`
	Locale      string            `json:"locale,omitempty"`
	Variables   map[string]string `json:"variables,omitempty"`
}

// NotificationPreferences is one user's notification preferences.
type NotificationPreferences struct {
	UserID             string          `json:"user_id"`
	TenantID           string          `json:"-"`
	PushEnabled        bool            `json:"push_enabled"`
	EmailEnabled       bool            `json:"email_enabled"`
	SMSEnabled         bool            `json:"sms_enabled"`
	LockScreenPrivacy  string          `json:"lock_screen_privacy"`
	QuietHoursStart    *string         `json:"quiet_hours_start"`
	QuietHoursEnd      *string         `json:"quiet_hours_end"`
	QuietHoursTimezone *string         `json:"quiet_hours_timezone"`
	Categories         map[string]bool `json:"categories"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

// OptionalString is a PATCH field that distinguishes "absent"
// from "explicitly null". The contract lets a client turn quiet
// hours off by sending quiet_hours_start/end as null; a plain
// *string decodes absent and null identically, so this type
// carries the presence bit.
type OptionalString struct {
	Present bool
	Value   *string
}

// UnmarshalJSON records presence and decodes null as a nil value.
func (o *OptionalString) UnmarshalJSON(data []byte) error {
	o.Present = true
	if string(data) == "null" {
		o.Value = nil
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	o.Value = &s
	return nil
}

// NotificationPreferencesUpdateRequest is the PATCH /preferences
// body. Allowlisted fields only: user_id and tenant_id are never
// updatable through this body. Quiet-hours fields use
// OptionalString so an explicit null turns quiet hours off while
// an absent field leaves them unchanged.
type NotificationPreferencesUpdateRequest struct {
	PushEnabled        *bool           `json:"push_enabled,omitempty"`
	EmailEnabled       *bool           `json:"email_enabled,omitempty"`
	SMSEnabled         *bool           `json:"sms_enabled,omitempty"`
	LockScreenPrivacy  *string         `json:"lock_screen_privacy,omitempty"`
	QuietHoursStart    OptionalString  `json:"quiet_hours_start,omitempty"`
	QuietHoursEnd      OptionalString  `json:"quiet_hours_end,omitempty"`
	QuietHoursTimezone OptionalString  `json:"quiet_hours_timezone,omitempty"`
	Categories         map[string]bool `json:"categories,omitempty"`
}

// TemplateLocale is one localized title/body pair of a template.
type TemplateLocale struct {
	Locale        string `json:"locale"`
	TitleTemplate string `json:"title_template"`
	BodyTemplate  string `json:"body_template"`
}

// NotificationTemplate is one versioned notification template.
// Version is internal (migration 0011): the contract schema has
// no version field, so it never appears in a response body. Every
// update bumps it; render uses the current version.
type NotificationTemplate struct {
	ID                   string           `json:"id"`
	TenantID             string           `json:"-"`
	Key                  string           `json:"key"`
	Name                 string           `json:"name"`
	Category             string           `json:"category"`
	Channels             []string         `json:"channels"`
	DefaultTitleTemplate string           `json:"default_title_template"`
	DefaultBodyTemplate  string           `json:"default_body_template"`
	Locales              []TemplateLocale `json:"locales"`
	Version              int              `json:"-"`
	UpdatedAt            time.Time        `json:"updated_at"`
}

// NotificationTemplateListResponse is the GET /templates shape.
type NotificationTemplateListResponse struct {
	Data       []NotificationTemplate  `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// TemplateCreateRequest is the service-level create shape.
// Templates are read-only in the HTTP contract (template
// management has no HTTP surface yet); other domains and seeds
// create templates through the service.
type TemplateCreateRequest struct {
	Key                  string           `json:"key"`
	Name                 string           `json:"name"`
	Category             string           `json:"category"`
	Channels             []string         `json:"channels"`
	DefaultTitleTemplate string           `json:"default_title_template"`
	DefaultBodyTemplate  string           `json:"default_body_template"`
	Locales              []TemplateLocale `json:"locales,omitempty"`
}

// TemplateUpdateRequest is the service-level update shape. Every
// successful update bumps the template version by one.
type TemplateUpdateRequest struct {
	Name                 *string          `json:"name,omitempty"`
	Category             *string          `json:"category,omitempty"`
	Channels             []string         `json:"channels,omitempty"`
	DefaultTitleTemplate *string          `json:"default_title_template,omitempty"`
	DefaultBodyTemplate  *string          `json:"default_body_template,omitempty"`
	Locales              []TemplateLocale `json:"locales,omitempty"`
}

// DeviceRegistration is one device registration per user,
// installation, and platform. The push token is write-only: it is
// accepted on registration, never returned, never logged, and
// stored only as a SHA-256 hash (migration 0010).
type DeviceRegistration struct {
	ID             string     `json:"id"`
	TenantID       string     `json:"-"`
	UserID         string     `json:"user_id"`
	InstallationID string     `json:"installation_id"`
	Platform       string     `json:"platform"`
	DeviceModel    *string    `json:"device_model"`
	AppVersion     *string    `json:"app_version"`
	IsRevoked      bool       `json:"is_revoked"`
	RevokedAt      *time.Time `json:"revoked_at"`
	LastSeenAt     time.Time  `json:"last_seen_at"`
	CreatedAt      time.Time  `json:"created_at"`
}

// DeviceRegistrationCreateRequest is the POST /devices body. The
// device_token is a credential: never log it, never put it in a
// URL, and never return it.
type DeviceRegistrationCreateRequest struct {
	InstallationID string  `json:"installation_id"`
	Platform       string  `json:"platform"`
	DeviceToken    string  `json:"device_token"`
	DeviceModel    *string `json:"device_model,omitempty"`
	AppVersion     *string `json:"app_version,omitempty"`
}

// DeviceRegistrationListResponse is the GET /devices shape.
type DeviceRegistrationListResponse struct {
	Data       []DeviceRegistration    `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// PushDelivery is one per-device delivery attempt record: the
// dead-letter trail. Status transitions queued -> sent ->
// delivered, or queued/failed -> failed (terminal after
// MaxDeliveryAttempts). LastError carries the adapter's last
// failure; it is the dead-letter detail.
type PushDelivery struct {
	ID             string    `json:"id"`
	TenantID       string    `json:"-"`
	NotificationID string    `json:"notification_id"`
	DeviceID       *string   `json:"device_id"`
	Status         string    `json:"status"`
	Attempts       int       `json:"attempts"`
	LastError      *string   `json:"last_error"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// PushDeliveryListResponse is the service-level dead-letter
// listing shape. There is no HTTP dead-letter endpoint in the
// contract yet; this is the read-only visibility surface a future
// endpoint will serve.
type PushDeliveryListResponse struct {
	Data       []PushDelivery          `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// UnreadCounts is the per-user unread inbox count, total and by
// category. There is no HTTP unread-counts endpoint in the
// notifications contract (UnreadCountsResponse is served by
// /api/v1/communication/unread); this is the service-level shape
// other domains and a future endpoint use.
type UnreadCounts struct {
	Total      int            `json:"total_unread"`
	ByCategory map[string]int `json:"by_category"`
}
