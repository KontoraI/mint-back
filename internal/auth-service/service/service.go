package service

import (
	"context"

	"github.com/KontoraI/mint-back/internal/auth-service/repository"
	"github.com/KontoraI/mint-back/pkg/models"
)

type Authorization interface {
	SignUp(ctx context.Context, username, passwordHash, clientSalt, serverSalt, encryptedKey, publicKey string) (models.User, error)
	GetUserSalt(ctx context.Context, username string) (string, string, error)
	SignIn(ctx context.Context, username, password, deviceID string) (string, string, int64, models.User, error)
	RefreshToken(ctx context.Context, token string, deviceID string) (string, string, int64, error)
}

type User interface {
	UpdateAvatar(ctx context.Context, userID int, avatarPath string) error
}

type Service struct {
	Authorization
	User
}

func NewService(repos *repository.Repository) *Service {
	return &Service{
		Authorization: NewAuthService(repos.Authorization),
		User:          NewUserService(repos.User),
	}
}
