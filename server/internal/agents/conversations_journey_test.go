//go:build darwin || linux

package agents_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func keepConversation(t *testing.T, folder, prompt, answer string) string {
	t.Helper()
	id := uuid.NewString()
	var content []byte
	for _, line := range []any{
		map[string]any{"cwd": folder, "type": "user", "timestamp": "2026-03-05T10:00:00Z", "message": map[string]any{"role": "user", "content": prompt}},
		map[string]any{"at": "one", "text": answer},
	} {
		written, err := json.Marshal(line)
		if err != nil {
			t.Fatal(err)
		}
		content = append(append(content, written...), '\n')
	}
	path := agenttest.ConversationIn("claude", id)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestAConversationFromATerminalIsFoundAndGoesOnAsACopy(t *testing.T) {
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	folder := computer.Folder("shop")
	id := keepConversation(t, folder, "count the pears", "seven pears")
	before, err := os.ReadFile(agenttest.ConversationIn("claude", id))
	if err != nil {
		t.Fatal(err)
	}

	var found agents.AgentConversationSearch
	coretest.WantStatus(t, s.request(http.MethodGet, "/agent-conversations?nodeId=workshop&query=pears", nil, &found), http.StatusOK)
	if len(found.Items) != 1 || found.Items[0].Conversation.ID != id || found.Items[0].Conversation.Directory != folder {
		t.Fatalf("the search found %+v", found)
	}

	var made agents.AgentSession
	body := map[string]any{"nodeId": "workshop", "prompt": "recall"}
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-conversations/"+id+"/sessions", body, &made), http.StatusCreated)
	if made.ConversationFrom != id || made.Title != "count the pears" || made.Directory != folder || made.Provider != "claude" {
		t.Errorf("the session is %+v", made)
	}
	s.waitForState(made.ID, "idle")
	if recalled := messages(s.timeline(made.ID)); len(recalled) != 1 || !strings.Contains(recalled[0], "seven pears") {
		t.Errorf("the session knows %q", recalled)
	}
	if after, err := os.ReadFile(agenttest.ConversationIn("claude", id)); err != nil || string(after) != string(before) {
		t.Errorf("the conversation of the terminal changed to %q, %v", after, err)
	}
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-conversations/"+uuid.NewString()+"/sessions", body, nil), http.StatusNotFound)
}
