package terminals

import (
	"context"
	"fmt"
	"net/http"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	liveAction      = "adb.live."
	joinLiveAction  = "adb.live.join"
	closeLiveAction = "adb.live.close"
	olderNode       = "adb:older-node"
)

type way struct {
	capability nodelink.Capability
	open       string
	join       string
	close      string
}

var (
	toComputers = way{
		capability: nodelink.CapabilityTerminal,
		open:       nodelink.MethodTerminalOpen,
		join:       nodelink.MethodTerminalJoin,
		close:      nodelink.MethodTerminalClose,
	}
	toPhones = way{
		capability: nodelink.CapabilityADB,
		open:       nodelink.MethodADBOpen,
		join:       nodelink.MethodADBJoin,
		close:      nodelink.MethodADBClose,
	}
)

type place struct {
	nodeID   string
	deviceID string
}

func (t Terminal) place() place {
	return place{nodeID: t.NodeID, deviceID: t.DeviceID}
}

func (p place) way() way {
	if p.deviceID != "" {
		return toPhones
	}
	return toComputers
}

func (p place) audited() (closing, target string) {
	if p.deviceID != "" {
		return closeLiveAction, p.deviceID
	}
	return closeAction, p.nodeID
}

func (p place) joining() string {
	if p.deviceID != "" {
		return joinLiveAction
	}
	return joinAction
}

func (p place) use() core.SecurityKind {
	if p.deviceID != "" {
		return core.PhoneControlled
	}
	return core.TerminalOpened
}

type wish struct {
	place
	action  string
	key     string
	request nodelink.TerminalOpen
	tmux    *TmuxChoice
	typed   string
}

func (s *Service) wishFor(ctx context.Context, input *OpenTerminalInput) (wish, error) {
	wanted := wish{
		place:  place{nodeID: input.Body.NodeID},
		action: openAction,
		key:    input.IdempotencyKey,
		request: nodelink.TerminalOpen{
			Directory:   input.Body.Directory,
			Columns:     input.Body.Columns,
			Rows:        input.Body.Rows,
			WithoutTmux: input.Body.WithoutTmux,
			Foreground:  input.Body.Foreground,
			Background:  input.Body.Background,
		},
		tmux:  input.Body.Tmux,
		typed: input.Body.Typed,
	}
	if input.Body.DeviceID == "" {
		return wanted, nil
	}
	phone, err := s.dependencies.Phones.ReadyForLive(ctx, input.Body.DeviceID, input.Body.Arguments)
	if err != nil {
		return wish{}, err
	}
	wanted.place = place{nodeID: phone.NodeID, deviceID: input.Body.DeviceID}
	wanted.action = liveAction + phone.Command
	wanted.request.Serial, wanted.request.Command = phone.Serial, input.Body.Arguments
	return wanted, nil
}

func (s *Service) explain(ctx context.Context, at place, err error) error {
	if problem := explainResize(err); problem != nil {
		return problem
	}
	if at.deviceID == "" || !nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return core.NodeError(err)
	}
	name := at.nodeID
	if node, findErr := s.dependencies.Devices.Find(ctx, at.nodeID); findErr == nil {
		name = node.DisplayName()
	}
	return core.Problem(http.StatusServiceUnavailable, olderNode, fmt.Sprintf("An older version of tsyn runs on %s, which cannot show a phone live. Update it.", name))
}
