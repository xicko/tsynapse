package nodes

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

const (
	updatesAction = "node.updates"

	longestChange = 10 * time.Minute

	tooOldToUpdate = "tsynapse there is too old to update itself. Run the command of “Add a computer” there once, or install the new desktop app if tsynapse came with it"
)

const (
	updateCurrent = "current"
	updateWaiting = "waiting"
	updateRunning = "updating"
	updateFailed  = "failed"
	updateManual  = "manual"
	updateOff     = "off"
)

var updateStates = []nodelink.UpdateState{
	nodelink.UpdateNone, nodelink.UpdateWaiting, nodelink.UpdateRunning, nodelink.UpdateFailed, nodelink.UpdateImpossible, nodelink.UpdateOff,
}

type NodeUpdate struct {
	State     string `json:"state" enum:"current,waiting,updating,failed,manual,off" doc:"waiting until nothing runs there or until it is connected, manual when a person has to install the version there"`
	Reason    string `json:"reason,omitempty" doc:"What it does, what it waits for or why it failed, for a person to read" translate:"yes"`
	Automatic *bool  `json:"automatic,omitempty" doc:"Whether it follows the hub by itself. Absent when that cannot be chosen here"`
}

type FollowInput struct {
	NodeID string `path:"nodeId" maxLength:"64"`
	Body   struct {
		Automatic bool `json:"automatic" doc:"Whether the computer follows the hub to its version when nothing runs there"`
	}
}

func (s *Service) release() string {
	if s.dependencies.Releases == nil {
		return ""
	}
	return s.dependencies.Releases.Release()
}

func (s *Service) releaseFor(isHeld bool) *nodelink.HubRelease {
	version := s.release()
	if version == "" {
		return nil
	}
	return &nodelink.HubRelease{Version: version, Hold: isHeld}
}

func reported(update *nodelink.Update) nodelink.Update {
	if update == nil || !slices.Contains(updateStates, update.State) {
		return nodelink.Update{}
	}
	return nodelink.Update{State: update.State, Reason: readable(update.Reason)}
}

func updateOf(row store.Node, release string, isLinked bool, now time.Time) *NodeUpdate {
	if release == "" {
		return nil
	}
	isCurrent, isAutomatic := row.Version == release, !row.UpdatesHeld
	switch state := nodelink.UpdateState(row.UpdateState); {
	case state == nodelink.UpdateOff:
		return &NodeUpdate{State: updateOff}
	case state == "" && isCurrent, state == nodelink.UpdateImpossible && isCurrent:
		return &NodeUpdate{State: updateCurrent}
	case state == "":
		return &NodeUpdate{State: updateManual, Reason: tooOldToUpdate}
	case state == nodelink.UpdateImpossible:
		return &NodeUpdate{State: updateManual, Reason: row.UpdateReason}
	case state == nodelink.UpdateRunning && (isLinked || row.DisconnectedAt != nil && now.Sub(*row.DisconnectedAt) < longestChange):
		return &NodeUpdate{State: updateRunning, Reason: row.UpdateReason, Automatic: &isAutomatic}
	case isCurrent:
		return &NodeUpdate{State: updateCurrent, Automatic: &isAutomatic}
	case row.UpdatesHeld:
		return &NodeUpdate{State: updateOff, Automatic: &isAutomatic}
	case state == nodelink.UpdateFailed:
		return &NodeUpdate{State: updateFailed, Reason: row.UpdateReason, Automatic: &isAutomatic}
	case state == nodelink.UpdateWaiting:
		return &NodeUpdate{State: updateWaiting, Reason: row.UpdateReason, Automatic: &isAutomatic}
	default:
		return &NodeUpdate{State: updateWaiting, Automatic: &isAutomatic}
	}
}

func (s *session) update(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var told nodelink.Update
	if len(body) > helloLimit || json.Unmarshal(body, &told) != nil || !slices.Contains(updateStates, told.State) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the update is not valid")
	}
	told = reported(&told)
	release, err := s.service.turns.take(ctx, s.caller.DeviceID)
	if err != nil {
		return nil, err
	}
	defer release()
	link := s.link.Load()
	if link == nil || !s.service.registry.Holds(link) {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "an update needs a hello before it")
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	err = s.service.queries.StoreUpdate(ctx, store.StoreUpdateParams{ID: s.caller.DeviceID, UpdateState: string(told.State), UpdateReason: told.Reason})
	if err != nil {
		return nil, fmt.Errorf("store how the update of a node goes: %w", err)
	}
	s.service.dependencies.Logger.Info("the update of a node goes on", "node", s.caller.DeviceID, "state", told.State, "reason", told.Reason)
	s.service.dependencies.Events.Publish(events.NodeUpdated, events.NodeData{NodeID: s.caller.DeviceID})
	return struct{}{}, nil
}

func (s *Service) follow(ctx context.Context, input *FollowInput) (*core.Empty, error) {
	outcome := core.Refused
	defer func() {
		if err := s.dependencies.Audit.Record(ctx, updatesAction, input.NodeID, outcome); err != nil {
			s.dependencies.Logger.Error("record who changed the updates of a node", "node", input.NodeID, "error", err)
		}
	}()
	caller, _ := identity.FromContext(ctx)
	if len(caller.Tags) > 0 || caller.Login == "" {
		return nil, huma.Error403Forbidden("only a person can choose how a computer is updated, and this device has no owner")
	}
	turn, err := s.turns.take(ctx, input.NodeID)
	if err != nil {
		return nil, err
	}
	defer turn()
	if _, _, err := s.find(ctx, input.NodeID); err != nil {
		return nil, err
	}
	if err := s.queries.HoldUpdates(ctx, store.HoldUpdatesParams{ID: input.NodeID, UpdatesHeld: !input.Body.Automatic}); err != nil {
		outcome = core.Failed
		return nil, fmt.Errorf("store whether a node follows the hub: %w", err)
	}
	outcome = core.Succeeded
	s.tellRelease(ctx, input.NodeID, !input.Body.Automatic)
	s.dependencies.Events.Publish(events.NodeUpdated, events.NodeData{NodeID: input.NodeID})
	return nil, nil
}

func (s *Service) tellRelease(ctx context.Context, nodeID string, isHeld bool) {
	link, isLinked := s.registry.Link(nodeID)
	told := s.releaseFor(isHeld)
	if !isLinked || told == nil {
		return
	}
	told.Retry = !isHeld
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), tellTimeout)
	defer cancel()
	err := link.Tell(ctx, nodelink.MethodRelease, told)
	if err == nil || nodelink.HasCode(err, nodelink.CodeUnknownMethod) || nodelink.HasCode(err, nodelink.CodeUnavailable) {
		return
	}
	s.dependencies.Logger.Info("a node has to link again to learn whether it follows the hub", "node", nodeID, "reason", err)
	link.Close()
}
