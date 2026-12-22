package nodes

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

const tag = "nodes"

type Node struct {
	ID             string     `json:"id" doc:"The same as the device id"`
	Name           string     `json:"name"`
	Version        string     `json:"version"`
	OS             string     `json:"os"`
	Arch           string     `json:"arch"`
	Capabilities   []string   `json:"capabilities" nullable:"false" enum:"battery,wake,adb,terminal,agent"`
	Connected      bool       `json:"connected"`
	ConnectedAt    time.Time  `json:"connectedAt"`
	DisconnectedAt *time.Time `json:"disconnectedAt,omitempty"`
}

type NodeList struct {
	Items []Node `json:"items" nullable:"false"`
}

func (s *Service) Register(api huma.API, sockets chi.Router) {
	huma.Register(api, core.Operation("list-nodes", http.MethodGet, "/nodes", tag, "List the computers running tsyn node", http.StatusOK), s.list)
	sockets.Get("/nodes/link", s.accept)
}

func (s *Service) list(ctx context.Context, _ *core.Empty) (*core.Output[NodeList], error) {
	rows, err := s.queries.ListNodes(ctx)
	if err != nil {
		return nil, err
	}
	body := NodeList{Items: make([]Node, 0, len(rows))}
	for _, row := range rows {
		body.Items = append(body.Items, toNode(row))
	}
	return &core.Output[NodeList]{Body: body}, nil
}

func toNode(row store.Node) Node {
	return Node{
		ID:             row.ID,
		Name:           row.Name,
		Version:        row.Version,
		OS:             row.Os,
		Arch:           row.Arch,
		Capabilities:   row.Capabilities,
		Connected:      row.Connected,
		ConnectedAt:    row.ConnectedAt,
		DisconnectedAt: row.DisconnectedAt,
	}
}
