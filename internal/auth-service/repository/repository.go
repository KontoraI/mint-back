package repository

import (
	"context"

	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Authorization interface {
	CreateUser(ctx context.Context, passwordHash, username, clientSalt, serverSalt, encryptedKey, publicKey string) (id int, err error)
	GetUserSalt(ctx context.Context, username string) (clientSalt, serverSalt string, err error)
	CheckUserCredentials(ctx context.Context, username, passwordHash string) (int, error)
	GetUserByID(ctx context.Context, id int) (models.User, error)
	GetUserKeys(ctx context.Context, username, passwordHash string) (string, string, error)
	SaveRefreshToken(ctx context.Context, userID int, deviceID string, refreshToken string, expiresAt int64) error
}

type User interface {
	UpdateAvatar(ctx context.Context, userID int, avatarPath string) error
}
type Repository struct {
	Authorization
	User
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		Authorization: NewAuthPostgres(db),
		User:          NewUserPostgres(db),
	}
}
