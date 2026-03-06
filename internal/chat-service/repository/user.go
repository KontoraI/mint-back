package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/KontoraI/mint-back/pkg/errdefs"
	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/jmoiron/sqlx"
)

type UserPostgres struct {
	db *sqlx.DB
}

func NewUserPostgres(db *sqlx.DB) *UserPostgres {
	return &UserPostgres{db}
}

func (r *UserPostgres) RegisterUser(ctx context.Context, username string, userID int) error {

	query := fmt.Sprintf("INSERT INTO %s (username, id) values ($1, $2)", usersTable)
	_, err := r.db.ExecContext(ctx, query, username, userID)

	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return errdefs.ErrUserAlreadyExists
		}
		return err
	}

	return nil
}

func (r *UserPostgres) GetUserByID(ctx context.Context, userID int) (models.User, error) {

	var user models.User

	query := fmt.Sprintf("SELECT * FROM %s WHERE id = $1", usersTable)
	err := r.db.QueryRowContext(ctx, query, userID).Scan(&user)

	return user, err
}

func (r *UserPostgres) UpdateAvatar(ctx context.Context, userID int, avatarURL string) error {
	query := fmt.Sprintf("UPDATE %s SET avatar_path = $1 WHERE id = $2", usersTable)
	_, err := r.db.ExecContext(ctx, query, avatarURL, userID)
	return err
}
