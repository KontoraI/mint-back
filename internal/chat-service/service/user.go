package service

import (
	"context"

	"github.com/KontoraI/mint-back/internal/chat-service/repository"
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo}
}

func (s *UserService) RegisterUser(ctx context.Context, username string, userID int) error {
	return s.repo.RegisterUser(ctx, username, userID)
}

func (s *UserService) UpdateAvatar(ctx context.Context, userID int, avatarURL string) error {
	return s.repo.UpdateAvatar(ctx, userID, avatarURL)
}
