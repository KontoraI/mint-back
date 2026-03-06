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

	messages, err := s.repo.GetChatMessages(ctx, chatID)
	if err != nil {
		return models.Chat{}, err
	}

	getSenderInfo(&members, &messages)

	return models.Chat{
		ID:           chatID,
		Title:        title,
		Members:      members,
		MembersCount: len(members),
		Messages:     messages,
	}, nil
}

func (s *ChatService) SendMessage(ctx context.Context, userID int, chatID int64, title string) (models.Message, []int, error) {

	var meebmersID []int

	message, err := s.repo.SendMessage(ctx, userID, chatID, title)
	if err != nil {
		return models.Message{}, meebmersID, err
	}

	chatUsers, err := s.repo.GetChatUsers(ctx, chatID)
	if err != nil {
		return models.Message{}, meebmersID, err
	}

	meebmersID = getUsersID(chatUsers)

	return message, meebmersID, err

}

func getUsersID(users []models.User) []int {
	var ids []int

	for _, v := range users {
		ids = append(ids, v.ID)
	}

	return ids
}

func getSenderInfo(members *[]models.User, messages *[]models.Message) {
	userMap := make(map[int]models.User)
	for _, u := range *members {
		userMap[u.ID] = u
	}

	for i := range *messages {
		senderID := (*messages)[i].SenderID

		if user, ok := userMap[senderID]; ok {
			(*messages)[i].Sender.AvatarPath = user.AvatarPath
			(*messages)[i].Sender.Username = user.Username
		}
	}
}
