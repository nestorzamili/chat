package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/sfdaus/chat/domain"
	apperrors "github.com/sfdaus/chat/pkg/errors"
	"github.com/sfdaus/chat/transport/request"
	"github.com/sfdaus/chat/transport/response"
)

type conversationUsecase struct {
	conversationRepo domain.ConversationRepository
	userRepo         domain.UserRepository
	presenceRepo     domain.PresenceRepository
	contextTimeout   time.Duration
}

func NewConversationUsecase(
	convRepo domain.ConversationRepository,
	userRepo domain.UserRepository,
	presenceRepo domain.PresenceRepository,
	timeout time.Duration,
) domain.ConversationUsecase {
	return &conversationUsecase{
		conversationRepo: convRepo,
		userRepo:         userRepo,
		presenceRepo:     presenceRepo,
		contextTimeout:   timeout,
	}
}

func (u *conversationUsecase) Create(ctx context.Context, req *request.CreateConversationReq) (*response.ConversationRes, error) {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	recipient, err := u.userRepo.GetByPublicID(ctx, req.RecipientPublicID)
	if err != nil {
		return nil, err
	}
	if recipient == nil {
		return nil, apperrors.ErrUserNotFound
	}

	if recipient.ID == req.CreatedBy {
		return nil, fmt.Errorf("cannot create conversation with yourself")
	}

	existing, err := u.conversationRepo.GetByParticipants(ctx, req.CreatedBy, recipient.ID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		isOnline, _ := u.presenceRepo.IsOnline(ctx, recipient.ID)
		return &response.ConversationRes{
			ID: existing.ID,
			Recipient: response.UserInfo{
				UserID:   recipient.ID,
				PublicID: recipient.PublicID,
				Name:     recipient.Name,
				Avatar:   recipient.Avatar,
				IsOnline: isOnline,
			},
			CreatedAt: existing.CreatedAt,
			UpdatedAt: existing.UpdatedAt,
		}, nil
	}

	conversation := &domain.Conversation{
		ID:             uuid.New().String(),
		Participant1ID: req.CreatedBy,
		Participant2ID: recipient.ID,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := u.conversationRepo.Create(ctx, conversation); err != nil {
		return nil, err
	}

	isOnline, _ := u.presenceRepo.IsOnline(ctx, recipient.ID)

	return &response.ConversationRes{
		ID: conversation.ID,
		Recipient: response.UserInfo{
			UserID:   recipient.ID,
			PublicID: recipient.PublicID,
			Name:     recipient.Name,
			Avatar:   recipient.Avatar,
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

	if conversation.Participant1ID != userID && conversation.Participant2ID != userID {
		return nil, fmt.Errorf("user is not a participant of this conversation")
	}

	recipientID := conversation.Participant1ID
	if recipientID == userID {
		recipientID = conversation.Participant2ID
	}

	// Get recipient user info
	recipient, err := u.userRepo.GetByID(ctx, recipientID)
	if err != nil {
		return nil, err
	}

	isOnline, _ := u.presenceRepo.IsOnline(ctx, recipientID)

	userInfo := response.UserInfo{
		UserID:   recipientID,
		IsOnline: isOnline,
	}
	if recipient != nil {
		userInfo.PublicID = recipient.PublicID
		userInfo.Name = recipient.Name
		userInfo.Avatar = recipient.Avatar
	}

	return &response.ConversationDetailRes{
		ID:        conversation.ID,
		Recipient: userInfo,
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

	if conversation.Participant1ID != userID && conversation.Participant2ID != userID {
		return fmt.Errorf("user is not a participant of this conversation")
	}

	return u.conversationRepo.Delete(ctx, id)
}
