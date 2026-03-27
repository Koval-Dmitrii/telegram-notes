package note

import (
	"context"
	"database/sql"
	"testing"

	"github.com/Koval-Dmitrii/telegram_notes/internal/entity"
	_ "modernc.org/sqlite"
)

func TestRepository_CreateAndGet(t *testing.T) {
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open db: %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`CREATE TABLE notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		body TEXT NOT NULL
	);`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	repo := New(db)
	ctx := context.Background()

	note := &entity.Note{
		UserID: 123,
		Title:  "Test Note",
		Body:   "This is a test note",
	}

	id, err := repo.Create(ctx, note)
	if err != nil {
		t.Fatalf("failed to create note: %v", err)
	}

	fetched, err := repo.Get(ctx, id)
	if err != nil {
		t.Fatalf("failed to get note: %v", err)
	}

	if fetched.Title != note.Title {
		t.Errorf("expected title %q, got %q", note.Title, fetched.Title)
	}
}
