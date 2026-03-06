package handler

import (
	"context"
	"log"

	"github.com/KontoraI/mint-back/pkg/kafka"
	userpb "github.com/KontoraI/mint-back/pkg/proto/user"
)

func (h *Handler) UpdateAvatar(ctx context.Context, req *userpb.UpdateAvatarRequest) (res *userpb.UpdateAvatarResponse, err error) {
	err = h.services.User.UpdateAvatar(ctx, req.Key, int(req.UserId))
	if err != nil {
		return &userpb.UpdateAvatarResponse{}, err
	}

	if err := kafka.PublishBroadcastEvent(h.producer, kafka.AvatarUpdated, map[string]interface{}{
		"user_id":    req.UserId,
		"avatar_url": req.Key,
	}); err != nil {
		log.Printf("failed to publish avatar update event: %v", err)
	}

	return &userpb.UpdateAvatarResponse{}, nil
}

func (h *Handler) DeleteAvatar(ctx context.Context, req *userpb.DeleteAvatarRequest) (res *userpb.DeleteAvatarResponse, err error) {
	oldKey, err := h.services.User.DeleteAvatar(ctx, int(req.UserId))
	if err != nil {
		return &userpb.DeleteAvatarResponse{}, err
	}

	if err := kafka.PublishBroadcastEvent(h.producer, kafka.AvatarUpdated, map[string]interface{}{
		"user_id":    req.UserId,
		"avatar_url": "",
	}); err != nil {
		log.Printf("failed to publish avatar deletion event: %v", err)
	}

	return &userpb.DeleteAvatarResponse{
		OldKey: oldKey,
	}, nil
}
