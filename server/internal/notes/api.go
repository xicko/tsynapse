package notes

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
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
	Body struct {
		Body string `json:"body" minLength:"1" maxLength:"20000"`
	}
}

type PathInput struct {
	NoteID string `path:"noteId" format:"uuid"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("list-notes", http.MethodGet, "/notes", tag, "List notes, newest first", http.StatusOK), core.NotImplemented[core.PageInput, core.Output[core.Page[Note]]])
	huma.Register(api, core.Operation("create-note", http.MethodPost, "/notes", tag, "Send a note to every device", http.StatusCreated), core.NotImplemented[CreateNoteInput, core.Created[Note]])
	huma.Register(api, core.Operation("delete-note", http.MethodDelete, "/notes/{noteId}", tag, "Delete a note", http.StatusNoContent), core.NotImplemented[PathInput, core.Empty])
}
