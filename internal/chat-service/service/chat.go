package service

import (
	"context"

	"github.com/KontoraI/mint-back/internal/chat-service/repository"
	"github.com/KontoraI/mint-back/pkg/models"
)

type ChatService struct {
	repo repository.ChatRepository
}

func NewChatService(repo repository.ChatRepository) *ChatService {
	return &ChatService{repo}
}

func (s *ChatService) CreateChat(ctx context.Context, userID int, title string) (models.Chat, error) {
	chatID, err := s.repo.CreateChat(ctx, title)
	if err != nil {
		return models.Chat{}, err
	}

	if err := s.repo.AddUserToChat(ctx, userID, chatID); err != nil {
		return models.Chat{}, err
	}

	members, err := s.repo.GetChatUsers(ctx, chatID)
	if err != nil {
		return models.Chat{}, err
	}

	return models.Chat{
		ID:           chatID,
		Title:        title,
		Members:      members,
		MembersCount: len(members),
	}, nil
}

func (s *ChatService) SendMessage(ctx context.Context, userID int, chatID int64, title string) (models.Message, models.Users, error) {

	message, err := s.repo.SendMessage(ctx, userID, chatID, title)
	if err != nil {
		return models.Message{}, models.Users{}, err
	}

	chatUsers, err := s.repo.GetChatUsers(ctx, chatID)
	if err != nil {
		return models.Message{}, models.Users{}, err
	}

	return message, chatUsers, err

}

func (s *ChatService) GetUserChats(ctx context.Context, userID int) (models.Chats, error) {
	chats, err := s.repo.GetUserChats(ctx, userID)
	if err != nil {
		return nil, err
	}

	return chats, nil
}

func (s *ChatService) GetChatMessages(ctx context.Context, chatID int64) (models.Messages, error) {
	return s.repo.GetChatMessages(ctx, chatID)
}

func (s *ChatService) JoinChat(ctx context.Context, chatID int64, userID int) (models.Chat, error) {
	return s.repo.JoinChat(ctx, chatID, userID)
}
