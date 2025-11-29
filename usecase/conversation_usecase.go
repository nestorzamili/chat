package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sfdaus/chat/domain"
	"github.com/sfdaus/chat/transport/request"
	"github.com/sfdaus/chat/transport/response"
)

type conversationUsecase struct {
	conversationRepo domain.ConversationRepository
	presenceRepo     domain.PresenceRepository
	contextTimeout   time.Duration
}

func NewConversationUsecase(
	convRepo domain.ConversationRepository,
	presenceRepo domain.PresenceRepository,
	timeout time.Duration,
) domain.ConversationUsecase {
	return &conversationUsecase{
		conversationRepo: convRepo,
		presenceRepo:     presenceRepo,
		contextTimeout:   timeout,
	}
}

func (u *conversationUsecase) Create(ctx context.Context, req *request.CreateConversationReq) (*response.ConversationRes, error) {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	if req.RecipientID == req.CreatedBy {
		return nil, fmt.Errorf("cannot create conversation with yourself")
	}

	existing, err := u.conversationRepo.GetByParticipants(ctx, req.CreatedBy, req.RecipientID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		isOnline, _ := u.presenceRepo.IsOnline(ctx, req.RecipientID)
		return &response.ConversationRes{
			ID: existing.ID,
			Recipient: response.UserInfo{
				UserID:   req.RecipientID,
				IsOnline: isOnline,
			},
			CreatedAt: existing.CreatedAt,
			UpdatedAt: existing.UpdatedAt,
		}, nil
	}

	conversation := &domain.Conversation{
		ID:        uuid.New().String(),
		User1ID:   req.CreatedBy,
		User2ID:   req.RecipientID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := u.conversationRepo.Create(ctx, conversation); err != nil {
		return nil, err
	}

	isOnline, _ := u.presenceRepo.IsOnline(ctx, req.RecipientID)

	return &response.ConversationRes{
		ID: conversation.ID,
		Recipient: response.UserInfo{
			UserID:   req.RecipientID,
			IsOnline: isOnline,
		},
		CreatedAt: conversation.CreatedAt,
		UpdatedAt: conversation.UpdatedAt,
	}, nil
}

func (u *conversationUsecase) GetByID(ctx context.Context, id string, userID string) (*response.ConversationDetailRes, error) {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	conversation, err := u.conversationRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if conversation == nil {
		return nil, fmt.Errorf("conversation not found")
	}

	if conversation.User1ID != userID && conversation.User2ID != userID {
		return nil, fmt.Errorf("user is not a participant of this conversation")
	}

	recipientID := conversation.User1ID
	if recipientID == userID {
		recipientID = conversation.User2ID
	}

	isOnline, _ := u.presenceRepo.IsOnline(ctx, recipientID)

	return &response.ConversationDetailRes{
		ID: conversation.ID,
		Recipient: response.UserInfo{
			UserID:   recipientID,
			IsOnline: isOnline,
		},
		CreatedAt: conversation.CreatedAt,
		UpdatedAt: conversation.UpdatedAt,
	}, nil
}

func (u *conversationUsecase) GetByUserID(ctx context.Context, req *request.GetConversationsReq) ([]response.ConversationRes, response.MetaRes, error) {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	return u.conversationRepo.GetByUserID(ctx, req)
}

func (u *conversationUsecase) Delete(ctx context.Context, id string, userID string) error {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	conversation, err := u.conversationRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if conversation == nil {
		return fmt.Errorf("conversation not found")
	}

	if conversation.User1ID != userID && conversation.User2ID != userID {
		return fmt.Errorf("user is not a participant of this conversation")
	}

	return u.conversationRepo.Delete(ctx, id)
}
