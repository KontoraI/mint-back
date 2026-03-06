package handler

import (
	"context"
	"net/http"

	commonpb "github.com/KontoraI/mint-back/pkg/proto/common"
	userpb "github.com/KontoraI/mint-back/pkg/proto/user"
	"google.golang.org/grpc/status"
)

func (h *Handler) GetFriendsIn(ctx context.Context, req *userpb.GetFriendsListRequest) (res *userpb.GetFriendsListResponse, err error) {

	friends, err := h.services.GetUserFriendInList(ctx, int(req.UserId))

	if err != nil {
		return nil, status.Error(http.StatusInternalServerError, err.Error())
	}

	pbFriends := make([]*commonpb.User, len(friends))

	for i, f := range friends {
		pbFriends[i] = &commonpb.User{
			Id:         int64(f.ID),
			Username:   f.Username,
			AvatarPath: f.AvatarPath,
		}
	}

	return &userpb.GetFriendsListResponse{
		Friends: pbFriends,
	}, nil
}

func (h *Handler) GetFriendsList(ctx context.Context, req *userpb.GetFriendsListRequest) (res *userpb.GetFriendsListResponse, err error) {

	friends, err := h.services.GetUserFriendList(ctx, int(req.UserId))

	pbFriends := make([]*commonpb.User, len(friends))

	if err != nil {
		return nil, err
	}

	for i, f := range friends {
		pbFriends[i] = &commonpb.User{
			Id:         int64(f.ID),
			Username:   f.Username,
			AvatarPath: f.AvatarPath,
		}
	}

	return &userpb.GetFriendsListResponse{
		Friends: pbFriends,
	}, nil

}

func (h *Handler) GetFriendsOut(ctx context.Context, req *userpb.GetFriendsListRequest) (res *userpb.GetFriendsListResponse, err error) {

	friends, err := h.services.GetUserFriendOutList(ctx, int(req.UserId))

	pbFriends := make([]*commonpb.User, len(friends))

	if err != nil {
		return nil, err
	}

	for i, f := range friends {
		pbFriends[i] = &commonpb.User{
			Id:         int64(f.ID),
			Username:   f.Username,
			AvatarPath: f.AvatarPath,
		}
	}

	return &userpb.GetFriendsListResponse{
		Friends: pbFriends,
	}, nil

}
