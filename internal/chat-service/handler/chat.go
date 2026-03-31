package handler

import (
	"context"

	"github.com/KontoraI/mint-back/pkg/models"
	chatpb "github.com/KontoraI/mint-back/pkg/proto/chat"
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
	message, chatMembers, err := h.services.Chat.SendMessage(ctx, int(req.FromUserId), req.ChatId, req.Title)
	if err != nil {
		return &chatpb.SendMessageResponse{}, err
	}

	for _, v := range chatMembers {
		ev := &models.SocketEvent{
			UserID:   v.ID,
			Username: v.Username,
			Service:  "socket-server",
			Data:     message,
		}
		h.publishMessageEvent(ev)
	}

	return &chatpb.SendMessageResponse{
		Message: models.MapMessageToProto(&message),
	}, nil
}

func (h *Handler) GetUserChats(ctx context.Context, req *chatpb.GetUserChatsRequest) (*chatpb.GetUserChatsResponse, error) {

	chats, err := h.services.Chat.GetUserChats(ctx, int(req.UserId))

	return &chatpb.GetUserChatsResponse{
		Chats: chatsToProto(chats),
	}, err
}

func (h *Handler) GetChatMessages(ctx context.Context, req *chatpb.GetChatMessagesRequest) (*chatpb.GetChatMessagesResponse, error) {

	messages, err := h.services.Chat.GetChatMessages(ctx, req.ChatId)

	if err != nil {
		return &chatpb.GetChatMessagesResponse{}, err
	}

	return &chatpb.GetChatMessagesResponse{
		Messages: messagesToProto(messages),
	}, nil
}

func (h *Handler) JoinChat(ctx context.Context, req *chatpb.JoinChatRequest) (*chatpb.JoinChatResponse, error) {

	chat, err := h.services.Chat.JoinChat(ctx, req.ChatId, int(req.UserId))
	if err != nil {
		return &chatpb.JoinChatResponse{}, err
	}

	return &chatpb.JoinChatResponse{
		Chat: models.MapChatToProto(&chat),
	}, nil
}

func chatsToProto(chats models.Chats) []*chatpb.Chat {
	protoChats := make([]*chatpb.Chat, len(chats))
	for _, c := range chats {
		protoChats = append(protoChats, models.MapChatToProto(&c))
	}
	
	return protoChats
}

func messagesToProto(messages models.Messages) []*chatpb.Message {
	protoMessage := make([]*chatpb.Message, len(messages))
	for _, m := range messages {
		protoMessage = append(protoMessage, models.MapMessageToProto(m))
	}

	return protoMessage
}
