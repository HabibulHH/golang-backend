package models

import "events/internal/db"

type User struct {
	ID       int64  `json:"id"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (u *User) Save() error {
	query := `
		INSERT INTO users (email, password)
		VALUES (?, ?)
	`

	result, err := db.DB.Exec(query, u.Email, u.Password)
	if err != nil {
		return err
	}

	userID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	u.ID = userID

	return nil
}

func GetUserByEmail(email string) (*User, error) {
	query := `
	SELECT id, email, password
	FROM users
	WHERE email = ?
	`

	var user User

	err := db.DB.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.Password,
	)
	if err != nil {
		return nil, err
	}

	return &user, nil
}
