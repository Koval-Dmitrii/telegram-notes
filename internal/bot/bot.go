package bot

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	desc "github.com/Koval-Dmitrii/telegram_notes/pkg/api/note/v1"
	tele "gopkg.in/telebot.v3"
)

type Bot struct {
	client desc.NoteServiceClient
}

func New(client desc.NoteServiceClient) *Bot {
	return &Bot{client: client}
}

func (b *Bot) Register(bot *tele.Bot) {
	bot.Handle("/start", b.onStart)
	bot.Handle("/help", b.onHelp)
	bot.Handle("/add", b.onAdd)
	bot.Handle("/list", b.onList)
	bot.Handle("/get", b.onGet)
	bot.Handle("/update", b.onUpdate)
	bot.Handle("/delete", b.onDelete)
}

func (b *Bot) onStart(c tele.Context) error {
	return c.Send(helpMessage())
}

func (b *Bot) onHelp(c tele.Context) error {
	return c.Send(helpMessage())
}

func (b *Bot) onAdd(c tele.Context) error {
	payload := c.Message().Payload
	parts := strings.SplitN(payload, "|", 2)
	if len(parts) < 2 {
		return c.Send("Usage: /add <title> | <body>")
	}

	title := strings.TrimSpace(parts[0])
	body := strings.TrimSpace(parts[1])
	userID := c.Sender().ID

	resp, err := b.client.CreateNote(context.Background(), &desc.CreateNoteRequest{
		UserId: userID,
		Title:  title,
		Body:   body,
	})
	if err != nil {
		log.Printf("failed to create note: %v", err)
		return c.Send(fmt.Sprintf("Failed to create note: %v", err))
	}

	return c.Send(fmt.Sprintf("Note created! ID: %d", resp.Id))
}

func (b *Bot) onList(c tele.Context) error {
	userID := c.Sender().ID

	resp, err := b.client.ListNotes(context.Background(), &desc.ListNotesRequest{
		UserId: userID,
		Limit:  10,
		Offset: 0,
	})
	if err != nil {
		log.Printf("failed to list notes: %v", err)
		return c.Send(fmt.Sprintf("Failed to list notes: %v", err))
	}

	if len(resp.Notes) == 0 {
		return c.Send("No notes found.")
	}

	var sb strings.Builder
	for _, note := range resp.Notes {
		sb.WriteString(fmt.Sprintf("ID: %d\nTitle: %s\nBody: %s\n---\n", note.Id, note.Title, note.Body))
	}

	return c.Send(sb.String())
}

func (b *Bot) onGet(c tele.Context) error {
	idStr := strings.TrimSpace(c.Message().Payload)
	if idStr == "" {
		return c.Send("Usage: /get <id>")
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return c.Send("Invalid note id. Usage: /get <id>")
	}

	resp, err := b.client.GetNote(context.Background(), &desc.GetNoteRequest{Id: id})
	if err != nil {
		log.Printf("failed to get note: %v", err)
		return c.Send(fmt.Sprintf("Failed to get note: %v", err))
	}

	n := resp.GetNote()
	if n == nil {
		return c.Send("Note not found")
	}

	return c.Send(fmt.Sprintf("ID: %d\nTitle: %s\nBody: %s", n.Id, n.Title, n.Body))
}

func (b *Bot) onUpdate(c tele.Context) error {
	payload := strings.TrimSpace(c.Message().Payload)
	parts := strings.SplitN(payload, "|", 3)
	if len(parts) < 3 {
		return c.Send("Usage: /update <id> | <title> | <body>")
	}

	idStr := strings.TrimSpace(parts[0])
	title := strings.TrimSpace(parts[1])
	body := strings.TrimSpace(parts[2])

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return c.Send("Invalid note id. Usage: /update <id> | <title> | <body>")
	}

	_, err = b.client.UpdateNote(context.Background(), &desc.UpdateNoteRequest{
		Id:    id,
		Title: title,
		Body:  body,
	})
	if err != nil {
		log.Printf("failed to update note: %v", err)
		return c.Send(fmt.Sprintf("Failed to update note: %v", err))
	}

	return c.Send("Note updated")
}

func (b *Bot) onDelete(c tele.Context) error {
	idStr := strings.TrimSpace(c.Message().Payload)
	if idStr == "" {
		return c.Send("Usage: /delete <id>")
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		return c.Send("Invalid note id. Usage: /delete <id>")
	}

	_, err = b.client.DeleteNote(context.Background(), &desc.DeleteNoteRequest{Id: id})
	if err != nil {
		log.Printf("failed to delete note: %v", err)
		return c.Send(fmt.Sprintf("Failed to delete note: %v", err))
	}

	return c.Send("Note deleted")
}

func helpMessage() string {
	return strings.Join([]string{
		"Hello! I can manage your notes.",
		"",
		"Commands:",
		"/start - Show welcome message",
		"/help - Show this help",
		"/add <title> | <body> - Add note",
		"/list - List notes",
		"/get <id> - Get note by id",
		"/update <id> | <title> | <body> - Update note",
		"/delete <id> - Delete note",
	}, "\n")
}
