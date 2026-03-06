package service

import (
	"context"

	"github.com/KontoraI/mint-back/internal/chat-service/repository"
	"github.com/KontoraI/mint-back/pkg/models"
)

type Chat interface {
	CreateChat(ctx context.Context, userID int, title string) (models.Chat, error)
	SendMessage(ctx context.Context, userID int, chatID int64, title string) (models.Message, []int, error)
}

type User interface {
	RegisterUser(ctx context.Context, username string, userID int) error
	UpdateAvatar(ctx context.Context, userID int, avatarURL string) error
}

type Service struct {
	Chat
	User
}

func NewService(repos *repository.Repository) *Service {
	return &Service{
		Chat: NewChatService(repos.ChatRepository),
		User: NewUserService(repos.UserRepository),
	}
}
