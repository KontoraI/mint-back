package repository

import (
	"context"
	"database/sql"
	"strings"

	_ "embed"

	"github.com/KontoraI/mint-back/pkg/errdefs"
	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthPostgres struct {
	db *pgxpool.Pool
}

func NewAuthPostgres(db *pgxpool.Pool) *AuthPostgres {
	return &AuthPostgres{db}
}

type DeviceToken struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expires_at"`
}

//go:embed queries/create_user.sql
var createUserQuery string

//go:embed queries/get_user_salt.sql
var getUserSaltQuery string

//go:embed queries/check_user_credentials.sql
var checkUserCredentialsQuery string

//go:embed queries/get_user_by_id.sql
var getUserByIDQuery string

//go:embed queries/get_user_keys.sql
var getUserKeysQuery string

//go:embed queries/save_refresh_token.sql
var saveRefreshTokenQuery string

func (r *AuthPostgres) CreateUser(ctx context.Context, username, passwordHash, clientSalt, serverSalt, encryptedKey, publicKey string) (int, error) {
	var id int
	row := r.db.QueryRow(ctx, createUserQuery, username, passwordHash, clientSalt, serverSalt, encryptedKey, publicKey)

	if err := row.Scan(&id); err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return 0, errdefs.ErrUserAlreadyExists
		}
		return 0, err
	}
	return id, nil
}

func (r *AuthPostgres) GetUserSalt(ctx context.Context, username string) (string, string, error) {
	var clientSalt, serverSalt string
	row := r.db.QueryRow(ctx, getUserSaltQuery, username)

	if err := row.Scan(&clientSalt, &serverSalt); err != nil {
		return "", "", errdefs.ErrUserNotFound
	}

	return clientSalt, serverSalt, nil
}

func (r *AuthPostgres) CheckUserCredentials(ctx context.Context, username, passwordHash string) (int, error) {
	var id int
	row := r.db.QueryRow(ctx, checkUserCredentialsQuery, username, passwordHash)

	if err := row.Scan(&id); err != nil {
		return 0, errdefs.ErrWrongCredentials
	}

	return id, nil
}

func (r *AuthPostgres) GetUserByID(ctx context.Context, id int) (models.User, error) {
	var user models.User
	err := r.db.QueryRow(ctx, getUserByIDQuery, id).Scan(&user)

	if err != nil {
		return models.User{}, errdefs.ErrWrongCredentials
	}

	return user, nil
}

func (r *AuthPostgres) GetUserKeys(ctx context.Context, username, passwordHash string) (string, string, error) {
	var encryptedKey, publicKey string
	err := r.db.QueryRow(ctx, getUserKeysQuery, username).Scan(&encryptedKey, &publicKey)

	if err != nil {
		if err == sql.ErrNoRows {
			return "", "", errdefs.ErrWrongCredentials
		}

		return "", "", err
	}

	return encryptedKey, publicKey, nil
}

func (r *AuthPostgres) SaveRefreshToken(ctx context.Context, userID int, deviceID string, refreshToken string, expiresAt int64) error {
	devices := map[string]DeviceToken{
		deviceID: {Token: refreshToken, ExpiresAt: expiresAt},
	}

	_, err := r.db.Exec(ctx, saveRefreshTokenQuery, userID, devices)
	return err
}
