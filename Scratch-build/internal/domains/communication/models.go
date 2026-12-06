// Data shapes for the communication domain. DTO field names and
// JSON shapes follow api/openapi/openapi.json exactly (Phase 3,
// Communication tag). A conversation is always read through its
// membership: a caller who is not a member sees neither the
// conversation nor its messages (404, never 403, per contract).
package communication

import (
	"time"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// Conversation types, per the contract and migration 0009.
const (
	ConvDirect        = "direct"
	ConvGroup         = "group"
	ConvClass         = "class"
	ConvDepartment    = "department"
	ConvHostel        = "hostel"
	ConvTeacherParent = "teacher_parent"
	ConvAnnouncement  = "announcement"
)

// Announcement audiences, per the contract.
const (
	AudienceAll      = "all"
	AudienceStudents = "students"
	AudienceParents  = "parents"
	AudienceStaff    = "staff"
)

// Conversation is one conversation, with the requesting user's
// own view (mute, archive, unread) folded in, per the contract.
type Conversation struct {
	ID                 string     `json:"id"`
	Type               string     `json:"type"`
	Title              *string    `json:"title"`
	StructureID        *string    `json:"structure_id"`
	AudienceType       *string    `json:"audience_type"`
	CreatedByUserID    string     `json:"created_by_user_id"`
	MemberCount        int        `json:"member_count"`
	LastMessageAt      *time.Time `json:"last_message_at"`
	LastMessagePreview *string    `json:"last_message_preview"`
	UnreadCount        int        `json:"unread_count"`
	IsMuted            bool       `json:"is_muted"`
	MuteUntil          *time.Time `json:"mute_until"`
	IsArchived         bool       `json:"is_archived"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

// ConversationCreateRequest is the POST /conversations body.
type ConversationCreateRequest struct {
	Type          string   `json:"type"`
	Title         string   `json:"title,omitempty"`
	StructureID   string   `json:"structure_id,omitempty"`
	AudienceType  string   `json:"audience_type,omitempty"`
	MemberUserIDs []string `json:"member_user_ids"`
}

// ConversationUpdateRequest is the PATCH /conversations/{id} body.
// Only the listed fields may change. Title renames need creator
// or conversation-admin rights; mute/archive touch only the
// caller's own member row.
type ConversationUpdateRequest struct {
	Title      *string    `json:"title,omitempty"`
	IsMuted    *bool      `json:"is_muted,omitempty"`
	MuteUntil  *time.Time `json:"mute_until,omitempty"`
	IsArchived *bool      `json:"is_archived,omitempty"`
}

// ConversationListResponse is the GET /conversations shape.
type ConversationListResponse struct {
	Data       []Conversation          `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// ConversationMember is one membership row, per the contract.
// Mute/archive are deliberately absent here: they are the
// caller's own view and surface on Conversation, not on members.
type ConversationMember struct {
	UserID           string     `json:"user_id"`
	Role             string     `json:"role"`
	JoinedAt         time.Time  `json:"joined_at"`
	IsRestricted     bool       `json:"is_restricted"`
	RestrictedUntil  *time.Time `json:"restricted_until"`
	RestrictedReason *string    `json:"restricted_reason"`
}

// ConversationMemberCreateRequest is the POST .../members body.
type ConversationMemberCreateRequest struct {
	UserID string `json:"user_id"`
	Role   string `json:"role"`
}

// ConversationMemberListResponse is the GET .../members shape.
type ConversationMemberListResponse struct {
	Data       []ConversationMember    `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// MemberRestriction is the applied restriction, per the contract.
type MemberRestriction struct {
	UserID             string     `json:"user_id"`
	ConversationID     string     `json:"conversation_id"`
	Reason             string     `json:"reason"`
	RestrictedUntil    *time.Time `json:"restricted_until"`
	RestrictedByUserID string     `json:"restricted_by_user_id"`
	CreatedAt          time.Time  `json:"created_at"`
}

// MemberRestrictionCreateRequest is the POST .../restrict body.
type MemberRestrictionCreateRequest struct {
	Reason          string     `json:"reason"`
	RestrictedUntil *time.Time `json:"restricted_until,omitempty"`
}

// Message is one persisted message. A deleted message keeps its
// identifier and audit history; its body is never returned.
type Message struct {
	ID                   string     `json:"id"`
	ConversationID       string     `json:"conversation_id"`
	SenderUserID         string     `json:"sender_user_id"`
	Body                 string     `json:"body"`
	ReplyToMessageID     *string    `json:"reply_to_message_id"`
	AttachmentIDs        []string   `json:"attachment_ids"`
	Reactions            []Reaction `json:"reactions"`
	IsPinned             bool       `json:"is_pinned"`
	IsEdited             bool       `json:"is_edited"`
	IsDeleted            bool       `json:"is_deleted"`
	Status               string     `json:"status"`
	ClientIdempotencyKey *string    `json:"client_idempotency_key"`
	CreatedAt            time.Time  `json:"created_at"`
	EditedAt             *time.Time `json:"edited_at"`
	DeletedAt            *time.Time `json:"deleted_at"`
}

// MessageCreateRequest is the POST .../messages body. The
// idempotency key is required; the Idempotency-Key header, when
// present, takes precedence over the body field.
type MessageCreateRequest struct {
	Body                 string   `json:"body,omitempty"`
	ReplyToMessageID     string   `json:"reply_to_message_id,omitempty"`
	AttachmentIDs        []string `json:"attachment_ids,omitempty"`
	ClientIdempotencyKey string   `json:"client_idempotency_key,omitempty"`
}

// MessageUpdateRequest is the PATCH .../messages/{id} body.
type MessageUpdateRequest struct {
	Body string `json:"body"`
}

// MessageListResponse is the GET .../messages shape.
type MessageListResponse struct {
	Data       []Message               `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// MessageSearchResponse is the GET /communication/search shape.
type MessageSearchResponse struct {
	Data       []Message               `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// Reaction is one emoji reaction on a message.
type Reaction struct {
	Emoji     string    `json:"emoji"`
	UserID    string    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
}

// ReactionCreateRequest is the POST .../reactions body.
type ReactionCreateRequest struct {
	Emoji string `json:"emoji"`
}

// Attachment is attachment metadata only. Bytes live in private
// object storage behind short-lived signed URLs, never in
// PostgreSQL. UploadURL is present only on creation; SignedURL
// is present on reads.
type Attachment struct {
	ID                 string     `json:"id"`
	ConversationID     string     `json:"conversation_id"`
	MessageID          *string    `json:"message_id"`
	ObjectKey          string     `json:"object_key"`
	ContentType        string     `json:"content_type"`
	SizeBytes          int64      `json:"size_bytes"`
	UploadedByUserID   string     `json:"uploaded_by_user_id"`
	UploadURL          *string    `json:"upload_url"`
	UploadExpiresAt    *time.Time `json:"upload_expires_at"`
	SignedURL          *string    `json:"signed_url"`
	SignedURLExpiresAt *time.Time `json:"signed_url_expires_at"`
	CreatedAt          time.Time  `json:"created_at"`
}

// AttachmentCreateRequest is the POST .../attachments body.
type AttachmentCreateRequest struct {
	MessageID   string `json:"message_id,omitempty"`
	ContentType string `json:"content_type"`
	SizeBytes   int64  `json:"size_bytes"`
}

// AttachmentListResponse is the GET .../attachments shape.
type AttachmentListResponse struct {
	Data       []Attachment            `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// UserBlock is one block. A block is one direction only.
type UserBlock struct {
	BlockedUserID   string    `json:"blocked_user_id"`
	BlockedByUserID string    `json:"blocked_by_user_id"`
	CreatedAt       time.Time `json:"created_at"`
}

// UserBlockCreateRequest is the POST /communication/blocks body.
type UserBlockCreateRequest struct {
	BlockedUserID string `json:"blocked_user_id"`
}

// UserBlockListResponse is the GET /communication/blocks shape.
type UserBlockListResponse struct {
	Data       []UserBlock             `json:"data"`
	Pagination identity.PaginationMeta `json:"pagination"`
}

// ModerationReport is one report of a message for moderation.
type ModerationReport struct {
	ID             string    `json:"id"`
	ConversationID string    `json:"conversation_id"`
	MessageID      string    `json:"message_id"`
	ReporterUserID string    `json:"reporter_user_id"`
	Reason         string    `json:"reason"`
	Detail         *string   `json:"detail"`
	Status         string    `json:"status"`
	CreatedAt      time.Time `json:"created_at"`
}

// ModerationReportCreateRequest is the POST .../report body.
type ModerationReportCreateRequest struct {
	Reason string `json:"reason"`
	Detail string `json:"detail,omitempty"`
}

// ConversationReadState is the POST .../read response shape.
type ConversationReadState struct {
	ConversationID    string     `json:"conversation_id"`
	UserID            string     `json:"user_id"`
	LastReadMessageID *string    `json:"last_read_message_id"`
	LastReadAt        *time.Time `json:"last_read_at"`
	UnreadCount       int        `json:"unread_count"`
}

// ReadStateUpdateRequest is the POST .../read body.
type ReadStateUpdateRequest struct {
	LastReadMessageID string `json:"last_read_message_id"`
}

// UnreadCount is one per-conversation unread count.
type UnreadCount struct {
	ConversationID string `json:"conversation_id"`
	UnreadCount    int    `json:"unread_count"`
}

// UnreadCountsResponse is the GET /communication/unread shape.
type UnreadCountsResponse struct {
	Data        []UnreadCount `json:"data"`
	TotalUnread int           `json:"total_unread"`
}

// MessageEdit is one edit-history row: the previous body of an
// edited message, kept for audit. There is no contract endpoint
// for it yet; the service exposes EditHistory for tests and for
// a future endpoint.
type MessageEdit struct {
	ID             string    `json:"id"`
	MessageID      string    `json:"message_id"`
	PreviousBody   string    `json:"previous_body"`
	EditedByUserID string    `json:"edited_by_user_id"`
	CreatedAt      time.Time `json:"created_at"`
}
