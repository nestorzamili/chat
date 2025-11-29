package domain

import (
	"context"
	"time"
)

type PresenceRepository interface {
	SetOnline(ctx context.Context, userID string, ttl time.Duration) error
	SetOffline(ctx context.Context, userID string) error
	IsOnline(ctx context.Context, userID string) (bool, error)
	GetOnlineUsers(ctx context.Context, userIDs []string) ([]string, error)
	SetTyping(ctx context.Context, conversationID string, userID string, ttl time.Duration) error
	GetTypingUsers(ctx context.Context, conversationID string) ([]string, error)
}

type PubSubRepository interface {
	Publish(ctx context.Context, channel string, message interface{}) error
	Subscribe(ctx context.Context, channel string) (<-chan []byte, error)
	Unsubscribe(ctx context.Context, channel string) error
}
