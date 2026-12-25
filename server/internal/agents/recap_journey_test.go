//go:build darwin || linux

package agents_test

import (
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func TestASessionOutlivesItsConversation(t *testing.T) {
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	session := s.start("say apple", target("workshop", "claude", computer.Folder("app")))[0]
	s.answerWith(session.ID, "apple")
	for _, round := range []string{"say banana", "say cherry"} {
		coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+session.ID+"/stop", nil, nil), http.StatusAccepted)
		s.waitForState(session.ID, "stopped")
		kept, err := os.ReadDir(agenttest.ConversationsOf("claude"))
		if err != nil || len(kept) != 1 {
			t.Fatalf("claude keeps %d conversations: %v", len(kept), err)
		}
		if err := os.RemoveAll(agenttest.ConversationsOf("claude")); err != nil {
			t.Fatal(err)
		}
		coretest.WantStatus(t, s.say(session.ID, "recall\n"+round), http.StatusAccepted)
		s.answerWith(session.ID, strings.TrimPrefix(round, "say "))
	}
	events := s.timeline(session.ID)
	if told := prompts(events); !slices.Equal(told, []string{"say apple", "recall\nsay banana", "recall\nsay cherry"}) {
		t.Errorf("the timeline shows the prompts %q", told)
	}
	recalled := slices.DeleteFunc(messages(events), func(text string) bool { return !strings.HasPrefix(text, "recalls ") })
	if len(recalled) < 2 || !strings.Contains(recalled[0], "say apple") || !strings.Contains(recalled[len(recalled)-1], "say banana") {
		t.Errorf("the agent knew %q", recalled)
	}
	lines := slices.DeleteFunc(events, func(event agents.AgentEvent) bool {
		return !strings.Contains(event.Detail, "no longer has the conversation")
	})
	if len(lines) != 2 {
		t.Errorf("the timeline says it %d times", len(lines))
	}
}
