package repository

import (
	"context"
	"fmt"

	_ "embed"

	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ChatPostgres struct {
	db *pgxpool.Pool
}

func NewChatPostgres(db *pgxpool.Pool) *ChatPostgres {
	return &ChatPostgres{db}
}

//go:embed queries/create_chat.sql
var createChatQuery string

//go:embed queries/add_user_to_chat.sql
var addUserToChatQuery string

//go:embed queries/get_chat_users.sql
var getChatUsersQuery string

//go:embed queries/get_chat_messages.sql
var getChatMessagesQuery string

//go:embed queries/get_user_chats.sql
var getUserChatsQuery string

//go:embed queries/send_message.sql
var sendMessageQuery string

//go:embed queries/join_chat.sql
var joinChatQuery string

func (r *ChatPostgres) CreateChat(ctx context.Context, title string) (int64, error) {
	var chatID int64

	err := r.db.QueryRow(ctx, createChatQuery, title).Scan(&chatID)
	return chatID, err
}

func (r *ChatPostgres) AddUserToChat(ctx context.Context, userID int, chatID int64) error {

	_, err := r.db.Exec(ctx, addUserToChatQuery, chatID, userID)
	return err
}

func (r *ChatPostgres) GetChatUsers(ctx context.Context, chatID int64) (models.Users, error) {

	rows, err := r.db.Query(ctx, getChatUsersQuery, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToStructByName[models.User])
}

func (r *ChatPostgres) GetChatMessages(ctx context.Context, chatID int64) (models.Messages, error) {
	rows, err := r.db.Query(ctx, getChatMessagesQuery, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[models.Message])
}

func (r *ChatPostgres) SendMessage(ctx context.Context, userID int, chat_id int64, title string) (models.Message, error) {
	var msg models.Message

	err := r.db.QueryRow(ctx, sendMessageQuery, userID, chat_id, title).Scan(
		&msg.ID,
		&msg.ChatID,
		&msg.SenderID,
		&msg.Title,
		&msg.CreatedAt,
		&msg.Sender,
	)

	if err != nil {
		return models.Message{}, fmt.Errorf("send message scan: %w", err)
	}

	return msg, nil
}

func (r *ChatPostgres) GetUserChats(ctx context.Context, userID int) (models.Chats, error) {
	rows, err := r.db.Query(ctx, getUserChatsQuery, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return pgx.CollectRows(rows, pgx.RowToStructByName[models.Chat])
}

func (r *ChatPostgres) JoinChat(ctx context.Context, chatID int64, userID int) (models.Chat, error) {
	var chat models.Chat

	err := r.db.QueryRow(ctx, joinChatQuery, chatID, userID).Scan(
		&chat.ID,
		&chat.Title,
		&chat.Members,
		&chat.MembersCount,
		&chat.LastMessage,
		&chat.Messages,
	)

	if err != nil {
		return models.Chat{}, fmt.Errorf("scan join chat: %w", err)
	}

	return chat, nil
}
