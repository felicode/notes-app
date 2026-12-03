// Package store implements data access for notes.
package store

import (
	"database/sql"
	"errors"

	"notes-app/model"
)

// ErrNotFound is returned when a note with the given ID does not exist.
var ErrNotFound = errors.New("note not found")

type NoteStore struct {
	DB *sql.DB
}

func (s *NoteStore) Create(title, body string) (model.Note, error) {
	res, err := s.DB.Exec("INSERT INTO notes (title, body) VALUES (?, ?)", title, body)
	if err != nil {
		return model.Note{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.Note{}, err
	}
	return model.Note{ID: id, Title: title, Body: body}, nil
}

func (s *NoteStore) List() ([]model.Note, error) {
	rows, err := s.DB.Query("SELECT id, title, body FROM notes ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	notes := []model.Note{}
	for rows.Next() {
		var n model.Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Body); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return notes, nil
}

func (s *NoteStore) Get(id int64) (model.Note, error) {
	var n model.Note
	err := s.DB.QueryRow("SELECT id, title, body FROM notes WHERE id=?", id).
		Scan(&n.ID, &n.Title, &n.Body)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Note{}, ErrNotFound
	}
	return n, err
}

func (s *NoteStore) Update(id int64, title, body string) error {
	res, err := s.DB.Exec("UPDATE notes SET title=?, body=? WHERE id=?", title, body, id)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func (s *NoteStore) Delete(id int64) error {
	res, err := s.DB.Exec("DELETE FROM notes WHERE id=?", id)
	if err != nil {
		return err
	}
	return checkAffected(res)
}

func checkAffected(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
