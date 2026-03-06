package handler

import (
	"context"

	"github.com/foruww/mint-back/pkg/models"
	chatpb "github.com/foruww/mint-back/pkg/proto/chat"
)

func (h *Handler) CreateChat(ctx context.Context, req *chatpb.CreateChatRequest) (*chatpb.CreateChatResponse, error) {

	chat, err := h.services.Chat.CreateChat(ctx, int(req.UserId), req.Title)

	if err != nil {
		return &chatpb.CreateChatResponse{}, err
	}

	return &chatpb.CreateChatResponse{
		Chat: models.MapChatToProto(&chat),
	}, nil
}

func (h *Handler) SendMessage(ctx context.Context, req *chatpb.SendMessageRequest) (*chatpb.SendMessageResponse, error) {
	message, membersID, err := h.services.Chat.SendMessage(ctx, int(req.FromUserId), req.ChatId, req.Title)
	if err != nil {
		return &chatpb.SendMessageResponse{}, err
	}

	// h.publishEvent() for all users in chat

	return &chatpb.SendMessageResponse{
		Message: models.MapMessageToProto(&message),
	}, nil
}
