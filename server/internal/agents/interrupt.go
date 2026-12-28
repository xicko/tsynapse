package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	interruptAction = "agent.interrupt"
	olderNode       = "agents:older-node"
)

var (
	errNoTurn          = errors.New("the agent has no turn that could be stopped")
	errOtherTurn       = errors.New("the turn that you saw is over, and the agent works on the next one")
	errStopping        = errors.New("the hub is stopping")
	errCannotInterrupt = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "end only the turn of an agent"))
)

type InterruptInput struct {
	PathInput
	Body *InterruptBody `required:"false"`
}

type InterruptBody struct {
	SeenThrough int64 `json:"seenThrough,omitempty" minimum:"0" doc:"The newest event that the owner saw. When that turn is over and the agent works on another one, nothing is stopped"`
}

func (s *Service) interruptSession(ctx context.Context, input *InterruptInput) (*core.Empty, error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	var seenThrough int64
	if input.Body != nil {
		seenThrough = input.Body.SeenThrough
	}
	err = s.interrupt(ctx, sessionID, seenThrough)
	s.recordOutcome(ctx, interruptAction, sessionID, err)
	if err != nil {
		return nil, problem(clientError(err))
	}
	return nil, nil
}

func (s *Service) interrupt(ctx context.Context, sessionID uuid.UUID, seenThrough int64) error {
	session, err := s.change(ctx, sessionID, func(ctx context.Context, made *change) error {
		if !isActive(made.session.State) {
			return errNoTurn
		}
		isOver, err := made.hasRestedSince(ctx, seenThrough)
		switch {
		case err != nil:
			return err
		case made.session.State == stateIdle:
			return s.stopQueue(ctx, made, isOver)
		case made.session.AgentIdle:
			made.session.QueueHeld = heldStopped
			return nil
		case isOver:
			return errOtherTurn
		default:
			return nil
		}
	})
	if err != nil || session.State == stateIdle {
		return err
	}
	stop := nodelink.AgentInterrupt{SessionID: sessionID.String(), Run: session.Run, SeenThrough: session.NodeEvent}
	err = s.call(context.WithoutCancel(ctx), sendTimeout, session.NodeID, nodelink.MethodAgentInterrupt, stop, nil)
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return errCannotInterrupt
	case nodelink.HasCode(err, nodelink.CodeNotFound):
		return errNoTurn
	case nodelink.HasCode(err, nodelink.CodeTurnOver):
		return errOtherTurn
	default:
		return err
	}
}

func (c *change) hasRestedSince(ctx context.Context, seenThrough int64) (bool, error) {
	if seenThrough == 0 {
		return false, nil
	}
	hasRested, err := c.queries.RestedAgentSince(ctx, store.RestedAgentSinceParams{SessionID: c.session.ID, After: seenThrough})
	if err != nil {
		return false, fmt.Errorf("look whether the turn is over: %w", err)
	}
	return hasRested, nil
}
