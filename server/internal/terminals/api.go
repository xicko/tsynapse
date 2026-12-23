package terminals

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const tag = "terminals"

type Terminal struct {
	ID        string    `json:"id" format:"uuid"`
	NodeID    string    `json:"nodeId"`
	Directory string    `json:"directory,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	Running   string    `json:"running,omitempty" doc:"The program in front of the shell. Absent at a prompt and when the node is too old to say"`
	Away      bool      `json:"away,omitempty" doc:"The node is not connected, and the terminal waits there"`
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
	huma.Register(api, core.Operation("list-terminals", http.MethodGet, "/terminals", tag, "List the caller's open terminals", http.StatusOK), s.listTerminals)
	huma.Register(api, core.Operation("open-terminal", http.MethodPost, "/terminals", tag, "Open a terminal on a node", http.StatusCreated), s.openTerminal)
	huma.Register(api, core.Operation("close-terminal", http.MethodDelete, "/terminals/{terminalId}", tag, "Close a terminal", http.StatusNoContent), s.closeTerminal)
	sockets.Get("/terminals/{terminalId}/stream", s.stream)
}

func (s *Service) listTerminals(ctx context.Context, _ *core.Empty) (*core.Output[TerminalList], error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	items, err := s.list(ctx, owner)
	if err != nil {
		return nil, err
	}
	return &core.Output[TerminalList]{Body: TerminalList{Items: items}}, nil
}

func (s *Service) openTerminal(ctx context.Context, input *OpenTerminalInput) (*core.Created[Terminal], error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	opened, err := s.open(ctx, owner, input.Body.NodeID, nodelink.TerminalOpen{
		Directory: input.Body.Directory,
		Columns:   input.Body.Columns,
		Rows:      input.Body.Rows,
	})
	if err != nil {
		return nil, err
	}
	return &core.Created[Terminal]{Location: httpx.BasePath + "/terminals/" + opened.ID, Body: opened}, nil
}

func (s *Service) closeTerminal(ctx context.Context, input *PathInput) (*core.Empty, error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	return nil, s.close(ctx, owner, input.TerminalID)
}

func ownerOf(ctx context.Context) (string, error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return "", huma.Error401Unauthorized("the caller is unknown")
	}
	if caller.Login == "" {
		return "", huma.Error403Forbidden("a terminal belongs to a person, and this device has no login")
	}
	return caller.Login, nil
}
