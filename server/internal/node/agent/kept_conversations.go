package agent

import (
	"context"
	"encoding/json"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (e *Executor) isForAgents(folder string) bool {
	return filepath.IsAbs(folder) && e.isWorkplace(e.allowed(), filepath.Clean(folder))
}

func (e *Executor) findConversations(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentConversationSearch
	if err := json.Unmarshal(body, &asked); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the search is not valid")
	}
	found, err := e.library.Find(ctx, asked)
	return found, withoutPath(err)
}

func (e *Executor) readConversation(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentConversationWanted
	if err := json.Unmarshal(body, &asked); err != nil || !placePattern.MatchString(asked.Conversation) {
		return nil, errBadConversation
	}
	part, err := e.library.Read(ctx, asked)
	return part, withoutPath(err)
}
