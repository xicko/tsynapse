package agents

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	removeGoalAction = "agent.goal.remove"
	clearsGoal       = "/goal clear"

	goalLimit       = 4000
	goalReasonLimit = 1000
)

var (
	goalsAtWork = []string{nodelink.GoalActive, nodelink.GoalPaused, nodelink.GoalBlocked, nodelink.GoalLimited, nodelink.GoalHalted}
	goalsEnded  = []string{nodelink.GoalReached, nodelink.GoalFailed}
)

type AgentGoal struct {
	Text   string `json:"text"`
	State  string `json:"state" enum:"active,paused,blocked,limited,halted,reached,failed" doc:"active: the agent works toward it turn after turn, or continues with it on the next message. blocked: it needs the owner. limited: a usage limit stopped it. halted: the computer stopped the agent after many turns, or after some that brought nothing new, and the next message continues it. failed: the work on it ended before it was reached"`
	Reason string `json:"reason,omitempty" doc:"What the agent said about it at its last check" translate:"no"`
}

func (s *Service) registerGoal(api huma.API) {
	huma.Register(api, core.Operation("remove-agent-goal", http.MethodDelete, "/agent-sessions/{sessionId}/goal", tag, "Remove the goal of a session. When the agent still works toward it, it gets a message that clears it", http.StatusNoContent), s.removeGoal)
}

func (s *Service) removeGoal(ctx context.Context, input *PathInput) (*core.Empty, error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	err = s.leaveGoal(ctx, caller, sessionID)
	s.recordOutcome(ctx, removeGoalAction, sessionID, err)
	return nil, problem(clientError(err))
}

func (s *Service) leaveGoal(ctx context.Context, caller identity.Caller, sessionID uuid.UUID) error {
	var kept *AgentGoal
	_, err := s.change(ctx, sessionID, func(_ context.Context, made *change) error {
		kept = goalOf(made.session)
		made.leaveEndedGoal()
		return nil
	})
	if err != nil || kept == nil || kept.hasEnded() {
		return err
	}
	return s.send(ctx, caller, sessionID, request{text: clearsGoal})
}

func (g *AgentGoal) hasEnded() bool {
	return slices.Contains(goalsEnded, g.State)
}

func goalOf(row store.AgentSession) *AgentGoal {
	var kept *AgentGoal
	if json.Unmarshal(row.Goal, &kept) != nil {
		return nil
	}
	return kept
}

func (c *change) takeGoal(told *nodelink.AgentGoal) error {
	switch {
	case told == nil:
		return nil
	case told.State == nodelink.GoalRemoved:
		c.session.Goal = nil
		return nil
	case told.Text == "" || !slices.Contains(goalsAtWork, told.State) && !slices.Contains(goalsEnded, told.State):
		return nil
	}
	return c.keepGoal(AgentGoal{Text: shorten.To(storable(told.Text), goalLimit), State: told.State, Reason: shorten.To(storable(told.Reason), goalReasonLimit)})
}

func (c *change) keepGoal(now AgentGoal) error {
	if kept := goalOf(c.session); kept != nil && *kept == now {
		return nil
	}
	encoded, err := json.Marshal(now)
	if err != nil {
		return fmt.Errorf("encode the goal of an agent: %w", err)
	}
	c.session.Goal = encoded
	return nil
}

func (c *change) leaveEndedGoal() {
	if kept := goalOf(c.session); kept != nil && kept.hasEnded() {
		c.session.Goal = nil
	}
}

func (c *change) goesOnWithGoal() error {
	c.leaveEndedGoal()
	kept := goalOf(c.session)
	if kept == nil || kept.State != nodelink.GoalHalted {
		return nil
	}
	kept.State = nodelink.GoalActive
	return c.keepGoal(*kept)
}

func (c *change) hasHaltedGoal() bool {
	kept := goalOf(c.session)
	return kept != nil && kept.State == nodelink.GoalHalted
}

func goalLines(row store.AgentSession) string {
	kept := goalOf(row)
	if kept == nil || kept.hasEnded() {
		return ""
	}
	return paragraphs(kept.Text, "Do not stop before it is reached, unless you need the owner.")
}
