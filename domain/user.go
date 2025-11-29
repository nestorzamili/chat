package domain

import "context"

type User struct {
	ID       string `json:"id"`
	PublicID string `json:"public_id"`
	Name     string `json:"name"`
	Avatar   string `json:"avatar,omitempty"`
}

type UserRepository interface {
	GetByPublicID(ctx context.Context, publicID string) (*User, error)
	GetByID(ctx context.Context, userID string) (*User, error)
}
