package handler

import (
	"context"

	userpb "github.com/foruww/mint-back/pkg/proto/user"
)

func (h *Handler) UpdateAvatar(ctx context.Context, req *userpb.UpdateAvatarRequest) (res *userpb.UpdateAvaterResponse, err error) {

	ID, err := getID(ctx)
	if err != nil {
		return nil, err
	}

	return &userpb.UpdateAvaterResponse{}, h.services.User.UpdateAvatar(ctx, req.Key, ID)
}

func (h *Handler) DeleteAvatar(ctx context.Context, req *userpb.DeleteAvatarRequest) (res *userpb.DeleteAvatarResponse, err error) {
	ID, err := getID(ctx)
	if err != nil {
		return nil, err
	}

	oldKey, err := h.services.User.DeleteAvatar(ctx, ID)

	if err != nil {
		return &userpb.DeleteAvatarResponse{}, err
	}

	return &userpb.DeleteAvatarResponse{
		OldKey: oldKey,
	}, err
}
