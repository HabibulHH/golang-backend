package models

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

/*
	Follow represents a relationship between two users.

	Schema:
	user_follows (
		follower_id BIGINT,
		following_id BIGINT,
		created_at TIMESTAMP
	)

	Primary key: (follower_id, following_id)
*/

type Follow struct {
	FollowerID  int64     `json:"follower_id"`
	FollowingID int64     `json:"following_id"`
	CreatedAt   time.Time `json:"created_at"`
}

/*
	FollowModel handles all follow-related operations
*/

type FollowModel struct {
	DB *pgxpool.Pool
}

/* =========================
   TOGGLE FOLLOW (MAIN ACTION)
========================= */

func (fm *FollowModel) ToggleFollow(ctx context.Context, followerID, followingID int64) (bool, error) {
	// prevent self-follow
	if followerID == followingID {
		return false, errors.New("cannot follow yourself")
	}

	// try unfollow first
	deleteQuery := `
		DELETE FROM user_follows
		WHERE follower_id = $1 AND following_id = $2
	`

	result, err := fm.DB.Exec(ctx, deleteQuery, followerID, followingID)
	if err != nil {
		return false, err
	}

	// if row existed → it was an unfollow
	if result.RowsAffected() > 0 {
		return false, nil
	}

	// otherwise → follow
	insertQuery := `
		INSERT INTO user_follows (follower_id, following_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`

	_, err = fm.DB.Exec(ctx, insertQuery, followerID, followingID)
	if err != nil {
		return false, err
	}

	return true, nil
}

/* =========================
   CHECK FOLLOW STATUS
========================= */

func (fm *FollowModel) IsFollowing(ctx context.Context, followerID, followingID int64) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM user_follows
			WHERE follower_id = $1 AND following_id = $2
		)
	`

	var exists bool
	err := fm.DB.QueryRow(ctx, query, followerID, followingID).Scan(&exists)
	return exists, err
}

/* =========================
   GET FOLLOWERS
========================= */

func (fm *FollowModel) GetFollowers(ctx context.Context, userID int64) ([]int64, error) {
	query := `
		SELECT follower_id
		FROM user_follows
		WHERE following_id = $1
	`

	rows, err := fm.DB.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var followers []int64

	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		followers = append(followers, id)
	}

	return followers, nil
}

/* =========================
   GET FOLLOWING
========================= */

func (fm *FollowModel) GetFollowing(ctx context.Context, userID int64) ([]int64, error) {
	query := `
		SELECT following_id
		FROM user_follows
		WHERE follower_id = $1
	`

	rows, err := fm.DB.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var following []int64

	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		following = append(following, id)
	}

	return following, nil
}

/* =========================
   COUNT FOLLOWERS
========================= */

func (fm *FollowModel) CountFollowers(ctx context.Context, userID int64) (int64, error) {
	query := `
		SELECT COUNT(*)
		FROM user_follows
		WHERE following_id = $1
	`

	var count int64
	err := fm.DB.QueryRow(ctx, query, userID).Scan(&count)
	return count, err
}

/* =========================
   COUNT FOLLOWING
========================= */

func (fm *FollowModel) CountFollowing(ctx context.Context, userID int64) (int64, error) {
	query := `
		SELECT COUNT(*)
		FROM user_follows
		WHERE follower_id = $1
	`

	var count int64
	err := fm.DB.QueryRow(ctx, query, userID).Scan(&count)
	return count, err
}
