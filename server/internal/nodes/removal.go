package nodes

import (
	"context"
	"fmt"
	"slices"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodes/store"
)

const removeAction = "node.remove"

type NodeInput struct {
	NodeID string `path:"nodeId" maxLength:"64"`
}

func (s *Service) remove(ctx context.Context, input *NodeInput) (*core.Empty, error) {
	outcome := core.Refused
	defer func() {
		if err := s.dependencies.Audit.Record(ctx, removeAction, input.NodeID, outcome); err != nil {
			s.dependencies.Logger.Error("record who removed a node", "node", input.NodeID, "error", err)
		}
	}()
	caller, _ := identity.FromContext(ctx)
	if len(caller.Tags) > 0 || caller.Login == "" {
		return nil, huma.Error403Forbidden("only a person can remove a computer, and this device has no login")
	}
	release, err := s.turns.take(ctx, input.NodeID)
	if err != nil {
		return nil, err
	}
	defer release()
	if _, _, err := s.find(ctx, input.NodeID); err != nil {
		return nil, err
	}
	if slices.Contains(s.registry.NodeIDs(), input.NodeID) {
		return nil, huma.Error409Conflict("this computer is connected. Stop tsyn node there first")
	}
	if err := s.forget(ctx, input.NodeID); err != nil {
		outcome = core.Failed
		return nil, err
	}
	outcome = core.Succeeded
	s.dependencies.Events.Publish(events.NodeUpdated, events.NodeData{NodeID: input.NodeID})
	return nil, nil
}

func (s *Service) forget(ctx context.Context, nodeID string) error {
	return pgx.BeginFunc(ctx, s.dependencies.Database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if err := queries.RemoveGrantsOfNode(ctx, nodeID); err != nil {
			return fmt.Errorf("take back what a node may do: %w", err)
		}
		if err := queries.RemoveNode(ctx, store.RemoveNodeParams{ID: nodeID, RemovedAt: s.dependencies.Now()}); err != nil {
			return fmt.Errorf("remove a node: %w", err)
		}
		return nil
	})
}

func (s *Service) departed(ctx context.Context) (func(nodeID string) bool, error) {
	devices, err := s.dependencies.Devices.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the devices of the tailnet: %w", err)
	}
	return func(nodeID string) bool {
		return len(devices) > 0 && !slices.ContainsFunc(devices, func(device core.Device) bool { return device.ID == nodeID })
	}, nil
}
