package repository

import (
	"context"
	_ "embed"
	"errors"

	"github.com/KontoraI/mint-back/pkg/errdefs"
	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/georgysavva/scany/v2/pgxscan"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserFriendsPostgres struct {
	db *pgxpool.Pool
}

func NewUserFriendsPostgres(db *pgxpool.Pool) *UserFriendsPostgres {
	return &UserFriendsPostgres{db}
}

//go:embed queries/request_friend.sql
var requestFriendQuery string

//go:embed queries/accept_friend.sql
var acceptFriendQuery string

//go:embed queries/reject_request.sql
var rejectRequestQuery string

//go:embed queries/reject_accept.sql
var rejectAcceptQuery string

//go:embed queries/remove_friend.sql
var removeFriendQuery string

//go:embed queries/get_user_friend_out_list.sql
var getUserFriendOutListQuery string

//go:embed queries/get_user_friend_in_list.sql
var getUserFriendInListQuery string

//go:embed queries/get_user_friend_list.sql
var getUserFriendListQuery string

func (r *UserFriendsPostgres) RequestFriend(ctx context.Context, username string, fromUserID int) (int, error) {
	var targetID int
	var insertedID *int

	err := r.db.QueryRow(ctx, requestFriendQuery, fromUserID, username).Scan(&targetID, &insertedID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, errdefs.ErrUserNotFound
		}
		return 0, err
	}

	if insertedID == nil {
		return 0, errdefs.ErrRequestAlreadyExists
	}

	return *insertedID, nil
}

func (r *UserFriendsPostgres) AcceptFriend(ctx context.Context, username string, fromUserID int) (int, error) {
	var toUserID int

	err := r.db.QueryRow(ctx, acceptFriendQuery, fromUserID, username).Scan(&toUserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, errdefs.ErrRequestNotFound
		}
		return 0, err
	}
	return toUserID, nil
}

func (r *UserFriendsPostgres) RejectAccept(ctx context.Context, username string, fromUserID int) (int, error) {
	var toUserID int

	err := r.db.QueryRow(ctx, rejectAcceptQuery, fromUserID, username).Scan(&toUserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, errdefs.ErrRequestNotFound
		}
		return 0, err
	}

	return toUserID, nil
}

func (r *UserFriendsPostgres) RejectRequest(ctx context.Context, username string, fromUserID int) (int, error) {
	var toUserID int

	err := r.db.QueryRow(ctx, rejectRequestQuery, fromUserID, username).Scan(&toUserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, errdefs.ErrRequestNotFound
		}
		return 0, err
	}
	return toUserID, nil
}

func (r *UserFriendsPostgres) RemoveFriend(ctx context.Context, username string, fromUserID int) (int, error) {
	var toUserID int

	err := r.db.QueryRow(ctx, removeFriendQuery, fromUserID, username).Scan(&toUserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, errdefs.ErrNotFriends
		}
		return 0, err
	}
	return toUserID, nil
}

func (r *UserFriendsPostgres) GetUserFriendOutList(ctx context.Context, userID int) (models.Users, error) {
	var friends models.Users

	err := pgxscan.Select(ctx, r.db, &friends, getUserFriendOutListQuery, userID)
	return friends, err
}

func (r *UserFriendsPostgres) GetUserFriendInList(ctx context.Context, userID int) (models.Users, error) {
	var friends models.Users

	err := pgxscan.Select(ctx, r.db, &friends, getUserFriendInListQuery, userID)

	return friends, err
}

func (r *UserFriendsPostgres) GetUserFriendList(ctx context.Context, userID int) (models.Users, error) {

	var friends models.Users

	err := pgxscan.Select(ctx, r.db, &friends, getUserFriendListQuery, userID)

	return friends, err
}
