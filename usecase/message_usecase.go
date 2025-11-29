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

type messageUsecase struct {
	messageRepo      domain.MessageRepository
	conversationRepo domain.ConversationRepository
	contextTimeout   time.Duration
}

func NewMessageUsecase(
	msgRepo domain.MessageRepository,
	convRepo domain.ConversationRepository,
	timeout time.Duration,
) domain.MessageUsecase {
	return &messageUsecase{
		messageRepo:      msgRepo,
		conversationRepo: convRepo,
		contextTimeout:   timeout,
	}
}

func (u *messageUsecase) Create(ctx context.Context, req *request.CreateMessageReq) (*response.MessageRes, error) {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	conv, err := u.conversationRepo.GetByID(ctx, req.ConversationID)
	if err != nil {
		return nil, err
	}
	if conv == nil {
		return nil, fmt.Errorf("conversation not found")
	}
	if conv.Participant1ID != req.SenderID && conv.Participant2ID != req.SenderID {
		return nil, fmt.Errorf("user is not a participant of this conversation")
	}

	if req.MessageType == "" {
		req.MessageType = "text"
	}

	message := &domain.Message{
		ID:             uuid.New().String(),
		ConversationID: req.ConversationID,
		SenderID:       req.SenderID,
		Content:        req.Content,
		MessageType:    req.MessageType,
		Status:         "sent",
		ReplyToID:      req.ReplyToID,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	if err := u.messageRepo.Create(ctx, message); err != nil {
		return nil, err
	}

	res := &response.MessageRes{
		ID:             message.ID,
		ConversationID: message.ConversationID,
		SenderID:       message.SenderID,
		Content:        message.Content,
		MessageType:    message.MessageType,
		Status:         message.Status,
		CreatedAt:      message.CreatedAt,
		UpdatedAt:      message.UpdatedAt,
		IsEdited:       false,
	}

	if req.ReplyToID != nil {
		replyMsg, _ := u.messageRepo.GetByID(ctx, *req.ReplyToID)
		if replyMsg != nil {
			res.ReplyTo = &response.MessageRes{
				ID:       replyMsg.ID,
				SenderID: replyMsg.SenderID,
				Content:  replyMsg.Content,
			}
		}
	}

	return res, nil
}

func (u *messageUsecase) GetByConversationID(ctx context.Context, req *request.GetMessagesReq) ([]response.MessageRes, response.MetaRes, error) {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	conv, err := u.conversationRepo.GetByID(ctx, req.ConversationID)
	if err != nil {
		return nil, response.MetaRes{}, err
	}
	if conv == nil {
		return nil, response.MetaRes{}, fmt.Errorf("conversation not found")
	}
	if conv.Participant1ID != req.UserID && conv.Participant2ID != req.UserID {
		return nil, response.MetaRes{}, fmt.Errorf("user is not a participant of this conversation")
	}

	return u.messageRepo.GetByConversationID(ctx, req)
}

func (u *messageUsecase) Update(ctx context.Context, req *request.UpdateMessageReq) (*response.MessageRes, error) {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	message, err := u.messageRepo.GetByID(ctx, req.ID)
	if err != nil {
		return nil, err
	}
	if message == nil {
		return nil, fmt.Errorf("message not found")
	}

	if message.SenderID != req.SenderID {
		return nil, fmt.Errorf("only sender can edit message")
	}

	message.Content = req.Content
	if err := u.messageRepo.Update(ctx, message); err != nil {
		return nil, err
	}

	return &response.MessageRes{
		ID:             message.ID,
		ConversationID: message.ConversationID,
		SenderID:       message.SenderID,
		Content:        message.Content,
		MessageType:    message.MessageType,
		CreatedAt:      message.CreatedAt,
		UpdatedAt:      time.Now(),
		IsEdited:       true,
	}, nil
}

func (u *messageUsecase) Delete(ctx context.Context, id string, userID string) error {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	message, err := u.messageRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if message == nil {
		return fmt.Errorf("message not found")
	}

	if message.SenderID != userID {
		return fmt.Errorf("only sender can delete message")
	}

	return u.messageRepo.Delete(ctx, id)
}

func (u *messageUsecase) MarkAsRead(ctx context.Context, req *request.MarkAsReadReq) error {
	ctx, cancel := context.WithTimeout(ctx, u.contextTimeout)
	defer cancel()

	conv, err := u.conversationRepo.GetByID(ctx, req.ConversationID)
	if err != nil {
		return err
	}
	if conv == nil {
		return fmt.Errorf("conversation not found")
	}
	if conv.Participant1ID != req.UserID && conv.Participant2ID != req.UserID {
		return fmt.Errorf("user is not a participant of this conversation")
	}

	return u.messageRepo.MarkAsRead(ctx, req.ConversationID, req.UserID)
}
