package store

import (
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"
)

// newTestStore returns a NoteStore backed by a fresh in-memory SQLite database.
func newTestStore(t *testing.T) *NoteStore {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	// Each connection to ":memory:" gets its own database, so keep just one.
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })

	_, err = db.Exec(`CREATE TABLE notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		body TEXT NOT NULL
	)`)
	if err != nil {
		t.Fatal(err)
	}
	return &NoteStore{DB: db}
}

func TestCreateAndGet(t *testing.T) {
	s := newTestStore(t)

	created, err := s.Create("Shopping", "milk, eggs")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("Create returned a note with ID 0")
	}

	got, err := s.Get(created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != created {
		t.Errorf("Get = %+v, want %+v", got, created)
	}
}

func TestListReturnsNotesInOrder(t *testing.T) {
	s := newTestStore(t)

	notes, err := s.List()
	if err != nil {
		t.Fatalf("List on empty store: %v", err)
	}
	if len(notes) != 0 {
		t.Fatalf("List on empty store returned %d notes, want 0", len(notes))
	}

	a, _ := s.Create("first", "")
	b, _ := s.Create("second", "")

	notes, err = s.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(notes) != 2 || notes[0].ID != a.ID || notes[1].ID != b.ID {
		t.Errorf("List = %+v, want [%+v %+v]", notes, a, b)
	}
}

func TestUpdate(t *testing.T) {
	s := newTestStore(t)
	n, _ := s.Create("old", "old body")

	if err := s.Update(n.ID, "new", "new body"); err != nil {
		t.Fatalf("Update: %v", err)
	}

	got, _ := s.Get(n.ID)
	if got.Title != "new" || got.Body != "new body" {
		t.Errorf("after Update got %+v", got)
	}
}

func TestDelete(t *testing.T) {
	s := newTestStore(t)
	n, _ := s.Create("to delete", "")

	if err := s.Delete(n.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := s.Get(n.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get after Delete: err = %v, want ErrNotFound", err)
	}
}

func TestMissingNoteReturnsErrNotFound(t *testing.T) {
	s := newTestStore(t)
	const missing = 999

	if _, err := s.Get(missing); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get: err = %v, want ErrNotFound", err)
	}
	if err := s.Update(missing, "t", "b"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Update: err = %v, want ErrNotFound", err)
	}
	if err := s.Delete(missing); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete: err = %v, want ErrNotFound", err)
	}
}
