package response

import "time"

type ConversationRes struct {
	ID          string      `json:"id"`
	Recipient   UserInfo    `json:"recipient"`
	LastMessage *MessageRes `json:"last_message,omitempty"`
	UnreadCount int         `json:"unread_count"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type ConversationDetailRes struct {
	ID        string    `json:"id"`
	Recipient UserInfo  `json:"recipient"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type UserInfo struct {
	UserID   string `json:"user_id"`
	IsOnline bool   `json:"is_online"`
}
