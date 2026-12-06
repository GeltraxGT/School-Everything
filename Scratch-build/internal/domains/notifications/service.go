// Service is the notifications domain's business logic. Handlers
// do HTTP plumbing only; every rule lives here and is tested
// through the service and through HTTP. Tenant resolution comes
// from the authenticated session, never from a request field
// (ADR-011): every HTTP-facing method takes the identity
// AuthContext and derives the tenant from its active membership.
// Permissions resolve from the membership stored server-side.
//
// Delivery model (DOMAIN_MAP section 3.12, spec section 3 H):
// one notification record with a lifecycle; the inbox row is the
// source of truth and push delivery is never guaranteed. Create
// persists the row and the outbox event atomically, then fans out
// to push devices (persist-then-deliver). Quiet hours defer push
// (rows stay queued, never suppressed); a per-category opt-out
// suppresses push for that category only; the inbox row is always
// kept. Retries are bounded (MaxDeliveryAttempts) with backoff;
// exhaustion marks the notification failed, which is the
// dead-letter surface, and publishes
// notifications.delivery.failed. Invalid-token adapter feedback
// revokes the device and publishes
// notifications.device.invalidated, and the device is never
// retried again.
package notifications

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/database"
	"github.com/geltraxgt/school-everything/scratch-build/internal/platform/events"
	apperrors "github.com/geltraxgt/school-everything/scratch-build/internal/shared/errors"
	"github.com/geltraxgt/school-everything/scratch-build/internal/shared/ids"
)

// Permissions enforced here, per the OpenAPI contract. template
// management has no HTTP surface in the contract, so its
// permission is service-level only: a future template-management
// endpoint will carry it.
const (
	permInboxRead         = "notifications.inbox.read"
	permDeviceManage      = "notifications.device.manage"
	permPreferencesManage = "notifications.preferences.manage"
	permTemplateRead      = "notifications.template.read"
	permTemplateManage    = "notifications.template.manage"
)

// Event types this domain publishes, per api/events/.
const (
	eventNotificationCreated   = "notifications.notification.created"
	eventNotificationDelivered = "notifications.notification.delivered"
	eventDeliveryFailed        = "notifications.delivery.failed"
	eventDeviceRegistered      = "notifications.device.registered"
	eventDeviceRevoked         = "notifications.device.revoked"
	eventDeviceInvalidated     = "notifications.device.invalidated"
)

// Service owns notification persistence, delivery, and rules.
type Service struct {
	db           *database.DB
	outbox       *database.PostgresOutbox
	auth         *identity.Service
	push         PushAdapter
	email        EmailAdapter
	sms          SMSAdapter
	retryBackoff func(attempts int) time.Duration
	now          func() time.Time
}

// NewService returns a Service bound to db, with the fake push
// adapter and noop email/SMS adapters. auth resolves sessions and
// verifies CSRF tokens for the handlers; db must already have
// migrations applied.
func NewService(db *database.DB, auth *identity.Service) *Service {
	return NewServiceWithAdapters(db, auth, NewFakePushAdapter(), NoopEmailAdapter{}, NoopSMSAdapter{})
}

// NewServiceWithAdapters returns a Service bound to db with
// explicit delivery adapters. Tests inject a fake push adapter
// here to observe sends and arm failures.
func NewServiceWithAdapters(db *database.DB, auth *identity.Service, push PushAdapter, email EmailAdapter, sms SMSAdapter) *Service {
	if push == nil {
		push = NewFakePushAdapter()
	}
	if email == nil {
		email = NoopEmailAdapter{}
	}
	if sms == nil {
		sms = NoopSMSAdapter{}
	}
	return &Service{
		db: db, outbox: database.NewPostgresOutbox(db), auth: auth,
		push: push, email: email, sms: sms,
		retryBackoff: defaultRetryBackoff, now: time.Now,
	}
}

// Auth exposes the identity service the handlers authenticate with.
func (s *Service) Auth() *identity.Service { return s.auth }

// PushAdapter exposes the configured push adapter, for tests that
// need to observe sends.
func (s *Service) PushAdapter() PushAdapter { return s.push }

// SetRetryBackoff overrides the retry backoff (tests use zero so
// retries run immediately). Attempts is the number of attempts
// already made on the delivery row.
func (s *Service) SetRetryBackoff(fn func(attempts int) time.Duration) {
	if fn != nil {
		s.retryBackoff = fn
	}
}

// defaultRetryBackoff waits 2^attempts * 30s, capped at 10 minutes.
// attempts=1 waits 60s, attempts=2 waits 120s; attempts>=3 is
// terminal anyway (MaxDeliveryAttempts).
func defaultRetryBackoff(attempts int) time.Duration {
	d := 30 * time.Second
	for i := 0; i < attempts; i++ {
		d *= 2
		if d >= 10*time.Minute {
			return 10 * time.Minute
		}
	}
	return d
}

func errNotifications(code string, status int, message string) error {
	return apperrors.New("notifications", code, status, message)
}

func errForbidden(permission string) error {
	return apperrors.New("identity", "identity.forbidden", 403, "Permission "+permission+" is required.")
}

func errNotFound(what string) error {
	return errNotifications("notifications.not_found", 404, what+" was not found.")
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

// hashToken returns the SHA-256 hex digest of a push token, the
// only form ever stored (migration 0010). It mirrors identity's
// hashToken: the same algorithm, so a token hashes the same way
// in both domains.
func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func validCategory(c string) bool {
	for _, v := range ValidCategories {
		if v == c {
			return true
		}
	}
	return false
}

func validChannel(c string) bool {
	for _, v := range ValidChannels {
		if v == c {
			return true
		}
	}
	return false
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

// publishTx appends one event inside the caller's transaction, so
// the event lands atomically with the change it describes.
func (s *Service) publishTx(ctx context.Context, tx pgx.Tx, eventType, tenant, correlationID string, data map[string]any) error {
	return s.outbox.AppendTx(ctx, tx, events.Event{
		EventID: uuidString(), EventType: eventType, EventVersion: 1,
		TenantID: tenant, OccurredAt: s.now().UTC(), CorrelationID: correlationID,
		Data: data,
	})
}

// publish appends one event outside a business transaction. Used
// only for delivery outcomes, which happen after the business
// change committed (persist-then-deliver).
func (s *Service) publish(ctx context.Context, eventType, tenant, correlationID string, data map[string]any) error {
	return s.outbox.Append(ctx, events.Event{
		EventID: uuidString(), EventType: eventType, EventVersion: 1,
		TenantID: tenant, OccurredAt: s.now().UTC(), CorrelationID: correlationID,
		Data: data,
	})
}

// --- row scanning ---

const notificationColumns = `id::text, tenant_id::text, user_id::text, category,
	title, body, data, deep_link, related_resource_type, related_resource_id::text,
	delivery_status, dedup_key, read_at, created_at`

func scanNotification(row pgx.Row) (Notification, error) {
	var n Notification
	var raw []byte
	var readAt *time.Time
	err := row.Scan(&n.ID, &n.TenantID, &n.UserID, &n.Category, &n.Title, &n.Body,
		&raw, &n.DeepLink, &n.RelatedResourceType, &n.RelatedResourceID,
		&n.DeliveryStatus, &n.DedupKey, &readAt, &n.CreatedAt)
	if err != nil {
		return n, err
	}
	n.ReadAt = readAt
	n.IsRead = readAt != nil
	if len(raw) > 0 {
		var data map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			return n, fmt.Errorf("notifications: parse notification data: %w", err)
		}
		n.Data = data
	}
	if n.Data == nil {
		n.Data = map[string]any{}
	}
	return n, nil
}

const preferencesColumns = `tenant_id::text, user_id::text, push_enabled,
	email_enabled, sms_enabled, lock_screen_privacy, quiet_hours_start,
	quiet_hours_end, quiet_hours_timezone, categories, updated_at`

func scanPreferences(row pgx.Row) (NotificationPreferences, error) {
	var p NotificationPreferences
	var raw []byte
	err := row.Scan(&p.TenantID, &p.UserID, &p.PushEnabled, &p.EmailEnabled,
		&p.SMSEnabled, &p.LockScreenPrivacy, &p.QuietHoursStart, &p.QuietHoursEnd,
		&p.QuietHoursTimezone, &raw, &p.UpdatedAt)
	if err != nil {
		return p, err
	}
	if len(raw) > 0 {
		var cats map[string]bool
		if err := json.Unmarshal(raw, &cats); err != nil {
			return p, fmt.Errorf("notifications: parse preference categories: %w", err)
		}
		p.Categories = cats
	}
	if p.Categories == nil {
		p.Categories = map[string]bool{}
	}
	return p, nil
}

// defaultPreferences is the preference shape for a user with no
// stored row: push and email on, SMS off, minimal lock-screen
// content, no quiet hours, no per-category overrides.
func defaultPreferences(tenant, userID string) NotificationPreferences {
	return NotificationPreferences{
		TenantID: tenant, UserID: userID,
		PushEnabled: true, EmailEnabled: true, SMSEnabled: false,
		LockScreenPrivacy: PrivacyMinimal,
		Categories:        map[string]bool{},
	}
}

const templateColumns = `id::text, tenant_id::text, key, name, category,
	channels, default_title_template, default_body_template, locales,
	version, updated_at`

func scanTemplate(row pgx.Row) (NotificationTemplate, error) {
	var t NotificationTemplate
	var raw []byte
	err := row.Scan(&t.ID, &t.TenantID, &t.Key, &t.Name, &t.Category,
		&t.Channels, &t.DefaultTitleTemplate, &t.DefaultBodyTemplate,
		&raw, &t.Version, &t.UpdatedAt)
	if err != nil {
		return t, err
	}
	if len(raw) > 0 {
		var locales []TemplateLocale
		if err := json.Unmarshal(raw, &locales); err != nil {
			return t, fmt.Errorf("notifications: parse template locales: %w", err)
		}
		t.Locales = locales
	}
	if t.Channels == nil {
		t.Channels = []string{}
	}
	if t.Locales == nil {
		t.Locales = []TemplateLocale{}
	}
	return t, nil
}

const deviceColumns = `id::text, tenant_id::text, user_id::text, installation_id,
	platform, device_model, app_version, is_revoked, revoked_at,
	last_seen_at, created_at`

func scanDevice(row pgx.Row) (DeviceRegistration, error) {
	var d DeviceRegistration
	err := row.Scan(&d.ID, &d.TenantID, &d.UserID, &d.InstallationID,
		&d.Platform, &d.DeviceModel, &d.AppVersion, &d.IsRevoked,
		&d.RevokedAt, &d.LastSeenAt, &d.CreatedAt)
	if err != nil {
		return d, err
	}
	return d, nil
}

const pushDeliveryColumns = `id::text, tenant_id::text, notification_id::text,
	device_id::text, status, attempts, last_error, created_at, updated_at`

func scanPushDelivery(row pgx.Row) (PushDelivery, error) {
	var d PushDelivery
	err := row.Scan(&d.ID, &d.TenantID, &d.NotificationID, &d.DeviceID,
		&d.Status, &d.Attempts, &d.LastError, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return d, err
	}
	return d, nil
}

// --- validation ---

var hhmmPattern = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]$`)

// parseHHMM parses an HH:MM wall-clock time into minutes after midnight.
func parseHHMM(s string) (int, error) {
	if !hhmmPattern.MatchString(s) {
		return 0, errNotifications("notifications.validation_failed", 400, "quiet hours must be HH:MM (00:00-23:59)")
	}
	var h, m int
	if _, err := fmt.Sscanf(s, "%d:%d", &h, &m); err != nil {
		return 0, errNotifications("notifications.validation_failed", 400, "quiet hours must be HH:MM (00:00-23:59)")
	}
	return h*60 + m, nil
}

// inQuietHours reports whether now falls inside the user's quiet
// hours, evaluated in the quiet-hours timezone (UTC when unset).
// A window that crosses midnight (start > end) covers the
// overnight span. Quiet hours defer push delivery: the delivery
// rows stay queued, they are never suppressed.
func inQuietHours(prefs *NotificationPreferences, now time.Time) bool {
	if prefs == nil || prefs.QuietHoursStart == nil || prefs.QuietHoursEnd == nil {
		return false
	}
	start, err := parseHHMM(*prefs.QuietHoursStart)
	if err != nil {
		return false
	}
	end, err := parseHHMM(*prefs.QuietHoursEnd)
	if err != nil {
		return false
	}
	tz := "UTC"
	if prefs.QuietHoursTimezone != nil && *prefs.QuietHoursTimezone != "" {
		tz = *prefs.QuietHoursTimezone
	}
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	local := now.In(loc)
	cur := local.Hour()*60 + local.Minute()
	if start <= end {
		return cur >= start && cur < end
	}
	return cur >= start || cur < end
}

// validateCategories checks a per-category preference map: keys
// must be known categories.
func validateCategories(cats map[string]bool) error {
	for k := range cats {
		if !validCategory(k) {
			return errNotifications("notifications.validation_failed", 400, "unknown notification category in preferences: "+k)
		}
	}
	return nil
}

func validateChannels(channels []string) error {
	for _, c := range channels {
		if !validChannel(c) {
			return errNotifications("notifications.validation_failed", 400, "unknown delivery channel: "+c)
		}
	}
	return nil
}

// --- inbox ---

// ListInbox lists the requesting user's notifications, newest
// first. Filters: category (empty means all), unreadOnly.
func (s *Service) ListInbox(ctx context.Context, auth *identity.AuthContext, category string, unreadOnly bool, page, pageSize int) (NotificationListResponse, error) {
	tenant, err := requirePermission(auth, permInboxRead)
	if err != nil {
		return NotificationListResponse{}, err
	}
	if category != "" && !validCategory(category) {
		return NotificationListResponse{}, errNotifications("notifications.validation_failed", 400, "unknown notification category: "+category)
	}
	userID := auth.User.ID
	var total int
	var rows pgx.Rows
	where := "tenant_id = $1 AND user_id = $2"
	args := []any{tenant, userID}
	if category != "" {
		where += " AND category = $3"
		args = append(args, category)
	}
	if unreadOnly {
		where += " AND read_at IS NULL"
	}
	countSQL := "SELECT count(*) FROM notifications WHERE " + where
	if err := s.db.Pool().QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return NotificationListResponse{}, fmt.Errorf("notifications: count inbox: %w", err)
	}
	listSQL := "SELECT " + notificationColumns + " FROM notifications WHERE " + where +
		" ORDER BY created_at DESC, id DESC LIMIT $" + fmt.Sprint(len(args)+1) +
		" OFFSET $" + fmt.Sprint(len(args)+2)
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err = s.db.Pool().Query(ctx, listSQL, args...)
	if err != nil {
		return NotificationListResponse{}, fmt.Errorf("notifications: list inbox: %w", err)
	}
	defer rows.Close()
	out := []Notification{}
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return NotificationListResponse{}, err
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		return NotificationListResponse{}, fmt.Errorf("notifications: list inbox: %w", err)
	}
	return NotificationListResponse{Data: out, Pagination: paginate(page, pageSize, total)}, nil
}

// GetNotification returns one notification of the requesting
// user. A cross-tenant or another user's id returns 404, never a
// leak.
func (s *Service) GetNotification(ctx context.Context, auth *identity.AuthContext, notificationID string) (*Notification, error) {
	tenant, err := requirePermission(auth, permInboxRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(notificationID) {
		return nil, errNotifications("notifications.validation_failed", 400, "notification id is not a valid UUID")
	}
	n, err := scanNotification(s.db.Pool().QueryRow(ctx,
		`SELECT `+notificationColumns+` FROM notifications
		 WHERE tenant_id = $1 AND user_id = $2 AND id = $3`,
		tenant, auth.User.ID, notificationID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Notification")
		}
		return nil, fmt.Errorf("notifications: get notification: %w", err)
	}
	return &n, nil
}

// MarkRead marks one notification read for the requesting user.
// Marking read does not change delivery status.
func (s *Service) MarkRead(ctx context.Context, auth *identity.AuthContext, notificationID string) (*Notification, error) {
	tenant, err := requirePermission(auth, permInboxRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(notificationID) {
		return nil, errNotifications("notifications.validation_failed", 400, "notification id is not a valid UUID")
	}
	var n Notification
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanNotification(tx.QueryRow(ctx,
			`UPDATE notifications SET read_at = now(), updated_at = now()
			 WHERE tenant_id = $1 AND user_id = $2 AND id = $3
			 RETURNING `+notificationColumns,
			tenant, auth.User.ID, notificationID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Notification")
			}
			return fmt.Errorf("notifications: mark read: %w", err)
		}
		n = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &n, nil
}

// MarkAllRead marks every notification of the requesting user
// read and returns the first page of the inbox, now read.
func (s *Service) MarkAllRead(ctx context.Context, auth *identity.AuthContext) (NotificationListResponse, error) {
	tenant, err := requirePermission(auth, permInboxRead)
	if err != nil {
		return NotificationListResponse{}, err
	}
	if err := s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`UPDATE notifications SET read_at = now(), updated_at = now()
			 WHERE tenant_id = $1 AND user_id = $2 AND read_at IS NULL`,
			tenant, auth.User.ID); err != nil {
			return fmt.Errorf("notifications: mark all read: %w", err)
		}
		return nil
	}); err != nil {
		return NotificationListResponse{}, err
	}
	return s.ListInbox(ctx, auth, "", false, 1, 20)
}

// UnreadCounts returns the requesting user's unread total and
// per-category counts. Service-level: the contract serves
// UnreadCountsResponse from /api/v1/communication/unread, not
// from a notifications path.
func (s *Service) UnreadCounts(ctx context.Context, auth *identity.AuthContext) (UnreadCounts, error) {
	tenant, err := requirePermission(auth, permInboxRead)
	if err != nil {
		return UnreadCounts{}, err
	}
	out := UnreadCounts{Total: 0, ByCategory: map[string]int{}}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT category, count(*) FROM notifications
		 WHERE tenant_id = $1 AND user_id = $2 AND read_at IS NULL
		 GROUP BY category`,
		tenant, auth.User.ID)
	if err != nil {
		return UnreadCounts{}, fmt.Errorf("notifications: unread counts: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var category string
		var n int
		if err := rows.Scan(&category, &n); err != nil {
			return UnreadCounts{}, fmt.Errorf("notifications: unread counts: %w", err)
		}
		out.ByCategory[category] = n
		out.Total += n
	}
	if err := rows.Err(); err != nil {
		return UnreadCounts{}, fmt.Errorf("notifications: unread counts: %w", err)
	}
	return out, nil
}

// ListDeadLetters returns the requesting user's failed
// notifications: delivery exhausted, visible, never silently
// dropped. Service-level: the contract has no dead-letter HTTP
// path yet, so this is the read-only visibility surface a future
// endpoint will serve.
func (s *Service) ListDeadLetters(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (NotificationListResponse, error) {
	tenant, err := requirePermission(auth, permInboxRead)
	if err != nil {
		return NotificationListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM notifications
		 WHERE tenant_id = $1 AND user_id = $2 AND delivery_status = $3`,
		tenant, auth.User.ID, DeliveryFailed).Scan(&total); err != nil {
		return NotificationListResponse{}, fmt.Errorf("notifications: count dead letters: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+notificationColumns+` FROM notifications
		 WHERE tenant_id = $1 AND user_id = $2 AND delivery_status = $3
		 ORDER BY created_at DESC, id DESC LIMIT $4 OFFSET $5`,
		tenant, auth.User.ID, DeliveryFailed, pageSize, (page-1)*pageSize)
	if err != nil {
		return NotificationListResponse{}, fmt.Errorf("notifications: list dead letters: %w", err)
	}
	defer rows.Close()
	out := []Notification{}
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return NotificationListResponse{}, err
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		return NotificationListResponse{}, fmt.Errorf("notifications: list dead letters: %w", err)
	}
	return NotificationListResponse{Data: out, Pagination: paginate(page, pageSize, total)}, nil
}

// --- preferences ---

// loadPreferences returns the stored row, or defaults when the
// user has none. Defaults are not persisted by reads.
func (s *Service) loadPreferences(ctx context.Context, tenant, userID string) (NotificationPreferences, error) {
	p, err := scanPreferences(s.db.Pool().QueryRow(ctx,
		`SELECT `+preferencesColumns+` FROM notification_preferences
		 WHERE tenant_id = $1 AND user_id = $2`, tenant, userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return defaultPreferences(tenant, userID), nil
		}
		return p, fmt.Errorf("notifications: load preferences: %w", err)
	}
	return p, nil
}

// GetPreferences returns the requesting user's preferences,
// creating the default row on first read so the shape is stable
// and updated_at is real.
func (s *Service) GetPreferences(ctx context.Context, auth *identity.AuthContext) (*NotificationPreferences, error) {
	tenant, err := requirePermission(auth, permPreferencesManage)
	if err != nil {
		return nil, err
	}
	userID := auth.User.ID
	if _, err := s.db.Pool().Exec(ctx,
		`INSERT INTO notification_preferences (tenant_id, user_id)
		 VALUES ($1, $2) ON CONFLICT (tenant_id, user_id) DO NOTHING`,
		tenant, userID); err != nil {
		return nil, fmt.Errorf("notifications: ensure preferences: %w", err)
	}
	p, err := s.loadPreferences(ctx, tenant, userID)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// UpdatePreferences applies an allowlisted preference update for
// the requesting user only. Quiet hours are paired: setting a
// start without an end (or the reverse) is rejected, and an
// explicit null on start or end clears both. When quiet hours are
// set without a timezone, UTC is assumed.
func (s *Service) UpdatePreferences(ctx context.Context, auth *identity.AuthContext, req NotificationPreferencesUpdateRequest) (*NotificationPreferences, error) {
	tenant, err := requirePermission(auth, permPreferencesManage)
	if err != nil {
		return nil, err
	}
	if req.LockScreenPrivacy != nil && *req.LockScreenPrivacy != PrivacyMinimal && *req.LockScreenPrivacy != PrivacyFull {
		return nil, errNotifications("notifications.validation_failed", 400, "lock_screen_privacy must be minimal or full")
	}
	if err := validateCategories(req.Categories); err != nil {
		return nil, err
	}
	current, err := s.loadPreferences(ctx, tenant, auth.User.ID)
	if err != nil {
		return nil, err
	}
	next := current
	if req.PushEnabled != nil {
		next.PushEnabled = *req.PushEnabled
	}
	if req.EmailEnabled != nil {
		next.EmailEnabled = *req.EmailEnabled
	}
	if req.SMSEnabled != nil {
		next.SMSEnabled = *req.SMSEnabled
	}
	if req.LockScreenPrivacy != nil {
		next.LockScreenPrivacy = *req.LockScreenPrivacy
	}
	clearQuiet := false
	if req.QuietHoursStart.Present && req.QuietHoursStart.Value == nil {
		clearQuiet = true
	}
	if req.QuietHoursEnd.Present && req.QuietHoursEnd.Value == nil {
		clearQuiet = true
	}
	if clearQuiet {
		next.QuietHoursStart, next.QuietHoursEnd, next.QuietHoursTimezone = nil, nil, nil
	} else {
		if req.QuietHoursStart.Present {
			next.QuietHoursStart = req.QuietHoursStart.Value
		}
		if req.QuietHoursEnd.Present {
			next.QuietHoursEnd = req.QuietHoursEnd.Value
		}
		if req.QuietHoursTimezone.Present {
			next.QuietHoursTimezone = req.QuietHoursTimezone.Value
		}
	}
	// Quiet hours are paired: start set iff end set.
	if (next.QuietHoursStart == nil) != (next.QuietHoursEnd == nil) {
		return nil, errNotifications("notifications.validation_failed", 400, "quiet_hours_start and quiet_hours_end must be set together")
	}
	if next.QuietHoursStart != nil {
		if _, err := parseHHMM(*next.QuietHoursStart); err != nil {
			return nil, err
		}
		if _, err := parseHHMM(*next.QuietHoursEnd); err != nil {
			return nil, err
		}
		if next.QuietHoursTimezone == nil || strings.TrimSpace(*next.QuietHoursTimezone) == "" {
			tz := "UTC"
			next.QuietHoursTimezone = &tz
		} else if _, err := time.LoadLocation(*next.QuietHoursTimezone); err != nil {
			return nil, errNotifications("notifications.validation_failed", 400, "quiet_hours_timezone is not a valid IANA timezone")
		}
	}
	// Per-category overrides merge: only listed categories change.
	merged := map[string]bool{}
	for k, v := range current.Categories {
		merged[k] = v
	}
	for k, v := range req.Categories {
		merged[k] = v
	}
	next.Categories = merged
	catsRaw, err := json.Marshal(merged)
	if err != nil {
		return nil, errNotifications("notifications.validation_failed", 400, "categories are invalid")
	}
	var updated NotificationPreferences
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanPreferences(tx.QueryRow(ctx,
			`INSERT INTO notification_preferences
				(tenant_id, user_id, push_enabled, email_enabled, sms_enabled,
				 lock_screen_privacy, quiet_hours_start, quiet_hours_end,
				 quiet_hours_timezone, categories)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			 ON CONFLICT (tenant_id, user_id) DO UPDATE SET
				push_enabled = EXCLUDED.push_enabled,
				email_enabled = EXCLUDED.email_enabled,
				sms_enabled = EXCLUDED.sms_enabled,
				lock_screen_privacy = EXCLUDED.lock_screen_privacy,
				quiet_hours_start = EXCLUDED.quiet_hours_start,
				quiet_hours_end = EXCLUDED.quiet_hours_end,
				quiet_hours_timezone = EXCLUDED.quiet_hours_timezone,
				categories = EXCLUDED.categories,
				updated_at = now()
			 RETURNING `+preferencesColumns,
			tenant, auth.User.ID, next.PushEnabled, next.EmailEnabled, next.SMSEnabled,
			next.LockScreenPrivacy, next.QuietHoursStart, next.QuietHoursEnd,
			next.QuietHoursTimezone, catsRaw))
		if err != nil {
			return fmt.Errorf("notifications: update preferences: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// --- templates ---

// placeholderPattern matches {{name}} with optional spaces.
// Template definitions carry placeholders only: no user data
// beyond a placeholder name is ever stored in a template.
var placeholderPattern = regexp.MustCompile(`\{\{\s*([A-Za-z_][A-Za-z0-9_]*)\s*\}\}`)

// validateTemplateText checks a template string: balanced braces
// and well-formed placeholders only.
func validateTemplateText(text string, field string) error {
	if strings.Count(text, "{{") != strings.Count(text, "}}") {
		return errNotifications("notifications.validation_failed", 400, field+" has unbalanced template placeholders")
	}
	// Any {{...}} that does not match the placeholder shape is a
	// malformed placeholder.
	stripped := placeholderPattern.ReplaceAllString(text, "")
	if strings.Contains(stripped, "{{") || strings.Contains(stripped, "}}") {
		return errNotifications("notifications.validation_failed", 400, field+" has a malformed template placeholder")
	}
	return nil
}

func validateTemplateLocales(locales []TemplateLocale) error {
	seen := map[string]bool{}
	for _, l := range locales {
		if strings.TrimSpace(l.Locale) == "" {
			return errNotifications("notifications.validation_failed", 400, "every template locale needs a locale")
		}
		if seen[l.Locale] {
			return errNotifications("notifications.validation_failed", 400, "duplicate template locale: "+l.Locale)
		}
		seen[l.Locale] = true
		if err := validateTemplateText(l.TitleTemplate, "locale title_template"); err != nil {
			return err
		}
		if err := validateTemplateText(l.BodyTemplate, "locale body_template"); err != nil {
			return err
		}
	}
	return nil
}

func validateTemplateReq(req TemplateCreateRequest) error {
	if strings.TrimSpace(req.Key) == "" || len(req.Key) > 128 {
		return errNotifications("notifications.validation_failed", 400, "key is required and at most 128 characters")
	}
	if strings.TrimSpace(req.Name) == "" || len(req.Name) > 200 {
		return errNotifications("notifications.validation_failed", 400, "name is required and at most 200 characters")
	}
	if !validCategory(req.Category) {
		return errNotifications("notifications.validation_failed", 400, "unknown notification category: "+req.Category)
	}
	if err := validateChannels(req.Channels); err != nil {
		return err
	}
	if strings.TrimSpace(req.DefaultTitleTemplate) == "" || len(req.DefaultTitleTemplate) > 500 {
		return errNotifications("notifications.validation_failed", 400, "default_title_template is required and at most 500 characters")
	}
	if len(req.DefaultBodyTemplate) > 2000 {
		return errNotifications("notifications.validation_failed", 400, "default_body_template is at most 2000 characters")
	}
	if err := validateTemplateText(req.DefaultTitleTemplate, "default_title_template"); err != nil {
		return err
	}
	if err := validateTemplateText(req.DefaultBodyTemplate, "default_body_template"); err != nil {
		return err
	}
	return validateTemplateLocales(req.Locales)
}

// CreateTemplate creates a versioned template (version 1) in the
// session tenant. Templates are read-only in the HTTP contract,
// so this is service-level: seeds and other domains create
// templates through it. A duplicate key in the tenant is a 409.
func (s *Service) CreateTemplate(ctx context.Context, auth *identity.AuthContext, req TemplateCreateRequest) (*NotificationTemplate, error) {
	tenant, err := requirePermission(auth, permTemplateManage)
	if err != nil {
		return nil, err
	}
	if err := validateTemplateReq(req); err != nil {
		return nil, err
	}
	localesRaw, err := json.Marshal(nonNilLocales(req.Locales))
	if err != nil {
		return nil, errNotifications("notifications.validation_failed", 400, "locales are invalid")
	}
	channels := nonNilStrings(req.Channels)
	var created NotificationTemplate
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanTemplate(tx.QueryRow(ctx,
			`INSERT INTO notification_templates
				(tenant_id, key, name, category, channels,
				 default_title_template, default_body_template, locales, version)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, 1)
			 RETURNING `+templateColumns,
			tenant, strings.TrimSpace(req.Key), strings.TrimSpace(req.Name), req.Category,
			channels, req.DefaultTitleTemplate, req.DefaultBodyTemplate, localesRaw))
		if err != nil {
			if isUniqueViolation(err) {
				return errNotifications("notifications.template_exists", 409, "a template with this key already exists in this tenant")
			}
			return fmt.Errorf("notifications: create template: %w", err)
		}
		created = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &created, nil
}

// UpdateTemplate updates a template and bumps its version by one.
// Service-level, like CreateTemplate: no HTTP surface yet.
func (s *Service) UpdateTemplate(ctx context.Context, auth *identity.AuthContext, templateID string, req TemplateUpdateRequest) (*NotificationTemplate, error) {
	tenant, err := requirePermission(auth, permTemplateManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(templateID) {
		return nil, errNotifications("notifications.validation_failed", 400, "template id is not a valid UUID")
	}
	current, err := s.getTemplateRow(ctx, tenant, templateID)
	if err != nil {
		return nil, err
	}
	next := *current
	if req.Name != nil {
		if strings.TrimSpace(*req.Name) == "" || len(*req.Name) > 200 {
			return nil, errNotifications("notifications.validation_failed", 400, "name is required and at most 200 characters")
		}
		next.Name = strings.TrimSpace(*req.Name)
	}
	if req.Category != nil {
		if !validCategory(*req.Category) {
			return nil, errNotifications("notifications.validation_failed", 400, "unknown notification category: "+*req.Category)
		}
		next.Category = *req.Category
	}
	if req.Channels != nil {
		if err := validateChannels(req.Channels); err != nil {
			return nil, err
		}
		next.Channels = req.Channels
	}
	if req.DefaultTitleTemplate != nil {
		if strings.TrimSpace(*req.DefaultTitleTemplate) == "" || len(*req.DefaultTitleTemplate) > 500 {
			return nil, errNotifications("notifications.validation_failed", 400, "default_title_template is required and at most 500 characters")
		}
		if err := validateTemplateText(*req.DefaultTitleTemplate, "default_title_template"); err != nil {
			return nil, err
		}
		next.DefaultTitleTemplate = *req.DefaultTitleTemplate
	}
	if req.DefaultBodyTemplate != nil {
		if len(*req.DefaultBodyTemplate) > 2000 {
			return nil, errNotifications("notifications.validation_failed", 400, "default_body_template is at most 2000 characters")
		}
		if err := validateTemplateText(*req.DefaultBodyTemplate, "default_body_template"); err != nil {
			return nil, err
		}
		next.DefaultBodyTemplate = *req.DefaultBodyTemplate
	}
	if req.Locales != nil {
		if err := validateTemplateLocales(req.Locales); err != nil {
			return nil, err
		}
		next.Locales = req.Locales
	}
	localesRaw, err := json.Marshal(nonNilLocales(next.Locales))
	if err != nil {
		return nil, errNotifications("notifications.validation_failed", 400, "locales are invalid")
	}
	var updated NotificationTemplate
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanTemplate(tx.QueryRow(ctx,
			`UPDATE notification_templates
			 SET name = $2, category = $3, channels = $4,
				 default_title_template = $5, default_body_template = $6,
				 locales = $7, version = version + 1, updated_at = now()
			 WHERE tenant_id = $1 AND id = $8
			 RETURNING `+templateColumns,
			tenant, next.Name, next.Category, nonNilStrings(next.Channels),
			next.DefaultTitleTemplate, next.DefaultBodyTemplate, localesRaw, templateID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Notification template")
			}
			return fmt.Errorf("notifications: update template: %w", err)
		}
		updated = row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

// getTemplateRow loads one template row of the tenant, or 404.
func (s *Service) getTemplateRow(ctx context.Context, tenant, templateID string) (*NotificationTemplate, error) {
	t, err := scanTemplate(s.db.Pool().QueryRow(ctx,
		`SELECT `+templateColumns+` FROM notification_templates
		 WHERE tenant_id = $1 AND id = $2`, tenant, templateID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Notification template")
		}
		return nil, fmt.Errorf("notifications: get template: %w", err)
	}
	return &t, nil
}

// GetTemplate returns one template of the session tenant.
func (s *Service) GetTemplate(ctx context.Context, auth *identity.AuthContext, templateID string) (*NotificationTemplate, error) {
	tenant, err := requirePermission(auth, permTemplateRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(templateID) {
		return nil, errNotifications("notifications.validation_failed", 400, "template id is not a valid UUID")
	}
	return s.getTemplateRow(ctx, tenant, templateID)
}

// getTemplateByKey loads one template by key in a tenant, for
// rendering. Internal: no auth context, the caller resolved the
// tenant.
func (s *Service) getTemplateByKey(ctx context.Context, tenant, key string) (*NotificationTemplate, error) {
	t, err := scanTemplate(s.db.Pool().QueryRow(ctx,
		`SELECT `+templateColumns+` FROM notification_templates
		 WHERE tenant_id = $1 AND key = $2`, tenant, key))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Notification template")
		}
		return nil, fmt.Errorf("notifications: get template by key: %w", err)
	}
	return &t, nil
}

// ListTemplates lists templates of the session tenant, optionally
// filtered by category, key order.
func (s *Service) ListTemplates(ctx context.Context, auth *identity.AuthContext, category string, page, pageSize int) (NotificationTemplateListResponse, error) {
	tenant, err := requirePermission(auth, permTemplateRead)
	if err != nil {
		return NotificationTemplateListResponse{}, err
	}
	if category != "" && !validCategory(category) {
		return NotificationTemplateListResponse{}, errNotifications("notifications.validation_failed", 400, "unknown notification category: "+category)
	}
	var total int
	var rows pgx.Rows
	if category == "" {
		if err := s.db.Pool().QueryRow(ctx,
			`SELECT count(*) FROM notification_templates WHERE tenant_id = $1`, tenant).Scan(&total); err != nil {
			return NotificationTemplateListResponse{}, fmt.Errorf("notifications: count templates: %w", err)
		}
		rows, err = s.db.Pool().Query(ctx,
			`SELECT `+templateColumns+` FROM notification_templates
			 WHERE tenant_id = $1 ORDER BY key ASC LIMIT $2 OFFSET $3`,
			tenant, pageSize, (page-1)*pageSize)
	} else {
		if err := s.db.Pool().QueryRow(ctx,
			`SELECT count(*) FROM notification_templates WHERE tenant_id = $1 AND category = $2`,
			tenant, category).Scan(&total); err != nil {
			return NotificationTemplateListResponse{}, fmt.Errorf("notifications: count templates: %w", err)
		}
		rows, err = s.db.Pool().Query(ctx,
			`SELECT `+templateColumns+` FROM notification_templates
			 WHERE tenant_id = $1 AND category = $2 ORDER BY key ASC LIMIT $3 OFFSET $4`,
			tenant, category, pageSize, (page-1)*pageSize)
	}
	if err != nil {
		return NotificationTemplateListResponse{}, fmt.Errorf("notifications: list templates: %w", err)
	}
	defer rows.Close()
	out := []NotificationTemplate{}
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return NotificationTemplateListResponse{}, err
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return NotificationTemplateListResponse{}, fmt.Errorf("notifications: list templates: %w", err)
	}
	return NotificationTemplateListResponse{Data: out, Pagination: paginate(page, pageSize, total)}, nil
}

// RenderTemplate renders a template's title and body for a locale
// with variables. The locale variant wins when present; otherwise
// the default wins. Every placeholder in the chosen text must have
// a variable, or rendering fails: a notification must never go out
// with a raw {{placeholder}} in it.
func RenderTemplate(tmpl *NotificationTemplate, locale string, vars map[string]string) (title, body string, err error) {
	if tmpl == nil {
		return "", "", errNotifications("notifications.validation_failed", 400, "template is required")
	}
	titleTmpl, bodyTmpl := tmpl.DefaultTitleTemplate, tmpl.DefaultBodyTemplate
	for _, l := range tmpl.Locales {
		if l.Locale == locale {
			titleTmpl, bodyTmpl = l.TitleTemplate, l.BodyTemplate
			break
		}
	}
	if title, err = renderText(titleTmpl, vars); err != nil {
		return "", "", err
	}
	if body, err = renderText(bodyTmpl, vars); err != nil {
		return "", "", err
	}
	return title, body, nil
}

// renderText substitutes {{name}} placeholders. A placeholder
// without a variable is an error; extra variables are ignored.
func renderText(text string, vars map[string]string) (string, error) {
	var missing string
	out := placeholderPattern.ReplaceAllStringFunc(text, func(m string) string {
		name := placeholderPattern.FindStringSubmatch(m)[1]
		v, ok := vars[name]
		if !ok {
			missing = name
			return m
		}
		return v
	})
	if missing != "" {
		return "", errNotifications("notifications.validation_failed", 400, "template variable is missing: "+missing)
	}
	return out, nil
}

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func nonNilLocales(in []TemplateLocale) []TemplateLocale {
	if in == nil {
		return []TemplateLocale{}
	}
	return in
}

// isUniqueViolation reports whether err is a PostgreSQL unique
// violation (SQLSTATE 23505).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	return strings.Contains(err.Error(), "duplicate key")
}

// --- create + delivery ---

// DeliveryReport summarizes what fan-out did for one
// notification. It is informational: the inbox row is
// authoritative and delivery is never guaranteed.
type DeliveryReport struct {
	PushAttempted      int
	PushDelivered      int
	PushFailed         int
	DeferredQuietHours bool
	CategorySuppressed bool
	EmailAttempted     bool
	EmailError         string
	SMSAttempted       bool
	SMSError           string
}

// validateCreate checks a create request: recipient, category,
// title/body lengths, channels, and template rendering inputs.
func validateCreate(req NotificationCreateRequest) error {
	if !validUUID(req.UserID) {
		return errNotifications("notifications.validation_failed", 400, "user_id is not a valid UUID")
	}
	if !validCategory(req.Category) {
		return errNotifications("notifications.validation_failed", 400, "unknown notification category: "+req.Category)
	}
	if strings.TrimSpace(req.Title) == "" || len(req.Title) > 200 {
		return errNotifications("notifications.validation_failed", 400, "title is required and at most 200 characters")
	}
	if len(req.Body) > 1000 {
		return errNotifications("notifications.validation_failed", 400, "body is at most 1000 characters")
	}
	if req.DedupKey != nil && len(*req.DedupKey) > 128 {
		return errNotifications("notifications.validation_failed", 400, "dedup_key is at most 128 characters")
	}
	if req.RelatedResourceID != nil && *req.RelatedResourceID != "" && !validUUID(*req.RelatedResourceID) {
		return errNotifications("notifications.validation_failed", 400, "related_resource_id is not a valid UUID")
	}
	return validateChannels(req.Channels)
}

// recipientIsMember reports whether the user is a member of the
// tenant. A notification in a tenant to a non-member would be a
// leak vector, so creation requires membership.
func (s *Service) recipientIsMember(ctx context.Context, tenant, userID string) (bool, error) {
	var n int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM user_tenant_memberships
		 WHERE tenant_id = $1 AND user_id = $2`, tenant, userID).Scan(&n); err != nil {
		return false, fmt.Errorf("notifications: check recipient membership: %w", err)
	}
	return n > 0, nil
}

// CreateNotification persists one notification and fans out
// delivery. It is the published interface other domains call:
// there is no HTTP create endpoint in the contract. The row and
// the notifications.notification.created event commit atomically
// (TenantTxWithSetting); delivery happens after the commit
// (persist-then-deliver). A duplicate dedup key returns the stored
// row without a second delivery or a second event.
func (s *Service) CreateNotification(ctx context.Context, tenant string, req NotificationCreateRequest, correlationID string) (*Notification, *DeliveryReport, error) {
	if strings.TrimSpace(tenant) == "" || !validUUID(tenant) {
		return nil, nil, errNotifications("notifications.validation_failed", 400, "tenant_id is not a valid UUID")
	}
	// A template renders title/body; explicit title/body win when
	// no template key is given.
	if req.TemplateKey != "" {
		tmpl, err := s.getTemplateByKey(ctx, tenant, req.TemplateKey)
		if err != nil {
			return nil, nil, err
		}
		title, body, err := RenderTemplate(tmpl, req.Locale, req.Variables)
		if err != nil {
			return nil, nil, err
		}
		req.Title, req.Body = title, body
		if req.Category == "" {
			req.Category = tmpl.Category
		}
	}
	if err := validateCreate(req); err != nil {
		return nil, nil, err
	}
	member, err := s.recipientIsMember(ctx, tenant, req.UserID)
	if err != nil {
		return nil, nil, err
	}
	if !member {
		return nil, nil, errNotFound("Recipient user")
	}
	channels := req.Channels
	if len(channels) == 0 {
		channels = []string{ChannelInApp, ChannelPush}
	}
	dataRaw, err := json.Marshal(nonNilData(req.Data))
	if err != nil {
		return nil, nil, errNotifications("notifications.validation_failed", 400, "data is invalid")
	}
	var created Notification
	isDuplicate := false
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		row, err := scanNotification(tx.QueryRow(ctx,
			`INSERT INTO notifications
				(tenant_id, user_id, category, title, body, data,
				 deep_link, related_resource_type, related_resource_id, dedup_key)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			 ON CONFLICT (tenant_id, user_id, category, dedup_key)
				WHERE dedup_key IS NOT NULL
			 DO NOTHING
			 RETURNING `+notificationColumns,
			tenant, req.UserID, req.Category, strings.TrimSpace(req.Title), req.Body,
			dataRaw, req.DeepLink, req.RelatedResourceType, req.RelatedResourceID, req.DedupKey))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				// Dedup hit: the row already exists.
				isDuplicate = true
				return nil
			}
			return fmt.Errorf("notifications: create notification: %w", err)
		}
		created = row
		return s.publishTx(ctx, tx, eventNotificationCreated, tenant, correlationID, map[string]any{
			"notification_id": created.ID, "user_id": created.UserID, "category": created.Category,
		})
	})
	if err != nil {
		return nil, nil, err
	}
	if isDuplicate {
		if req.DedupKey == nil {
			// Cannot happen: DO NOTHING only fires on the dedup
			// conflict, which needs a key. Defensive: re-read by
			// key is impossible without one, so report it.
			return nil, nil, fmt.Errorf("notifications: duplicate insert without a dedup key")
		}
		existing, err := s.notificationByDedupKey(ctx, tenant, req.UserID, req.Category, *req.DedupKey)
		if err != nil {
			return nil, nil, err
		}
		return existing, &DeliveryReport{}, nil
	}
	report, err := s.deliver(ctx, tenant, &created, channels, correlationID)
	if err != nil {
		return nil, nil, err
	}
	// deliver() updates delivery_status in the database; return
	// the fresh row, not the pre-delivery insert.
	fresh, err := s.notificationByID(ctx, tenant, created.ID)
	if err != nil {
		return nil, nil, err
	}
	return fresh, report, nil
}

// notificationByDedupKey loads the stored row for a dedup key.
func (s *Service) notificationByDedupKey(ctx context.Context, tenant, userID, category, dedupKey string) (*Notification, error) {
	n, err := scanNotification(s.db.Pool().QueryRow(ctx,
		`SELECT `+notificationColumns+` FROM notifications
		 WHERE tenant_id = $1 AND user_id = $2 AND category = $3 AND dedup_key = $4`,
		tenant, userID, category, dedupKey))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Notification")
		}
		return nil, fmt.Errorf("notifications: load dedup notification: %w", err)
	}
	return &n, nil
}

func nonNilData(in map[string]any) map[string]any {
	if in == nil {
		return map[string]any{}
	}
	return in
}

// activeDevices lists the user's non-revoked devices, for fan-out.
func (s *Service) activeDevices(ctx context.Context, tenant, userID string) ([]DeviceRegistration, error) {
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+deviceColumns+` FROM devices
		 WHERE tenant_id = $1 AND user_id = $2 AND revoked_at IS NULL
		 ORDER BY last_seen_at DESC`,
		tenant, userID)
	if err != nil {
		return nil, fmt.Errorf("notifications: list active devices: %w", err)
	}
	defer rows.Close()
	out := []DeviceRegistration{}
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("notifications: list active devices: %w", err)
	}
	return out, nil
}

// deliver fans a stored notification out over the requested
// channels. In-app delivery is the inbox row itself. Push goes to
// every active device through the push adapter; quiet hours leave
// the delivery rows queued for later; a category opt-out or a
// disabled push channel skips push entirely.
func (s *Service) deliver(ctx context.Context, tenant string, n *Notification, channels []string, correlationID string) (*DeliveryReport, error) {
	report := &DeliveryReport{}
	prefs, err := s.loadPreferences(ctx, tenant, n.UserID)
	if err != nil {
		return nil, err
	}
	// A per-category opt-out suppresses delivery of that category.
	// The inbox row stays: it is the source of truth.
	if optedOut, ok := prefs.Categories[n.Category]; ok && !optedOut {
		report.CategorySuppressed = true
		return report, nil
	}
	wantPush, wantEmail, wantSMS := false, false, false
	for _, c := range channels {
		switch c {
		case ChannelPush:
			wantPush = true
		case ChannelEmail:
			wantEmail = true
		case ChannelSMS:
			wantSMS = true
		}
	}
	if wantEmail && prefs.EmailEnabled {
		report.EmailAttempted = true
		if err := s.email.Send(ctx, EmailMessage{UserID: n.UserID, Subject: n.Title, Body: n.Body}); err != nil {
			report.EmailError = err.Error()
		} else if err := s.publish(ctx, eventNotificationDelivered, tenant, correlationID, map[string]any{
			"notification_id": n.ID, "user_id": n.UserID, "channel": ChannelEmail,
		}); err != nil {
			return nil, err
		}
	}
	if wantSMS && prefs.SMSEnabled {
		report.SMSAttempted = true
		if err := s.sms.Send(ctx, SMSMessage{UserID: n.UserID, Body: n.Title + "\n" + n.Body}); err != nil {
			report.SMSError = err.Error()
		} else if err := s.publish(ctx, eventNotificationDelivered, tenant, correlationID, map[string]any{
			"notification_id": n.ID, "user_id": n.UserID, "channel": ChannelSMS,
		}); err != nil {
			return nil, err
		}
	}
	if !wantPush || !prefs.PushEnabled {
		return report, nil
	}
	devices, err := s.activeDevices(ctx, tenant, n.UserID)
	if err != nil {
		return nil, err
	}
	if len(devices) == 0 {
		return report, nil
	}
	// Quiet hours defer push: queue the delivery rows now, attempt
	// them later (RetryDeliveries re-checks quiet hours).
	if inQuietHours(&prefs, s.now()) {
		report.DeferredQuietHours = true
		for _, d := range devices {
			if _, err := s.createDeliveryRow(ctx, tenant, n.ID, d.ID); err != nil {
				return nil, err
			}
		}
		return report, nil
	}
	// Lock-screen privacy minimal: the push payload carries the
	// title only.
	pushBody := n.Body
	if prefs.LockScreenPrivacy == PrivacyMinimal {
		pushBody = ""
	}
	msg := PushMessage{
		NotificationID: n.ID, UserID: n.UserID, Category: n.Category,
		Title: n.Title, Body: pushBody, DeepLink: n.DeepLink,
		Data: map[string]string{"category": n.Category},
	}
	for _, d := range devices {
		deliveryID, err := s.createDeliveryRow(ctx, tenant, n.ID, d.ID)
		if err != nil {
			return nil, err
		}
		report.PushAttempted++
		tokenHash, err := s.deviceTokenHash(ctx, tenant, d.ID)
		if err != nil {
			return nil, err
		}
		res := s.push.Send(ctx, DeviceTarget{DeviceID: d.ID, Platform: d.Platform, TokenHash: tokenHash}, msg)
		if err := s.recordAttempt(ctx, tenant, deliveryID, res); err != nil {
			return nil, err
		}
		switch {
		case res.Delivered:
			report.PushDelivered++
			if err := s.publish(ctx, eventNotificationDelivered, tenant, correlationID, map[string]any{
				"notification_id": n.ID, "user_id": n.UserID,
				"channel": ChannelPush, "device_id": d.ID,
			}); err != nil {
				return nil, err
			}
		case res.InvalidToken:
			report.PushFailed++
			if err := s.invalidateDevice(ctx, tenant, d.ID, correlationID, "adapter reported an invalid token"); err != nil {
				return nil, err
			}
		default:
			report.PushFailed++
		}
	}
	if err := s.recomputeDeliveryStatus(ctx, tenant, n.ID, correlationID); err != nil {
		return nil, err
	}
	return report, nil
}

// createDeliveryRow inserts a queued push delivery row.
func (s *Service) createDeliveryRow(ctx context.Context, tenant, notificationID, deviceID string) (string, error) {
	var id string
	if err := s.db.Pool().QueryRow(ctx,
		`INSERT INTO push_deliveries (tenant_id, notification_id, device_id, status, attempts)
		 VALUES ($1, $2, $3, 'queued', 0) RETURNING id::text`,
		tenant, notificationID, deviceID).Scan(&id); err != nil {
		return "", fmt.Errorf("notifications: create delivery row: %w", err)
	}
	return id, nil
}

// recordAttempt moves a delivery row to sent, delivered, or
// failed and bumps the attempt count. A delivered send is
// terminal; a transient failure stays retryable until the budget
// is exhausted; an invalid token is a permanent failure, so its
// attempts jump straight to the budget and it is never retried.
func (s *Service) recordAttempt(ctx context.Context, tenant, deliveryID string, res PushSendResult) error {
	status := DeliverySent
	terminal := false
	var lastErr *string
	switch {
	case res.Delivered:
		status = DeliveryDelivered
		terminal = true
	case res.InvalidToken:
		status = DeliveryFailed
		terminal = true
		e := "push token is invalid"
		if res.Err != nil {
			e = res.Err.Error()
		}
		lastErr = &e
	default:
		status = DeliveryFailed
		e := "push delivery failed"
		if res.Err != nil {
			e = res.Err.Error()
		}
		lastErr = &e
	}
	if _, err := s.db.Pool().Exec(ctx,
		`UPDATE push_deliveries
		 SET status = $2,
			 attempts = CASE WHEN $5 THEN $6 ELSE attempts + 1 END,
			 last_error = $3, updated_at = now()
		 WHERE tenant_id = $1 AND id = $4`,
		tenant, status, lastErr, deliveryID, terminal, MaxDeliveryAttempts); err != nil {
		return fmt.Errorf("notifications: record delivery attempt: %w", err)
	}
	return nil
}

// recomputeDeliveryStatus aggregates a notification's delivery
// rows into its delivery_status. delivered wins; then sent; then
// failed only when every row is terminally failed (attempts
// exhausted); otherwise queued. The transition to failed
// publishes notifications.delivery.failed exactly once.
func (s *Service) recomputeDeliveryStatus(ctx context.Context, tenant, notificationID, correlationID string) error {
	rows, err := s.db.Pool().Query(ctx,
		`SELECT status, attempts FROM push_deliveries
		 WHERE tenant_id = $1 AND notification_id = $2`,
		tenant, notificationID)
	if err != nil {
		return fmt.Errorf("notifications: aggregate delivery status: %w", err)
	}
	defer rows.Close()
	var (
		anyDelivered, anySent, anyRetryable bool
		total, terminalFailed               int
	)
	for rows.Next() {
		var status string
		var attempts int
		if err := rows.Scan(&status, &attempts); err != nil {
			return fmt.Errorf("notifications: aggregate delivery status: %w", err)
		}
		total++
		switch status {
		case DeliveryDelivered:
			anyDelivered = true
		case DeliverySent:
			anySent = true
		case DeliveryFailed:
			if attempts < MaxDeliveryAttempts {
				anyRetryable = true
			} else {
				terminalFailed++
			}
		default: // queued
			anyRetryable = true
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("notifications: aggregate delivery status: %w", err)
	}
	if total == 0 {
		return nil
	}
	next := DeliveryQueued
	switch {
	case anyDelivered:
		next = DeliveryDelivered
	case anySent:
		next = DeliverySent
	case total == terminalFailed:
		next = DeliveryFailed
	case anyRetryable:
		next = DeliveryQueued
	}
	var prev string
	var userID string
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx,
			`SELECT delivery_status, user_id::text FROM notifications
			 WHERE tenant_id = $1 AND id = $2`, tenant, notificationID).Scan(&prev, &userID); err != nil {
			return fmt.Errorf("notifications: load notification status: %w", err)
		}
		if prev == next {
			return nil
		}
		if _, err := tx.Exec(ctx,
			`UPDATE notifications SET delivery_status = $2, updated_at = now()
			 WHERE tenant_id = $1 AND id = $3`, tenant, next, notificationID); err != nil {
			return fmt.Errorf("notifications: update delivery status: %w", err)
		}
		if next == DeliveryFailed {
			return s.publishTx(ctx, tx, eventDeliveryFailed, tenant, correlationID, map[string]any{
				"notification_id": notificationID, "user_id": userID,
				"channel": ChannelPush, "reason": "delivery attempts exhausted",
				"attempts": MaxDeliveryAttempts,
			})
		}
		return nil
	})
	return err
}

// RetryDeliveries retries due push deliveries for one tenant:
// queued or failed rows under the attempt budget whose backoff
// has elapsed and whose user is not in quiet hours. It returns
// the number of deliveries attempted. A delivery that exhausts
// its budget marks its notification failed (dead letter). This is
// the worker entry point: the relay worker calls it on a schedule;
// there is no HTTP endpoint for it in the contract.
func (s *Service) RetryDeliveries(ctx context.Context, tenant, correlationID string) (int, error) {
	if strings.TrimSpace(tenant) == "" || !validUUID(tenant) {
		return 0, errNotifications("notifications.validation_failed", 400, "tenant_id is not a valid UUID")
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+pushDeliveryColumns+` FROM push_deliveries
		 WHERE tenant_id = $1 AND status IN ('queued', 'failed') AND attempts < $2
		 ORDER BY created_at ASC LIMIT 100`,
		tenant, MaxDeliveryAttempts)
	if err != nil {
		return 0, fmt.Errorf("notifications: list due deliveries: %w", err)
	}
	defer rows.Close()
	var due []PushDelivery
	for rows.Next() {
		d, err := scanPushDelivery(rows)
		if err != nil {
			return 0, err
		}
		due = append(due, d)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("notifications: list due deliveries: %w", err)
	}
	attempted := 0
	for _, d := range due {
		// Backoff: wait out the interval since the last attempt.
		if !d.UpdatedAt.IsZero() && s.now().Before(d.UpdatedAt.Add(s.retryBackoff(d.Attempts))) {
			continue
		}
		n, err := s.notificationByID(ctx, tenant, d.NotificationID)
		if err != nil {
			return attempted, err
		}
		prefs, err := s.loadPreferences(ctx, tenant, n.UserID)
		if err != nil {
			return attempted, err
		}
		if inQuietHours(&prefs, s.now()) {
			continue
		}
		if d.DeviceID == nil {
			// Device row is gone: terminal, no retry target.
			if err := s.terminalFailDelivery(ctx, tenant, d.ID, "device registration is gone"); err != nil {
				return attempted, err
			}
			if err := s.recomputeDeliveryStatus(ctx, tenant, d.NotificationID, correlationID); err != nil {
				return attempted, err
			}
			continue
		}
		dev, err := s.deviceByID(ctx, tenant, *d.DeviceID)
		if err != nil {
			return attempted, err
		}
		if dev.IsRevoked {
			// Revoked devices are never retried.
			if err := s.terminalFailDelivery(ctx, tenant, d.ID, "device was revoked"); err != nil {
				return attempted, err
			}
			if err := s.recomputeDeliveryStatus(ctx, tenant, d.NotificationID, correlationID); err != nil {
				return attempted, err
			}
			continue
		}
		pushBody := n.Body
		if prefs.LockScreenPrivacy == PrivacyMinimal {
			pushBody = ""
		}
		msg := PushMessage{
			NotificationID: n.ID, UserID: n.UserID, Category: n.Category,
			Title: n.Title, Body: pushBody, DeepLink: n.DeepLink,
			Data: map[string]string{"category": n.Category},
		}
		tokenHash, err := s.deviceTokenHash(ctx, tenant, dev.ID)
		if err != nil {
			return attempted, err
		}
		res := s.push.Send(ctx, DeviceTarget{DeviceID: dev.ID, Platform: dev.Platform, TokenHash: tokenHash}, msg)
		if err := s.recordAttempt(ctx, tenant, d.ID, res); err != nil {
			return attempted, err
		}
		attempted++
		switch {
		case res.Delivered:
			if err := s.publish(ctx, eventNotificationDelivered, tenant, correlationID, map[string]any{
				"notification_id": n.ID, "user_id": n.UserID,
				"channel": ChannelPush, "device_id": dev.ID,
			}); err != nil {
				return attempted, err
			}
		case res.InvalidToken:
			if err := s.invalidateDevice(ctx, tenant, dev.ID, correlationID, "adapter reported an invalid token"); err != nil {
				return attempted, err
			}
		}
		if err := s.recomputeDeliveryStatus(ctx, tenant, n.ID, correlationID); err != nil {
			return attempted, err
		}
	}
	return attempted, nil
}

// terminalFailDelivery marks a delivery row failed with no
// retries left (attempts forced to the budget).
func (s *Service) terminalFailDelivery(ctx context.Context, tenant, deliveryID, reason string) error {
	if _, err := s.db.Pool().Exec(ctx,
		`UPDATE push_deliveries
		 SET status = 'failed', attempts = $2, last_error = $3, updated_at = now()
		 WHERE tenant_id = $1 AND id = $4`,
		tenant, MaxDeliveryAttempts, reason, deliveryID); err != nil {
		return fmt.Errorf("notifications: terminal-fail delivery: %w", err)
	}
	return nil
}

// notificationByID loads one notification row of a tenant.
func (s *Service) notificationByID(ctx context.Context, tenant, notificationID string) (*Notification, error) {
	n, err := scanNotification(s.db.Pool().QueryRow(ctx,
		`SELECT `+notificationColumns+` FROM notifications
		 WHERE tenant_id = $1 AND id = $2`, tenant, notificationID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Notification")
		}
		return nil, fmt.Errorf("notifications: load notification: %w", err)
	}
	return &n, nil
}

// --- devices ---

// DeviceStatus implements identity.DeviceRegistry: it reports who
// owns a device registration and whether it is revoked, so identity
// refresh can block a revoked device. The call names no tenant, so
// the lookup is by id alone (device ids are globally unique UUIDs).
// A missing device returns identity.ErrDeviceNotFound, which
// identity treats as not revoked (stale link).
func (s *Service) DeviceStatus(ctx context.Context, deviceID string) (identity.DeviceStatus, error) {
	d, err := scanDevice(s.db.Pool().QueryRow(ctx,
		`SELECT `+deviceColumns+` FROM devices WHERE id = $1`, deviceID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return identity.DeviceStatus{}, identity.ErrDeviceNotFound
		}
		return identity.DeviceStatus{}, fmt.Errorf("notifications: load device status: %w", err)
	}
	return identity.DeviceStatus{UserID: d.UserID, TenantID: d.TenantID, IsRevoked: d.IsRevoked}, nil
}

// deviceByID loads one device row of a tenant.
func (s *Service) deviceByID(ctx context.Context, tenant, deviceID string) (*DeviceRegistration, error) {
	d, err := scanDevice(s.db.Pool().QueryRow(ctx,
		`SELECT `+deviceColumns+` FROM devices
		 WHERE tenant_id = $1 AND id = $2`, tenant, deviceID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Device registration")
		}
		return nil, fmt.Errorf("notifications: load device: %w", err)
	}
	return &d, nil
}

// deviceTokenHash loads the stored token hash for one device. The
// hash is the adapter's credential-store lookup key; the raw token
// is never stored in this database and never leaves it.
func (s *Service) deviceTokenHash(ctx context.Context, tenant, deviceID string) (string, error) {
	var hash string
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT token_hash FROM devices WHERE tenant_id = $1 AND id = $2`,
		tenant, deviceID).Scan(&hash); err != nil {
		return "", fmt.Errorf("notifications: load device token hash: %w", err)
	}
	return hash, nil
}

// RegisterDevice registers a device for push delivery, one row
// per (tenant, user, installation_id). Rotating the token for the
// same installation updates the registration instead of creating
// a duplicate. Registering the same installation under a different
// user is a 409 notifications.device_exists. The device_token is
// write-only: only its SHA-256 hash is stored, it is never
// returned and never logged.
//
// Idempotency-Key replay is safe without a key store: the upsert
// key is the installation, so replaying the same registration
// returns the same row instead of performing the write twice.
func (s *Service) RegisterDevice(ctx context.Context, auth *identity.AuthContext, req DeviceRegistrationCreateRequest, correlationID string) (*DeviceRegistration, error) {
	tenant, err := requirePermission(auth, permDeviceManage)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.InstallationID) == "" || len(req.InstallationID) > 128 {
		return nil, errNotifications("notifications.validation_failed", 400, "installation_id is required and at most 128 characters")
	}
	if req.Platform != PlatformAndroid && req.Platform != PlatformIOS && req.Platform != PlatformWeb {
		return nil, errNotifications("notifications.validation_failed", 400, "platform must be android, ios, or web")
	}
	if strings.TrimSpace(req.DeviceToken) == "" || len(req.DeviceToken) > 4096 {
		return nil, errNotifications("notifications.validation_failed", 400, "device_token is required and at most 4096 characters")
	}
	if req.DeviceModel != nil && len(*req.DeviceModel) > 200 {
		return nil, errNotifications("notifications.validation_failed", 400, "device_model is at most 200 characters")
	}
	if req.AppVersion != nil && len(*req.AppVersion) > 64 {
		return nil, errNotifications("notifications.validation_failed", 400, "app_version is at most 64 characters")
	}
	tokenHash := hashToken(req.DeviceToken)
	var registered DeviceRegistration
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		// The same installation under a different active user is
		// a conflict, not a rotation.
		var otherUser string
		err := tx.QueryRow(ctx,
			`SELECT user_id::text FROM devices
			 WHERE tenant_id = $1 AND installation_id = $2
			   AND user_id <> $3 AND revoked_at IS NULL`,
			tenant, req.InstallationID, auth.User.ID).Scan(&otherUser)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("notifications: check installation owner: %w", err)
		}
		if err == nil {
			return errNotifications("notifications.device_exists", 409, "This installation is already registered.")
		}
		row, inserted, err := func() (DeviceRegistration, bool, error) {
			var d DeviceRegistration
			var isNew bool
			err := tx.QueryRow(ctx,
				`INSERT INTO devices
					(tenant_id, user_id, installation_id, platform, token_hash,
					 device_model, app_version)
				 VALUES ($1, $2, $3, $4, $5, $6, $7)
				 ON CONFLICT (tenant_id, user_id, installation_id) DO UPDATE SET
					platform = EXCLUDED.platform,
					token_hash = EXCLUDED.token_hash,
					device_model = EXCLUDED.device_model,
					app_version = EXCLUDED.app_version,
					is_revoked = false, revoked_at = NULL,
					last_seen_at = now(), updated_at = now()
				 RETURNING `+deviceColumns+`, (xmax = 0) AS inserted`,
				tenant, auth.User.ID, req.InstallationID, req.Platform, tokenHash,
				req.DeviceModel, req.AppVersion).Scan(
				&d.ID, &d.TenantID, &d.UserID, &d.InstallationID, &d.Platform,
				&d.DeviceModel, &d.AppVersion, &d.IsRevoked, &d.RevokedAt,
				&d.LastSeenAt, &d.CreatedAt, &isNew)
			return d, isNew, err
		}()
		if err != nil {
			return fmt.Errorf("notifications: register device: %w", err)
		}
		// xmax = 0 marks a fresh insert; an updated row (token
		// rotation) has xmax != 0 and publishes no second
		// registered event.
		registered = row
		if !inserted {
			return nil
		}
		return s.publishTx(ctx, tx, eventDeviceRegistered, tenant, correlationID, map[string]any{
			"device_id": registered.ID, "user_id": registered.UserID, "platform": registered.Platform,
		})
	})
	if err != nil {
		return nil, err
	}
	return &registered, nil
}

// ListDevices lists the requesting user's device registrations.
// Push tokens are never returned.
func (s *Service) ListDevices(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (DeviceRegistrationListResponse, error) {
	tenant, err := requirePermission(auth, permDeviceManage)
	if err != nil {
		return DeviceRegistrationListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM devices WHERE tenant_id = $1 AND user_id = $2`,
		tenant, auth.User.ID).Scan(&total); err != nil {
		return DeviceRegistrationListResponse{}, fmt.Errorf("notifications: count devices: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+deviceColumns+` FROM devices
		 WHERE tenant_id = $1 AND user_id = $2
		 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		tenant, auth.User.ID, pageSize, (page-1)*pageSize)
	if err != nil {
		return DeviceRegistrationListResponse{}, fmt.Errorf("notifications: list devices: %w", err)
	}
	defer rows.Close()
	out := []DeviceRegistration{}
	for rows.Next() {
		d, err := scanDevice(rows)
		if err != nil {
			return DeviceRegistrationListResponse{}, err
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return DeviceRegistrationListResponse{}, fmt.Errorf("notifications: list devices: %w", err)
	}
	return DeviceRegistrationListResponse{Data: out, Pagination: paginate(page, pageSize, total)}, nil
}

// RevokeDevice revokes one device registration of the requesting
// user. Revoked devices receive no further push delivery; the
// inbox remains the source of truth. Revoking an already-revoked
// device returns it without a duplicate event.
//
// Refresh blocking: identity sessions carry only a free-text
// device_label, with no link to a device registration, so this
// unit cannot block a revoked device's refresh token. That needs
// an identity migration linking sessions to device registrations
// (see the module README); it is a known limitation, not silently
// claimed here.
func (s *Service) RevokeDevice(ctx context.Context, auth *identity.AuthContext, deviceID, correlationID string) (*DeviceRegistration, error) {
	tenant, err := requirePermission(auth, permDeviceManage)
	if err != nil {
		return nil, err
	}
	if !validUUID(deviceID) {
		return nil, errNotifications("notifications.validation_failed", 400, "device id is not a valid UUID")
	}
	var revoked DeviceRegistration
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		d, err := scanDevice(tx.QueryRow(ctx,
			`SELECT `+deviceColumns+` FROM devices
			 WHERE tenant_id = $1 AND user_id = $2 AND id = $3`,
			tenant, auth.User.ID, deviceID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errNotFound("Device registration")
			}
			return fmt.Errorf("notifications: load device for revoke: %w", err)
		}
		if d.IsRevoked {
			revoked = d
			return nil
		}
		row, err := scanDevice(tx.QueryRow(ctx,
			`UPDATE devices SET is_revoked = true, revoked_at = now(), updated_at = now()
			 WHERE tenant_id = $1 AND user_id = $2 AND id = $3
			 RETURNING `+deviceColumns,
			tenant, auth.User.ID, deviceID))
		if err != nil {
			return fmt.Errorf("notifications: revoke device: %w", err)
		}
		revoked = row
		return s.publishTx(ctx, tx, eventDeviceRevoked, tenant, correlationID, map[string]any{
			"device_id": revoked.ID, "user_id": revoked.UserID,
			"platform": revoked.Platform, "actor_user_id": auth.User.ID,
		})
	})
	if err != nil {
		return nil, err
	}
	return &revoked, nil
}

// invalidateDevice revokes a device on invalid-token adapter
// feedback and publishes notifications.device.invalidated. The
// actor is null: cleanup, not a user action. Already-revoked
// devices publish nothing twice.
func (s *Service) invalidateDevice(ctx context.Context, tenant, deviceID, correlationID, reason string) error {
	var dev *DeviceRegistration
	err := s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		d, err := scanDevice(tx.QueryRow(ctx,
			`SELECT `+deviceColumns+` FROM devices
			 WHERE tenant_id = $1 AND id = $2`, tenant, deviceID))
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil
			}
			return fmt.Errorf("notifications: load device for invalidate: %w", err)
		}
		if d.IsRevoked {
			return nil
		}
		row, err := scanDevice(tx.QueryRow(ctx,
			`UPDATE devices SET is_revoked = true, revoked_at = now(), updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+deviceColumns,
			tenant, deviceID))
		if err != nil {
			return fmt.Errorf("notifications: invalidate device: %w", err)
		}
		dev = &row
		return s.publishTx(ctx, tx, eventDeviceInvalidated, tenant, correlationID, map[string]any{
			"device_id": dev.ID, "user_id": dev.UserID,
			"platform": dev.Platform, "reason": reason,
		})
	})
	if err != nil {
		return err
	}
	_ = dev
	return nil
}

// MarkDeviceInvalid is the internal entry point for
// invalid-token cleanup: revoke the device (if not already) and
// publish the invalidated event.
func (s *Service) MarkDeviceInvalid(ctx context.Context, tenant, deviceID, correlationID string) error {
	if strings.TrimSpace(tenant) == "" || !validUUID(tenant) {
		return errNotifications("notifications.validation_failed", 400, "tenant_id is not a valid UUID")
	}
	if !validUUID(deviceID) {
		return errNotifications("notifications.validation_failed", 400, "device id is not a valid UUID")
	}
	return s.invalidateDevice(ctx, tenant, deviceID, correlationID, "adapter reported an invalid token")
}
