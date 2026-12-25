package agent

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var errForgotten = nodelink.Errorf(nodelink.CodeForgotten, "the agent no longer has this conversation, start a new session")

func (e *Executor) checkMemory(ctx context.Context, provider provider, program, conversation string) error {
	if provider.name() != claudeName || !placePattern.MatchString(conversation) {
		return nil
	}
	isThere, err := provider.remembers(ctx, program, conversation)
	if err == nil && !isThere {
		return errForgotten
	}
	if err != nil {
		e.logger.Warn("an agent did not say whether it has a conversation", "provider", provider.name(), "error", withoutPath(err))
	}
	return nil
}
