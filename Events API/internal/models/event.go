package models

import (
	"events/internal/db"
	"time"
)

type Event struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Location    string    `json:"location"`
	DateTime    time.Time `json:"date_time"`
	UserID      int64     `json:"user_id"`
}

func (e Event) Save() error {
	query := `
	INSERT INTO events (
		user_id, name, description, location, date_time
	) VALUES (?, ?, ?, ?, ?)`

	result, err := db.DB.Exec(query, e.UserID, e.Name, e.Description, e.Location, e.DateTime)
	if err != nil {
		return err
	}

	eventID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	e.ID = eventID

	return nil
}

func GetEvents() ([]Event, error) {
	query := `
	SELECT id, user_id, name, description, location, date_time FROM events ORDER BY id ASC`

	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []Event

	for rows.Next() {
		var event Event

		err := rows.Scan(&event.ID, &event.UserID, &event.Name,
			&event.Description, &event.Location, &event.DateTime)
		if err != nil {
			return nil, err
		}

		events = append(events, event)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return events, nil
}

func GetEvent(id int64) (*Event, error) {
	query := `
	SELECT id, user_id, name, description, location, date_time
	FROM events
	WHERE id = ?
	`

	var event Event

	err := db.DB.QueryRow(query, id).Scan(&event.ID, &event.UserID, &event.Name, &event.Description, &event.Location, &event.DateTime)
	if err != nil {
		return nil, err
	}

	return &event, nil
}

func (e *Event) Update() error {
	query := `
	UPDATE events
	SET
		name = ?,
		description = ?,
		location = ?
	WHERE id = ?	
	`
	_, err := db.DB.Exec(query, e.Name, e.Description, e.Location, e.ID)

	return err
}

func DeleteEvent(id int64) error {
	query := `DELETE FROM events WHERE id = ?`

	_, err := db.DB.Exec(query, id)
	if err != nil {
		return err
	}

	return nil
}
