package pgsql

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/sfdaus/chat/domain"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) GetByPublicID(ctx context.Context, publicID string) (*domain.User, error) {
	query := `
		SELECT u.id, u.public_id, COALESCE(p.name, '') as name, COALESCE(p.avatar, '') as avatar
		FROM users u
		LEFT JOIN profiles p ON u.id = p.user_id
		WHERE u.public_id = $1 AND u.deleted_at IS NULL
	`
	var user domain.User
	err := r.db.QueryRowContext(ctx, query, publicID).Scan(
		&user.ID,
		&user.PublicID,
		&user.Name,
		&user.Avatar,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by public_id: %w", err)
	}
	return &user, nil
}

func (r *userRepository) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	query := `
		SELECT u.id, u.public_id, COALESCE(p.name, '') as name, COALESCE(p.avatar, '') as avatar
		FROM users u
		LEFT JOIN profiles p ON u.id = p.user_id
		WHERE u.id = $1 AND u.deleted_at IS NULL
	`
	var user domain.User
	err := r.db.QueryRowContext(ctx, query, userID).Scan(
		&user.ID,
		&user.PublicID,
		&user.Name,
		&user.Avatar,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}
	return &user, nil
}
