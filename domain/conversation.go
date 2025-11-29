package domain

import (
	"context"
	"time"

	"github.com/sfdaus/chat/transport/request"
	"github.com/sfdaus/chat/transport/response"
)

type Conversation struct {
	ID             string     `json:"id"`
	Participant1ID string     `json:"participant1_id"`
	Participant2ID string     `json:"participant2_id"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty"`
}

type ConversationRepository interface {
	Create(ctx context.Context, conversation *Conversation) error
	GetByID(ctx context.Context, id string) (*Conversation, error)
	GetByUserID(ctx context.Context, req *request.GetConversationsReq) ([]response.ConversationRes, response.MetaRes, error)
	GetByParticipants(ctx context.Context, user1ID, user2ID string) (*Conversation, error)
	GetConversationIDsByUserID(ctx context.Context, userID string) ([]string, error)
	Delete(ctx context.Context, id string) error
}

type ConversationUsecase interface {
	Create(ctx context.Context, req *request.CreateConversationReq) (*response.ConversationRes, error)
	GetByID(ctx context.Context, id string, userID string) (*response.ConversationDetailRes, error)
	GetByUserID(ctx context.Context, req *request.GetConversationsReq) ([]response.ConversationRes, response.MetaRes, error)
	Delete(ctx context.Context, id string, userID string) error
}
