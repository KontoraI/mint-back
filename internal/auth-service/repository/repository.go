package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type Authorization interface {
	CreateUser(ctx context.Context, passwordHash, username, clientSalt, serverSalt, encryptedKey, publicKey string) (id int, err error)
	GetUserSalt(ctx context.Context, username string) (clientSalt, serverSalt string, err error)
	GetUserID(ctx context.Context, username, passwordHash string) (id int, err error)
	GetUserKeys(ctx context.Context, username, passwordHash string) (string, string, error)
	SaveRefreshToken(ctx context.Context, userID int, deviceID string, refreshToken string, expiresAt int64) error
}

type Repository struct {
	Authorization
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{Authorization: NewAuthPostgres(db)}
}
