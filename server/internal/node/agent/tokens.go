package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var (
	conversationHomes = map[string]struct{ variable, folder string }{
		claudeName: {variable: "CLAUDE_CONFIG_DIR", folder: ".claude"},
		codexName:  {variable: "CODEX_HOME", folder: ".codex"},
	}

	errBadConversation = nodelink.Errorf(nodelink.CodeInvalid, "the conversation is not valid")
)

func conversationHome(provider string) (string, error) {
	known := conversationHomes[provider]
	if chosen := os.Getenv(known.variable); chosen != "" {
		return chosen, nil
	}
	user, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find the conversations of %s: %w", provider, err)
	}
	return filepath.Join(user, known.folder), nil
}

func isReadable(wanted nodelink.AgentConversation) bool {
	return uuid.Validate(wanted.SessionID) == nil && placePattern.MatchString(wanted.Conversation) &&
		!slices.ContainsFunc(wanted.Helpers, func(id string) bool { return len(id) > nameLimit })
}

func (e *Executor) countTokens(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentTokensWanted
	if err := json.Unmarshal(body, &asked); err != nil {
		return nil, errBadConversation
	}
	answer := nodelink.AgentTokensUsed{Conversations: []nodelink.AgentConversationTokens{}}
	for _, wanted := range asked.Conversations {
		if !isReadable(wanted) {
			continue
		}
		spans, isKept, err := e.tokens.Count(ctx, wanted)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if err != nil {
			e.logger.Warn("the tokens of a session cannot be counted", "session", wanted.SessionID, "error", withoutPath(err))
			continue
		}
		if isKept {
			answer.Conversations = append(answer.Conversations, nodelink.AgentConversationTokens{SessionID: wanted.SessionID, Spans: spans})
		}
	}
	return answer, nil
}
