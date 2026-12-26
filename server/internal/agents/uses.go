package agents

import (
	"context"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

func (s *Service) noteUse(ctx context.Context, sessionID uuid.UUID, problem error) {
	if problem != nil {
		return
	}
	ctx = context.WithoutCancel(ctx)
	session, err := s.find(ctx, sessionID)
	if err != nil {
		s.logger.Error("find the computer of a used agent", "session", sessionID, "error", err)
		return
	}
	s.noteStart(ctx, session)
}

func (s *Service) NotePlanned(ctx context.Context, wanted core.ScheduledPrompt) {
	if wanted.SessionID == "" {
		s.noteStart(ctx, store.AgentSession{NodeID: wanted.NodeID})
		return
	}
	sessionID, err := uuid.Parse(wanted.SessionID)
	s.noteUse(ctx, sessionID, err)
}

func (s *Service) noteStart(ctx context.Context, sessions ...store.AgentSession) {
	noted := map[string]bool{}
	for _, session := range sessions {
		if !noted[session.NodeID] {
			noted[session.NodeID] = true
			s.security.Note(ctx, core.UseOf(ctx, core.AgentUsed, session.NodeID))
		}
	}
}
