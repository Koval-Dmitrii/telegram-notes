package note

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/Koval-Dmitrii/telegram_notes/internal/entity"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) Create(ctx context.Context, note *entity.Note) (int64, error) {
	query := `INSERT INTO notes (user_id, title, body) VALUES (?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query, note.UserID, note.Title, note.Body)
	if err != nil {
		return 0, fmt.Errorf("failed to insert note: %w", err)
	}
	return res.LastInsertId()
}

func (r *Repository) Get(ctx context.Context, id int64) (*entity.Note, error) {
	query := `SELECT id, user_id, title, body FROM notes WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)

	var note entity.Note
	err := row.Scan(&note.ID, &note.UserID, &note.Title, &note.Body)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("note not found")
		}
		return nil, fmt.Errorf("failed to get note: %w", err)
	}
	return &note, nil
}

func (r *Repository) List(ctx context.Context, userID int64, limit, offset int64) ([]*entity.Note, error) {
	query := `SELECT id, user_id, title, body FROM notes WHERE user_id = ? LIMIT ? OFFSET ?`
	rows, err := r.db.QueryContext(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list notes: %w", err)
	}
	defer rows.Close()

	var notes []*entity.Note
	for rows.Next() {
		var note entity.Note
		if err := rows.Scan(&note.ID, &note.UserID, &note.Title, &note.Body); err != nil {
			return nil, fmt.Errorf("failed to scan note: %w", err)
		}
		notes = append(notes, &note)
	}
	return notes, rows.Err()
}

func (r *Repository) Update(ctx context.Context, note *entity.Note) error {
	query := `UPDATE notes SET title = ?, body = ? WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, note.Title, note.Body, note.ID)
	if err != nil {
		return fmt.Errorf("failed to update note: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("note not found")
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM notes WHERE id = ?`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete note: %w", err)
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return fmt.Errorf("note not found")
	}
	return nil
}
