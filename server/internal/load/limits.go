package load

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/load/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	tellTimeout = 20 * time.Second

	tooOldToLimit   = "tsynapse on this computer is too old to limit agents"
	limitsTurnedOff = "limits for agents are turned off on this computer"
)

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodAgentLimitWanted: func(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
			percent, err := s.queries.FindLimit(ctx, nodeID)
			if err != nil && !errors.Is(err, pgx.ErrNoRows) {
				s.logger.Error("find the limit for the agents of a node", "node", nodeID, "error", err)
				return nil, nodelink.Errorf(nodelink.CodeInternal, "the limit was not found")
			}
			return choiceOf(percent), nil
		},
	}
}

func (s *Service) PausedNodes(ctx context.Context) ([]string, error) {
	limits, err := s.queries.ListLimits(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the limits of agents: %w", err)
	}
	var paused []string
	for _, limit := range limits {
		if limit.Percent != nil && *limit.Percent == 0 {
			paused = append(paused, limit.NodeID)
		}
	}
	return paused, nil
}

func (s *Service) listLimits(ctx context.Context, _ *core.Empty) (*core.Output[AgentLoadLimitList], error) {
	limits, err := s.queries.ListLimits(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the limits of agents: %w", err)
	}
	list := AgentLoadLimitList{Items: make([]AgentLoadLimit, 0, len(limits))}
	for _, limit := range limits {
		list.Items = append(list.Items, AgentLoadLimit(limit))
	}
	return &core.Output[AgentLoadLimitList]{Body: list}, nil
}

func (s *Service) setLimit(ctx context.Context, input *limitInput) (*core.Output[ChangedAgentLoadLimit], error) {
	saved, err := s.queries.SaveLimit(ctx, store.SaveLimitParams{NodeID: input.NodeID, Percent: input.Body.Percent, ChangedAt: s.now().UTC()})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, huma.Error404NotFound("this computer is not known")
	}
	if err != nil {
		return nil, fmt.Errorf("save the limit for the agents of %s: %w", input.NodeID, err)
	}
	changed := ChangedAgentLoadLimit{AgentLoadLimit: AgentLoadLimit(saved)}
	changed.Holds, changed.Problem = s.tell(ctx, input.NodeID, input.Body.Percent)
	s.events.Publish(events.AgentLimitsUpdated, nil)
	return &core.Output[ChangedAgentLoadLimit]{Body: changed}, nil
}

func (s *Service) pauseAll(ctx context.Context, _ *core.Empty) (*core.Output[ChangedAgentLoadLimitList], error) {
	ctx = context.WithoutCancel(ctx)
	paused, err := s.queries.PauseAll(ctx, store.PauseAllParams{PausedAt: s.now().UTC(), Capability: string(nodelink.CapabilityAgent)})
	if err != nil {
		return nil, fmt.Errorf("pause the agents of all computers: %w", err)
	}
	changed := s.tellAll(ctx, paused)
	if err := s.takeBackPause(ctx, changed); err != nil {
		return nil, err
	}
	return s.told(changed), nil
}

func (s *Service) takeBackPause(ctx context.Context, changed []ChangedAgentLoadLimit) error {
	var unable []string
	for _, limit := range changed {
		if limit.Problem == tooOldToLimit || limit.Problem == limitsTurnedOff {
			unable = append(unable, limit.NodeID)
		}
	}
	if len(unable) == 0 {
		return nil
	}
	limits, err := s.queries.TakeBackPause(ctx, unable)
	if err != nil {
		return fmt.Errorf("take back the pause of computers that cannot pause: %w", err)
	}
	for _, limit := range limits {
		place := slices.IndexFunc(changed, func(one ChangedAgentLoadLimit) bool { return one.NodeID == limit.NodeID })
		changed[place].AgentLoadLimit = AgentLoadLimit(limit)
	}
	return nil
}

func (s *Service) resumeAll(ctx context.Context, _ *core.Empty) (*core.Output[ChangedAgentLoadLimitList], error) {
	ctx = context.WithoutCancel(ctx)
	resumed, err := s.queries.ResumeAll(ctx, s.now().UTC())
	if err != nil {
		return nil, fmt.Errorf("let the agents of all computers go on: %w", err)
	}
	return s.told(s.tellAll(ctx, resumed)), nil
}

func (s *Service) tellAll(ctx context.Context, limits []store.AgentLimit) []ChangedAgentLoadLimit {
	changed := make([]ChangedAgentLoadLimit, len(limits))
	var group sync.WaitGroup
	for place, limit := range limits {
		group.Go(func() {
			changed[place].AgentLoadLimit = AgentLoadLimit(limit)
			changed[place].Holds, changed[place].Problem = s.tell(ctx, limit.NodeID, limit.Percent)
		})
	}
	group.Wait()
	slices.SortFunc(changed, func(a, b ChangedAgentLoadLimit) int { return strings.Compare(a.NodeID, b.NodeID) })
	return changed
}

func (s *Service) told(changed []ChangedAgentLoadLimit) *core.Output[ChangedAgentLoadLimitList] {
	if len(changed) > 0 {
		s.events.Publish(events.AgentLimitsUpdated, nil)
	}
	return &core.Output[ChangedAgentLoadLimitList]{Body: ChangedAgentLoadLimitList{Items: changed}}
}

func (s *Service) tell(ctx context.Context, nodeID string, percent *int32) (holds bool, problem string) {
	ctx, cancel := context.WithTimeout(ctx, tellTimeout)
	defer cancel()
	var held *nodelink.AgentLimitState
	err := s.nodes.Call(ctx, nodeID, nodelink.MethodAgentLimit, choiceOf(percent), &held)
	switch {
	case errors.Is(err, nodelink.ErrDisconnected):
		return false, ""
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return false, tooOldToLimit
	case err != nil:
		s.logger.Warn("a node did not take the limit for its agents", "node", nodeID, "error", err)
		return false, "the computer did not take the limit"
	case held == nil:
		return false, limitsTurnedOff
	}
	return held.Problem == "", held.Problem
}

func choiceOf(percent *int32) nodelink.AgentLimitChoice {
	if percent == nil {
		return nodelink.AgentLimitChoice{}
	}
	chosen := int(*percent)
	return nodelink.AgentLimitChoice{Percent: &chosen}
}
