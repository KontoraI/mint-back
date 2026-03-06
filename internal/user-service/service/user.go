package service

import (
	"context"

	"github.com/KontoraI/mint-back/internal/user-service/repository"
)

type UserService struct {
	repo repository.User
}

func NewUserService(repo repository.User) *UserService {
	return &UserService{repo}
}

func (s *UserService) RegisterUser(ctx context.Context, username string, userID int) error {

	return s.repo.RegisterUser(ctx, username, userID)
}

func (s *UserService) UpdateAvatar(ctx context.Context, key string, userID int) error {

	return s.repo.UpdateAvatar(ctx, key, userID)
}

func (s *UserService) DeleteAvatar(ctx context.Context, userID int) (string, error) {

	return s.repo.DeleteAvatar(ctx, userID)
}
