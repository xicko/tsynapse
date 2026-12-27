//go:build darwin || linux

package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestOnlyConversationsFromFoldersForAgentsLeaveTheComputer(t *testing.T) {
	t.Parallel()
	b := startBench(t, nil)
	word := uuid.NewString()
	keep := func(folder string) string {
		t.Helper()
		id := uuid.NewString()
		line, err := json.Marshal(map[string]any{"cwd": folder, "type": "user", "timestamp": "2026-03-05T10:00:00Z", "message": map[string]any{"role": "user", "content": "find " + word}})
		if err != nil {
			t.Fatal(err)
		}
		path := agenttest.ConversationIn(claudeName, id)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(line, '\n'), 0o600); err != nil {
			t.Fatal(err)
		}
		return id
	}
	folder := b.computer.Folder("shop")
	open, removed := keep(folder), keep(filepath.Join(folder, "gone"))
	secret, beside := keep("/"), keep(folder+"/../../other")

	var found nodelink.AgentFoundConversations
	if err := b.call(nodelink.MethodAgentConversations, nodelink.AgentConversationSearch{Query: word}, &found); err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, one := range found.Conversations {
		seen[one.Conversation] = true
	}
	if len(seen) != 2 || !seen[open] || !seen[removed] || found.Elsewhere < 2 {
		t.Errorf("found %+v", found)
	}
	for id, isOpen := range map[string]bool{open: true, removed: true, secret: false, beside: false} {
		var part nodelink.AgentConversationPart
		err := b.call(nodelink.MethodAgentReadConversation, nodelink.AgentConversationWanted{Provider: claudeName, Conversation: id, Limit: 5}, &part)
		if isOpen && (err != nil || len(part.Said) != 1) || !isOpen && !nodelink.HasCode(err, nodelink.CodeNotFound) {
			t.Errorf("reading %s gives %+v, %v", id, part, err)
		}
	}
	if err := b.call(nodelink.MethodAgentReadConversation, nodelink.AgentConversationWanted{Provider: claudeName, Conversation: "../key", Limit: 5}, nil); !nodelink.HasCode(err, nodelink.CodeInvalid) {
		t.Errorf("a path instead of an id gives %v", err)
	}
}
