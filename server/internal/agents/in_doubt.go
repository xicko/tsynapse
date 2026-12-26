package agents

import (
	"context"
	"errors"
	"fmt"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var errStillTelling = errors.New("the computer still tells what the agent did last")

func (s *Service) isInDoubt(session store.AgentSession, asked request, refusal error) bool {
	if asked.goesOn {
		return errors.Is(refusal, nodelink.ErrDisconnected)
	}
	return asked.isKept && isAway(refusal) && (asked.afterTurn || s.isCareful(session.NodeID))
}

func (s *Service) hasCompared(nodeID string) bool {
	_, isCompared := s.compared.Load(nodeID)
	return isCompared
}

func (s *Service) isStillTelling(ctx context.Context, session store.AgentSession, asked request) bool {
	if !asked.isKept || asked.afterTurn {
		return false
	}
	err := s.call(ctx, sendTimeout, session.NodeID, nodelink.MethodAgentSendNext, asked.sendTo(session), nil)
	return nodelink.HasCode(err, nodelink.CodeUnavailable)
}

func (s *Service) undoResume(ctx context.Context, before, restarted store.AgentSession, asked request, refusal error) error {
	switch {
	case !s.isInDoubt(restarted, asked, refusal):
		return s.restore(ctx, before, restarted.Run)
	case asked.goesOn:
		return nil
	default:
		return s.leaveOpen(ctx, restarted)
	}
}

func (s *Service) leaveOpen(ctx context.Context, restarted store.AgentSession) error {
	_, err := s.change(ctx, restarted.ID, func(_ context.Context, made *change) error {
		if made.session.Run == restarted.Run && made.session.State == stateStarting {
			made.rest()
		}
		return nil
	})
	return err
}

func (c *change) rest() {
	c.session.State, c.session.AgentIdle = stateIdle, true
}

func (c *change) isUnheard(ctx context.Context) (bool, error) {
	if c.session.State != stateStarting || c.session.Run == 1 || c.session.ResumeToken == "" {
		return false, nil
	}
	return c.isAwaited(ctx)
}

func (c *change) takeUp(ctx context.Context, run int64) error {
	if c.session.State != stateIdle || c.session.NodeInstance != "" || c.session.Run != run+1 {
		return nil
	}
	isAwaited, err := c.isAwaited(ctx)
	if isAwaited {
		c.session.Run = run
	}
	return err
}

func (c *change) isAwaited(ctx context.Context) (bool, error) {
	waiting, err := c.queries.ListWaitingAgentMessages(ctx, c.session.ID)
	if err != nil {
		return false, fmt.Errorf("list waiting agent messages: %w", err)
	}
	_, isForNow := firstForNow(waiting)
	return isForNow || len(waiting) > 0 && c.session.QueueHeld == "", nil
}
