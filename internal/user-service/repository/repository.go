package repository

import (
	"context"

	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/jmoiron/sqlx"
)

type UserFriendRequests interface {
	RequestFriend(ctx context.Context, username string, fromUserID int) (int, error)
	AcceptFriend(ctx context.Context, username string, fromUserID int) (int, error)
	RejectAccept(ctx context.Context, username string, fromUserID int) (int, error)
	RejectRequest(ctx context.Context, username string, fromUserID int) (int, error)
	RemoveFriend(ctx context.Context, username string, fromUserID int) (int, error)
	GetUserFriendOutList(ctx context.Context, userID int) ([]models.User, error)
	GetUserFriendInList(ctx context.Context, userID int) ([]models.User, error)
	GetUserFriendList(ctx context.Context, userID int) ([]models.User, error)
}

type User interface {
	RegisterUser(ctx context.Context, username string, userID int) error
	UpdateAvatar(ctx context.Context, key string, userID int) error
	DeleteAvatar(ctx context.Context, userID int) (string, error)
	GetUserByID(ctx context.Context, userID int) (models.User, error)
}

type Repository struct {
	UserFriendRequests
	User
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		UserFriendRequests: NewUserFriendsPostgres(db),
		User:               NewUserPostgres(db),
	}
}
