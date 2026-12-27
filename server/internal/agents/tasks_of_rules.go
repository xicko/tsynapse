package agents

import (
	"context"
	"fmt"
	"slices"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	begunByRule = "rule"
	rulePrompt  = "rule"
)

var firstSenders = map[string]string{begunBySchedule: scheduledPrompt, begunByRule: rulePrompt, begunByRepair: repairPrompt}

func (s *Service) WhyNoAgent(ctx context.Context, nodeID string) error {
	_, err := s.whoTakes(ctx, core.AgentTask{NodeID: nodeID, OnlyHere: nodeID != ""})
	return err
}

func (s *Service) StartAgent(ctx context.Context, task core.AgentTask) (string, error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return "", err
	}
	chosen, err := s.whoTakes(ctx, task)
	if err != nil {
		return "", err
	}
	wanted := order{
		caller:      identity.Caller{Login: caller.Login},
		prompt:      storable(task.Text),
		title:       oneLine(task.Title, questionTitleLimit),
		begunBy:     begunByRule,
		attachments: []uuid.UUID{},
		targets:     []AgentTarget{{NodeID: chosen.NodeID, Provider: chosen.Provider, Effort: chosen.effort, Question: true}},
	}
	ctx = context.WithoutCancel(ctx)
	created, err := s.create(ctx, wanted, s.policiesFor(ctx, wanted))
	if err != nil {
		return "", err
	}
	s.noteStart(ctx, created...)
	if err := s.openLate(ctx, created[0].ID); err != nil {
		return "", err
	}
	started, err := s.find(ctx, created[0].ID)
	if err != nil {
		return "", err
	}
	if started.State == stateFailed {
		return "", huma.Error409Conflict("the agent did not start. Its page says why")
	}
	device, err := s.devices.Find(ctx, chosen.NodeID)
	if err != nil {
		return "", fmt.Errorf("find the computer of a new agent: %w", err)
	}
	place := nameOf(chosen.Provider) + " on " + device.DisplayName()
	if isUnlaunched(started) {
		place += ", which starts as soon as the computer answers"
	}
	return place, nil
}

func (s *Service) whoTakes(ctx context.Context, task core.AgentTask) (candidate, error) {
	found, obstacles, err := s.whoCanAnswer(ctx, task.NodeID, "")
	if err != nil {
		return candidate{}, err
	}
	reason := "no computer with an agent is connected"
	if task.OnlyHere {
		found = slices.DeleteFunc(found, func(one candidate) bool { return one.NodeID != task.NodeID })
		obstacles = slices.DeleteFunc(obstacles, func(one AgentQuestionObstacle) bool { return one.NodeID != task.NodeID })
		reason = "this computer is not connected, or has no agent"
	}
	if len(found) > 0 {
		return found[0], nil
	}
	if len(obstacles) > 0 {
		reason = obstacles[0].Message
	}
	return candidate{}, huma.Error409Conflict(fmt.Sprintf("no agent can start now: %s", reason))
}
