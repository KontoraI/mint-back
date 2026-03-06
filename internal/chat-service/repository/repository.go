package repository

import (
	"context"

	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/jmoiron/sqlx"
)

type ChatRepository interface {
	CreateChat(ctx context.Context, title string) (int64, error)
	AddUserToChat(ctx context.Context, userID int, chatID int64) error
	GetChatUsers(ctx context.Context, chatID int64) ([]models.User, error)
	GetChatMessages(ctx context.Context, chatID int64) ([]models.Message, error)
	SendMessage(ctx context.Context, userID int, chatID int64, title string) (models.Message, error)
}

type UserRepository interface {
	RegisterUser(ctx context.Context, username string, userID int) error
	UpdateAvatar(ctx context.Context, userID int, avatarURL string) error
}

type Repository struct {
	ChatRepository
	UserRepository
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		ChatRepository: NewChatPostgres(db),
		UserRepository: NewUserPostgres(db),
	}
}
