package repository

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type UserPostgres struct {
	db *sqlx.DB
}

func NewUserPostgres(db *sqlx.DB) *UserPostgres {
	return &UserPostgres{db}
}

func (r *UserPostgres) UpdateAvatar(ctx context.Context, userID int, avatarPath string) error {
	query := fmt.Sprintf("UPDATE %s SET avatar_path = $1 WHERE id = $2", usersTable)
	_, err := r.db.ExecContext(ctx, query, avatarPath, userID)
	return err
}
