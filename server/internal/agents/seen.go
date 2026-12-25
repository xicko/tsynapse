package agents

import (
	"context"
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
)

type SeeSessionInput struct {
	PathInput
	Body struct {
		Sequence int64 `json:"sequence" minimum:"1" doc:"The newest event that the device showed"`
	}
}

func (s *Service) registerSeen(api huma.API) {
	huma.Register(api, core.Operation("see-agent-session", http.MethodPut, "/agent-sessions/{sessionId}/seen", tag, "Tell how far the owner has read a session, for all devices", http.StatusNoContent), s.seeSession)
}

func (s *Service) seeSession(ctx context.Context, input *SeeSessionInput) (*core.Empty, error) {
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	if _, err := s.find(ctx, sessionID); err != nil {
		return nil, problem(err)
	}
	moved, err := s.queries.SeeAgentSession(ctx, store.SeeAgentSessionParams{ID: sessionID, Sequence: input.Body.Sequence})
	if err != nil {
		return nil, fmt.Errorf("note how far an agent session was read: %w", err)
	}
	if moved > 0 {
		s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
	}
	return &core.Empty{}, nil
}
