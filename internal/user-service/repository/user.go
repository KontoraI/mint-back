package repository

import (
	"context"
	_ "embed"
	"strings"

	"github.com/KontoraI/mint-back/pkg/errdefs"
	"github.com/KontoraI/mint-back/pkg/models"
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

//go:embed queries/update_avatar.sql
var updateAvatarQuery string

//go:embed queries/delete_avatar.sql
var deleteAvatarQuery string

//go:embed queries/get_user_by_id.sql
var getUserByIDQuery string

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

func (r *UserPostgres) UpdateAvatar(ctx context.Context, key string, userID int) error {

	_, err := r.db.Exec(ctx, updateAvatarQuery, key, userID)

	return err
}

func (r *UserPostgres) DeleteAvatar(ctx context.Context, userID int) (string, error) {

	var oldKey string

	err := r.db.QueryRow(ctx, deleteAvatarQuery, userID).Scan(&oldKey)
	if err != nil {
		return "", err
	}

	return oldKey, nil
}

func (r *UserPostgres) GetUserByID(ctx context.Context, userID int) (models.User, error) {

	var user models.User

	err := r.db.QueryRow(ctx, getUserByIDQuery, userID).Scan(&user)

	return user, err
}
