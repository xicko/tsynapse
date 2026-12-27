package agents

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const suggestionLimit = 300

func (s *Service) agentsSuggest(ctx context.Context) bool {
	settings, err := s.settings.Current(ctx)
	if err != nil {
		s.logger.Error("read whether agents suggest the next message", "error", err)
	}
	return settings.AgentsSuggestMessages
}

func isReadByOwner(session store.AgentSession, role string) bool {
	return session.OpinionOf == nil && role != nodelink.CrewWorker
}

func (s *Service) SuggestionsTurned(ctx context.Context, on bool) {
	defer s.expectDeliveries()
	if on {
		return
	}
	forgotten, err := s.queries.ForgetSuggestedAgentMessages(ctx)
	if err != nil {
		s.logger.Error("forget the messages that agents suggested", "error", err)
	}
	for _, sessionID := range forgotten {
		s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: sessionID.String()})
	}
}

func (c *change) takeSuggestion(text string) {
	if text != "" && c.maySuggest && c.session.State == stateIdle && text == shorten.Line(text, suggestionLimit) {
		c.session.SuggestedMessage = text
	}
}
