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
	"github.com/xicko/tsynapse/server/internal/hubproof"
	"github.com/xicko/tsynapse/server/internal/identity"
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
	Capabilities   []string                `json:"capabilities" nullable:"false" enum:"battery,wake,power,adb,terminal,agent,files,folders,notifications,backup,explorer,camera" doc:"What the hub uses this node for"`
	Withheld       []WithheldCapability    `json:"withheldCapabilities" nullable:"false" doc:"What the node offers and the hub does not use"`
	Unavailable    []UnavailableCapability `json:"unavailableCapabilities,omitempty" nullable:"false" doc:"What the owner of the node allowed and the node cannot do now. A node of an older version does not say it"`
	OffersCopies   bool                    `json:"offersCopies,omitempty" doc:"This computer can keep copies of the backups, and nobody allowed it yet"`
	Trust          *NodeTrust              `json:"trust,omitempty" doc:"Who allowed what on this node, and whether the caller may change it"`
	Problem        string                  `json:"problem,omitempty" doc:"What keeps this node from working well, for a person to read" translate:"yes"`
	Update         *NodeUpdate             `json:"update,omitempty" doc:"How this node follows the version of the hub. Absent when the hub has no programs to give out"`
	Disks          []NodeDisk              `json:"disks,omitempty" nullable:"false" doc:"How much room there is, as the computer said last. A node of an older version does not say it"`
	DisksAt        *time.Time              `json:"disksAt,omitempty" doc:"When it said so"`
	LeftTailnet    bool                    `json:"leftTailnet,omitempty" doc:"The device of this node is no longer on the tailnet. It comes back under the same id or not at all"`
	Connected      bool                    `json:"connected"`
	ConnectedAt    time.Time               `json:"connectedAt"`
	DisconnectedAt *time.Time              `json:"disconnectedAt,omitempty"`
}

type NodeDisk struct {
	Name          string `json:"name,omitempty" doc:"The letter of a drive, such as C:. Absent for the disk with the home folder on Linux and macOS"`
	HoldsLinux    bool   `json:"holdsLinux,omitempty" doc:"A drive of Windows with the disk file of this Linux, which runs in WSL. When it is full, every program in Linux stops"`
	FreeBytes     int64  `json:"freeBytes"`
	TotalBytes    int64  `json:"totalBytes"`
	FullInSeconds int64  `json:"fullInSeconds,omitempty" doc:"When it is full at the pace of the last hours. Absent when it does not fill up"`
	HasGrown      bool   `json:"hasGrown,omitempty" doc:"True when little is left and this computer knows which folder grew. Its owner can ask for it"`
}

type WithheldCapability struct {
	Capability string `json:"capability" enum:"adb,terminal,agent,folders,explorer,camera"`
	Reason     string `json:"reason" doc:"Why, and which setting changes it" translate:"yes"`
}

type NodeTrust struct {
	MayAllow bool         `json:"mayAllow" doc:"Whether the caller may allow what is withheld"`
	Refusal  string       `json:"refusal,omitempty" doc:"Why the caller may not" translate:"yes"`
	Given    []GivenTrust `json:"given" nullable:"false"`
}

type GivenTrust struct {
	Capability string     `json:"capability" enum:"adb,terminal,agent,backup,folders,explorer,camera"`
	Source     string     `json:"source" enum:"setting,app" doc:"What the setting of the hub allows can only be changed there"`
	By         string     `json:"by,omitempty" doc:"The name of the device that allowed it in the app"`
	At         *time.Time `json:"at,omitempty"`
}

type NodeList struct {
	Items []Node `json:"items" nullable:"false"`
}

func (s *Service) Register(api huma.API, sockets chi.Router) {
	huma.Register(api, core.Operation("list-nodes", http.MethodGet, "/nodes", tag, "List the computers running tsyn node", http.StatusOK), s.list)
	huma.Register(api, core.Operation("allow-node", http.MethodPut, "/nodes/{nodeId}/trust/{capability}", tag, "Let the hub use a capability that a computer offers", http.StatusNoContent), s.allow)
	huma.Register(api, core.Operation("withdraw-node", http.MethodDelete, "/nodes/{nodeId}/trust/{capability}", tag, "Take back what was allowed in the app", http.StatusNoContent), s.withdraw)
	huma.Register(api, core.Operation("remove-node", http.MethodDelete, "/nodes/{nodeId}", tag, "Take a computer that is not connected off the list, until it links again", http.StatusNoContent), s.remove)
	huma.Register(api, core.Operation("follow-node", http.MethodPut, "/nodes/{nodeId}/updates", tag, "Choose whether a computer follows the hub to its version by itself", http.StatusNoContent), s.follow)
	huma.Register(api, core.Operation("get-node-disk-history", http.MethodGet, "/nodes/{nodeId}/disk-history", tag, "Read how much room a computer had on its disks, for up to 7 days. Only for its owner", http.StatusOK), s.diskHistory)
	huma.Register(api, core.Operation("prove-hub", http.MethodGet, hubproof.Path, tag, "Prove to a computer that this is still its hub, also on a new server", http.StatusOK), s.prove)
	huma.Register(api, core.Operation("list-approvers", http.MethodGet, "/approvers", tag, "Tell whether the calling device may approve what agents ask for, and which devices may", http.StatusOK), s.listApprovers)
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
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the names of nodes: %w", err)
	}
	names := make(map[string]string, len(devices))
	for _, device := range devices {
		names[device.ID] = device.DisplayName()
	}
	grants, err := s.queries.ListGrants(ctx)
	if err != nil {
		return nil, fmt.Errorf("list what nodes may do: %w", err)
	}
	granted := map[string][]store.NodeGrant{}
	for _, grant := range grants {
		grant.GrantedByName = cmp.Or(names[grant.GrantedByDevice], grant.GrantedByName)
		granted[grant.NodeID] = append(granted[grant.NodeID], grant)
	}
	caller, _ := identity.FromContext(ctx)
	refusal, err := s.WhyNotGiver(ctx, caller)
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.ListNodes(ctx)
	if err != nil {
		return nil, fmt.Errorf("list nodes: %w", err)
	}
	linked := s.registry.NodeIDs()
	release := s.release()
	items := make([]Node, 0, len(rows))
	for _, row := range rows {
		name := strings.ToLower(row.Name)
		listed := candidate{id: row.ID, name: name, nameHolder: holders[name], granted: capabilitiesOf(granted[row.ID])}
		node, err := toNode(row, s.trust.judge(listed, converted[nodelink.Capability](row.Capabilities)))
		if err != nil {
			return nil, err
		}
		node.DisplayName = cmp.Or(names[row.ID], node.DisplayName)
		node.Trust = s.trust.describe(listed, granted[row.ID])
		node.Trust.Refusal = refusal
		if refusal == "" && row.ID == caller.DeviceID {
			node.Trust.Refusal = selfRefusal
		}
		node.Trust.MayAllow = node.Trust.Refusal == ""
		node.Connected = slices.Contains(linked, row.ID)
		_, isKnown := names[row.ID]
		node.LeftTailnet = !node.Connected && !isKnown && len(names) > 0
		node.Update = updateOf(row, release, node.Connected, time.Now())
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
	disks, err := disksOf(row)
	if err != nil {
		return Node{}, err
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
		OffersCopies:   reached.offersCopies,
		Unavailable:    lacks,
		Disks:          disks,
		DisksAt:        row.DisksAt,
		ConnectedAt:    row.ConnectedAt,
		DisconnectedAt: row.DisconnectedAt,
	}, nil
}
