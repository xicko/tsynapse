package agents

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const errAskerGone = crewRefusalError("Whoever gave you this task may no longer use this hub, so no worker can begin or go on.")

func askerOf(session store.AgentSession) identity.Caller {
	return identity.Caller{Login: session.AskedLogin, Tags: session.AskedTags}
}

func (s *Service) isStillWanted(session store.AgentSession) bool {
	return s.mayUse(askerOf(session))
}

func (s *Service) noteAsker(ctx context.Context, sessionID uuid.UUID, asker identity.Caller) error {
	err := s.queries.NoteAgentAsker(ctx, store.NoteAgentAskerParams{ID: sessionID, AskedLogin: asker.Login, AskedTags: append([]string{}, asker.Tags...)})
	if err != nil {
		return fmt.Errorf("note who asked an agent last: %w", err)
	}
	return nil
}
