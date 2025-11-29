package domain

import (
	"context"
	"time"

	"github.com/sfdaus/chat/transport/request"
	"github.com/sfdaus/chat/transport/response"
)

type Message struct {
	ID             string     `json:"id"`
	ConversationID string     `json:"conversation_id"`
	SenderID       string     `json:"sender_id"`
	Content        string     `json:"content"`
	MessageType    string     `json:"message_type"`
	Status         string     `json:"status"`
	ReadAt         *time.Time `json:"read_at,omitempty"`
	ReplyToID      *string    `json:"reply_to_id,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty"`
}

type MessageRepository interface {
	Create(ctx context.Context, message *Message) error
	GetByID(ctx context.Context, id string) (*Message, error)
	GetByConversationID(ctx context.Context, req *request.GetMessagesReq) ([]response.MessageRes, response.MetaRes, error)
	Update(ctx context.Context, message *Message) error
	Delete(ctx context.Context, id string) error
	MarkAsRead(ctx context.Context, conversationID string, userID string) error
	UpdateStatus(ctx context.Context, messageID string, status string) error
	GetUnreadCount(ctx context.Context, conversationID string, userID string) (int, error)
}

type MessageUsecase interface {
	Create(ctx context.Context, req *request.CreateMessageReq) (*response.MessageRes, error)
	GetByConversationID(ctx context.Context, req *request.GetMessagesReq) ([]response.MessageRes, response.MetaRes, error)
	Update(ctx context.Context, req *request.UpdateMessageReq) (*response.MessageRes, error)
	Delete(ctx context.Context, id string, userID string) error
	MarkAsRead(ctx context.Context, req *request.MarkAsReadReq) error
}
