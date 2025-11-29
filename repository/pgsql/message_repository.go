package pgsql

import (
	"context"
	"database/sql"
	"fmt"
	"math"

	"github.com/sfdaus/chat/domain"
	"github.com/sfdaus/chat/transport/request"
	"github.com/sfdaus/chat/transport/response"
)

type messageRepository struct {
	db *sql.DB
}

func NewMessageRepository(db *sql.DB) domain.MessageRepository {
	return &messageRepository{db: db}
}

func (r *messageRepository) Create(ctx context.Context, message *domain.Message) error {
	query := `
		INSERT INTO messages (message_id, conversation_id, sender_id, content, message_type, status, reply_to_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`
	_, err := r.db.ExecContext(ctx, query,
		message.ID,
		message.ConversationID,
		message.SenderID,
		message.Content,
		message.MessageType,
		message.Status,
		message.ReplyToID,
		message.CreatedAt,
		message.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create message: %w", err)
	}

	updateQuery := `UPDATE conversations SET updated_at = NOW() WHERE conversation_id = $1`
	_, _ = r.db.ExecContext(ctx, updateQuery, message.ConversationID)

	return nil
}

func (r *messageRepository) GetByID(ctx context.Context, id string) (*domain.Message, error) {
	query := `
		SELECT message_id, conversation_id, sender_id, content, message_type, status, read_at, reply_to_id, created_at, updated_at, deleted_at
		FROM messages
		WHERE message_id = $1 AND deleted_at IS NULL
	`
	var msg domain.Message
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&msg.ID,
		&msg.ConversationID,
		&msg.SenderID,
		&msg.Content,
		&msg.MessageType,
		&msg.Status,
		&msg.ReadAt,
		&msg.ReplyToID,
		&msg.CreatedAt,
		&msg.UpdatedAt,
		&msg.DeletedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get message: %w", err)
	}
	return &msg, nil
}

func (r *messageRepository) GetByConversationID(ctx context.Context, req *request.GetMessagesReq) ([]response.MessageRes, response.MetaRes, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 50
	}
	offset := (req.Page - 1) * req.Limit

	countQuery := `
		SELECT COUNT(*)
		FROM messages
		WHERE conversation_id = $1 AND deleted_at IS NULL
	`
	var total int64
	err := r.db.QueryRowContext(ctx, countQuery, req.ConversationID).Scan(&total)
	if err != nil {
		return nil, response.MetaRes{}, fmt.Errorf("failed to count messages: %w", err)
	}

	query := `
		SELECT m.message_id, m.conversation_id, m.sender_id, m.content, m.message_type, 
		       m.status, m.read_at, m.created_at, m.updated_at,
		       m.created_at != m.updated_at as is_edited,
		       r.message_id as reply_id, r.sender_id as reply_sender_id, r.content as reply_content
		FROM messages m
		LEFT JOIN messages r ON m.reply_to_id = r.message_id
		WHERE m.conversation_id = $1 AND m.deleted_at IS NULL
		ORDER BY m.created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, query, req.ConversationID, req.Limit, offset)
	if err != nil {
		return nil, response.MetaRes{}, fmt.Errorf("failed to get messages: %w", err)
	}
	defer rows.Close()

	var messages []response.MessageRes
	for rows.Next() {
		var msg response.MessageRes
		var replyID, replySenderID, replyContent sql.NullString

		err := rows.Scan(
			&msg.ID, &msg.ConversationID, &msg.SenderID, &msg.Content, &msg.MessageType,
			&msg.Status, &msg.ReadAt, &msg.CreatedAt, &msg.UpdatedAt, &msg.IsEdited,
			&replyID, &replySenderID, &replyContent,
		)
		if err != nil {
			return nil, response.MetaRes{}, fmt.Errorf("failed to scan message: %w", err)
		}

		if replyID.Valid {
			msg.ReplyTo = &response.MessageRes{
				ID:       replyID.String,
				SenderID: replySenderID.String,
				Content:  replyContent.String,
			}
		}

		messages = append(messages, msg)
	}

	meta := response.MetaRes{
		Page:       req.Page,
		Limit:      req.Limit,
		TotalItems: total,
		TotalPages: int(math.Ceil(float64(total) / float64(req.Limit))),
	}

	return messages, meta, nil
}

func (r *messageRepository) Update(ctx context.Context, message *domain.Message) error {
	query := `
		UPDATE messages
		SET content = $2, updated_at = NOW()
		WHERE message_id = $1 AND deleted_at IS NULL
	`
	result, err := r.db.ExecContext(ctx, query, message.ID, message.Content)
	if err != nil {
		return fmt.Errorf("failed to update message: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("message not found")
	}
	return nil
}

func (r *messageRepository) Delete(ctx context.Context, id string) error {
	query := `
		UPDATE messages
		SET deleted_at = NOW(), updated_at = NOW()
		WHERE message_id = $1 AND deleted_at IS NULL
	`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete message: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("message not found")
	}
	return nil
}

func (r *messageRepository) MarkAsRead(ctx context.Context, conversationID string, userID string) error {
	query := `
		UPDATE messages
		SET status = 'read', read_at = NOW(), updated_at = NOW()
		WHERE conversation_id = $1 
		AND sender_id != $2
		AND status != 'read'
		AND deleted_at IS NULL
	`
	_, err := r.db.ExecContext(ctx, query, conversationID, userID)
	if err != nil {
		return fmt.Errorf("failed to mark messages as read: %w", err)
	}
	return nil
}

func (r *messageRepository) UpdateStatus(ctx context.Context, messageID string, status string) error {
	query := `
		UPDATE messages
		SET status = $2, updated_at = NOW()
		WHERE message_id = $1 AND deleted_at IS NULL
	`
	_, err := r.db.ExecContext(ctx, query, messageID, status)
	if err != nil {
		return fmt.Errorf("failed to update message status: %w", err)
	}
	return nil
}

func (r *messageRepository) GetUnreadCount(ctx context.Context, conversationID string, userID string) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM messages
		WHERE conversation_id = $1
		AND deleted_at IS NULL
		AND sender_id != $2
		AND status != 'read'
	`
	var count int
	err := r.db.QueryRowContext(ctx, query, conversationID, userID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get unread count: %w", err)
	}
	return count, nil
}
