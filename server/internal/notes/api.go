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

	RecipientID string     `json:"recipientId,omitempty" doc:"The only device that the message is for. Absent in the room for all devices"`
	DeliveredAt *time.Time `json:"deliveredAt,omitempty" doc:"When a message for one device was there. Absent until then, and always in the room"`
}

type ListNotesInput struct {
	core.PageInput
	With string `query:"with" maxLength:"64" doc:"The other device of a chat with the calling one. Without it the room for all devices is listed, and never a message for one device"`
}

type CreateNoteInput struct {
	IdempotencyKey string `header:"Idempotency-Key" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one note. The same request sent again with it answers with that note instead of storing a second one"`
	Body           struct {
		Body        string `json:"body" minLength:"1" maxLength:"20000"`
		RecipientID string `json:"recipientId,omitempty" maxLength:"64" doc:"Sends it to this device alone, which must take messages or have written to the calling one before. Without it the message is for every device"`
	}
}

type PathInput struct {
	NoteID string `path:"noteId" format:"uuid"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("list-notes", http.MethodGet, "/notes", tag, "List the notes of the room for all devices, or of a chat, newest first", http.StatusOK), s.list)
	huma.Register(api, core.Operation("create-note", http.MethodPost, "/notes", tag, "Send a note to every device, or to one", http.StatusCreated), s.create)
	huma.Register(api, core.Operation("delete-note", http.MethodDelete, "/notes/{noteId}", tag, "Delete a note for every device that sees it: one of the room, or one of a chat of the calling device", http.StatusNoContent), s.delete)
	registerChats(api, s)
}

func (s *Service) list(ctx context.Context, input *ListNotesInput) (*core.Output[core.Page[Note]], error) {
	if input.With != "" {
		caller, found := identity.FromContext(ctx)
		if !found {
			return nil, errNoCaller
		}
		return s.listDirect(ctx, caller, storable(input.With), input.PageInput)
	}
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
		return nil, errNoCaller
	}
	body := storable(input.Body.Body)
	if strings.TrimSpace(body) == "" {
		return nil, huma.Error422UnprocessableEntity("the message is blank",
			&huma.ErrorDetail{Location: "body.body", Message: "expected text that is not blank"})
	}
	if input.Body.RecipientID != "" {
		note, err := s.sendTo(ctx, caller, storable(input.Body.RecipientID), body, input.IdempotencyKey)
		if err != nil {
			return nil, err
		}
		return created(toDirectNote(note)), nil
	}
	note, err := s.send(ctx, caller, body, input.IdempotencyKey)
	if err != nil {
		return nil, err
	}
	return created(toNote(note)), nil
}

func created(note Note) *core.Created[Note] {
	return &core.Created[Note]{Location: httpx.BasePath + "/notes/" + note.ID, Body: note}
}

func (s *Service) delete(ctx context.Context, input *PathInput) (*core.Empty, error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, errNoCaller
	}
	id, err := uuid.Parse(input.NoteID)
	if err != nil {
		return nil, huma.Error404NotFound("the message does not exist")
	}
	deleted, err := s.remove(ctx, caller, id)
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
