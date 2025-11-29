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

type conversationRepository struct {
	db *sql.DB
}

func NewConversationRepository(db *sql.DB) domain.ConversationRepository {
	return &conversationRepository{db: db}
}

func (r *conversationRepository) Create(ctx context.Context, conversation *domain.Conversation) error {
	query := `
		INSERT INTO conversations (conversation_id, user1_id, user2_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.ExecContext(ctx, query,
		conversation.ID,
		conversation.User1ID,
		conversation.User2ID,
		conversation.CreatedAt,
		conversation.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create conversation: %w", err)
	}
	return nil
}

func (r *conversationRepository) GetByID(ctx context.Context, id string) (*domain.Conversation, error) {
	query := `
		SELECT conversation_id, user1_id, user2_id, created_at, updated_at, deleted_at
		FROM conversations
		WHERE conversation_id = $1 AND deleted_at IS NULL
	`
	var conv domain.Conversation
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&conv.ID,
		&conv.User1ID,
		&conv.User2ID,
		&conv.CreatedAt,
		&conv.UpdatedAt,
		&conv.DeletedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get conversation: %w", err)
	}
	return &conv, nil
}

func (r *conversationRepository) GetByParticipants(ctx context.Context, user1ID, user2ID string) (*domain.Conversation, error) {
	query := `
		SELECT conversation_id, user1_id, user2_id, created_at, updated_at, deleted_at
		FROM conversations
		WHERE ((user1_id = $1 AND user2_id = $2) OR (user1_id = $2 AND user2_id = $1))
		AND deleted_at IS NULL
	`
	var conv domain.Conversation
	err := r.db.QueryRowContext(ctx, query, user1ID, user2ID).Scan(
		&conv.ID,
		&conv.User1ID,
		&conv.User2ID,
		&conv.CreatedAt,
		&conv.UpdatedAt,
		&conv.DeletedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get conversation by participants: %w", err)
	}
	return &conv, nil
}

func (r *conversationRepository) GetByUserID(ctx context.Context, req *request.GetConversationsReq) ([]response.ConversationRes, response.MetaRes, error) {
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.Limit <= 0 {
		req.Limit = 20
	}
	offset := (req.Page - 1) * req.Limit

	countQuery := `
		SELECT COUNT(*)
		FROM conversations
		WHERE (user1_id = $1 OR user2_id = $1) AND deleted_at IS NULL
	`
	var total int64
	err := r.db.QueryRowContext(ctx, countQuery, req.UserID).Scan(&total)
	if err != nil {
		return nil, response.MetaRes{}, fmt.Errorf("failed to count conversations: %w", err)
	}

	query := `
		SELECT c.conversation_id, 
		       CASE WHEN c.user1_id = $1 THEN c.user2_id ELSE c.user1_id END as recipient_id,
		       c.created_at, c.updated_at,
		       m.message_id as last_msg_id, m.sender_id, m.content, m.message_type, m.created_at as msg_created_at,
		       (SELECT COUNT(*) FROM messages msg 
		        WHERE msg.conversation_id = c.conversation_id 
		        AND msg.sender_id != $1
		        AND msg.deleted_at IS NULL
		        AND NOT EXISTS (
		            SELECT 1 FROM message_reads mr 
		            WHERE mr.message_id = msg.message_id AND mr.user_id = $1
		        )
		       ) as unread_count
		FROM conversations c
		LEFT JOIN LATERAL (
			SELECT message_id, sender_id, content, message_type, created_at
			FROM messages
			WHERE conversation_id = c.conversation_id AND deleted_at IS NULL
			ORDER BY created_at DESC
			LIMIT 1
		) m ON true
		WHERE (c.user1_id = $1 OR c.user2_id = $1) AND c.deleted_at IS NULL
		ORDER BY COALESCE(m.created_at, c.created_at) DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.db.QueryContext(ctx, query, req.UserID, req.Limit, offset)
	if err != nil {
		return nil, response.MetaRes{}, fmt.Errorf("failed to get conversations: %w", err)
	}
	defer rows.Close()

	var conversations []response.ConversationRes
	for rows.Next() {
		var conv response.ConversationRes
		var recipientID string
		var lastMsgID, senderID, content, msgType sql.NullString
		var msgCreatedAt sql.NullTime

		err := rows.Scan(
			&conv.ID, &recipientID, &conv.CreatedAt, &conv.UpdatedAt,
			&lastMsgID, &senderID, &content, &msgType, &msgCreatedAt,
			&conv.UnreadCount,
		)
		if err != nil {
			return nil, response.MetaRes{}, fmt.Errorf("failed to scan conversation: %w", err)
		}

		conv.Recipient = response.UserInfo{
			UserID:   recipientID,
			IsOnline: false, // Will be set by usecase with presence check
		}

		if lastMsgID.Valid {
			conv.LastMessage = &response.MessageRes{
				ID:             lastMsgID.String,
				ConversationID: conv.ID,
				SenderID:       senderID.String,
				Content:        content.String,
				MessageType:    msgType.String,
				CreatedAt:      msgCreatedAt.Time,
			}
		}

		conversations = append(conversations, conv)
	}

	meta := response.MetaRes{
		Page:       req.Page,
		Limit:      req.Limit,
		TotalItems: total,
		TotalPages: int(math.Ceil(float64(total) / float64(req.Limit))),
	}

	return conversations, meta, nil
}

func (r *conversationRepository) Delete(ctx context.Context, id string) error {
	query := `
		UPDATE conversations
		SET deleted_at = NOW(), updated_at = NOW()
		WHERE conversation_id = $1 AND deleted_at IS NULL
	`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete conversation: %w", err)
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("conversation not found")
	}
	return nil
}

func (r *conversationRepository) GetConversationIDsByUserID(ctx context.Context, userID string) ([]string, error) {
	query := `
		SELECT conversation_id FROM conversations
		WHERE (user1_id = $1 OR user2_id = $1) AND deleted_at IS NULL
	`
	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get conversation IDs: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("failed to scan conversation ID: %w", err)
		}
		ids = append(ids, id)
	}

	return ids, nil
}
