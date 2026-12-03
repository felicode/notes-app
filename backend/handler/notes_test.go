package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"notes-app/model"
	"notes-app/store"

	_ "modernc.org/sqlite"
)

// newTestServer wires the handlers to an in-memory database, like main.go does.
func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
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

	h := &NoteHandler{Store: &store.NoteStore{DB: db}}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notes", h.Create)
	mux.HandleFunc("GET /notes", h.List)
	mux.HandleFunc("GET /notes/{id}", h.Get)
	mux.HandleFunc("PUT /notes/{id}", h.Update)
	mux.HandleFunc("DELETE /notes/{id}", h.Delete)
	return mux
}

func do(t *testing.T, srv http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func TestCreateNote(t *testing.T) {
	srv := newTestServer(t)

	rec := do(t, srv, "POST", "/notes", `{"title":"  Hello  ","body":"world"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", rec.Code, rec.Body)
	}

	var n model.Note
	if err := json.NewDecoder(rec.Body).Decode(&n); err != nil {
		t.Fatal(err)
	}
	if n.ID == 0 || n.Title != "Hello" || n.Body != "world" {
		t.Errorf("created note = %+v (title should be trimmed)", n)
	}
}

func TestCreateNoteValidation(t *testing.T) {
	srv := newTestServer(t)

	tests := []struct {
		name string
		body string
	}{
		{"invalid JSON", `{not json`},
		{"missing title", `{"body":"x"}`},
		{"blank title", `{"title":"   "}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, srv, "POST", "/notes", tc.body)
			if rec.Code != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", rec.Code)
			}
		})
	}
}

func TestGetNote(t *testing.T) {
	srv := newTestServer(t)
	do(t, srv, "POST", "/notes", `{"title":"a"}`)

	if rec := do(t, srv, "GET", "/notes/1", ""); rec.Code != http.StatusOK {
		t.Errorf("existing note: status = %d, want 200", rec.Code)
	}
	if rec := do(t, srv, "GET", "/notes/999", ""); rec.Code != http.StatusNotFound {
		t.Errorf("missing note: status = %d, want 404", rec.Code)
	}
	if rec := do(t, srv, "GET", "/notes/abc", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("bad id: status = %d, want 400", rec.Code)
	}
}

func TestListNotes(t *testing.T) {
	srv := newTestServer(t)
	do(t, srv, "POST", "/notes", `{"title":"a"}`)
	do(t, srv, "POST", "/notes", `{"title":"b"}`)

	rec := do(t, srv, "GET", "/notes", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var notes []model.Note
	if err := json.NewDecoder(rec.Body).Decode(&notes); err != nil {
		t.Fatal(err)
	}
	if len(notes) != 2 {
		t.Errorf("got %d notes, want 2", len(notes))
	}
}

func TestUpdateAndDeleteNote(t *testing.T) {
	srv := newTestServer(t)
	do(t, srv, "POST", "/notes", `{"title":"a"}`)

	if rec := do(t, srv, "PUT", "/notes/1", `{"title":"b","body":"c"}`); rec.Code != http.StatusNoContent {
		t.Errorf("update: status = %d, want 204", rec.Code)
	}
	if rec := do(t, srv, "PUT", "/notes/999", `{"title":"b"}`); rec.Code != http.StatusNotFound {
		t.Errorf("update missing: status = %d, want 404", rec.Code)
	}
	if rec := do(t, srv, "DELETE", "/notes/1", ""); rec.Code != http.StatusNoContent {
		t.Errorf("delete: status = %d, want 204", rec.Code)
	}
	if rec := do(t, srv, "DELETE", "/notes/1", ""); rec.Code != http.StatusNotFound {
		t.Errorf("delete again: status = %d, want 404", rec.Code)
	}
}
