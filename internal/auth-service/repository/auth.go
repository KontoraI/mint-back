package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/KontoraI/mint-back/pkg/errdefs"
	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/jmoiron/sqlx"
)

type AuthPostgres struct {
	db *sqlx.DB
}

func NewAuthPostgres(db *sqlx.DB) *AuthPostgres {
	return &AuthPostgres{db}
}

type DeviceToken struct {
	Token     string `json:"token"`
	ExpiresAt int64  `json:"expires_at"`
}

func (r *AuthPostgres) CreateUser(ctx context.Context, username, passwordHash, clientSalt, serverSalt, encryptedKey, publicKey string) (int, error) {
	var id int
	query := fmt.Sprintf("INSERT INTO %s (username, password_hash, client_salt, server_salt, encrypted_key, public_key) values ($1, $2, $3, $4, $5, $6) RETURNING id", usersTable)
	row := r.db.QueryRowContext(ctx, query, username, passwordHash, clientSalt, serverSalt, encryptedKey, publicKey)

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
	query := fmt.Sprintf("SELECT client_salt, server_salt FROM %s where username = $1", usersTable)
	row := r.db.QueryRowContext(ctx, query, username)

	if err := row.Scan(&clientSalt, &serverSalt); err != nil {
		return "", "", errdefs.ErrUserNotFound
	}

	return clientSalt, serverSalt, nil
}

func (r *AuthPostgres) CheckUserCredentials(ctx context.Context, username, passwordHash string) (int, error) {
	var id int
	query := fmt.Sprintf("SELECT id FROM %s where username = $1 AND password_hash = $2", usersTable)
	row := r.db.QueryRowContext(ctx, query, username, passwordHash)

	if err := row.Scan(&id); err != nil {
		return 0, errdefs.ErrWrongCredentials
	}

	return id, nil
}

func (r *AuthPostgres) GetUserByID(ctx context.Context, id int) (models.User, error) {
	var user models.User
	query := fmt.Sprintf("SELECT username, avatar_path FROM %s where id = $1", usersTable)
	err := r.db.QueryRowContext(ctx, query, id).Scan(&user)

	if err != nil {
		return models.User{}, errdefs.ErrWrongCredentials
	}

	return user, nil
}

func (r *AuthPostgres) GetUserKeys(ctx context.Context, username, passwordHash string) (string, string, error) {
	var encryptedKey, publicKey string
	query := fmt.Sprintf("SELECT encrypted_key, public_key FROM %s where username = $1 AND password_hash = $2", usersTable)
	err := r.db.QueryRowContext(ctx, query, username).Scan(&encryptedKey, &publicKey)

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

	devicesJSON, err := json.Marshal(devices)
	if err != nil {
		return err
	}

	query := fmt.Sprintf("INSERT INTO %s (user_id, devices) VALUES ($1, $2) ON CONFLICT (user_id) DO  UPDATE SET devices = %s.devices || $2::jsonb", refreshTokensTable, refreshTokensTable)
	_, err = r.db.ExecContext(ctx, query, userID, devicesJSON)

	return err
}
