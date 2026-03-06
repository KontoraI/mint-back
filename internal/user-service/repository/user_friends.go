package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/KontoraI/mint-back/pkg/errdefs"
	"github.com/KontoraI/mint-back/pkg/models"
	"github.com/jmoiron/sqlx"
)

type UserFriendsPostgres struct {
	db *sqlx.DB
}

func NewUserFriendsPostgres(db *sqlx.DB) *UserFriendsPostgres {
	return &UserFriendsPostgres{db}
}

func (r *UserFriendsPostgres) RequestFriend(ctx context.Context, username string, fromUserID int) (int, error) {

	toUserID, err := r.idByUsername(username)
	if err != nil || fromUserID == toUserID {
		return 0, errdefs.ErrWrongUsername
	}

	query := fmt.Sprintf(`
		INSERT INTO %s (user1_id, user2_id, to_id, status) 
		VALUES ($1, $2, $3, 'pending') 
		ON CONFLICT (user1_id, user2_id) DO NOTHING
		RETURNING user1_id`, friendRequestTable)

	user1ID := min(fromUserID, toUserID)
	user2ID := max(fromUserID, toUserID)

	var dummy int
	if err = r.db.QueryRowContext(ctx, query, user1ID, user2ID, toUserID).Scan(&dummy); err != nil {
		if err == sql.ErrNoRows {
			return 0, errdefs.ErrRequestAlreadyExists
		}
		return 0, err
	}

	return toUserID, nil
}

func (r *UserFriendsPostgres) AcceptFriend(ctx context.Context, username string, fromUserID int) (int, error) {
	toUserID, err := r.idByUsername(username)
	if err != nil || toUserID == fromUserID {
		return 0, errdefs.ErrWrongUsername
	}

	user1ID := min(toUserID, fromUserID)
	user2ID := max(toUserID, fromUserID)

	query := fmt.Sprintf(`
		UPDATE %s SET status = 'accepted'
		WHERE user1_id = $1 AND user2_id = $2 AND to_id = $3 RETURNING to_id`, friendRequestTable)

	var toIDFromDB int
	if err = r.db.QueryRowContext(ctx, query, user1ID, user2ID, fromUserID).Scan(&toIDFromDB); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errdefs.ErrRequestNotFound
		}
	}

	return toUserID, nil
}

func (r *UserFriendsPostgres) RejectAccept(ctx context.Context, username string, fromUserID int) (int, error) {
	toUserID, err := r.idByUsername(username)
	if err != nil || toUserID == fromUserID {
		return 0, errdefs.ErrWrongUsername
	}

	user1ID := min(fromUserID, toUserID)
	user2ID := max(fromUserID, toUserID)

	query := fmt.Sprintf(`
		DELETE FROM %s 
		WHERE user1_id = $1 AND user2_id = $2 
		AND status = 'pending' AND to_id = $3`, friendRequestTable)

	res, err := r.db.ExecContext(ctx, query, user1ID, user2ID, fromUserID)
	if err != nil {
		return 0, err
	}

	count, _ := res.RowsAffected()
	if count == 0 {
		return 0, errdefs.ErrRequestNotFound
	}

	return toUserID, nil
}

func (r *UserFriendsPostgres) RejectRequest(ctx context.Context, username string, fromUserID int) (int, error) {
	toUserID, err := r.idByUsername(username)
	if err != nil || toUserID == fromUserID {
		return 0, errdefs.ErrWrongUsername
	}

	user1ID := min(toUserID, fromUserID)
	user2ID := max(toUserID, fromUserID)

	query := fmt.Sprintf(`
		DELETE FROM %s 
		WHERE user1_id = $1 AND user2_id = $2 
		AND status = 'pending' 
		AND to_id = $3
		RETURNING status`, friendRequestTable)

	var status string
	err = r.db.QueryRowContext(ctx, query, user1ID, user2ID, toUserID).Scan(&status)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errdefs.ErrRequestNotFound
		}
		return 0, err
	}

	return toUserID, nil
}

func (r *UserFriendsPostgres) RemoveFriend(ctx context.Context, username string, fromUserID int) (int, error) {
	toUserID, err := r.idByUsername(username)
	if err != nil || toUserID == fromUserID {
		return 0, errdefs.ErrWrongUsername
	}

	user1ID := min(fromUserID, toUserID)
	user2ID := max(fromUserID, toUserID)

	query := fmt.Sprintf(`
		DELETE FROM %s 
		WHERE user1_id = $1 AND user2_id = $2 
		AND status = 'accepted'`, friendRequestTable)

	_, err = r.db.ExecContext(ctx, query, user1ID, user2ID)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, errdefs.ErrNotFriends
		}
		return 0, err

	}

	return toUserID, nil
}

func (r *UserFriendsPostgres) GetUserFriendOutList(ctx context.Context, userID int) (friends []models.User, err error) {
	query := fmt.Sprintf(`
		SELECT u.*
		FROM %s u
		JOIN %s fr ON u.id = fr.to_id
		WHERE fr.status = 'pending'
		AND (fr.user1_id = $1 OR fr.user2_id = $1)
		AND fr.to_id != $1
	`, usersTable, friendRequestTable)

	err = r.db.SelectContext(ctx, &friends, query, userID)
	if err != nil {
		return nil, err
	}
	return friends, err
}

func (r *UserFriendsPostgres) GetUserFriendInList(ctx context.Context, userID int) (friends []models.User, err error) {
	query := fmt.Sprintf(`
		SELECT u.*
		FROM %s u
		JOIN %s fr ON (
			(fr.to_id = $1 AND fr.user1_id = u.id AND fr.user1_id != $1) OR
			(fr.to_id = $1 AND fr.user2_id = u.id AND fr.user2_id != $1)
		)
		WHERE fr.status = 'pending'
		AND fr.to_id = $1
	`, usersTable, friendRequestTable)

	err = r.db.SelectContext(ctx, &friends, query, userID)

	return friends, err
}

func (r *UserFriendsPostgres) GetUserFriendList(ctx context.Context, userID int) (friends []models.User, err error) {

	query := fmt.Sprintf(`
		SELECT u.*
		FROM %s u
		JOIN %s fr ON (
			(fr.user1_id = $1 AND fr.user2_id = u.id) OR 
			(fr.user2_id = $1 AND fr.user1_id = u.id)
		)
		WHERE fr.status = 'accepted'
	`, usersTable, friendRequestTable)

	err = r.db.SelectContext(ctx, &friends, query, userID)
	if err != nil {
		return nil, err
	}
	return friends, err
}

func (r *UserFriendsPostgres) idByUsername(username string) (int, error) {
	var toUserID int

	queryID := fmt.Sprintf("SELECT id FROM %s WHERE username=$1", usersTable)

	err := r.db.QueryRow(queryID, username).Scan(&toUserID)

	return toUserID, err
}
