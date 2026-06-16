package db

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func CloseDB() {
	if DB != nil {
		DB.Close()
	}
}

func InitDB() {
	db, err := sql.Open("sqlite", "api.db")
	if err != nil {
		panic("Database error: " + err.Error())
	}

	DB = db

	err = createTables()
	if err != nil {
		panic("Database error: " + err.Error())
	}

	fmt.Println("Database and tables initialized successfully.")
}

func createTables() error {
	createUsersTable := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL
	)`
	_, err := DB.Exec(createUsersTable)
	if err != nil {
		return err
	}

	createEventsTable := `
	CREATE TABLE IF NOT EXISTS events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		name TEXT NOT NULL,
		description TEXT NOT NULL,
		location TEXT NOT NULL,
		date_time DATETIME NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users (id)
	)`
	_, err = DB.Exec(createEventsTable)

	return err
}
