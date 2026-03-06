package service

import (
	"context"

	"github.com/KontoraI/mint-back/internal/auth-service/repository"
)

type UserService struct {
	repo repository.User
}

func NewUserService(repo repository.User) *UserService {
	return &UserService{repo}
}

func (s *UserService) UpdateAvatar(ctx context.Context, userID int, avatarPath string) error {
	return s.repo.UpdateAvatar(ctx, userID, avatarPath)
}
