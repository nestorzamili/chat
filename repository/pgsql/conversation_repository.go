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
		INSERT INTO conversations (conversation_id, participant1_id, participant2_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5)
	`
	_, err := r.db.ExecContext(ctx, query,
		conversation.ID,
		conversation.Participant1ID,
		conversation.Participant2ID,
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
		SELECT conversation_id, participant1_id, participant2_id, created_at, updated_at, deleted_at
		FROM conversations
		WHERE conversation_id = $1 AND deleted_at IS NULL
	`
	var conv domain.Conversation
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&conv.ID,
		&conv.Participant1ID,
		&conv.Participant2ID,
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

func (r *conversationRepository) GetByParticipants(ctx context.Context, participant1ID, participant2ID string) (*domain.Conversation, error) {
	query := `
		SELECT conversation_id, participant1_id, participant2_id, created_at, updated_at, deleted_at
		FROM conversations
		WHERE ((participant1_id = $1 AND participant2_id = $2) OR (participant1_id = $2 AND participant2_id = $1))
		AND deleted_at IS NULL
	`
	var conv domain.Conversation
	err := r.db.QueryRowContext(ctx, query, participant1ID, participant2ID).Scan(
		&conv.ID,
		&conv.Participant1ID,
		&conv.Participant2ID,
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
		WHERE (participant1_id = $1 OR participant2_id = $1) AND deleted_at IS NULL
	`
	var total int64
	err := r.db.QueryRowContext(ctx, countQuery, req.UserID).Scan(&total)
	if err != nil {
		return nil, response.MetaRes{}, fmt.Errorf("failed to count conversations: %w", err)
	}

	query := `
		SELECT c.conversation_id, 
		       CASE WHEN c.participant1_id = $1 THEN c.participant2_id ELSE c.participant1_id END as recipient_id,
		       CASE WHEN c.participant1_id = $1 THEN u2.public_id ELSE u1.public_id END as recipient_public_id,
		       CASE WHEN c.participant1_id = $1 THEN COALESCE(p2.name, '') ELSE COALESCE(p1.name, '') END as recipient_name,
		       CASE WHEN c.participant1_id = $1 THEN COALESCE(p2.avatar, '') ELSE COALESCE(p1.avatar, '') END as recipient_avatar,
		       c.created_at, c.updated_at,
		       m.message_id as last_msg_id, m.sender_id, m.content, m.message_type, m.created_at as msg_created_at,
		       (SELECT COUNT(*) FROM messages msg 
		        WHERE msg.conversation_id = c.conversation_id 
		        AND msg.sender_id != $1
		        AND msg.deleted_at IS NULL
		        AND msg.status != 'read'
		       ) as unread_count
		FROM conversations c
		LEFT JOIN users u1 ON c.participant1_id = u1.id
		LEFT JOIN users u2 ON c.participant2_id = u2.id
		LEFT JOIN profiles p1 ON c.participant1_id = p1.user_id
		LEFT JOIN profiles p2 ON c.participant2_id = p2.user_id
		LEFT JOIN LATERAL (
			SELECT message_id, sender_id, content, message_type, created_at
			FROM messages
			WHERE conversation_id = c.conversation_id AND deleted_at IS NULL
			ORDER BY created_at DESC
			LIMIT 1
		) m ON true
		WHERE (c.participant1_id = $1 OR c.participant2_id = $1) AND c.deleted_at IS NULL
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
		var recipientID, recipientPublicID, recipientName, recipientAvatar string
		var lastMsgID, senderID, content, msgType sql.NullString
		var msgCreatedAt sql.NullTime

		err := rows.Scan(
			&conv.ID, &recipientID, &recipientPublicID, &recipientName, &recipientAvatar,
			&conv.CreatedAt, &conv.UpdatedAt,
			&lastMsgID, &senderID, &content, &msgType, &msgCreatedAt,
			&conv.UnreadCount,
		)
		if err != nil {
			return nil, response.MetaRes{}, fmt.Errorf("failed to scan conversation: %w", err)
		}

		conv.Recipient = response.UserInfo{
			UserID:   recipientID,
			PublicID: recipientPublicID,
			Name:     recipientName,
			Avatar:   recipientAvatar,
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
		WHERE (participant1_id = $1 OR participant2_id = $1) AND deleted_at IS NULL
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
