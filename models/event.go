package models

import (
	"event-booking/db"
	"time"
)

type Event struct {
	ID          int64
	Title       string    `binding:"required"`
	Description string    `binding:"required"`
	Location    string    `binding:"required"`
	DateTime    time.Time `binding:"required"`
	UserID      int64
}

func (e *Event) Save() error {
	//save event to database

	query := `INSERT INTO events(title, description,location,dateTime,user_id) 
	VALUES(?,?,?,?,?)`

	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}
	defer stmt.Close()
	result, err := stmt.Exec(e.Title, e.Description, e.Location, e.DateTime, e.UserID)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	e.ID = id
	return err
}

func GetAllEvents() ([]Event, error) {
	query := `SELECT * FROM events `
	rows, err := db.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []Event

	for rows.Next() {
		var event Event
		err := rows.Scan(&event.ID, &event.Title, &event.Description, &event.Location, &event.DateTime, &event.UserID)

		if err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	return events, nil
}

func GetEventbyID(id int64) (*Event, error) {

	query := `SELECT * FROM events WHERE id=?`

	row := db.DB.QueryRow(query, id)
	var event Event
	err := row.Scan(&event.ID, &event.Title, &event.Description, &event.Location, &event.DateTime, &event.UserID)

	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (e Event) Update() error {
	query := `
	UPDATE events
	SET title =?, description=?, location=?, dateTime=?
	WHERE id=?`
	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(e.Title, e.Description, e.Location, e.DateTime, e.ID)

	return err

}
func (e Event) Delete() error {
	query := `
	DELETE FROM events
	WHERE id=?
	`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(e.ID)
	return err

}

func (e Event) Register(userId int64) error {
	query := `INSERT INTO registrations(event_id, user_id)
	VALUED(?,?)`

	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return nil
	}
	defer stmt.Close()

	_, err = stmt.Exec(e.ID, userId)
	return err
}
func (e Event) CancelReg(userId int64) error {
	query := `DELETE FROM registrations WHERE event_id=? AND user_id=?`

	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return nil
	}
	defer stmt.Close()

	_, err = stmt.Exec(e.ID, userId)
	return err
}
