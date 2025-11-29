package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/sfdaus/chat/domain"
)

type presenceRepository struct {
	client *redis.Client
}

func NewPresenceRepository(client *redis.Client) domain.PresenceRepository {
	return &presenceRepository{client: client}
}

func (r *presenceRepository) SetOnline(ctx context.Context, userID string, ttl time.Duration) error {
	key := fmt.Sprintf("user:online:%s", userID)
	return r.client.Set(ctx, key, "1", ttl).Err()
}

func (r *presenceRepository) SetOffline(ctx context.Context, userID string) error {
	key := fmt.Sprintf("user:online:%s", userID)
	return r.client.Del(ctx, key).Err()
}

func (r *presenceRepository) IsOnline(ctx context.Context, userID string) (bool, error) {
	key := fmt.Sprintf("user:online:%s", userID)
	result, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return result > 0, nil
}

func (r *presenceRepository) GetOnlineUsers(ctx context.Context, userIDs []string) ([]string, error) {
	if len(userIDs) == 0 {
		return []string{}, nil
	}

	keys := make([]string, len(userIDs))
	for i, id := range userIDs {
		keys[i] = fmt.Sprintf("user:online:%s", id)
	}

	results, err := r.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}

	var onlineUsers []string
	for i, result := range results {
		if result != nil {
			onlineUsers = append(onlineUsers, userIDs[i])
		}
	}

	return onlineUsers, nil
}

func (r *presenceRepository) SetTyping(ctx context.Context, conversationID string, userID string, ttl time.Duration) error {
	key := fmt.Sprintf("typing:%s:%s", conversationID, userID)
	return r.client.Set(ctx, key, "1", ttl).Err()
}

func (r *presenceRepository) GetTypingUsers(ctx context.Context, conversationID string) ([]string, error) {
	pattern := fmt.Sprintf("typing:%s:*", conversationID)
	keys, err := r.client.Keys(ctx, pattern).Result()
	if err != nil {
		return nil, err
	}

	var typingUsers []string
	for _, key := range keys {
		userID := key[len(fmt.Sprintf("typing:%s:", conversationID)):]
		typingUsers = append(typingUsers, userID)
	}

	return typingUsers, nil
}

type pubSubRepository struct {
	client *redis.Client
	subs   map[string]*redis.PubSub
	mu     sync.RWMutex
}

func NewPubSubRepository(client *redis.Client) domain.PubSubRepository {
	return &pubSubRepository{
		client: client,
		subs:   make(map[string]*redis.PubSub),
	}
}

func (r *pubSubRepository) Publish(ctx context.Context, channel string, message interface{}) error {
	data, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}
	return r.client.Publish(ctx, channel, data).Err()
}

func (r *pubSubRepository) Subscribe(ctx context.Context, channel string) (<-chan []byte, error) {
	pubsub := r.client.Subscribe(ctx, channel)

	r.mu.Lock()
	r.subs[channel] = pubsub
	r.mu.Unlock()

	ch := make(chan []byte, 100)
	go func() {
		defer close(ch)
		for msg := range pubsub.Channel() {
			ch <- []byte(msg.Payload)
		}
	}()

	return ch, nil
}

func (r *pubSubRepository) Unsubscribe(ctx context.Context, channel string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if pubsub, ok := r.subs[channel]; ok {
		err := pubsub.Close()
		delete(r.subs, channel)
		return err
	}
	return nil
}
