package service

import (
	"context"

	"github.com/KontoraI/mint-back/internal/user-service/repository"
	"github.com/KontoraI/mint-back/pkg/models"
)

type UserFriendRequests interface {
	RequestFriend(ctx context.Context, data interface{}, userID int) (int, error)
	AcceptFriend(ctx context.Context, data interface{}, userID int) (int, error)
	RejectAccept(ctx context.Context, data interface{}, userID int) (int, error)
	RejectRequest(ctx context.Context, data interface{}, userID int) (int, error)
	RemoveFriend(ctx context.Context, data interface{}, userID int) (int, error)
	GetUserFriendOutList(ctx context.Context, userID int) ([]models.User, error)
	GetUserFriendInList(ctx context.Context, userID int) ([]models.User, error)
	GetUserFriendList(ctx context.Context, userID int) ([]models.User, error)
}

type User interface {
	RegisterUser(ctx context.Context, username string, userID int) error
	UpdateAvatar(ctx context.Context, key string, userID int) error
	DeleteAvatar(ctx context.Context, userId int) (string, error)
}

type Service struct {
	UserFriendRequests
	User
}

func NewService(repos *repository.Repository) *Service {
	return &Service{
		UserFriendRequests: NewUserFriendService(repos.UserFriendRequests),
		User:               NewUserService(repos.User),
	}
}
