package response

import "time"

type MessageRes struct {
	ID             string     `json:"id"`
	ConversationID string     `json:"conversation_id"`
	SenderID       string     `json:"sender_id"`
	SenderName     string     `json:"sender_name,omitempty"`
	Content        string     `json:"content"`
	MessageType    string     `json:"message_type"`
	ReplyTo        *MessageRes `json:"reply_to,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
	IsEdited       bool       `json:"is_edited"`
}
