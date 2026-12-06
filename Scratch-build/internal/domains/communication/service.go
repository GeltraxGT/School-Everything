// Service is the communication domain's business logic.
// Handlers do HTTP plumbing only; every rule lives here and is
// tested through the service and through HTTP. Tenant resolution
// comes from the authenticated session, never from a request
// field (ADR-011): every method takes the identity AuthContext
// and derives the tenant from its active membership. Permissions
// resolve from the membership stored server-side.
//
// Persist-then-deliver (ADR-006): every message row and its
// outbox record land in the same transaction, through
// TenantTxWithSetting, before any live delivery. The WebSocket
// gateway (U5) is delivery only, never the source of truth.
//
// Membership gates every read and write: a caller who is not a
// member of a conversation sees 404, never 403, so membership
// cannot be probed. Cross-tenant ids are 404 as well.
package communication

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// Permissions enforced here, per the OpenAPI contract.
const (
	permConversationRead   = "communication.conversation.read"
	permConversationManage = "communication.conversation.manage"
	permMessageSend        = "communication.message.send"
	permModerate           = "communication.moderate"
)

// Message size and attachment limits, per the contract and the
// migration CHECKs. The 10,000-character body limit is also a
// database CHECK on messages.body.
const (
	maxMessageBodyChars = 10000
	maxAttachmentBytes  = 25 * 1024 * 1024 // 25 MiB per attachment
)

// allowedAttachmentTypes is the allowlist for attachment MIME
// types: images, PDF, and approved document types only.
var allowedAttachmentTypes = map[string]string{
	"image/jpeg":         ".jpg",
	"image/png":          ".png",
	"image/gif":          ".gif",
	"image/webp":         ".webp",
	"application/pdf":    ".pdf",
	"text/plain":         ".txt",
	"application/msword": ".doc",
	"application/vnd.openxmlformats-officedocument.wordprocessingml.document": ".docx",
	"application/vnd.ms-excel": ".xls",
	"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet": ".xlsx",
}

// Service owns communication persistence and rules.
type Service struct {
	db      *database.DB
	outbox  *database.PostgresOutbox
	auth    *identity.Service
	storage StorageAdapter
	limiter *sendLimiter
}

// NewService returns a Service bound to db, using the local
// (fake, clearly-marked) storage adapter. auth resolves sessions
// and verifies CSRF tokens for the handlers; db must already
// have migrations applied.
func NewService(db *database.DB, auth *identity.Service) *Service {
	return NewServiceWithStorage(db, auth, NewLocalAdapter())
}

// NewServiceWithStorage returns a Service bound to db with an
// explicit storage adapter. Production wiring passes a real
// signed-URL adapter here; tests pass the local adapter or a
// stub. See README.md for the wiring.
func NewServiceWithStorage(db *database.DB, auth *identity.Service, storage StorageAdapter) *Service {
	if storage == nil {
		storage = NewLocalAdapter()
	}
	return &Service{
		db:      db,
		outbox:  database.NewPostgresOutbox(db),
		auth:    auth,
		storage: storage,
		limiter: newSendLimiter(defaultSendLimit, defaultSendWindow),
	}
}

// Auth exposes the identity service the handlers authenticate with.
func (s *Service) Auth() *identity.Service { return s.auth }

// SetStorage replaces the storage adapter. Tests use it to swap
// in a stub; production wiring uses NewServiceWithStorage.
func (s *Service) SetStorage(a StorageAdapter) {
	if a != nil {
		s.storage = a
	}
}

func errComm(code string, status int, message string) error {
	return apperrors.New("communication", code, status, message)
}

func errForbidden(permission string) error {
	return apperrors.New("identity", "identity.forbidden", 403, "Permission "+permission+" is required.")
}

func errNotFound(what string) error {
	return errComm("communication.not_found", 404, what+" was not found.")
}

// uuidString formats a 128-bit hex id as a UUID string, for event
// ids, which the event schemas type as uuid.
func uuidString() string {
	h := ids.New()
	return h[0:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:32]
}

// validUUID reports whether s is a 36-character hyphenated UUID
// of hex digits. The database would reject a malformed value with
// a 500; validation turns it into a 400 at the boundary.
func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, c := range s {
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
				return false
			}
		}
	}
	return true
}

func nullableUUID(s *string) any {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	return *s
}

func nullableString(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func nullableTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return *t
}

// requireTenant returns the session tenant. A request without an
// active tenant cannot touch tenant-owned data.
func requireTenant(auth *identity.AuthContext) (string, error) {
	if auth == nil {
		return "", apperrors.New("identity", "identity.unauthenticated", 401, "No valid session was presented.")
	}
	tenant := auth.ActiveTenantID()
	if tenant == "" {
		return "", apperrors.New("identity", "identity.forbidden", 403, "no active tenant for this session")
	}
	return tenant, nil
}

// requirePermission checks the permission against the active
// membership. A missing membership or a missing permission is a
// 403, never a silent pass.
func requirePermission(auth *identity.AuthContext, permission string) (string, error) {
	tenant, err := requireTenant(auth)
	if err != nil {
		return "", err
	}
	if auth.ActiveMembership == nil || !identity.HasPermission(*auth.ActiveMembership, permission) {
		return "", errForbidden(permission)
	}
	return tenant, nil
}

// paginate builds PaginationMeta: page and page_size as requested
// (page_size already clamped to 1..100 by the handler), total_pages
// rounding up.
func paginate(page, pageSize, total int) identity.PaginationMeta {
	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return identity.PaginationMeta{Page: page, PageSize: pageSize, TotalItems: total, TotalPages: totalPages}
}

// appendEvent writes one event inside the caller's transaction,
// in the same transaction as the business change (ADR-006).
func appendEvent(ctx context.Context, outbox *database.PostgresOutbox, tx pgx.Tx, eventType, tenant, correlationID string, data map[string]any) error {
	return outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: eventType, EventVersion: 1,
		TenantID: tenant, OccurredAt: time.Now().UTC(), CorrelationID: correlationID,
		Data: data,
	})
}

// ---- per-sender rate limiter (identity login-limiter pattern) ----

// defaultSendLimit is the per-sender message rate: 30 sends per
// minute per tenant. Bursts above it get 429
// communication.rate_limited. The limiter is in-memory, like the
// identity login limiter; a multi-instance deployment needs a
// shared store before this limit can be enforced globally.
const (
	defaultSendLimit  = 30
	defaultSendWindow = time.Minute
)

type sendLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	sends  map[string][]time.Time
}

func newSendLimiter(limit int, window time.Duration) *sendLimiter {
	return &sendLimiter{limit: limit, window: window, sends: map[string][]time.Time{}}
}

// allow reports whether key may send now, recording the send.
// Old entries age out of the window.
func (l *sendLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	cutoff := now.Add(-l.window)
	kept := l.sends[key][:0]
	for _, t := range l.sends[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.limit {
		l.sends[key] = kept
		return false
	}
	l.sends[key] = append(kept, now)
	return true
}

// ---- storage adapter ----

// StorageAdapter signs short-lived URLs for private objects.
// Bytes never pass through the API or PostgreSQL: the client
// uploads directly to object storage with the upload URL and
// downloads with the download URL.
type StorageAdapter interface {
	// SignedUploadURL returns a short-lived URL the client PUTs
	// bytes to, plus its expiry.
	SignedUploadURL(ctx context.Context, objectKey, contentType string, sizeBytes int64) (url string, expiresAt time.Time, err error)
	// SignedDownloadURL returns a short-lived URL the client GETs
	// bytes from, plus its expiry.
	SignedDownloadURL(ctx context.Context, objectKey string) (url string, expiresAt time.Time, err error)
}

// LocalAdapter is the fake storage adapter used by default and
// in tests. Its URLs point at a clearly-marked local placeholder
// host and carry no signature: they prove the metadata flow and
// the short-lived expiry shape, not real storage. Production
// wiring replaces it with a real signed-URL adapter (S3, GCS,
// or equivalent) via NewServiceWithStorage; see README.md.
type LocalAdapter struct {
	BaseURL string
	TTL     time.Duration
}

// NewLocalAdapter returns the fake adapter: 15-minute URLs under
// the placeholder host storage.local.
func NewLocalAdapter() *LocalAdapter {
	return &LocalAdapter{BaseURL: "https://storage.local", TTL: 15 * time.Minute}
}

func (a *LocalAdapter) SignedUploadURL(ctx context.Context, objectKey, contentType string, sizeBytes int64) (string, time.Time, error) {
	_ = ctx
	_ = contentType
	_ = sizeBytes
	exp := time.Now().UTC().Add(a.TTL)
	return fmt.Sprintf("%s/upload/%s?expires=%d&adapter=local", a.BaseURL, objectKey, exp.Unix()), exp, nil
}

func (a *LocalAdapter) SignedDownloadURL(ctx context.Context, objectKey string) (string, time.Time, error) {
	_ = ctx
	exp := time.Now().UTC().Add(a.TTL)
	return fmt.Sprintf("%s/download/%s?expires=%d&adapter=local", a.BaseURL, objectKey, exp.Unix()), exp, nil
}

// ---- shared query helpers ----

// memberRow is one conversation_members row as stored.
type memberRow struct {
	UserID           string
	Role             string
	Muted            bool
	MuteUntil        *time.Time
	Archived         bool
	IsRestricted     bool
	RestrictedUntil  *time.Time
	RestrictedReason *string
	RestrictedBy     *string
	JoinedAt         time.Time
	CreatedBy        string
}

// conversationRow is one conversations row plus the caller's
// member row, for DTO assembly.
type conversationRow struct {
	ID                 string
	Type               string
	Title              *string
	StructureID        *string
	AudienceType       *string
	CreatedByUserID    string
	LastMessageAt      *time.Time
	LastMessagePreview *string
	CreatedAt          time.Time
	UpdatedAt          time.Time
	MemberCount        int
	Member             *memberRow
}

const conversationColumns = `c.id::text, c.type, c.title, c.structure_id::text,
	c.audience_type, c.created_by_user_id::text, c.last_message_at,
	c.last_message_preview, c.created_at, c.updated_at`

// conversationColumnsInsert is conversationColumns without the c
// alias, for INSERT ... RETURNING, where no alias exists.
const conversationColumnsInsert = `id::text, type, title, structure_id::text,
	audience_type, created_by_user_id::text, last_message_at,
	last_message_preview, created_at, updated_at`

const memberColumns = `m.user_id::text, m.role, m.muted, m.mute_until, m.archived,
	m.is_restricted, m.restricted_until, m.restricted_reason,
	m.restricted_by_user_id::text, m.joined_at, c.created_by_user_id::text`

func scanConversation(row pgx.Row) (conversationRow, error) {
	var c conversationRow
	var memberCount int
	err := row.Scan(&c.ID, &c.Type, &c.Title, &c.StructureID, &c.AudienceType,
		&c.CreatedByUserID, &c.LastMessageAt, &c.LastMessagePreview,
		&c.CreatedAt, &c.UpdatedAt, &memberCount)
	if err != nil {
		return c, err
	}
	c.MemberCount = memberCount
	return c, nil
}

func scanConversationWithMember(row pgx.Row) (conversationRow, error) {
	var c conversationRow
	var m memberRow
	err := row.Scan(&c.ID, &c.Type, &c.Title, &c.StructureID, &c.AudienceType,
		&c.CreatedByUserID, &c.LastMessageAt, &c.LastMessagePreview,
		&c.CreatedAt, &c.UpdatedAt, &c.MemberCount,
		&m.UserID, &m.Role, &m.Muted, &m.MuteUntil, &m.Archived,
		&m.IsRestricted, &m.RestrictedUntil, &m.RestrictedReason,
		&m.RestrictedBy, &m.JoinedAt, &m.CreatedBy)
	if err != nil {
		return c, err
	}
	c.Member = &m
	return c, nil
}

// unreadFor returns the unread count for userID in conversationID:
// messages from other senders, not deleted, newer than the user's
// last read time (all of them when the user never marked read).
func unreadFor(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, tenant, conversationID, userID string) (int, error) {
	var n int
	err := q.QueryRow(ctx,
		`SELECT count(*) FROM messages m
		 WHERE m.tenant_id = $1 AND m.conversation_id = $2
		   AND m.sender_user_id <> $3 AND NOT m.is_deleted
		   AND m.created_at > COALESCE(
			(SELECT last_read_at FROM message_reads
			 WHERE tenant_id = $1 AND conversation_id = $2 AND user_id = $3),
			'-infinity'::timestamptz)`,
		tenant, conversationID, userID).Scan(&n)
	return n, err
}

// userBelongsToTenant reports whether userID has an active
// membership in tenant. The contract requires every member and
// every blocked user to belong to the session tenant.
func userBelongsToTenant(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, tenant, userID string) (bool, error) {
	var found int
	err := q.QueryRow(ctx,
		`SELECT count(*) FROM user_tenant_memberships
		 WHERE tenant_id = $1 AND user_id = $2 AND status = 'active'`,
		tenant, userID).Scan(&found)
	if err != nil {
		return false, err
	}
	return found > 0, nil
}

// userExists reports whether userID names an account at all.
func userExists(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, userID string) (bool, error) {
	var found int
	err := q.QueryRow(ctx, `SELECT count(*) FROM users WHERE id = $1`, userID).Scan(&found)
	if err != nil {
		return false, err
	}
	return found > 0, nil
}

// memberOfTx loads the caller's member row inside tx. A missing
// row is a 404 (non-members see nothing), never a 403.
func memberOfTx(ctx context.Context, tx pgx.Tx, tenant, conversationID, userID string) (*memberRow, error) {
	var m memberRow
	err := tx.QueryRow(ctx,
		`SELECT m.user_id::text, m.role, m.muted, m.mute_until, m.archived,
			m.is_restricted, m.restricted_until, m.restricted_reason,
			m.restricted_by_user_id::text, m.joined_at, c.created_by_user_id::text
		 FROM conversation_members m
		 JOIN conversations c ON c.id = m.conversation_id AND c.tenant_id = m.tenant_id
		 WHERE m.tenant_id = $1 AND m.conversation_id = $2 AND m.user_id = $3`,
		tenant, conversationID, userID).Scan(
		&m.UserID, &m.Role, &m.Muted, &m.MuteUntil, &m.Archived,
		&m.IsRestricted, &m.RestrictedUntil, &m.RestrictedReason,
		&m.RestrictedBy, &m.JoinedAt, &m.CreatedBy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Conversation")
		}
		return nil, fmt.Errorf("communication: find membership: %w", err)
	}
	return &m, nil
}

// memberOf loads the caller's member row outside a transaction.
func (s *Service) memberOf(ctx context.Context, tenant, conversationID, userID string) (*memberRow, error) {
	var m memberRow
	err := s.db.Pool().QueryRow(ctx,
		`SELECT m.user_id::text, m.role, m.muted, m.mute_until, m.archived,
			m.is_restricted, m.restricted_until, m.restricted_reason,
			m.restricted_by_user_id::text, m.joined_at, c.created_by_user_id::text
		 FROM conversation_members m
		 JOIN conversations c ON c.id = m.conversation_id AND c.tenant_id = m.tenant_id
		 WHERE m.tenant_id = $1 AND m.conversation_id = $2 AND m.user_id = $3`,
		tenant, conversationID, userID).Scan(
		&m.UserID, &m.Role, &m.Muted, &m.MuteUntil, &m.Archived,
		&m.IsRestricted, &m.RestrictedUntil, &m.RestrictedReason,
		&m.RestrictedBy, &m.JoinedAt, &m.CreatedBy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Conversation")
		}
		return nil, fmt.Errorf("communication: find membership: %w", err)
	}
	return &m, nil
}

// restrictedNow reports whether a member row's restriction is
// currently in force (set, and not yet expired).
func restrictedNow(m *memberRow) bool {
	if m == nil || !m.IsRestricted {
		return false
	}
	if m.RestrictedUntil != nil && !m.RestrictedUntil.After(time.Now()) {
		return false
	}
	return true
}

// conversationByIDTx loads one conversation inside tx,
// tenant-scoped. A cross-tenant id is a 404, never a 403.
func conversationByIDTx(ctx context.Context, tx pgx.Tx, tenant, id string) (conversationRow, error) {
	var c conversationRow
	err := tx.QueryRow(ctx,
		`SELECT `+conversationColumns+`,
			(SELECT count(*) FROM conversation_members cm
			 WHERE cm.tenant_id = c.tenant_id AND cm.conversation_id = c.id)
		 FROM conversations c WHERE c.tenant_id = $1 AND c.id = $2`,
		tenant, id).Scan(&c.ID, &c.Type, &c.Title, &c.StructureID, &c.AudienceType,
		&c.CreatedByUserID, &c.LastMessageAt, &c.LastMessagePreview,
		&c.CreatedAt, &c.UpdatedAt, &c.MemberCount)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c, errNotFound("Conversation")
		}
		return c, fmt.Errorf("communication: find conversation: %w", err)
	}
	return c, nil
}

// conversationWithMemberTx loads one conversation plus the
// caller's member row inside tx. Non-members get 404.
func conversationWithMemberTx(ctx context.Context, tx pgx.Tx, tenant, conversationID, userID string) (conversationRow, error) {
	var c conversationRow
	var m memberRow
	err := tx.QueryRow(ctx,
		`SELECT `+conversationColumns+`,
			(SELECT count(*) FROM conversation_members cm
			 WHERE cm.tenant_id = c.tenant_id AND cm.conversation_id = c.id),
			`+memberColumns+`
		 FROM conversations c
		 JOIN conversation_members m ON m.conversation_id = c.id AND m.tenant_id = c.tenant_id
		 WHERE c.tenant_id = $1 AND c.id = $2 AND m.user_id = $3`,
		tenant, conversationID, userID).Scan(&c.ID, &c.Type, &c.Title, &c.StructureID, &c.AudienceType,
		&c.CreatedByUserID, &c.LastMessageAt, &c.LastMessagePreview,
		&c.CreatedAt, &c.UpdatedAt, &c.MemberCount,
		&m.UserID, &m.Role, &m.Muted, &m.MuteUntil, &m.Archived,
		&m.IsRestricted, &m.RestrictedUntil, &m.RestrictedReason,
		&m.RestrictedBy, &m.JoinedAt, &m.CreatedBy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c, errNotFound("Conversation")
		}
		return c, fmt.Errorf("communication: find conversation: %w", err)
	}
	c.Member = &m
	return c, nil
}

// conversationDTO builds the contract Conversation for userID
// from a row that already carries the member row.
func (s *Service) conversationDTO(ctx context.Context, tenant string, c conversationRow, userID string) (Conversation, error) {
	out := Conversation{
		ID: c.ID, Type: c.Type, Title: c.Title, StructureID: c.StructureID,
		AudienceType: c.AudienceType, CreatedByUserID: c.CreatedByUserID,
		MemberCount: c.MemberCount, LastMessageAt: c.LastMessageAt,
		LastMessagePreview: c.LastMessagePreview,
		CreatedAt:          c.CreatedAt, UpdatedAt: c.UpdatedAt,
	}
	if c.Member != nil {
		out.IsMuted = c.Member.Muted
		out.MuteUntil = c.Member.MuteUntil
		out.IsArchived = c.Member.Archived
	}
	n, err := unreadFor(ctx, s.db.Pool(), tenant, c.ID, userID)
	if err != nil {
		return out, fmt.Errorf("communication: unread count: %w", err)
	}
	out.UnreadCount = n
	return out, nil
}

// ---- conversations ----

// CreateConversation creates a conversation inside the session
// tenant and adds the creator plus the listed members. A direct
// conversation needs exactly one other member; creating a second
// direct conversation with the same user returns 409
// communication.conversation_exists instead of a duplicate. A
// class conversation needs an existing structure; an announcement
// needs an audience. Emits communication.conversation.created in
// the same transaction.
func (s *Service) CreateConversation(ctx context.Context, auth *identity.AuthContext, req ConversationCreateRequest, correlationID string) (*Conversation, error) {
	tenant, err := requirePermission(auth, permConversationManage)
	if err != nil {
		return nil, err
	}
	switch req.Type {
	case ConvDirect, ConvGroup, ConvClass, ConvDepartment, ConvHostel, ConvTeacherParent, ConvAnnouncement:
	default:
		return nil, errComm("communication.validation_failed", 400, "type is invalid")
	}
	if len(req.Title) > 200 {
		return nil, errComm("communication.validation_failed", 400, "title is at most 200 characters")
	}
	if req.Type == ConvClass {
		if !validUUID(req.StructureID) {
			return nil, errComm("communication.validation_failed", 400, "structure_id is required for a class conversation and must be a valid UUID")
		}
	} else if req.StructureID != "" && !validUUID(req.StructureID) {
		return nil, errComm("communication.validation_failed", 400, "structure_id must be a valid UUID")
	}
	if req.Type == ConvAnnouncement {
		switch req.AudienceType {
		case AudienceAll, AudienceStudents, AudienceParents, AudienceStaff:
		default:
			return nil, errComm("communication.validation_failed", 400, "audience_type is required for an announcement conversation")
		}
	} else if req.AudienceType != "" {
		switch req.AudienceType {
		case AudienceAll, AudienceStudents, AudienceParents, AudienceStaff:
		default:
			return nil, errComm("communication.validation_failed", 400, "audience_type is invalid")
		}
	}
	if len(req.MemberUserIDs) == 0 {
		return nil, errComm("communication.validation_failed", 400, "at least one member is required")
	}
	seen := map[string]bool{}
	members := []string{}
	for _, id := range req.MemberUserIDs {
		if !validUUID(id) {
			return nil, errComm("communication.validation_failed", 400, "member_user_ids must be valid UUIDs")
		}
		if id == auth.User.ID {
			return nil, errComm("communication.validation_failed", 400, "the creator is added automatically; do not list yourself as a member")
		}
		if seen[id] {
			return nil, errComm("communication.validation_failed", 400, "one entry per member")
		}
		seen[id] = true
		members = append(members, id)
	}
	if req.Type == ConvDirect && len(members) != 1 {
		return nil, errComm("communication.validation_failed", 400, "a direct conversation needs exactly one other member")
	}
	// Every member must belong to the session tenant, and a
	// blocked user cannot be added to a new direct conversation
	// with the blocker.
	for _, id := range members {
		ok, err := userBelongsToTenant(ctx, s.db.Pool(), tenant, id)
		if err != nil {
			return nil, fmt.Errorf("communication: check member tenant: %w", err)
		}
		if !ok {
			return nil, errComm("communication.validation_failed", 400, "every member must belong to the session tenant")
		}
	}
	if req.Type == ConvDirect {
		blocked, err := s.blockedEitherWay(ctx, tenant, auth.User.ID, members[0])
		if err != nil {
			return nil, err
		}
		if blocked {
			return nil, errComm("communication.blocked", 403, "a blocked user cannot start a direct conversation")
		}
	}
	if req.Type == ConvClass {
		var found int
		if err := s.db.Pool().QueryRow(ctx,
			`SELECT count(*) FROM academic_structures WHERE tenant_id = $1 AND id = $2`,
			tenant, req.StructureID).Scan(&found); err != nil {
			return nil, fmt.Errorf("communication: check structure: %w", err)
		}
		if found == 0 {
			return nil, errComm("communication.validation_failed", 400, "structure_id does not name a structure in this tenant")
		}
	}

	var created conversationRow
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		if req.Type == ConvDirect {
			var existing string
			err := tx.QueryRow(ctx,
				`SELECT c.id::text FROM conversations c
				 WHERE c.tenant_id = $1 AND c.type = 'direct'
				   AND (SELECT count(*) FROM conversation_members cm
				        WHERE cm.tenant_id = c.tenant_id AND cm.conversation_id = c.id) = 2
				   AND EXISTS (SELECT 1 FROM conversation_members cm
				        WHERE cm.tenant_id = c.tenant_id AND cm.conversation_id = c.id AND cm.user_id = $2)
				   AND EXISTS (SELECT 1 FROM conversation_members cm
				        WHERE cm.tenant_id = c.tenant_id AND cm.conversation_id = c.id AND cm.user_id = $3)
				 LIMIT 1`,
				tenant, auth.User.ID, members[0]).Scan(&existing)
			if err == nil {
				return errComm("communication.conversation_exists", 409, "A direct conversation with this user already exists.")
			}
			if !errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("communication: check direct conversation: %w", err)
			}
		}
		title := nullableString(nil)
		if req.Type != ConvDirect && strings.TrimSpace(req.Title) != "" {
			t := strings.TrimSpace(req.Title)
			title = t
		}
		var audience any
		if req.Type == ConvAnnouncement {
			audience = req.AudienceType
		}
		var structure any
		if req.StructureID != "" {
			structure = req.StructureID
		}
		row, err := scanConversation(tx.QueryRow(ctx,
			`INSERT INTO conversations (tenant_id, type, title, structure_id, audience_type, created_by_user_id)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 RETURNING `+conversationColumnsInsert+`,
				(SELECT count(*) FROM conversation_members cm
				 WHERE cm.tenant_id = conversations.tenant_id AND cm.conversation_id = conversations.id)`,
			tenant, req.Type, title, structure, audience, auth.User.ID))
		if err != nil {
			return fmt.Errorf("communication: create conversation: %w", err)
		}
		created = row
		all := append([]string{auth.User.ID}, members...)
		for _, uid := range all {
			role := "member"
			if uid == auth.User.ID {
				role = "admin"
			}
			if _, err := tx.Exec(ctx,
				`INSERT INTO conversation_members (tenant_id, conversation_id, user_id, role)
				 VALUES ($1, $2, $3, $4)`,
				tenant, created.ID, uid, role); err != nil {
				return fmt.Errorf("communication: add member: %w", err)
			}
		}
		created.MemberCount = len(all)
		return appendEvent(ctx, s.outbox, tx, "communication.conversation.created", tenant, correlationID, map[string]any{
			"conversation_id": created.ID, "tenant_id": tenant,
			"creator_user_id": auth.User.ID, "type": req.Type,
		})
	})
	if err != nil {
		return nil, err
	}
	// The creator's own member row for the DTO view.
	m := &memberRow{UserID: auth.User.ID, Role: "admin", CreatedBy: auth.User.ID}
	created.Member = m
	dto, err := s.conversationDTO(ctx, tenant, created, auth.User.ID)
	if err != nil {
		return nil, err
	}
	return &dto, nil
}

// blockedEitherWay reports whether either user blocked the other.
func (s *Service) blockedEitherWay(ctx context.Context, tenant, a, b string) (bool, error) {
	var found int
	err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM blocks
		 WHERE tenant_id = $1 AND
		   ((blocked_by_user_id = $2 AND blocked_user_id = $3) OR
		    (blocked_by_user_id = $3 AND blocked_user_id = $2))`,
		tenant, a, b).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("communication: check blocks: %w", err)
	}
	return found > 0, nil
}

// ListConversations lists conversations the caller is a member
// of, newest activity first. Archived conversations are excluded
// unless includeArchived is true.
func (s *Service) ListConversations(ctx context.Context, auth *identity.AuthContext, typeFilter string, includeArchived bool, page, pageSize int) (ConversationListResponse, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return ConversationListResponse{}, err
	}
	switch typeFilter {
	case "", ConvDirect, ConvGroup, ConvClass, ConvDepartment, ConvHostel, ConvTeacherParent, ConvAnnouncement:
	default:
		return ConversationListResponse{}, errComm("communication.validation_failed", 400, "type is invalid")
	}
	where := `WHERE c.tenant_id = $1 AND m.user_id = $2`
	args := []any{tenant, auth.User.ID}
	if typeFilter != "" {
		args = append(args, typeFilter)
		where += fmt.Sprintf(" AND c.type = $%d", len(args))
	}
	if !includeArchived {
		where += " AND NOT m.archived"
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM conversations c
		 JOIN conversation_members m ON m.conversation_id = c.id AND m.tenant_id = c.tenant_id `+where,
		args...).Scan(&total); err != nil {
		return ConversationListResponse{}, fmt.Errorf("communication: count conversations: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+conversationColumns+`,
			(SELECT count(*) FROM conversation_members cm
			 WHERE cm.tenant_id = c.tenant_id AND cm.conversation_id = c.id),
			`+memberColumns+`
		 FROM conversations c
		 JOIN conversation_members m ON m.conversation_id = c.id AND m.tenant_id = c.tenant_id `+where+`
		 ORDER BY COALESCE(c.last_message_at, c.created_at) DESC, c.id DESC
		 LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return ConversationListResponse{}, fmt.Errorf("communication: list conversations: %w", err)
	}
	defer rows.Close()
	data := []Conversation{}
	for rows.Next() {
		c, err := scanConversationWithMember(rows)
		if err != nil {
			return ConversationListResponse{}, fmt.Errorf("communication: scan conversation: %w", err)
		}
		dto, err := s.conversationDTO(ctx, tenant, c, auth.User.ID)
		if err != nil {
			return ConversationListResponse{}, err
		}
		data = append(data, dto)
	}
	if err := rows.Err(); err != nil {
		return ConversationListResponse{}, err
	}
	return ConversationListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// GetConversation reads one conversation the caller is a member
// of. Non-members get 404, never 403.
func (s *Service) GetConversation(ctx context.Context, auth *identity.AuthContext, id string) (*Conversation, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errComm("communication.validation_failed", 400, "conversation id is not a valid UUID")
	}
	var c conversationRow
	var m memberRow
	err = s.db.Pool().QueryRow(ctx,
		`SELECT `+conversationColumns+`,
			(SELECT count(*) FROM conversation_members cm
			 WHERE cm.tenant_id = c.tenant_id AND cm.conversation_id = c.id),
			`+memberColumns+`
		 FROM conversations c
		 JOIN conversation_members m ON m.conversation_id = c.id AND m.tenant_id = c.tenant_id
		 WHERE c.tenant_id = $1 AND c.id = $2 AND m.user_id = $3`,
		tenant, id, auth.User.ID).Scan(&c.ID, &c.Type, &c.Title, &c.StructureID, &c.AudienceType,
		&c.CreatedByUserID, &c.LastMessageAt, &c.LastMessagePreview,
		&c.CreatedAt, &c.UpdatedAt, &c.MemberCount,
		&m.UserID, &m.Role, &m.Muted, &m.MuteUntil, &m.Archived,
		&m.IsRestricted, &m.RestrictedUntil, &m.RestrictedReason,
		&m.RestrictedBy, &m.JoinedAt, &m.CreatedBy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Conversation")
		}
		return nil, fmt.Errorf("communication: find conversation: %w", err)
	}
	c.Member = &m
	dto, err := s.conversationDTO(ctx, tenant, c, auth.User.ID)
	if err != nil {
		return nil, err
	}
	return &dto, nil
}

// UpdateConversation updates a conversation. Renaming needs the
// caller to be the creator or a conversation admin; mute and
// archive change only the caller's own view, never the
// conversation for other members.
func (s *Service) UpdateConversation(ctx context.Context, auth *identity.AuthContext, id string, req ConversationUpdateRequest) (*Conversation, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(id) {
		return nil, errComm("communication.validation_failed", 400, "conversation id is not a valid UUID")
	}
	if req.Title != nil && (strings.TrimSpace(*req.Title) == "" || len(*req.Title) > 200) {
		return nil, errComm("communication.validation_failed", 400, "title must be non-empty and at most 200 characters")
	}
	var updated conversationRow
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		c, err := conversationWithMemberTx(ctx, tx, tenant, id, auth.User.ID)
		if err != nil {
			return err
		}
		if req.Title != nil {
			if c.CreatedByUserID != auth.User.ID && c.Member.Role != "admin" {
				return errComm("communication.forbidden", 403, "only the conversation creator or a conversation admin may rename it")
			}
			if _, err := tx.Exec(ctx,
				`UPDATE conversations SET title = $1, updated_at = now()
				 WHERE tenant_id = $2 AND id = $3`,
				strings.TrimSpace(*req.Title), tenant, id); err != nil {
				return fmt.Errorf("communication: rename conversation: %w", err)
			}
		}
		sets := []string{}
		args := []any{tenant, id}
		if req.IsMuted != nil {
			args = append(args, *req.IsMuted)
			sets = append(sets, fmt.Sprintf("muted = $%d", len(args)))
			if *req.IsMuted && req.MuteUntil != nil {
				args = append(args, *req.MuteUntil)
				sets = append(sets, fmt.Sprintf("mute_until = $%d", len(args)))
			} else if *req.IsMuted {
				sets = append(sets, "mute_until = NULL")
			} else {
				sets = append(sets, "mute_until = NULL")
			}
		}
		if req.IsArchived != nil {
			args = append(args, *req.IsArchived)
			sets = append(sets, fmt.Sprintf("archived = $%d", len(args)))
		}
		if len(sets) > 0 {
			userPos := len(args) + 1
			if _, err := tx.Exec(ctx,
				`UPDATE conversation_members SET `+strings.Join(sets, ", ")+`, updated_at = now()
				 WHERE tenant_id = $1 AND conversation_id = $2 AND user_id = $`+fmt.Sprint(userPos),
				append(args, auth.User.ID)...); err != nil {
				return fmt.Errorf("communication: update member view: %w", err)
			}
		}
		c, err = conversationWithMemberTx(ctx, tx, tenant, id, auth.User.ID)
		if err != nil {
			return err
		}
		updated = c
		return nil
	})
	if err != nil {
		return nil, err
	}
	dto, err := s.conversationDTO(ctx, tenant, updated, auth.User.ID)
	if err != nil {
		return nil, err
	}
	return &dto, nil
}

// ---- members ----

// ListMembers lists members of a conversation the caller is a
// member of.
func (s *Service) ListMembers(ctx context.Context, auth *identity.AuthContext, conversationID string, page, pageSize int) (ConversationMemberListResponse, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return ConversationMemberListResponse{}, err
	}
	if !validUUID(conversationID) {
		return ConversationMemberListResponse{}, errComm("communication.validation_failed", 400, "conversation id is not a valid UUID")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return ConversationMemberListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM conversation_members WHERE tenant_id = $1 AND conversation_id = $2`,
		tenant, conversationID).Scan(&total); err != nil {
		return ConversationMemberListResponse{}, fmt.Errorf("communication: count members: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT user_id::text, role, joined_at, is_restricted, restricted_until, restricted_reason
		 FROM conversation_members
		 WHERE tenant_id = $1 AND conversation_id = $2
		 ORDER BY joined_at ASC, user_id ASC LIMIT $3 OFFSET $4`,
		tenant, conversationID, pageSize, (page-1)*pageSize)
	if err != nil {
		return ConversationMemberListResponse{}, fmt.Errorf("communication: list members: %w", err)
	}
	defer rows.Close()
	data := []ConversationMember{}
	for rows.Next() {
		var m ConversationMember
		if err := rows.Scan(&m.UserID, &m.Role, &m.JoinedAt, &m.IsRestricted, &m.RestrictedUntil, &m.RestrictedReason); err != nil {
			return ConversationMemberListResponse{}, fmt.Errorf("communication: scan member: %w", err)
		}
		data = append(data, m)
	}
	if err := rows.Err(); err != nil {
		return ConversationMemberListResponse{}, err
	}
	return ConversationMemberListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// AddMember adds a member to a conversation. Adding a member to
// a direct conversation is rejected with 400. The added user
// must belong to the session tenant.
func (s *Service) AddMember(ctx context.Context, auth *identity.AuthContext, conversationID string, req ConversationMemberCreateRequest) (*ConversationMember, error) {
	tenant, err := requirePermission(auth, permConversationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) || !validUUID(req.UserID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id and user_id must be valid UUIDs")
	}
	switch req.Role {
	case "member", "admin":
	default:
		return nil, errComm("communication.validation_failed", 400, "role must be member or admin")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return nil, err
	}
	ok, err := userBelongsToTenant(ctx, s.db.Pool(), tenant, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("communication: check member tenant: %w", err)
	}
	if !ok {
		return nil, errComm("communication.validation_failed", 400, "the user must belong to the session tenant")
	}
	var added *ConversationMember
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		c, err := conversationByIDTx(ctx, tx, tenant, conversationID)
		if err != nil {
			return err
		}
		if c.Type == ConvDirect {
			return errComm("communication.validation_failed", 400, "members cannot be added to a direct conversation")
		}
		var m ConversationMember
		err = tx.QueryRow(ctx,
			`INSERT INTO conversation_members (tenant_id, conversation_id, user_id, role)
			 VALUES ($1, $2, $3, $4)
			 RETURNING user_id::text, role, joined_at, is_restricted, restricted_until, restricted_reason`,
			tenant, conversationID, req.UserID, req.Role).Scan(
			&m.UserID, &m.Role, &m.JoinedAt, &m.IsRestricted, &m.RestrictedUntil, &m.RestrictedReason)
		if err != nil {
			if isUniqueViolation(err) {
				return errComm("communication.member_exists", 409, "this user is already a member")
			}
			return fmt.Errorf("communication: add member: %w", err)
		}
		added = &m
		return nil
	})
	if err != nil {
		return nil, err
	}
	return added, nil
}

// RemoveMember removes a member from a conversation. Direct
// conversations cannot remove the other member.
func (s *Service) RemoveMember(ctx context.Context, auth *identity.AuthContext, conversationID, userID string) (*ConversationMember, error) {
	tenant, err := requirePermission(auth, permConversationManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) || !validUUID(userID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id and user id must be valid UUIDs")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return nil, err
	}
	var removed *ConversationMember
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		c, err := conversationByIDTx(ctx, tx, tenant, conversationID)
		if err != nil {
			return err
		}
		if c.Type == ConvDirect {
			return errComm("communication.validation_failed", 400, "the other member of a direct conversation cannot be removed")
		}
		var m ConversationMember
		err = tx.QueryRow(ctx,
			`DELETE FROM conversation_members
			 WHERE tenant_id = $1 AND conversation_id = $2 AND user_id = $3
			 RETURNING user_id::text, role, joined_at, is_restricted, restricted_until, restricted_reason`,
			tenant, conversationID, userID).Scan(
			&m.UserID, &m.Role, &m.JoinedAt, &m.IsRestricted, &m.RestrictedUntil, &m.RestrictedReason)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Conversation member")
			}
			return fmt.Errorf("communication: remove member: %w", err)
		}
		removed = &m
		return nil
	})
	if err != nil {
		return nil, err
	}
	return removed, nil
}

// RestrictMember restricts a member from sending messages in
// this conversation (moderation). The restriction is recorded
// with its reason and expiry for audit, and emits
// communication.message.moderated.
func (s *Service) RestrictMember(ctx context.Context, auth *identity.AuthContext, conversationID, userID string, req MemberRestrictionCreateRequest, correlationID string) (*MemberRestriction, error) {
	tenant, err := requirePermission(auth, permModerate)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) || !validUUID(userID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id and user id must be valid UUIDs")
	}
	if strings.TrimSpace(req.Reason) == "" || len(req.Reason) > 2000 {
		return nil, errComm("communication.validation_failed", 400, "reason is required and at most 2000 characters")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return nil, err
	}
	var out *MemberRestriction
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var r MemberRestriction
		err := tx.QueryRow(ctx,
			`UPDATE conversation_members
			 SET is_restricted = true, restricted_until = $1, restricted_reason = $2,
			     restricted_by_user_id = $3, updated_at = now()
			 WHERE tenant_id = $4 AND conversation_id = $5 AND user_id = $6
			 RETURNING user_id::text, $5::uuid, $2::text, restricted_until, restricted_by_user_id::text, updated_at`,
			nullableTime(req.RestrictedUntil), strings.TrimSpace(req.Reason), auth.User.ID,
			tenant, conversationID, userID).Scan(
			&r.UserID, &r.ConversationID, &r.Reason, &r.RestrictedUntil, &r.RestrictedByUserID, &r.CreatedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Conversation member")
			}
			return fmt.Errorf("communication: restrict member: %w", err)
		}
		out = &r
		return appendEvent(ctx, s.outbox, tx, "communication.message.moderated", tenant, correlationID, map[string]any{
			"conversation_id": conversationID, "moderator_user_id": auth.User.ID,
			"restricted_user_id": userID, "action": "restricted",
		})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// LiftRestriction lifts a moderation restriction on a member.
func (s *Service) LiftRestriction(ctx context.Context, auth *identity.AuthContext, conversationID, userID string) (*MemberRestriction, error) {
	tenant, err := requirePermission(auth, permModerate)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) || !validUUID(userID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id and user id must be valid UUIDs")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return nil, err
	}
	var out *MemberRestriction
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var r MemberRestriction
		err := tx.QueryRow(ctx,
			`UPDATE conversation_members
			 SET is_restricted = false, restricted_until = NULL, restricted_reason = NULL,
			     restricted_by_user_id = NULL, updated_at = now()
			 WHERE tenant_id = $1 AND conversation_id = $2 AND user_id = $3
			 RETURNING user_id::text, $2::uuid,
				COALESCE(restricted_reason, ''), restricted_until,
				COALESCE(restricted_by_user_id::text, ''), updated_at`,
			tenant, conversationID, userID).Scan(
			&r.UserID, &r.ConversationID, &r.Reason, &r.RestrictedUntil, &r.RestrictedByUserID, &r.CreatedAt)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Conversation member")
			}
			return fmt.Errorf("communication: lift restriction: %w", err)
		}
		// restricted_by_user_id is NULL after the lift, so the
		// returned row cannot carry the moderator; report the
		// caller, who performed the lift.
		r.RestrictedByUserID = auth.User.ID
		r.Reason = ""
		out = &r
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// isUniqueViolation reports whether err is a PostgreSQL unique
// violation (SQLSTATE 23505).
func isUniqueViolation(err error) bool {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState() == "23505"
	}
	return strings.Contains(err.Error(), "duplicate key")
}
