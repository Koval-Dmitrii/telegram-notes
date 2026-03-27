package note

import (
	"context"

	"github.com/Koval-Dmitrii/telegram_notes/internal/entity"
	desc "github.com/Koval-Dmitrii/telegram_notes/pkg/api/note/v1"
)

type NoteService interface {
	Create(ctx context.Context, note *entity.Note) (int64, error)
	Get(ctx context.Context, id int64) (*entity.Note, error)
	List(ctx context.Context, userID int64, limit, offset int64) ([]*entity.Note, error)
	Update(ctx context.Context, note *entity.Note) error
	Delete(ctx context.Context, id int64) error
}

type noteServer struct {
	desc.UnimplementedNoteServiceServer
	noteService NoteService
}

func NewNoteServer(noteService NoteService) *noteServer {
	return &noteServer{noteService: noteService}
}

func (c *noteServer) CreateNote(ctx context.Context, req *desc.CreateNoteRequest) (*desc.CreateNoteResponse, error) {
	note := &entity.Note{
		UserID: req.GetUserId(),
		Title:  req.GetTitle(),
		Body:   req.GetBody(),
	}

	id, err := c.noteService.Create(ctx, note)
	if err != nil {
		return nil, err
	}

	return &desc.CreateNoteResponse{Id: id}, nil
}

func (c *noteServer) GetNote(ctx context.Context, req *desc.GetNoteRequest) (*desc.GetNoteResponse, error) {
	note, err := c.noteService.Get(ctx, req.GetId())
	if err != nil {
		return nil, err
	}

	return &desc.GetNoteResponse{
		Note: &desc.Note{
			Id:     note.ID,
			UserId: note.UserID,
			Title:  note.Title,
			Body:   note.Body,
		},
	}, nil
}

func (c *noteServer) ListNotes(ctx context.Context, req *desc.ListNotesRequest) (*desc.ListNotesResponse, error) {
	notes, err := c.noteService.List(ctx, req.GetUserId(), req.GetLimit(), req.GetOffset())
	if err != nil {
		return nil, err
	}

	var descNotes []*desc.Note
	for _, n := range notes {
		descNotes = append(descNotes, &desc.Note{
			Id:     n.ID,
			UserId: n.UserID,
			Title:  n.Title,
			Body:   n.Body,
		})
	}

	return &desc.ListNotesResponse{Notes: descNotes}, nil
}

func (c *noteServer) UpdateNote(ctx context.Context, req *desc.UpdateNoteRequest) (*desc.UpdateNoteResponse, error) {
	note := &entity.Note{
		ID:    req.GetId(),
		Title: req.GetTitle(),
		Body:  req.GetBody(),
	}

	err := c.noteService.Update(ctx, note)
	if err != nil {
		return nil, err
	}

	return &desc.UpdateNoteResponse{}, nil
}

func (c *noteServer) DeleteNote(ctx context.Context, req *desc.DeleteNoteRequest) (*desc.DeleteNoteResponse, error) {
	err := c.noteService.Delete(ctx, req.GetId())
	if err != nil {
		return nil, err
	}

	return &desc.DeleteNoteResponse{}, nil
}
