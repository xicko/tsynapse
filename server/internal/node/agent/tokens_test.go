package agent

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/agent/tokens"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestOnlyNamedConversationsOfThisComputerAreCounted(t *testing.T) {
	const session, conversation = "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"
	home := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", home)
	folder := filepath.Join(home, "projects", "-work-app")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	line := `{"type":"assistant","timestamp":"2026-12-25T12:00:00Z","message":{"id":"one","usage":{"input_tokens":1,"output_tokens":2}}}` + "\n"
	for _, name := range []string{conversation, "other"} {
		if err := os.WriteFile(filepath.Join(folder, name+".jsonl"), []byte(line), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	executor := &Executor{logger: slog.New(slog.DiscardHandler), tokens: tokens.NewBook(conversationHome)}
	asked := func(conversation string) nodelink.AgentConversation {
		return nodelink.AgentConversation{SessionID: session, Provider: claudeName, Conversation: conversation}
	}
	body, err := json.Marshal(nodelink.AgentTokensWanted{Conversations: []nodelink.AgentConversation{asked("*"), asked("../-work-app/other"), asked("gone"), asked(conversation)}})
	if err != nil {
		t.Fatal(err)
	}
	answer, err := executor.countTokens(t.Context(), body, nil)
	told, _ := answer.(nodelink.AgentTokensUsed)
	if err != nil || len(told.Conversations) != 1 || len(told.Conversations[0].Spans) != 1 || told.Conversations[0].Spans[0].Output != 2 {
		t.Fatalf("the computer tells %+v, %v", told, err)
	}
}
