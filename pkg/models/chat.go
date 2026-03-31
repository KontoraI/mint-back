package models

import (
	"encoding/json"
	"time"

	chatpb "github.com/KontoraI/mint-back/pkg/proto/chat"
	commonpb "github.com/KontoraI/mint-back/pkg/proto/common"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Chat struct {
	ID           int64    `json:"id" db:"id"`
	Title        string   `json:"title" db:"title"`
	Members      Users    `json:"members" db:"members"`
	MembersCount int      `json:"members_count" db:"members_count"`
	LastMessage  *Message `json:"last_message,omitempty" db:"last_message"`
	Messages     Messages `json:"messages,omitempty"`
}
type Chats []Chat

type Message struct {
	ID          int64       `json:"id" db:"id"`
	ChatID      int64       `json:"chat_id" db:"chat_id"`
	SenderID    int         `json:"sender_id" db:"sender_id"`
	Title       string      `json:"title" db:"title"`
	CreatedAt   time.Time   `json:"created_at" db:"created_at"`
	Sender      *User       `json:"sender"`
	MessageType string      `json:"message_type" db:"message_type"`
	Attachments Attachments `json:"attachments,omitempty" db:"attachments"`
}
type Messages = []*Message

type Attachment struct {
	ID        int64     `json:"id" db:"id"`
	MessageID int64     `json:"message_id" db:"message_id"`
	FileURL   string    `json:"file_url" db:"file_url"`
	FileType  string    `json:"file_type" db:"file_type"`
	FileName  string    `json:"file_name" db:"file_name"`
	FileSize  int       `json:"file_size" db:"file_size"`
	Metadata  any       `json:"metadata,omitempty" db:"metadata"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
type Attachments []Attachment

func MapAttachmentsToProto(a *Attachment) *chatpb.Attachment {
	if a == nil {
		return nil
	}

	var metaStr string
	if a.Metadata != nil {
		if b, err := json.Marshal(a.Metadata); err == nil {
			metaStr = string(b)
		}
	}

	return &chatpb.Attachment{
		Id:        a.ID,
		MessageId: a.MessageID,
		FileUrl:   a.FileURL,
		FileType:  a.FileType,
		FileName:  a.FileName,
		FileSize:  int32(a.FileSize),
		Metadata:  metaStr,
		CreatedAt: timestamppb.New(a.CreatedAt),
	}
}

func MapMessageToProto(m *Message) *chatpb.Message {
	if m == nil {
		return nil
	}

	attachments := make([]*chatpb.Attachment, len(m.Attachments))
	for i, a := range m.Attachments {
		att := MapAttachmentsToProto(&a)
		if att != nil {
			attachments[i] = att
		}
	}

	return &chatpb.Message{
		Id:          m.ID,
		Title:       m.Title,
		CreatedAt:   timestamppb.New(m.CreatedAt),
		SenderId:    int64(m.SenderID),
		ChatId:      m.ChatID,
		Sender:      MapUserToProto(m.Sender),
		Attachments: attachments,
		MessageType: m.MessageType,
	}
}

func MapChatToProto(c *Chat) *chatpb.Chat {
	if c == nil {
		return nil
	}

	lastMessage := MapMessageToProto(c.LastMessage)

	messages := make([]*chatpb.Message, len(c.Messages))
	for i, m := range c.Messages {
		messages[i] = MapMessageToProto(m)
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
		LastMessage:  lastMessage,
	}
}

func MapProtoToAttachments(pb *chatpb.Attachment) *Attachment {
	if pb == nil {
		return nil
	}

	var metaObj any
	if pb.Metadata != "" {
		_ = json.Unmarshal([]byte(pb.Metadata), &metaObj)
	}

	return &Attachment{
		ID:        pb.Id,
		MessageID: pb.MessageId,
		FileURL:   pb.FileUrl,
		FileType:  pb.FileType,
		FileName:  pb.FileName,
		FileSize:  int(pb.FileSize),
		Metadata:  metaObj,
		CreatedAt: pb.CreatedAt.AsTime(),
	}
}

func MapProtoToMessage(pb *chatpb.Message) *Message {
	if pb == nil {
		return nil
	}

	attachments := make(Attachments, len(pb.Attachments))
	for i, a := range pb.Attachments {
		att := MapProtoToAttachments(a)
		if att != nil {
			attachments[i] = *att
		}
	}

	return &Message{
		ID:          pb.Id,
		Title:       pb.Title,
		CreatedAt:   pb.CreatedAt.AsTime(),
		SenderID:    int(pb.SenderId),
		ChatID:      pb.ChatId,
		Sender:      MapProtoToUser(pb.Sender),
		Attachments: attachments,
		MessageType: pb.MessageType,
	}
}

func MapProtoToChat(pb *chatpb.Chat) *Chat {
	if pb == nil {
		return nil
	}

	lastMessage := MapProtoToMessage(pb.LastMessage)
	messages := make(Messages, len(pb.Messages))
	for i, m := range pb.Messages {
		msg := MapProtoToMessage(m)
		if msg != nil {
			messages[i] = msg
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
		LastMessage:  lastMessage,
	}
}
