package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	userpb "github.com/foruww/mint-back/pkg/proto/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func (h *Handler) GetFriendsIn(ctx context.Context, req *userpb.GetFriendsListRequest) (res *userpb.GetFriendsListResponse, err error) {

	ID, err := getID(ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "unauthorize")
	}

	friends, err := h.services.GetUserFriendInList(ctx, ID)

	if err != nil {
		return nil, status.Error(http.StatusInternalServerError, err.Error())
	}

	pbFriends := make([]*userpb.User, len(friends))

	for i, f := range friends {
		pbFriends[i] = &userpb.User{
			Id:        int64(f.ID),
			Username:  f.Username,
			AvatarUrl: f.AvatarPath,
		}
	}

	return &userpb.GetFriendsListResponse{
		Friends: pbFriends,
	}, nil
}

func (h *Handler) GetFriendsList(ctx context.Context, req *userpb.GetFriendsListRequest) (res *userpb.GetFriendsListResponse, err error) {

	ID, err := getID(ctx)
	if err != nil {
		return nil, err
	}

	friends, err := h.services.GetUserFriendList(ctx, ID)

	pbFriends := make([]*userpb.User, len(friends))

	if err != nil {
		return nil, err
	}

	for i, f := range friends {
		pbFriends[i] = &userpb.User{
			Id:        int64(f.ID),
			Username:  f.Username,
			AvatarUrl: f.AvatarPath,
		}
	}

	return &userpb.GetFriendsListResponse{
		Friends: pbFriends,
	}, nil

}

func (h *Handler) GetFriendsOut(ctx context.Context, req *userpb.GetFriendsListRequest) (res *userpb.GetFriendsListResponse, err error) {

	ID, err := getID(ctx)
	if err != nil {
		return nil, err
	}

	friends, err := h.services.GetUserFriendOutList(ctx, ID)

	pbFriends := make([]*userpb.User, len(friends))

	if err != nil {
		return nil, err
	}

	for i, f := range friends {
		pbFriends[i] = &userpb.User{
			Id:        int64(f.ID),
			Username:  f.Username,
			AvatarUrl: f.AvatarPath,
		}
	}

	return &userpb.GetFriendsListResponse{
		Friends: pbFriends,
	}, nil

}

func getID(ctx context.Context) (int, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return 0, errors.New("no metadata")
	}

	userIDs := md.Get("user-id")
	if len(userIDs) == 0 {
		return 0, errors.New("user id missing")
	}

	userID, _ := strconv.Atoi(userIDs[0])

	return userID, nil
}
