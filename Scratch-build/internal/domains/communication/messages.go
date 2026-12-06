// Message operations for the communication domain: send (with
// idempotency and persist-then-deliver), list, get, edit, delete,
// pin, reactions, replies, read states, search, attachments,
// moderation reports, and blocks. Every write that emits an
// event does so in the same transaction as the business change.
package communication

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/geltraxgt/school-everything/scratch-build/internal/domains/identity"
)

// ---- messages ----

const messageColumns = `id::text, tenant_id::text, conversation_id::text,
	sender_user_id::text, body, reply_to_id::text, idempotency_key,
	status, is_pinned, is_edited, edited_at, is_deleted, deleted_at,
	created_at, updated_at`

// messageRow is one messages row as stored.
type messageRow struct {
	ID               string
	TenantID         string
	ConversationID   string
	SenderUserID     string
	Body             string
	ReplyToMessageID *string
	IdempotencyKey   string
	Status           string
	IsPinned         bool
	IsEdited         bool
	EditedAt         *time.Time
	IsDeleted        bool
	DeletedAt        *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func scanMessage(row pgx.Row) (messageRow, error) {
	var m messageRow
	err := row.Scan(&m.ID, &m.TenantID, &m.ConversationID, &m.SenderUserID,
		&m.Body, &m.ReplyToMessageID, &m.IdempotencyKey, &m.Status,
		&m.IsPinned, &m.IsEdited, &m.EditedAt, &m.IsDeleted, &m.DeletedAt,
		&m.CreatedAt, &m.UpdatedAt)
	return m, err
}

// loadReactions loads reactions for the given message ids, in
// one query, grouped by message id.
func loadReactions(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, tenant string, messageIDs []string) (map[string][]Reaction, error) {
	out := map[string][]Reaction{}
	if len(messageIDs) == 0 {
		return out, nil
	}
	rows, err := q.Query(ctx,
		`SELECT message_id::text, emoji, user_id::text, created_at
		 FROM message_reactions WHERE tenant_id = $1 AND message_id = ANY($2::uuid[])
		 ORDER BY created_at ASC`,
		tenant, messageIDs)
	if err != nil {
		return nil, fmt.Errorf("communication: list reactions: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var mid string
		var r Reaction
		if err := rows.Scan(&mid, &r.Emoji, &r.UserID, &r.CreatedAt); err != nil {
			return nil, fmt.Errorf("communication: scan reaction: %w", err)
		}
		out[mid] = append(out[mid], r)
	}
	return out, rows.Err()
}

// loadAttachmentIDs loads attachment ids for the given message
// ids, in one query, grouped by message id.
func loadAttachmentIDs(ctx context.Context, q interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, tenant string, messageIDs []string) (map[string][]string, error) {
	out := map[string][]string{}
	if len(messageIDs) == 0 {
		return out, nil
	}
	rows, err := q.Query(ctx,
		`SELECT message_id::text, id::text FROM message_attachments
		 WHERE tenant_id = $1 AND message_id = ANY($2::uuid[])
		 ORDER BY created_at ASC`,
		tenant, messageIDs)
	if err != nil {
		return nil, fmt.Errorf("communication: list attachments: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var mid, aid string
		if err := rows.Scan(&mid, &aid); err != nil {
			return nil, fmt.Errorf("communication: scan attachment id: %w", err)
		}
		out[mid] = append(out[mid], aid)
	}
	return out, rows.Err()
}

// toMessageDTOs assembles contract Messages, hiding the body of
// deleted messages and attaching reactions and attachment ids.
func toMessageDTOs(ctx context.Context, pool interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, tenant string, rows []messageRow) ([]Message, error) {
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.ID)
	}
	reactions, err := loadReactions(ctx, pool, tenant, ids)
	if err != nil {
		return nil, err
	}
	attachments, err := loadAttachmentIDs(ctx, pool, tenant, ids)
	if err != nil {
		return nil, err
	}
	out := make([]Message, 0, len(rows))
	for _, r := range rows {
		body := r.Body
		if r.IsDeleted {
			body = ""
		}
		key := r.IdempotencyKey
		m := Message{
			ID: r.ID, ConversationID: r.ConversationID, SenderUserID: r.SenderUserID,
			Body: body, ReplyToMessageID: r.ReplyToMessageID,
			AttachmentIDs:        attachments[r.ID],
			Reactions:            reactions[r.ID],
			IsPinned:             r.IsPinned,
			IsEdited:             r.IsEdited,
			IsDeleted:            r.IsDeleted,
			Status:               r.Status,
			ClientIdempotencyKey: &key,
			CreatedAt:            r.CreatedAt,
			EditedAt:             r.EditedAt,
			DeletedAt:            r.DeletedAt,
		}
		if m.AttachmentIDs == nil {
			m.AttachmentIDs = []string{}
		}
		if m.Reactions == nil {
			m.Reactions = []Reaction{}
		}
		out = append(out, m)
	}
	return out, nil
}

// messageByIDTx loads one message inside tx, tenant- and
// conversation-scoped. A cross-tenant or cross-conversation id
// is a 404.
func messageByIDTx(ctx context.Context, tx pgx.Tx, tenant, conversationID, messageID string) (messageRow, error) {
	m, err := scanMessage(tx.QueryRow(ctx,
		`SELECT `+messageColumns+` FROM messages
		 WHERE tenant_id = $1 AND conversation_id = $2 AND id = $3`,
		tenant, conversationID, messageID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return m, errNotFound("Message")
		}
		return m, fmt.Errorf("communication: find message: %w", err)
	}
	return m, nil
}

// SendMessage persists a message and its outbox record in the
// same transaction, before any live delivery (ADR-006). A
// retried send with the same idempotency key returns the
// original message and stores one row only. Restricted members
// and blocked senders receive 403. The second return value
// reports whether the send was a replay of an earlier send.
func (s *Service) SendMessage(ctx context.Context, auth *identity.AuthContext, conversationID string, req MessageCreateRequest, headerKey, correlationID string) (*Message, bool, error) {
	tenant, err := requirePermission(auth, permMessageSend)
	if err != nil {
		return nil, false, err
	}
	if !validUUID(conversationID) {
		return nil, false, errComm("communication.validation_failed", 400, "conversation id is not a valid UUID")
	}
	key := strings.TrimSpace(headerKey)
	if key == "" {
		key = strings.TrimSpace(req.ClientIdempotencyKey)
	}
	if key == "" || len(key) > 128 {
		return nil, false, errComm("communication.validation_failed", 400, "client_idempotency_key is required and at most 128 characters")
	}
	body := strings.TrimSpace(req.Body)
	if len(body) > maxMessageBodyChars {
		return nil, false, errComm("communication.validation_failed", 400, "body is at most 10000 characters")
	}
	if body == "" && len(req.AttachmentIDs) == 0 {
		return nil, false, errComm("communication.validation_failed", 400, "body is required unless attachments are linked")
	}
	replyTo := ""
	if req.ReplyToMessageID != "" {
		if !validUUID(req.ReplyToMessageID) {
			return nil, false, errComm("communication.validation_failed", 400, "reply_to_message_id must be a valid UUID")
		}
		replyTo = req.ReplyToMessageID
	}
	for _, id := range req.AttachmentIDs {
		if !validUUID(id) {
			return nil, false, errComm("communication.validation_failed", 400, "attachment_ids must be valid UUIDs")
		}
	}
	if !s.limiter.allow(tenant + ":" + auth.User.ID) {
		return nil, false, errComm("communication.rate_limited", 429, "too many messages; slow down and retry")
	}
	var sent *messageRow
	var replay bool
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		// Idempotency first: a replay returns the original row
		// and writes nothing, not even a second outbox event.
		existing, err := scanMessage(tx.QueryRow(ctx,
			`SELECT `+messageColumns+` FROM messages
			 WHERE tenant_id = $1 AND conversation_id = $2 AND sender_user_id = $3 AND idempotency_key = $4`,
			tenant, conversationID, auth.User.ID, key))
		if err == nil {
			sent = &existing
			replay = true
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("communication: check idempotency: %w", err)
		}
		member, err := memberOfTx(ctx, tx, tenant, conversationID, auth.User.ID)
		if err != nil {
			return err
		}
		if restrictedNow(member) {
			return errComm("communication.restricted", 403, "this member is restricted from sending messages in this conversation")
		}
		c, err := conversationByIDTx(ctx, tx, tenant, conversationID)
		if err != nil {
			return err
		}
		if c.Type == ConvAnnouncement {
			// Announcements are broadcasts: only members who
			// can manage conversations (or moderate) may post
			// in them; ordinary members are recipients only.
			if auth.ActiveMembership == nil ||
				(!identity.HasPermission(*auth.ActiveMembership, permConversationManage) &&
					!identity.HasPermission(*auth.ActiveMembership, permModerate)) {
				return errComm("communication.forbidden", 403, "only announcement senders may post in an announcement conversation")
			}
		}
		if c.Type == ConvDirect {
			// The other member of a direct conversation: if they
			// blocked the sender, the send is refused.
			var other string
			err := tx.QueryRow(ctx,
				`SELECT user_id::text FROM conversation_members
				 WHERE tenant_id = $1 AND conversation_id = $2 AND user_id <> $3 LIMIT 1`,
				tenant, conversationID, auth.User.ID).Scan(&other)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return fmt.Errorf("communication: find direct peer: %w", err)
			}
			if err == nil {
				var blocked int
				if err := tx.QueryRow(ctx,
					`SELECT count(*) FROM blocks
					 WHERE tenant_id = $1 AND blocked_by_user_id = $2 AND blocked_user_id = $3`,
					tenant, other, auth.User.ID).Scan(&blocked); err != nil {
					return fmt.Errorf("communication: check block: %w", err)
				}
				if blocked > 0 {
					return errComm("communication.blocked", 403, "this user cannot receive messages from you")
				}
			}
		}
		var replyArg any
		if replyTo != "" {
			if _, err := messageByIDTx(ctx, tx, tenant, conversationID, replyTo); err != nil {
				return err
			}
			replyArg = replyTo
		}
		m, err := scanMessage(tx.QueryRow(ctx,
			`INSERT INTO messages (tenant_id, conversation_id, sender_user_id, body,
				reply_to_id, idempotency_key, status)
			 VALUES ($1, $2, $3, $4, $5, $6, 'sent')
			 RETURNING `+messageColumns,
			tenant, conversationID, auth.User.ID, body, replyArg, key))
		if err != nil {
			if isUniqueViolation(err) {
				// A concurrent retry raced this insert: re-read
				// the original row instead of failing.
				orig, rerr := scanMessage(tx.QueryRow(ctx,
					`SELECT `+messageColumns+` FROM messages
					 WHERE tenant_id = $1 AND conversation_id = $2 AND sender_user_id = $3 AND idempotency_key = $4`,
					tenant, conversationID, auth.User.ID, key))
				if rerr != nil {
					return fmt.Errorf("communication: re-read idempotent message: %w", rerr)
				}
				sent = &orig
				replay = true
				return nil
			}
			return fmt.Errorf("communication: insert message: %w", err)
		}
		// Link attachments created first through the attachments
		// endpoint: they must belong to this conversation and be
		// unlinked (or already linked to this message).
		for _, aid := range req.AttachmentIDs {
			tag, err := tx.Exec(ctx,
				`UPDATE message_attachments SET message_id = $1
				 WHERE tenant_id = $2 AND id = $3 AND conversation_id = $4
				   AND (message_id IS NULL OR message_id = $1)`,
				m.ID, tenant, aid, conversationID)
			if err != nil {
				return fmt.Errorf("communication: link attachment: %w", err)
			}
			if tag.RowsAffected() == 0 {
				return errComm("communication.validation_failed", 400, "an attachment does not belong to this conversation or is already linked elsewhere")
			}
		}
		preview := body
		if r := []rune(preview); len(r) > 200 {
			preview = string(r[:200])
		}
		if _, err := tx.Exec(ctx,
			`UPDATE conversations SET last_message_at = now(),
				last_message_preview = $1, updated_at = now()
			 WHERE tenant_id = $2 AND id = $3`,
			preview, tenant, conversationID); err != nil {
			return fmt.Errorf("communication: update conversation preview: %w", err)
		}
		data := map[string]any{
			"conversation_id": conversationID, "message_id": m.ID,
			"sender_user_id": auth.User.ID,
		}
		if replyTo != "" {
			data["reply_to_message_id"] = replyTo
		}
		if err := appendEvent(ctx, s.outbox, tx, "communication.message.created", tenant, correlationID, data); err != nil {
			return err
		}
		sent = &m
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	dtos, err := toMessageDTOs(ctx, s.db.Pool(), tenant, []messageRow{*sent})
	if err != nil {
		return nil, false, err
	}
	return &dtos[0], replay, nil
}

// ListMessages lists messages of a conversation the caller is a
// member of, newest first. before/after page by message id for
// missed-message recovery after a reconnect. Deleted messages
// are returned with is_deleted true and no body.
func (s *Service) ListMessages(ctx context.Context, auth *identity.AuthContext, conversationID, before, after string, page, pageSize int) (MessageListResponse, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return MessageListResponse{}, err
	}
	if !validUUID(conversationID) {
		return MessageListResponse{}, errComm("communication.validation_failed", 400, "conversation id is not a valid UUID")
	}
	if before != "" && !validUUID(before) {
		return MessageListResponse{}, errComm("communication.validation_failed", 400, "before must be a valid UUID")
	}
	if after != "" && !validUUID(after) {
		return MessageListResponse{}, errComm("communication.validation_failed", 400, "after must be a valid UUID")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return MessageListResponse{}, err
	}
	where := `WHERE tenant_id = $1 AND conversation_id = $2`
	args := []any{tenant, conversationID}
	if before != "" {
		args = append(args, before)
		where += fmt.Sprintf(` AND (created_at, id) < (SELECT created_at, id FROM messages WHERE tenant_id = $1 AND id = $%d)`, len(args))
	}
	if after != "" {
		args = append(args, after)
		where += fmt.Sprintf(` AND (created_at, id) > (SELECT created_at, id FROM messages WHERE tenant_id = $1 AND id = $%d)`, len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx, `SELECT count(*) FROM messages `+where, args...).Scan(&total); err != nil {
		return MessageListResponse{}, fmt.Errorf("communication: count messages: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+messageColumns+` FROM messages `+where+`
		 ORDER BY created_at DESC, id DESC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return MessageListResponse{}, fmt.Errorf("communication: list messages: %w", err)
	}
	defer rows.Close()
	data := []messageRow{}
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return MessageListResponse{}, fmt.Errorf("communication: scan message: %w", err)
		}
		data = append(data, m)
	}
	if err := rows.Err(); err != nil {
		return MessageListResponse{}, err
	}
	dtos, err := toMessageDTOs(ctx, s.db.Pool(), tenant, data)
	if err != nil {
		return MessageListResponse{}, err
	}
	return MessageListResponse{Data: dtos, Pagination: paginate(page, pageSize, total)}, nil
}

// GetMessage reads one message of a conversation the caller is
// a member of.
func (s *Service) GetMessage(ctx context.Context, auth *identity.AuthContext, conversationID, messageID string) (*Message, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) || !validUUID(messageID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id and message id must be valid UUIDs")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return nil, err
	}
	m, err := scanMessage(s.db.Pool().QueryRow(ctx,
		`SELECT `+messageColumns+` FROM messages
		 WHERE tenant_id = $1 AND conversation_id = $2 AND id = $3`,
		tenant, conversationID, messageID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Message")
		}
		return nil, fmt.Errorf("communication: find message: %w", err)
	}
	dtos, err := toMessageDTOs(ctx, s.db.Pool(), tenant, []messageRow{m})
	if err != nil {
		return nil, err
	}
	return &dtos[0], nil
}

// EditMessage edits the caller's own message. The previous body
// is kept in the edit history for audit. Editing another
// member's message requires communication.moderate and is a
// moderation action, not an edit.
func (s *Service) EditMessage(ctx context.Context, auth *identity.AuthContext, conversationID, messageID string, req MessageUpdateRequest, correlationID string) (*Message, error) {
	tenant, err := requirePermission(auth, permMessageSend)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) || !validUUID(messageID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id and message id must be valid UUIDs")
	}
	body := strings.TrimSpace(req.Body)
	if body == "" || len(body) > maxMessageBodyChars {
		return nil, errComm("communication.validation_failed", 400, "body is required and at most 10000 characters")
	}
	var edited *messageRow
	moderated := false
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		if _, err := memberOfTx(ctx, tx, tenant, conversationID, auth.User.ID); err != nil {
			return err
		}
		m, err := messageByIDTx(ctx, tx, tenant, conversationID, messageID)
		if err != nil {
			return err
		}
		if m.IsDeleted {
			return errComm("communication.invalid_status", 409, "a deleted message cannot be edited")
		}
		if m.SenderUserID != auth.User.ID {
			// Moderator edit of another member's message.
			if auth.ActiveMembership == nil || !identity.HasPermission(*auth.ActiveMembership, permModerate) {
				return errComm("communication.forbidden", 403, "only the sender or a moderator may edit this message")
			}
			moderated = true
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO message_edits (tenant_id, message_id, previous_body, edited_by_user_id)
			 VALUES ($1, $2, $3, $4)`,
			tenant, messageID, m.Body, auth.User.ID); err != nil {
			return fmt.Errorf("communication: record edit history: %w", err)
		}
		updated, err := scanMessage(tx.QueryRow(ctx,
			`UPDATE messages SET body = $1, is_edited = true, edited_at = now(), updated_at = now()
			 WHERE tenant_id = $2 AND id = $3
			 RETURNING `+messageColumns,
			body, tenant, messageID))
		if err != nil {
			return fmt.Errorf("communication: edit message: %w", err)
		}
		edited = &updated
		if err := appendEvent(ctx, s.outbox, tx, "communication.message.edited", tenant, correlationID, map[string]any{
			"conversation_id": conversationID, "message_id": messageID,
			"editor_user_id": auth.User.ID,
		}); err != nil {
			return err
		}
		if moderated {
			return appendEvent(ctx, s.outbox, tx, "communication.message.moderated", tenant, correlationID, map[string]any{
				"conversation_id": conversationID, "message_id": messageID,
				"moderator_user_id": auth.User.ID, "action": "edited",
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	dtos, err := toMessageDTOs(ctx, s.db.Pool(), tenant, []messageRow{*edited})
	if err != nil {
		return nil, err
	}
	return &dtos[0], nil
}

// DeleteMessage deletes the caller's own message. The message
// keeps its identifier and audit history; its body is no longer
// returned. Deleting another member's message requires
// communication.moderate and is a moderation action.
func (s *Service) DeleteMessage(ctx context.Context, auth *identity.AuthContext, conversationID, messageID string, correlationID string) (*Message, error) {
	tenant, err := requirePermission(auth, permMessageSend)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) || !validUUID(messageID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id and message id must be valid UUIDs")
	}
	var deleted *messageRow
	moderated := false
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		if _, err := memberOfTx(ctx, tx, tenant, conversationID, auth.User.ID); err != nil {
			return err
		}
		m, err := messageByIDTx(ctx, tx, tenant, conversationID, messageID)
		if err != nil {
			return err
		}
		if m.IsDeleted {
			return errComm("communication.invalid_status", 409, "this message is already deleted")
		}
		if m.SenderUserID != auth.User.ID {
			if auth.ActiveMembership == nil || !identity.HasPermission(*auth.ActiveMembership, permModerate) {
				return errComm("communication.forbidden", 403, "only the sender or a moderator may delete this message")
			}
			moderated = true
		}
		updated, err := scanMessage(tx.QueryRow(ctx,
			`UPDATE messages SET is_deleted = true, deleted_at = now(), updated_at = now()
			 WHERE tenant_id = $1 AND id = $2
			 RETURNING `+messageColumns,
			tenant, messageID))
		if err != nil {
			return fmt.Errorf("communication: delete message: %w", err)
		}
		deleted = &updated
		if err := appendEvent(ctx, s.outbox, tx, "communication.message.deleted", tenant, correlationID, map[string]any{
			"conversation_id": conversationID, "message_id": messageID,
			"deleter_user_id": auth.User.ID,
		}); err != nil {
			return err
		}
		if moderated {
			return appendEvent(ctx, s.outbox, tx, "communication.message.moderated", tenant, correlationID, map[string]any{
				"conversation_id": conversationID, "message_id": messageID,
				"moderator_user_id": auth.User.ID, "action": "deleted",
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	dtos, err := toMessageDTOs(ctx, s.db.Pool(), tenant, []messageRow{*deleted})
	if err != nil {
		return nil, err
	}
	return &dtos[0], nil
}

// setPinned pins or unpins a message in its conversation.
func (s *Service) setPinned(ctx context.Context, auth *identity.AuthContext, conversationID, messageID string, pinned bool) (*Message, error) {
	tenant, err := requirePermission(auth, permMessageSend)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) || !validUUID(messageID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id and message id must be valid UUIDs")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return nil, err
	}
	m, err := scanMessage(s.db.Pool().QueryRow(ctx,
		`UPDATE messages SET is_pinned = $1, updated_at = now()
		 WHERE tenant_id = $2 AND conversation_id = $3 AND id = $4
		 RETURNING `+messageColumns,
		pinned, tenant, conversationID, messageID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Message")
		}
		return nil, fmt.Errorf("communication: pin message: %w", err)
	}
	dtos, err := toMessageDTOs(ctx, s.db.Pool(), tenant, []messageRow{m})
	if err != nil {
		return nil, err
	}
	return &dtos[0], nil
}

// PinMessage pins a message in its conversation.
func (s *Service) PinMessage(ctx context.Context, auth *identity.AuthContext, conversationID, messageID string) (*Message, error) {
	return s.setPinned(ctx, auth, conversationID, messageID, true)
}

// UnpinMessage unpins a message in its conversation.
func (s *Service) UnpinMessage(ctx context.Context, auth *identity.AuthContext, conversationID, messageID string) (*Message, error) {
	return s.setPinned(ctx, auth, conversationID, messageID, false)
}

// ListReplies lists replies to one message, newest first.
// Replies are messages whose reply_to_message_id is this message.
func (s *Service) ListReplies(ctx context.Context, auth *identity.AuthContext, conversationID, messageID string, page, pageSize int) (MessageListResponse, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return MessageListResponse{}, err
	}
	if !validUUID(conversationID) || !validUUID(messageID) {
		return MessageListResponse{}, errComm("communication.validation_failed", 400, "conversation id and message id must be valid UUIDs")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return MessageListResponse{}, err
	}
	var found int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM messages WHERE tenant_id = $1 AND conversation_id = $2 AND id = $3`,
		tenant, conversationID, messageID).Scan(&found); err != nil {
		return MessageListResponse{}, fmt.Errorf("communication: find message: %w", err)
	}
	if found == 0 {
		return MessageListResponse{}, errNotFound("Message")
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM messages
		 WHERE tenant_id = $1 AND conversation_id = $2 AND reply_to_id = $3`,
		tenant, conversationID, messageID).Scan(&total); err != nil {
		return MessageListResponse{}, fmt.Errorf("communication: count replies: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+messageColumns+` FROM messages
		 WHERE tenant_id = $1 AND conversation_id = $2 AND reply_to_id = $3
		 ORDER BY created_at DESC, id DESC LIMIT $4 OFFSET $5`,
		tenant, conversationID, messageID, pageSize, (page-1)*pageSize)
	if err != nil {
		return MessageListResponse{}, fmt.Errorf("communication: list replies: %w", err)
	}
	defer rows.Close()
	data := []messageRow{}
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return MessageListResponse{}, fmt.Errorf("communication: scan reply: %w", err)
		}
		data = append(data, m)
	}
	if err := rows.Err(); err != nil {
		return MessageListResponse{}, err
	}
	dtos, err := toMessageDTOs(ctx, s.db.Pool(), tenant, data)
	if err != nil {
		return MessageListResponse{}, err
	}
	return MessageListResponse{Data: dtos, Pagination: paginate(page, pageSize, total)}, nil
}

// ---- reactions ----

// AddReaction adds an emoji reaction to a message. One reaction
// per user per emoji per message; adding the same emoji twice
// returns 409 communication.reaction_exists.
func (s *Service) AddReaction(ctx context.Context, auth *identity.AuthContext, conversationID, messageID string, req ReactionCreateRequest) (*Reaction, error) {
	tenant, err := requirePermission(auth, permMessageSend)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) || !validUUID(messageID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id and message id must be valid UUIDs")
	}
	emoji := strings.TrimSpace(req.Emoji)
	if emoji == "" || len(emoji) > 16 {
		return nil, errComm("communication.validation_failed", 400, "emoji is required and at most 16 characters")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return nil, err
	}
	var found int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM messages WHERE tenant_id = $1 AND conversation_id = $2 AND id = $3`,
		tenant, conversationID, messageID).Scan(&found); err != nil {
		return nil, fmt.Errorf("communication: find message: %w", err)
	}
	if found == 0 {
		return nil, errNotFound("Message")
	}
	var r Reaction
	err = s.db.Pool().QueryRow(ctx,
		`INSERT INTO message_reactions (tenant_id, message_id, user_id, emoji)
		 VALUES ($1, $2, $3, $4)
		 RETURNING emoji, user_id::text, created_at`,
		tenant, messageID, auth.User.ID, emoji).Scan(&r.Emoji, &r.UserID, &r.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, errComm("communication.reaction_exists", 409, "this reaction already exists")
		}
		return nil, fmt.Errorf("communication: add reaction: %w", err)
	}
	return &r, nil
}

// RemoveReaction removes the caller's reaction to a message.
func (s *Service) RemoveReaction(ctx context.Context, auth *identity.AuthContext, conversationID, messageID, emoji string) (*Reaction, error) {
	tenant, err := requirePermission(auth, permMessageSend)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) || !validUUID(messageID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id and message id must be valid UUIDs")
	}
	emoji = strings.TrimSpace(emoji)
	if emoji == "" || len(emoji) > 16 {
		return nil, errComm("communication.validation_failed", 400, "emoji is required and at most 16 characters")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return nil, err
	}
	var r Reaction
	err = s.db.Pool().QueryRow(ctx,
		`DELETE FROM message_reactions
		 WHERE tenant_id = $1 AND message_id = $2 AND user_id = $3 AND emoji = $4
		   AND EXISTS (SELECT 1 FROM messages m
		               WHERE m.tenant_id = $1 AND m.id = $2 AND m.conversation_id = $5)
		 RETURNING emoji, user_id::text, created_at`,
		tenant, messageID, auth.User.ID, emoji, conversationID).Scan(&r.Emoji, &r.UserID, &r.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errComm("communication.not_found", 404, "Reaction was not found.")
		}
		return nil, fmt.Errorf("communication: remove reaction: %w", err)
	}
	return &r, nil
}

// ---- read states ----

// MarkRead marks messages in a conversation read up to
// last_read_message_id for the requesting user. Unread counts
// are derived from read states, never from client counts. It
// emits communication.message.read in the same transaction, and
// moves messages the reader did not send to status read.
func (s *Service) MarkRead(ctx context.Context, auth *identity.AuthContext, conversationID string, req ReadStateUpdateRequest, correlationID string) (*ConversationReadState, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) || !validUUID(req.LastReadMessageID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id and last_read_message_id must be valid UUIDs")
	}
	var state *ConversationReadState
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		if _, err := memberOfTx(ctx, tx, tenant, conversationID, auth.User.ID); err != nil {
			return err
		}
		anchor, err := messageByIDTx(ctx, tx, tenant, conversationID, req.LastReadMessageID)
		if err != nil {
			return err
		}
		var lastReadAt *time.Time
		var lastReadID *string
		err = tx.QueryRow(ctx,
			`INSERT INTO message_reads (tenant_id, conversation_id, user_id, last_read_message_id, last_read_at)
			 VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (tenant_id, conversation_id, user_id)
			 DO UPDATE SET last_read_message_id = EXCLUDED.last_read_message_id,
				last_read_at = EXCLUDED.last_read_at, updated_at = now()
			 RETURNING last_read_message_id::text, last_read_at`,
			tenant, conversationID, auth.User.ID, anchor.ID, anchor.CreatedAt).Scan(&lastReadID, &lastReadAt)
		if err != nil {
			return fmt.Errorf("communication: mark read: %w", err)
		}
		if _, err := tx.Exec(ctx,
			`UPDATE messages SET status = 'read'
			 WHERE tenant_id = $1 AND conversation_id = $2
			   AND sender_user_id <> $3 AND created_at <= $4 AND status = 'sent'`,
			tenant, conversationID, auth.User.ID, anchor.CreatedAt); err != nil {
			return fmt.Errorf("communication: mark messages read: %w", err)
		}
		if err := appendEvent(ctx, s.outbox, tx, "communication.message.read", tenant, correlationID, map[string]any{
			"conversation_id": conversationID, "message_id": anchor.ID,
			"reader_user_id": auth.User.ID,
		}); err != nil {
			return err
		}
		n, err := unreadFor(ctx, tx, tenant, conversationID, auth.User.ID)
		if err != nil {
			return fmt.Errorf("communication: unread count: %w", err)
		}
		state = &ConversationReadState{
			ConversationID: conversationID, UserID: auth.User.ID,
			LastReadMessageID: lastReadID, LastReadAt: lastReadAt, UnreadCount: n,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return state, nil
}

// UnreadCounts returns per-conversation unread counts and the
// total unread count for the requesting user.
func (s *Service) UnreadCounts(ctx context.Context, auth *identity.AuthContext) (UnreadCountsResponse, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return UnreadCountsResponse{}, err
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT c.id::text, count(m.id) FROM conversations c
		 JOIN conversation_members cm ON cm.conversation_id = c.id AND cm.tenant_id = c.tenant_id
		 LEFT JOIN messages m ON m.tenant_id = c.tenant_id AND m.conversation_id = c.id
		   AND m.sender_user_id <> $2 AND NOT m.is_deleted
		   AND m.created_at > COALESCE(
			(SELECT last_read_at FROM message_reads
			 WHERE tenant_id = $1 AND conversation_id = c.id AND user_id = $2),
			'-infinity'::timestamptz)
		 WHERE c.tenant_id = $1 AND cm.user_id = $2
		 GROUP BY c.id ORDER BY c.id ASC`,
		tenant, auth.User.ID)
	if err != nil {
		return UnreadCountsResponse{}, fmt.Errorf("communication: unread counts: %w", err)
	}
	defer rows.Close()
	data := []UnreadCount{}
	total := 0
	for rows.Next() {
		var u UnreadCount
		if err := rows.Scan(&u.ConversationID, &u.UnreadCount); err != nil {
			return UnreadCountsResponse{}, fmt.Errorf("communication: scan unread count: %w", err)
		}
		data = append(data, u)
		total += u.UnreadCount
	}
	if err := rows.Err(); err != nil {
		return UnreadCountsResponse{}, err
	}
	return UnreadCountsResponse{Data: data, TotalUnread: total}, nil
}

// ---- search ----

// SearchMessages searches message text across conversations the
// caller is a member of, using the GIN full-text index on
// messages.body. Pass conversationID to search inside one
// conversation. Deleted messages never match: their bodies are
// not returned.
func (s *Service) SearchMessages(ctx context.Context, auth *identity.AuthContext, query, conversationID string, page, pageSize int) (MessageSearchResponse, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return MessageSearchResponse{}, err
	}
	q := strings.TrimSpace(query)
	if q == "" || len(q) > 500 {
		return MessageSearchResponse{}, errComm("communication.validation_failed", 400, "q is required and at most 500 characters")
	}
	if conversationID != "" {
		if !validUUID(conversationID) {
			return MessageSearchResponse{}, errComm("communication.validation_failed", 400, "conversation_id must be a valid UUID")
		}
		if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
			return MessageSearchResponse{}, err
		}
	}
	where := `WHERE m.tenant_id = $1 AND NOT m.is_deleted
		AND to_tsvector('english', m.body) @@ websearch_to_tsquery('english', $2)
		AND m.conversation_id IN (SELECT conversation_id FROM conversation_members
			WHERE tenant_id = $1 AND user_id = $3)`
	args := []any{tenant, q, auth.User.ID}
	if conversationID != "" {
		args = append(args, conversationID)
		where += fmt.Sprintf(" AND m.conversation_id = $%d", len(args))
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx, `SELECT count(*) FROM messages m `+where, args...).Scan(&total); err != nil {
		return MessageSearchResponse{}, fmt.Errorf("communication: count search: %w", err)
	}
	args = append(args, pageSize, (page-1)*pageSize)
	rows, err := s.db.Pool().Query(ctx,
		`SELECT `+messageColumns+` FROM messages m `+where+`
		 ORDER BY m.created_at DESC, m.id DESC LIMIT $`+fmt.Sprint(len(args)-1)+` OFFSET $`+fmt.Sprint(len(args)), args...)
	if err != nil {
		return MessageSearchResponse{}, fmt.Errorf("communication: search messages: %w", err)
	}
	defer rows.Close()
	data := []messageRow{}
	for rows.Next() {
		m, err := scanMessage(rows)
		if err != nil {
			return MessageSearchResponse{}, fmt.Errorf("communication: scan search result: %w", err)
		}
		data = append(data, m)
	}
	if err := rows.Err(); err != nil {
		return MessageSearchResponse{}, err
	}
	dtos, err := toMessageDTOs(ctx, s.db.Pool(), tenant, data)
	if err != nil {
		return MessageSearchResponse{}, err
	}
	return MessageSearchResponse{Data: dtos, Pagination: paginate(page, pageSize, total)}, nil
}

// ---- attachments ----

// CreateAttachment creates attachment metadata for a message and
// returns a short-lived signed upload URL. The client uploads
// bytes directly to private object storage with that URL; bytes
// never pass through the API or PostgreSQL. Only images, PDF,
// and approved document types within the size limit are accepted.
func (s *Service) CreateAttachment(ctx context.Context, auth *identity.AuthContext, conversationID string, req AttachmentCreateRequest) (*Attachment, error) {
	tenant, err := requirePermission(auth, permMessageSend)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id is not a valid UUID")
	}
	if req.MessageID != "" && !validUUID(req.MessageID) {
		return nil, errComm("communication.validation_failed", 400, "message_id must be a valid UUID")
	}
	ext, ok := allowedAttachmentTypes[strings.ToLower(strings.TrimSpace(req.ContentType))]
	if !ok {
		return nil, errComm("communication.validation_failed", 400, "content_type is not an accepted attachment type")
	}
	if req.SizeBytes < 1 || req.SizeBytes > maxAttachmentBytes {
		return nil, errComm("communication.validation_failed", 400, "size_bytes must be within 1..26214400")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return nil, err
	}
	var msgID *string
	if req.MessageID != "" {
		var found int
		if err := s.db.Pool().QueryRow(ctx,
			`SELECT count(*) FROM messages
			 WHERE tenant_id = $1 AND conversation_id = $2 AND id = $3`,
			tenant, conversationID, req.MessageID).Scan(&found); err != nil {
			return nil, fmt.Errorf("communication: find message: %w", err)
		}
		if found == 0 {
			return nil, errNotFound("Message")
		}
		msgID = &req.MessageID
	}
	var att Attachment
	var objectKey string
	err = s.db.TenantTxWithSetting(ctx, tenant, func(tx pgx.Tx) error {
		var id string
		var createdAt time.Time
		// Insert first so the object key can carry the stable
		// attachment id; the key is then set in the same tx.
		err := tx.QueryRow(ctx,
			`INSERT INTO message_attachments (tenant_id, conversation_id, message_id,
				object_key, content_type, size_bytes, uploaded_by_user_id)
			 VALUES ($1, $2, $3, '', $4, $5, $6)
			 RETURNING id::text, created_at`,
			tenant, conversationID, nullableUUID(msgID), req.ContentType, req.SizeBytes, auth.User.ID).Scan(&id, &createdAt)
		if err != nil {
			return fmt.Errorf("communication: create attachment: %w", err)
		}
		objectKey = "conversations/" + conversationID + "/" + id + ext
		if _, err := tx.Exec(ctx,
			`UPDATE message_attachments SET object_key = $1 WHERE tenant_id = $2 AND id = $3`,
			objectKey, tenant, id); err != nil {
			return fmt.Errorf("communication: set object key: %w", err)
		}
		att = Attachment{
			ID: id, ConversationID: conversationID, MessageID: msgID,
			ObjectKey: objectKey, ContentType: req.ContentType,
			SizeBytes: req.SizeBytes, UploadedByUserID: auth.User.ID,
			CreatedAt: createdAt,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	uploadURL, exp, err := s.storage.SignedUploadURL(ctx, objectKey, req.ContentType, req.SizeBytes)
	if err != nil {
		return nil, fmt.Errorf("communication: sign upload URL: %w", err)
	}
	att.UploadURL = &uploadURL
	att.UploadExpiresAt = &exp
	return &att, nil
}

// ListMessageAttachments lists attachment metadata of one
// message, each with a fresh short-lived signed download URL.
func (s *Service) ListMessageAttachments(ctx context.Context, auth *identity.AuthContext, conversationID, messageID string, page, pageSize int) (AttachmentListResponse, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return AttachmentListResponse{}, err
	}
	if !validUUID(conversationID) || !validUUID(messageID) {
		return AttachmentListResponse{}, errComm("communication.validation_failed", 400, "conversation id and message id must be valid UUIDs")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return AttachmentListResponse{}, err
	}
	var found int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM messages WHERE tenant_id = $1 AND conversation_id = $2 AND id = $3`,
		tenant, conversationID, messageID).Scan(&found); err != nil {
		return AttachmentListResponse{}, fmt.Errorf("communication: find message: %w", err)
	}
	if found == 0 {
		return AttachmentListResponse{}, errNotFound("Message")
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM message_attachments WHERE tenant_id = $1 AND message_id = $2`,
		tenant, messageID).Scan(&total); err != nil {
		return AttachmentListResponse{}, fmt.Errorf("communication: count attachments: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT id::text, conversation_id::text, message_id::text, object_key,
			content_type, size_bytes, uploaded_by_user_id::text, created_at
		 FROM message_attachments
		 WHERE tenant_id = $1 AND message_id = $2
		 ORDER BY created_at ASC LIMIT $3 OFFSET $4`,
		tenant, messageID, pageSize, (page-1)*pageSize)
	if err != nil {
		return AttachmentListResponse{}, fmt.Errorf("communication: list attachments: %w", err)
	}
	defer rows.Close()
	data := []Attachment{}
	for rows.Next() {
		var a Attachment
		if err := rows.Scan(&a.ID, &a.ConversationID, &a.MessageID, &a.ObjectKey,
			&a.ContentType, &a.SizeBytes, &a.UploadedByUserID, &a.CreatedAt); err != nil {
			return AttachmentListResponse{}, fmt.Errorf("communication: scan attachment: %w", err)
		}
		url, exp, err := s.storage.SignedDownloadURL(ctx, a.ObjectKey)
		if err != nil {
			return AttachmentListResponse{}, fmt.Errorf("communication: sign download URL: %w", err)
		}
		a.SignedURL = &url
		a.SignedURLExpiresAt = &exp
		data = append(data, a)
	}
	if err := rows.Err(); err != nil {
		return AttachmentListResponse{}, err
	}
	return AttachmentListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// GetAttachment gets attachment metadata with a fresh short-lived
// signed download URL. The caller must be a member of the
// attachment's conversation.
func (s *Service) GetAttachment(ctx context.Context, auth *identity.AuthContext, attachmentID string) (*Attachment, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(attachmentID) {
		return nil, errComm("communication.validation_failed", 400, "attachment id is not a valid UUID")
	}
	var a Attachment
	err = s.db.Pool().QueryRow(ctx,
		`SELECT id::text, conversation_id::text, message_id::text, object_key,
			content_type, size_bytes, uploaded_by_user_id::text, created_at
		 FROM message_attachments WHERE tenant_id = $1 AND id = $2`,
		tenant, attachmentID).Scan(&a.ID, &a.ConversationID, &a.MessageID, &a.ObjectKey,
		&a.ContentType, &a.SizeBytes, &a.UploadedByUserID, &a.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Attachment")
		}
		return nil, fmt.Errorf("communication: find attachment: %w", err)
	}
	if _, err := s.memberOf(ctx, tenant, a.ConversationID, auth.User.ID); err != nil {
		return nil, err
	}
	url, exp, err := s.storage.SignedDownloadURL(ctx, a.ObjectKey)
	if err != nil {
		return nil, fmt.Errorf("communication: sign download URL: %w", err)
	}
	a.SignedURL = &url
	a.SignedURLExpiresAt = &exp
	return &a, nil
}

// ---- moderation reports ----

// ReportMessage reports a message for moderation. Any member may
// report; reviewing and acting on the report requires
// communication.moderate. The report does not hide the message
// from other members.
func (s *Service) ReportMessage(ctx context.Context, auth *identity.AuthContext, conversationID, messageID string, req ModerationReportCreateRequest) (*ModerationReport, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) || !validUUID(messageID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id and message id must be valid UUIDs")
	}
	switch req.Reason {
	case "spam", "harassment", "inappropriate_content", "other":
	default:
		return nil, errComm("communication.validation_failed", 400, "reason is invalid")
	}
	if len(req.Detail) > 2000 {
		return nil, errComm("communication.validation_failed", 400, "detail is at most 2000 characters")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return nil, err
	}
	var found int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM messages WHERE tenant_id = $1 AND conversation_id = $2 AND id = $3`,
		tenant, conversationID, messageID).Scan(&found); err != nil {
		return nil, fmt.Errorf("communication: find message: %w", err)
	}
	if found == 0 {
		return nil, errNotFound("Message")
	}
	var r ModerationReport
	err = s.db.Pool().QueryRow(ctx,
		`INSERT INTO moderation_reports (tenant_id, conversation_id, message_id,
			reporter_user_id, reason, detail, status)
		 VALUES ($1, $2, $3, $4, $5, $6, 'open')
		 RETURNING id::text, conversation_id::text, message_id::text,
			reporter_user_id::text, reason, detail, status, created_at`,
		tenant, conversationID, messageID, auth.User.ID, req.Reason,
		nullableString(ptrOrNil(req.Detail))).Scan(
		&r.ID, &r.ConversationID, &r.MessageID, &r.ReporterUserID,
		&r.Reason, &r.Detail, &r.Status, &r.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("communication: report message: %w", err)
	}
	return &r, nil
}

func ptrOrNil(s string) *string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	v := strings.TrimSpace(s)
	return &v
}

// EditHistory returns the edit-history rows for one message,
// oldest first. It is a read helper for tests and for a future
// endpoint; the contract has no such endpoint yet, so it is not
// wired to HTTP.
func (s *Service) EditHistory(ctx context.Context, auth *identity.AuthContext, conversationID, messageID string) ([]MessageEdit, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(conversationID) || !validUUID(messageID) {
		return nil, errComm("communication.validation_failed", 400, "conversation id and message id must be valid UUIDs")
	}
	if _, err := s.memberOf(ctx, tenant, conversationID, auth.User.ID); err != nil {
		return nil, err
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT id::text, message_id::text, previous_body, edited_by_user_id::text, created_at
		 FROM message_edits
		 WHERE tenant_id = $1 AND message_id = $2
		   AND EXISTS (SELECT 1 FROM messages m
		               WHERE m.tenant_id = $1 AND m.id = $2 AND m.conversation_id = $3)
		 ORDER BY created_at ASC`,
		tenant, messageID, conversationID)
	if err != nil {
		return nil, fmt.Errorf("communication: list edit history: %w", err)
	}
	defer rows.Close()
	out := []MessageEdit{}
	for rows.Next() {
		var e MessageEdit
		if err := rows.Scan(&e.ID, &e.MessageID, &e.PreviousBody, &e.EditedByUserID, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("communication: scan edit history: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// ---- blocks ----

// ListBlocks lists users the requesting user has blocked.
func (s *Service) ListBlocks(ctx context.Context, auth *identity.AuthContext, page, pageSize int) (UserBlockListResponse, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return UserBlockListResponse{}, err
	}
	var total int
	if err := s.db.Pool().QueryRow(ctx,
		`SELECT count(*) FROM blocks WHERE tenant_id = $1 AND blocked_by_user_id = $2`,
		tenant, auth.User.ID).Scan(&total); err != nil {
		return UserBlockListResponse{}, fmt.Errorf("communication: count blocks: %w", err)
	}
	rows, err := s.db.Pool().Query(ctx,
		`SELECT blocked_user_id::text, blocked_by_user_id::text, created_at
		 FROM blocks WHERE tenant_id = $1 AND blocked_by_user_id = $2
		 ORDER BY created_at DESC LIMIT $3 OFFSET $4`,
		tenant, auth.User.ID, pageSize, (page-1)*pageSize)
	if err != nil {
		return UserBlockListResponse{}, fmt.Errorf("communication: list blocks: %w", err)
	}
	defer rows.Close()
	data := []UserBlock{}
	for rows.Next() {
		var b UserBlock
		if err := rows.Scan(&b.BlockedUserID, &b.BlockedByUserID, &b.CreatedAt); err != nil {
			return UserBlockListResponse{}, fmt.Errorf("communication: scan block: %w", err)
		}
		data = append(data, b)
	}
	if err := rows.Err(); err != nil {
		return UserBlockListResponse{}, err
	}
	return UserBlockListResponse{Data: data, Pagination: paginate(page, pageSize, total)}, nil
}

// BlockUser blocks a user. A blocked user cannot start a direct
// conversation with the blocker or send them messages in a
// direct conversation; existing group memberships are unaffected.
// Blocking the same user twice returns 409
// communication.block_exists.
func (s *Service) BlockUser(ctx context.Context, auth *identity.AuthContext, req UserBlockCreateRequest) (*UserBlock, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(req.BlockedUserID) {
		return nil, errComm("communication.validation_failed", 400, "blocked_user_id must be a valid UUID")
	}
	if req.BlockedUserID == auth.User.ID {
		return nil, errComm("communication.validation_failed", 400, "a user cannot block themselves")
	}
	ok, err := userBelongsToTenant(ctx, s.db.Pool(), tenant, req.BlockedUserID)
	if err != nil {
		return nil, fmt.Errorf("communication: check blocked user tenant: %w", err)
	}
	if !ok {
		return nil, errComm("communication.validation_failed", 400, "the blocked user must belong to the session tenant")
	}
	var b UserBlock
	err = s.db.Pool().QueryRow(ctx,
		`INSERT INTO blocks (tenant_id, blocked_by_user_id, blocked_user_id)
		 VALUES ($1, $2, $3)
		 RETURNING blocked_user_id::text, blocked_by_user_id::text, created_at`,
		tenant, auth.User.ID, req.BlockedUserID).Scan(&b.BlockedUserID, &b.BlockedByUserID, &b.CreatedAt)
	if err != nil {
		if isUniqueViolation(err) {
			return nil, errComm("communication.block_exists", 409, "This user is already blocked.")
		}
		return nil, fmt.Errorf("communication: block user: %w", err)
	}
	return &b, nil
}

// UnblockUser removes a block the requesting user created.
func (s *Service) UnblockUser(ctx context.Context, auth *identity.AuthContext, blockedUserID string) (*UserBlock, error) {
	tenant, err := requirePermission(auth, permConversationRead)
	if err != nil {
		return nil, err
	}
	if !validUUID(blockedUserID) {
		return nil, errComm("communication.validation_failed", 400, "blocked user id must be a valid UUID")
	}
	var b UserBlock
	err = s.db.Pool().QueryRow(ctx,
		`DELETE FROM blocks
		 WHERE tenant_id = $1 AND blocked_by_user_id = $2 AND blocked_user_id = $3
		 RETURNING blocked_user_id::text, blocked_by_user_id::text, created_at`,
		tenant, auth.User.ID, blockedUserID).Scan(&b.BlockedUserID, &b.BlockedByUserID, &b.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errNotFound("Block")
		}
		return nil, fmt.Errorf("communication: unblock user: %w", err)
	}
	return &b, nil
}
