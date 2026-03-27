package note

import (
	"context"

	"github.com/Koval-Dmitrii/telegram_notes/internal/entity"
)

type noteRepository interface {
	Create(ctx context.Context, note *entity.Note) (int64, error)
	Get(ctx context.Context, id int64) (*entity.Note, error)
	List(ctx context.Context, userID int64, limit, offset int64) ([]*entity.Note, error)
	Update(ctx context.Context, note *entity.Note) error
	Delete(ctx context.Context, id int64) error
}

type noteService struct {
	repo noteRepository
}

func NewNoteService(repo noteRepository) *noteService {
	return &noteService{repo: repo}
}

func (u *noteService) Create(ctx context.Context, note *entity.Note) (int64, error) {
	return u.repo.Create(ctx, note)
}

func (u *noteService) Get(ctx context.Context, id int64) (*entity.Note, error) {
	return u.repo.Get(ctx, id)
}

func (u *noteService) List(ctx context.Context, userID int64, limit, offset int64) ([]*entity.Note, error) {
	return u.repo.List(ctx, userID, limit, offset)
}

func (u *noteService) Update(ctx context.Context, note *entity.Note) error {
	return u.repo.Update(ctx, note)
}

func (u *noteService) Delete(ctx context.Context, id int64) error {
	return u.repo.Delete(ctx, id)
}
