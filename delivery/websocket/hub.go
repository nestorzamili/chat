package websocket

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/sfdaus/chat/domain"
	"github.com/sfdaus/chat/transport/request"
	"github.com/sfdaus/chat/transport/response"
)

type MessageType string

const (
	MessageTypeChat     MessageType = "message"
	MessageTypeTyping   MessageType = "typing"
	MessageTypeRead     MessageType = "read"
	MessageTypeOnline   MessageType = "online"
	MessageTypeOffline  MessageType = "offline"
	MessageTypeError    MessageType = "error"
	MessageTypeJoin     MessageType = "join"
	MessageTypeLeave    MessageType = "leave"
)

type WSMessage struct {
	Type           MessageType          `json:"type"`
	ConversationID string               `json:"conversation_id,omitempty"`
	Data           interface{}          `json:"data,omitempty"`
	Error          string               `json:"error,omitempty"`
}

type IncomingMessage struct {
	Type           MessageType `json:"type"`
	ConversationID string      `json:"conversation_id,omitempty"`
	Content        string      `json:"content,omitempty"`
	ReplyToID      *string     `json:"reply_to_id,omitempty"`
	MessageID      string      `json:"message_id,omitempty"`
	IsTyping       bool        `json:"is_typing,omitempty"`
}

type Hub struct {
	clients       map[string]*Client
	conversations map[string]map[string]*Client
	register      chan *Client
	unregister    chan *Client
	broadcast     chan *ClientMessage
	mu            sync.RWMutex

	messageUsecase   domain.MessageUsecase
	conversationRepo domain.ConversationRepository
	presenceRepo     domain.PresenceRepository
	pubSubRepo       domain.PubSubRepository
}

type ClientMessage struct {
	Client  *Client
	Message *IncomingMessage
}

func NewHub(
	msgUsecase domain.MessageUsecase,
	convRepo domain.ConversationRepository,
	presenceRepo domain.PresenceRepository,
	pubSubRepo domain.PubSubRepository,
) *Hub {
	return &Hub{
		clients:          make(map[string]*Client),
		conversations:    make(map[string]map[string]*Client),
		register:         make(chan *Client),
		unregister:       make(chan *Client),
		broadcast:        make(chan *ClientMessage, 256),
		messageUsecase:   msgUsecase,
		conversationRepo: convRepo,
		presenceRepo:     presenceRepo,
		pubSubRepo:       pubSubRepo,
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.registerClient(client)

		case client := <-h.unregister:
			h.unregisterClient(client)

		case clientMsg := <-h.broadcast:
			h.handleMessage(clientMsg)
		}
	}
}

func (h *Hub) registerClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.clients[client.UserID] = client

	ctx := context.Background()
	conversationIDs, err := h.conversationRepo.GetConversationIDsByUserID(ctx, client.UserID)
	if err != nil {
		log.Error().Err(err).Str("user_id", client.UserID).Msg("Failed to get user conversations")
		return
	}

	for _, convID := range conversationIDs {
		if h.conversations[convID] == nil {
			h.conversations[convID] = make(map[string]*Client)
		}
		h.conversations[convID][client.UserID] = client
	}

	_ = h.presenceRepo.SetOnline(ctx, client.UserID, 5*time.Minute)

	h.broadcastPresence(client.UserID, conversationIDs, MessageTypeOnline)

	log.Info().Str("user_id", client.UserID).Msg("Client registered")
}

func (h *Hub) unregisterClient(client *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if _, ok := h.clients[client.UserID]; ok {
		ctx := context.Background()
		conversationIDs, _ := h.conversationRepo.GetConversationIDsByUserID(ctx, client.UserID)

		delete(h.clients, client.UserID)
		close(client.send)

		for convID := range h.conversations {
			delete(h.conversations[convID], client.UserID)
			if len(h.conversations[convID]) == 0 {
				delete(h.conversations, convID)
			}
		}

		_ = h.presenceRepo.SetOffline(ctx, client.UserID)

		h.broadcastPresence(client.UserID, conversationIDs, MessageTypeOffline)

		log.Info().Str("user_id", client.UserID).Msg("Client unregistered")
	}
}

func (h *Hub) handleMessage(clientMsg *ClientMessage) {
	ctx := context.Background()
	client := clientMsg.Client
	msg := clientMsg.Message

	switch msg.Type {
	case MessageTypeChat:
		h.handleChatMessage(ctx, client, msg)

	case MessageTypeTyping:
		h.handleTypingIndicator(ctx, client, msg)

	case MessageTypeRead:
		h.handleReadReceipt(ctx, client, msg)

	case MessageTypeJoin:
		h.handleJoinConversation(client, msg.ConversationID)

	case MessageTypeLeave:
		h.handleLeaveConversation(client, msg.ConversationID)
	}
}

func (h *Hub) handleChatMessage(ctx context.Context, client *Client, msg *IncomingMessage) {
	req := &request.CreateMessageReq{
		ConversationID: msg.ConversationID,
		Content:        msg.Content,
		MessageType:    "text",
		ReplyToID:      msg.ReplyToID,
		SenderID:       client.UserID,
	}

	messageRes, err := h.messageUsecase.Create(ctx, req)
	if err != nil {
		h.sendError(client, err.Error())
		return
	}

	wsMsg := WSMessage{
		Type:           MessageTypeChat,
		ConversationID: msg.ConversationID,
		Data:           messageRes,
	}

	h.broadcastToConversation(msg.ConversationID, &wsMsg)
}

func (h *Hub) handleTypingIndicator(ctx context.Context, client *Client, msg *IncomingMessage) {
	if msg.IsTyping {
		_ = h.presenceRepo.SetTyping(ctx, msg.ConversationID, client.UserID, 3*time.Second)
	}

	wsMsg := WSMessage{
		Type:           MessageTypeTyping,
		ConversationID: msg.ConversationID,
		Data: map[string]interface{}{
			"user_id":   client.UserID,
			"is_typing": msg.IsTyping,
		},
	}

	h.broadcastToConversation(msg.ConversationID, &wsMsg)
}

func (h *Hub) handleReadReceipt(ctx context.Context, client *Client, msg *IncomingMessage) {
	req := &request.MarkAsReadReq{
		ConversationID: msg.ConversationID,
		MessageID:      msg.MessageID,
		UserID:         client.UserID,
	}

	if err := h.messageUsecase.MarkAsRead(ctx, req); err != nil {
		h.sendError(client, err.Error())
		return
	}

	wsMsg := WSMessage{
		Type:           MessageTypeRead,
		ConversationID: msg.ConversationID,
		Data: map[string]interface{}{
			"user_id":    client.UserID,
			"message_id": msg.MessageID,
		},
	}

	h.broadcastToConversation(msg.ConversationID, &wsMsg)
}

func (h *Hub) handleJoinConversation(client *Client, conversationID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.conversations[conversationID] == nil {
		h.conversations[conversationID] = make(map[string]*Client)
	}
	h.conversations[conversationID][client.UserID] = client
}

func (h *Hub) handleLeaveConversation(client *Client, conversationID string) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.conversations[conversationID] != nil {
		delete(h.conversations[conversationID], client.UserID)
		if len(h.conversations[conversationID]) == 0 {
			delete(h.conversations, conversationID)
		}
	}
}

func (h *Hub) broadcastToConversation(conversationID string, msg *WSMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	data, err := json.Marshal(msg)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal message")
		return
	}

	if clients, ok := h.conversations[conversationID]; ok {
		for _, client := range clients {
			select {
			case client.send <- data:
			default:
			}
		}
	}
}

func (h *Hub) broadcastPresence(userID string, conversationIDs []string, msgType MessageType) {
	msg := WSMessage{
		Type: msgType,
		Data: map[string]interface{}{
			"user_id": userID,
		},
	}

	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, convID := range conversationIDs {
		if clients, ok := h.conversations[convID]; ok {
			for _, client := range clients {
				if client.UserID != userID {
					select {
					case client.send <- data:
					default:
					}
				}
			}
		}
	}
}

func (h *Hub) sendError(client *Client, errorMsg string) {
	wsMsg := WSMessage{
		Type:  MessageTypeError,
		Error: errorMsg,
	}
	data, _ := json.Marshal(wsMsg)
	select {
	case client.send <- data:
	default:
	}
}

func (h *Hub) SendToUser(userID string, msg *response.MessageRes) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	if client, ok := h.clients[userID]; ok {
		wsMsg := WSMessage{
			Type:           MessageTypeChat,
			ConversationID: msg.ConversationID,
			Data:           msg,
		}
		data, _ := json.Marshal(wsMsg)
		select {
		case client.send <- data:
		default:
		}
	}
}
