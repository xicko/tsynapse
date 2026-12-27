package agents

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const suggestionLimit = 300

func (s *Service) agentsSuggest(ctx context.Context) bool {
	settings, err := s.settings.Current(ctx)
	if err != nil {
		s.logger.Error("read whether agents suggest the next message", "error", err)
	}
	return settings.AgentsSuggestMessages
}

func (s *Service) isSuggestedTo(ctx context.Context, session store.AgentSession, role string) bool {
	return session.OpinionOf == nil && role != nodelink.CrewWorker && s.agentsSuggest(ctx)
}

func (c *change) takeSuggestion(text string) {
	if text != "" && c.maySuggest && c.session.State == stateIdle && text == oneLine(text, suggestionLimit) {
		c.session.SuggestedMessage = text
	}
}
