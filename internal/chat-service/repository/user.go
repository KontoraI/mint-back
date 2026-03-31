package repository

import (
	"context"
	"errors"
	"strings"

	_ "embed"

	"github.com/KontoraI/mint-back/pkg/errdefs"
	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserPostgres struct {
	db *pgxpool.Pool
}

func NewUserPostgres(db *pgxpool.Pool) *UserPostgres {
	return &UserPostgres{db}
}

//go:embed queries/register_user.sql
var registerUserQuery string

//go:embed queries/get_user_by_id.sql
var getUserByIDQuery string

//go:embed queries/update_avatar.sql
var updateAvatarQuery string

func (r *UserPostgres) RegisterUser(ctx context.Context, username string, userID int) error {

	_, err := r.db.Exec(ctx, registerUserQuery, username, userID)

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

	err := r.db.QueryRow(ctx, getUserByIDQuery, userID).Scan(&user.ID, &user.Username, &user.AvatarPath)

	if errors.Is(err, pgx.ErrNoRows) {
		return models.User{}, errdefs.ErrUserNotFound
	}

	return user, err
}

func (r *UserPostgres) UpdateAvatar(ctx context.Context, userID int, avatarURL string) error {
	res, err := r.db.Exec(ctx, updateAvatarQuery, avatarURL, userID)
	if err != nil {
		return err
	}

	if res.RowsAffected() == 0 {
		return errdefs.ErrUserNotFound
	}

	return nil
}
