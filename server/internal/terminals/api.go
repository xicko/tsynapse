package terminals

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httperror"
)

const tag = "terminals"

type Terminal struct {
	ID        string    `json:"id" format:"uuid"`
	NodeID    string    `json:"nodeId"`
	Directory string    `json:"directory,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}

type TerminalList struct {
	Items []Terminal `json:"items" nullable:"false"`
}

type OpenTerminalInput struct {
	Body struct {
		NodeID    string `json:"nodeId" minLength:"1" maxLength:"64"`
		Directory string `json:"directory,omitempty" maxLength:"1000"`
		Columns   uint16 `json:"columns,omitempty" minimum:"1" maximum:"1000" default:"80"`
		Rows      uint16 `json:"rows,omitempty" minimum:"1" maximum:"1000" default:"24"`
	}
}

type PathInput struct {
	TerminalID string `path:"terminalId" format:"uuid"`
}

func (s *Service) Register(api huma.API, sockets chi.Router) {
	huma.Register(api, core.Operation("list-terminals", http.MethodGet, "/terminals", tag, "List the caller's open terminals", http.StatusOK), core.NotImplemented[core.Empty, core.Output[TerminalList]])
	huma.Register(api, core.Operation("open-terminal", http.MethodPost, "/terminals", tag, "Open a terminal on a node", http.StatusCreated), core.NotImplemented[OpenTerminalInput, core.Created[Terminal]])
	huma.Register(api, core.Operation("close-terminal", http.MethodDelete, "/terminals/{terminalId}", tag, "Close a terminal", http.StatusNoContent), core.NotImplemented[PathInput, core.Empty])
	sockets.Get("/terminals/{terminalId}/stream", s.stream)
}

func (s *Service) stream(response http.ResponseWriter, _ *http.Request) {
	httperror.Write(response, http.StatusNotImplemented, "terminals are not implemented yet")
}
