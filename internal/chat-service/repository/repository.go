package repository

import (
	"context"

	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatRepository interface {
	CreateChat(ctx context.Context, title string) (int64, error)
	AddUserToChat(ctx context.Context, userID int, chatID int64) error
	GetChatUsers(ctx context.Context, chatID int64) (models.Users, error)
	GetChatMessages(ctx context.Context, chatID int64) (models.Messages, error)
	SendMessage(ctx context.Context, userID int, chatID int64, title string) (models.Message, error)
	GetUserChats(ctx context.Context, userID int) (models.Chats, error)
	JoinChat(ctx context.Context, chatID int64, userID int) (models.Chat, error)
}

type UserRepository interface {
	RegisterUser(ctx context.Context, username string, userID int) error
	UpdateAvatar(ctx context.Context, userID int, avatarURL string) error
}

type Repository struct {
	ChatRepository
	UserRepository
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		ChatRepository: NewChatPostgres(db),
		UserRepository: NewUserPostgres(db),
	}
}
