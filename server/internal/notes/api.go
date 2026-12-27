package notes

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/notes/store"
)

const tag = "notes"

type Note struct {
	ID         string    `json:"id" format:"uuid"`
	DeviceID   string    `json:"deviceId"`
	DeviceName string    `json:"deviceName"`
	Body       string    `json:"body"`
	CreatedAt  time.Time `json:"createdAt"`
}

type CreateNoteInput struct {
	IdempotencyKey string `header:"Idempotency-Key" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one note. The same request sent again with it answers with that note instead of storing a second one"`
	Body           struct {
		Body string `json:"body" minLength:"1" maxLength:"20000"`
	}
}

type PathInput struct {
	NoteID string `path:"noteId" format:"uuid"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("list-notes", http.MethodGet, "/notes", tag, "List notes, newest first", http.StatusOK), s.list)
	huma.Register(api, core.Operation("create-note", http.MethodPost, "/notes", tag, "Send a note to every device", http.StatusCreated), s.create)
	huma.Register(api, core.Operation("delete-note", http.MethodDelete, "/notes/{noteId}", tag, "Delete a note", http.StatusNoContent), s.delete)
}

func (s *Service) list(ctx context.Context, input *core.PageInput) (*core.Output[core.Page[Note]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListNotes(ctx, store.ListNotesParams{Before: before, RowLimit: int64(input.Limit) + 1})
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	page := core.NewPage(rows, input.Limit, toNote, func(row store.Note) uuid.UUID { return row.ID })
	return &core.Output[core.Page[Note]]{Body: page}, nil
}

func (s *Service) create(ctx context.Context, input *CreateNoteInput) (*core.Created[Note], error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, huma.Error401Unauthorized("the caller is unknown")
	}
	body := storable(input.Body.Body)
	if strings.TrimSpace(body) == "" {
		return nil, huma.Error422UnprocessableEntity("the message is blank",
			&huma.ErrorDetail{Location: "body.body", Message: "expected text that is not blank"})
	}
	note, err := s.send(ctx, caller, body, input.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	return &core.Created[Note]{Location: httpx.BasePath + "/notes/" + note.ID.String(), Body: toNote(note)}, nil
}

func (s *Service) delete(ctx context.Context, input *PathInput) (*core.Empty, error) {
	id, err := uuid.Parse(input.NoteID)
	if err != nil {
		return nil, huma.Error404NotFound("the message does not exist")
	}
	deleted, err := s.remove(ctx, id)
	if err != nil {
		return nil, err
	}
	if !deleted {
		return nil, huma.Error404NotFound("the message does not exist")
	}
	return nil, nil
}

func toNote(row store.Note) Note {
	return Note{
		ID:         row.ID.String(),
		DeviceID:   row.DeviceID,
		DeviceName: row.DeviceName,
		Body:       row.Body,
		CreatedAt:  row.CreatedAt,
	}
}
