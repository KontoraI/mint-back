package models

import (
	"time"

	chatpb "github.com/KontoraI/mint-back/pkg/proto/chat"
	commonpb "github.com/KontoraI/mint-back/pkg/proto/common"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Chat struct {
	ID           int64     `json:"id" db:"id"`
	Title        string    `json:"title" db:"title"`
	Members      []User    `json:"members"`
	MembersCount int       `json:"members_count"`
	Messages     []Message `json:"messages"`
}

type Message struct {
	ID        int64     `json:"id" db:"id"`
	ChatID    int64     `json:"chat_id" db:"chat_id"`
	SenderID  int       `json:"sender_id" db:"sender_id"`
	Title     string    `json:"title" db:"title"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	Sender    User      `json:"sender"`
}

func MapMessageToProto(m *Message) *chatpb.Message {
	if m == nil {
		return nil
	}
	return &chatpb.Message{
		Id:        m.ID,
		Title:     m.Title,
		CreatedAt: timestamppb.New(m.CreatedAt),
		SenderId:  int64(m.SenderID),
		ChatId:    m.ChatID,
		Sender:    MapUserToProto(&m.Sender),
	}
}

func MapChatToProto(c *Chat) *chatpb.Chat {
	if c == nil {
		return nil
	}

	messages := make([]*chatpb.Message, len(c.Messages))
	for i, m := range c.Messages {
		messages[i] = MapMessageToProto(&m)
	}

	members := make([]*commonpb.User, len(c.Members))
	for i, m := range c.Members {
		members[i] = MapUserToProto(&m)
	}

	return &chatpb.Chat{
		Id:           int64(c.ID),
		Title:        c.Title,
		Messages:     messages,
		Members:      members,
		MembersCount: int64(c.MembersCount),
	}
}

func MapProtoToMessage(pb *chatpb.Message) *Message {
	if pb == nil {
		return nil
	}
	return &Message{
		ID:        pb.Id,
		Title:     pb.Title,
		CreatedAt: pb.CreatedAt.AsTime(),
		SenderID:  int(pb.SenderId),
		ChatID:    pb.ChatId,
		Sender:    *MapProtoToUser(pb.Sender),
	}
}

func MapProtoToChat(pb *chatpb.Chat) *Chat {
	if pb == nil {
		return nil
	}

	messages := make([]Message, len(pb.Messages))
	for i, m := range pb.Messages {
		msg := MapProtoToMessage(m)
		if msg != nil {
			messages[i] = *msg
		}
	}

	members := make([]User, len(pb.Members))
	for i, m := range pb.Members {
		u := MapProtoToUser(m)
		if u != nil {
			members[i] = *u
		}
	}

	return &Chat{
		ID:           pb.Id,
		Title:        pb.Title,
		Messages:     messages,
		Members:      members,
		MembersCount: int(pb.MembersCount),
	}
}
