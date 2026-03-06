package repository

import (
	"context"
	"fmt"

	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/jmoiron/sqlx"
)

type ChatPostgres struct {
	db *sqlx.DB
}

func NewChatPostgres(db *sqlx.DB) *ChatPostgres {
	return &ChatPostgres{db}
}

func (r *ChatPostgres) CreateChat(ctx context.Context, title string) (int64, error) {

	var chatID int64

	query := fmt.Sprintf("INSERT INTO %s (title) values ($1) RETURNING id", chatTable)

	err := r.db.QueryRowContext(ctx, query, title).Scan(&chatID)
	if err != nil {
		return 0, err
	}

	return chatID, nil
}

func (r *ChatPostgres) AddUserToChat(ctx context.Context, userID int, chatID int64) error {
	query := fmt.Sprintf("INSERT INTO %s (chat_id, user_id) values ($1, $2) ON CONFLICT (chat_id, user_id) DO NOTHING", chatMembersTable)

	_, err := r.db.ExecContext(ctx, query, chatID, userID)

	return err
}

func (r *ChatPostgres) GetChatUsers(ctx context.Context, chatID int64) ([]models.User, error) {
	var members []models.User

	query := fmt.Sprintf(`
        SELECT u.* 
        FROM %s u
        JOIN %s cm ON u.id = cm.user_id
        WHERE cm.chat_id = $1
    `, usersTable, chatMembersTable)

	err := r.db.SelectContext(ctx, &members, query, chatID)
	if err != nil {
		return nil, err
	}

	return members, nil
}

func (r *ChatPostgres) GetChatMessages(ctx context.Context, chatID int64) ([]models.Message, error) {
	var messages []models.Message

	query := fmt.Sprintf(`
		SELECT * FROM %s
		WHERE chat_id = $1
		ORDER BY created_at DESC
	`, messagesTable)

	err := r.db.SelectContext(ctx, &messages, query, chatID)
	if err != nil {
		return nil, err
	}

	return messages, nil
}

func (r *ChatPostgres) SendMessage(ctx context.Context, userID int, chatID int64, title string) (models.Message, error) {
	type messageRow struct {
		models.Message
		Username   string `db:"username"`
		AvatarPath string `db:"avatar_path"`
	}

	var row messageRow

	query := fmt.Sprintf(`
	WITH inserted_msg AS (
		INSERT INTO %s (sender_id, chat_id, title) 
		VALUES ($1, $2, $3) 
		RETURNING id, sender_id, created_at, title
    	)
    	SELECT 
		m.id, 
		m.created_at, 
		u.username, 
		u.avatar_path 
    	FROM inserted_msg m
    	JOIN %s u ON m.sender_id = u.id
		`, messagesTable, usersTable)

	err := r.db.Get(&row, query, userID, chatID, title)
	if err != nil {
		return models.Message{}, err
	}

	message := row.Message
	message.Sender = models.User{
		Username:   row.Username,
		AvatarPath: row.AvatarPath,
	}

	return message, nil
}
