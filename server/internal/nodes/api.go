package nodes

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

const tag = "nodes"

type Node struct {
	ID             string                  `json:"id" doc:"The same as the device id"`
	Name           string                  `json:"name"`
	DisplayName    string                  `json:"displayName" doc:"The name in the config of the device, or the first label of the MagicDNS name"`
	Version        string                  `json:"version"`
	OS             string                  `json:"os"`
	Arch           string                  `json:"arch"`
	Capabilities   []string                `json:"capabilities" nullable:"false" enum:"battery,wake,adb,terminal,agent,files,notifications" doc:"What the hub uses this node for"`
	Withheld       []WithheldCapability    `json:"withheldCapabilities" nullable:"false" doc:"What the node offers and the hub does not use"`
	Unavailable    []UnavailableCapability `json:"unavailableCapabilities,omitempty" nullable:"false" doc:"What the owner of the node allowed and the node cannot do now. A node of an older version does not say it"`
	Problem        string                  `json:"problem,omitempty" doc:"What keeps this node from working well, for a person to read"`
	Connected      bool                    `json:"connected"`
	ConnectedAt    time.Time               `json:"connectedAt"`
	DisconnectedAt *time.Time              `json:"disconnectedAt,omitempty"`
}

type WithheldCapability struct {
	Capability string `json:"capability" enum:"adb,terminal,agent"`
	Reason     string `json:"reason" doc:"Why, and which setting changes it"`
}

type NodeList struct {
	Items []Node `json:"items" nullable:"false"`
}

func (s *Service) Register(api huma.API, sockets chi.Router) {
	huma.Register(api, core.Operation("list-nodes", http.MethodGet, "/nodes", tag, "List the computers running tsyn node", http.StatusOK), s.list)
	sockets.Get("/nodes/link", s.accept)
}

func (s *Service) list(ctx context.Context, _ *core.Empty) (*core.Output[NodeList], error) {
	claimed, err := s.queries.ListClaimedNames(ctx)
	if err != nil {
		return nil, fmt.Errorf("list claimed names: %w", err)
	}
	holders := map[string]string{}
	for _, claim := range claimed {
		holders[claim.Name] = claim.NodeID
	}
	rows, err := s.queries.ListNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("list nodes: %w", err)
	}
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the names of nodes: %w", err)
	}
	names := make(map[string]string, len(devices))
	for _, device := range devices {
		names[device.ID] = device.DisplayName()
	}
	linked := s.registry.NodeIDs()
	items := make([]Node, 0, len(rows))
	for _, row := range rows {
		name := strings.ToLower(row.Name)
		listed := candidate{id: row.ID, name: name, nameHolder: holders[name]}
		node, err := toNode(row, s.trust.judge(listed, converted[nodelink.Capability](row.Capabilities)))
		if err != nil {
			return nil, err
		}
		node.DisplayName = cmp.Or(names[row.ID], node.DisplayName)
		node.Connected = slices.Contains(linked, row.ID)
		if s.rivals.fight(row.ID, time.Now()) {
			node.Problem = rivalsProblem
		}
		items = append(items, node)
	}
	slices.SortStableFunc(items, connectedFirst)
	return &core.Output[NodeList]{Body: NodeList{Items: items}}, nil
}

func connectedFirst(left, right Node) int {
	switch {
	case left.Connected == right.Connected:
		return 0
	case left.Connected:
		return -1
	default:
		return 1
	}
}

func toNode(row store.Node, reached verdict) (Node, error) {
	lacks, err := storedLacks(row.Unavailable)
	if err != nil {
		return Node{}, fmt.Errorf("read what a node cannot do: %w", err)
	}
	return Node{
		ID:             row.ID,
		Name:           row.Name,
		DisplayName:    core.ShortName(row.Name),
		Version:        row.Version,
		OS:             row.Os,
		Arch:           row.Arch,
		Capabilities:   converted[string](reached.used),
		Withheld:       reached.withheld,
		Unavailable:    lacks,
		ConnectedAt:    row.ConnectedAt,
		DisconnectedAt: row.DisconnectedAt,
	}, nil
}
