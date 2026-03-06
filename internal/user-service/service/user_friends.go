package service

import (
	"context"

	"github.com/KontoraI/mint-back/internal/user-service/repository"
	"github.com/KontoraI/mint-back/pkg/errdefs"
	"github.com/KontoraI/mint-back/pkg/models"
)

type UserFriendsService struct {
	repo repository.UserFriendRequests
}

func NewUserFriendService(repo repository.UserFriendRequests) *UserFriendsService {
	return &UserFriendsService{repo}
}

func (s *UserFriendsService) RequestFriend(ctx context.Context, data interface{}, userID int) (int, error) {
	username := data

	name, ok := username.(string)
	if !ok {
		return 0, errdefs.ErrUsernameIsNotString
	}

	return s.repo.RequestFriend(ctx, name, userID)
}

func (s *UserFriendsService) AcceptFriend(ctx context.Context, data interface{}, userID int) (int, error) {
	username := data

	name, ok := username.(string)
	if !ok {
		return 0, errdefs.ErrUsernameIsNotString
	}

	return s.repo.AcceptFriend(ctx, name, userID)
}

func (s *UserFriendsService) RemoveFriend(ctx context.Context, data interface{}, userID int) (int, error) {
	username := data

	name, ok := username.(string)
	if !ok {
		return 0, errdefs.ErrUsernameIsNotString
	}

	return s.repo.RemoveFriend(ctx, name, userID)
}

func (s *UserFriendsService) RejectAccept(ctx context.Context, data interface{}, userID int) (int, error) {
	username := data

	name, ok := username.(string)
	if !ok {
		return 0, errdefs.ErrUsernameIsNotString
	}

	return s.repo.RejectAccept(ctx, name, userID)
}

func (s *UserFriendsService) RejectRequest(ctx context.Context, data interface{}, userID int) (int, error) {
	username := data

	name, ok := username.(string)
	if !ok {
		return 0, errdefs.ErrUsernameIsNotString
	}

	return s.repo.RejectRequest(ctx, name, userID)
}

func (s *UserFriendsService) GetUserFriendOutList(ctx context.Context, userID int) ([]models.User, error) {
	return s.repo.GetUserFriendOutList(ctx, userID)
}

func (s *UserFriendsService) GetUserFriendInList(ctx context.Context, userID int) ([]models.User, error) {
	return s.repo.GetUserFriendInList(ctx, userID)
}

func (s *UserFriendsService) GetUserFriendList(ctx context.Context, userID int) ([]models.User, error) {
	return s.repo.GetUserFriendList(ctx, userID)
}
