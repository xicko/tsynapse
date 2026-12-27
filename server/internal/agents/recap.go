package agents

import (
	"context"
	"slices"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	recapOpening = "You worked on this task in this folder before, but the conversation is no longer stored. What you did is in the files here, so look at them before you go on. " +
		"A program put this summary together from what it still has of the earlier work. The new message stands at the end."
	recapEnd = "# The new message"
)

func forgottenNote(provider string) string {
	return nameOf(provider) + " no longer has the conversation, so a new one continues with a summary of it"
}

func (s *Service) startAnew(ctx context.Context, session store.AgentSession, start nodelink.AgentStart) (nodelink.AgentStart, error) {
	work, err := s.earlierWork(ctx, session, session)
	start.ResumeToken, start.Recap = "", paragraphs(slices.Concat([]string{recapOpening}, work, []string{recapEnd})...)
	return start, err
}
