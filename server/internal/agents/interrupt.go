package agents

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	interruptAction = "agent.interrupt"
	olderNode       = "agents:older-node"
)

var (
	errNoTurn          = errors.New("the agent has no turn that could be stopped")
	errStopping        = errors.New("the hub is stopping")
	errCannotInterrupt = core.Problem(http.StatusConflict, olderNode, "This computer runs an older version of tsyn, which can only end the whole agent. Update it.")
)

func (s *Service) interruptSession(ctx context.Context, input *PathInput) (*core.Empty, error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	err = s.interrupt(ctx, sessionID)
	s.recordOutcome(ctx, interruptAction, sessionID, err)
	if err != nil {
		return nil, problem(clientError(err))
	}
	return nil, nil
}

func (s *Service) interrupt(ctx context.Context, sessionID uuid.UUID) error {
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
