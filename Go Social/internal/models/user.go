package models

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID           int64   `json:"id"`
	Email        string  `json:"email"`
	Password     string  `json:"-"`
	RefreshToken *string `json:"-"`
}

type UserModel struct {
	DB *pgxpool.Pool
}

func (um *UserModel) Insert(ctx context.Context, user *User) (int64, error) {
	query := `
		INSERT INTO users (email, password)
		VALUES ($1, $2)
		RETURNING id
	`
	var id int64

	err := um.DB.QueryRow(ctx, query, user.Email, user.Password).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, err
}

func scanUser(row pgx.Row) (*User, error) {
	user := &User{}

	err := row.Scan(&user.ID, &user.Email, &user.Password, &user.RefreshToken)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return user, nil
}

func (um *UserModel) GetByEmail(ctx context.Context, email string) (*User, error) {
	query := `
		SELECT id, email, password, refresh_token
		FROM users
		WHERE email = $1
	`
	return scanUser(um.DB.QueryRow(ctx, query, email))
}

func (um *UserModel) GetByID(ctx context.Context, id int64) (*User, error) {
	query := `
		SELECT id, email, password, refresh_token
		FROM users
		WHERE id = $1
	`

	return scanUser(um.DB.QueryRow(ctx, query, id))

	// user := &User{}

	// err := um.DB.QueryRow(ctx, query, id).Scan(&user.ID, &user.Email, &user.Password)
	// if err != nil {
	// 	if err == pgx.ErrNoRows {
	// 		return nil, nil
	// 	}
	// 	return nil, err
	// }

	// return user, nil
}

func (um *UserModel) GetByRefreshToken(ctx context.Context, token string) (*User, error) {
	query := `
		SELECT id, email, password, refresh_token
		FROM users
		WHERE refresh_token = $1
	`

	return scanUser(um.DB.QueryRow(ctx, query, token))
}

func (um *UserModel) UpdateRefreshToken(ctx context.Context, userId int64, token *string) error {
	query := `
		UPDATE users
		SET refresh_token = $1
		WHERE id = $2
	`

	_, err := um.DB.Exec(ctx, query, token, userId)

	return err
}
