package agents

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

const mostHandedOver = 20

func (s *Service) TellMoments(tell core.TellMoment) {
	s.tell = tell
}

func (s *Service) tellDone(ctx context.Context, session store.AgentSession, ended outcome) {
	if ended != (outcome{text: finishedOutcome, deviceID: ended.deviceID}) {
		return
	}
	ofJob, err := s.worksForJob(ctx, session)
	if err != nil {
		s.logger.Error("find out who gave an agent its task", "session", session.ID, "error", err)
		return
	}
	if !ofJob {
		s.tell(core.Moment{Kind: core.MomentAgentDone, DeviceID: session.NodeID})
	}
}

func (s *Service) worksForJob(ctx context.Context, session store.AgentSession) (bool, error) {
	for range mostHandedOver {
		sender, err := s.queries.FindWhoGaveAgentItsTask(ctx, session.ID)
		if err == nil {
			return sender == scheduledPrompt, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return false, fmt.Errorf("find the last task of an agent: %w", err)
		}
		if session.HandedFrom == nil {
			return false, nil
		}
		if session, err = s.find(ctx, *session.HandedFrom); errors.Is(err, errUnknownSession) {
			return false, nil
		} else if err != nil {
			return false, err
		}
	}
	return true, nil
}
