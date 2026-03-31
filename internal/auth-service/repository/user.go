package repository

import (
	"context"

	_ "embed"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserPostgres struct {
	db *pgxpool.Pool
}

func NewUserPostgres(db *pgxpool.Pool) *UserPostgres {
	return &UserPostgres{db}
}

//go:embed queries/update_avatar.sql
var updateAvatarQuery string

func (r *UserPostgres) UpdateAvatar(ctx context.Context, userID int, avatarPath string) error {

	_, err := r.db.Exec(ctx, updateAvatarQuery, avatarPath, userID)
	return err
}
