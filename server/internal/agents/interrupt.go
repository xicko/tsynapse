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
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return err
	}
	if !isActive(session.State) {
		return errNoTurn
	}
	if session.State == stateIdle {
		return s.stopQueue(ctx, sessionID)
	}
	if seenThrough > 0 {
		isOver, err := s.queries.RestedAgentSince(ctx, store.RestedAgentSinceParams{SessionID: sessionID, After: seenThrough})
		if err != nil {
			return fmt.Errorf("look whether the turn is over: %w", err)
		}
		if isOver {
			return errOtherTurn
		}
	}
	err = s.call(context.WithoutCancel(ctx), sendTimeout, session.NodeID, nodelink.MethodAgentInterrupt, nodelink.AgentInterrupt{SessionID: sessionID.String(), Run: session.Run}, nil)
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return errCannotInterrupt
	case nodelink.HasCode(err, nodelink.CodeNotFound):
		return errNoTurn
	default:
		return err
	}
}
