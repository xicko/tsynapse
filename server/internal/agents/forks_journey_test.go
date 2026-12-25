//go:build darwin || linux

package agents_test

import (
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func (s *system) answerWith(id, text string) int64 {
	s.t.Helper()
	sequence := int64(0)
	agenttest.Eventually(s.t, "the agent rests after "+text, func() bool {
		events := s.timeline(id)
		index := slices.IndexFunc(events, func(event agents.AgentEvent) bool { return event.Kind == "message" && event.Text == text })
		if index < 0 {
			return false
		}
		sequence = events[index].Sequence
		return slices.ContainsFunc(events[index:], func(event agents.AgentEvent) bool { return event.Forkable })
	})
	return sequence
}

func TestASessionGoesOnFromAnAnswerOfAnotherOne(t *testing.T) {
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for _, provider := range []string{"claude", "codex"} {
		source := s.start("say apple", target("workshop", provider, computer.Folder(provider)))[0]
		first := s.answerWith(source.ID, "apple")
		coretest.WantStatus(t, s.say(source.ID, "say banana"), http.StatusAccepted)
		second := s.answerWith(source.ID, "banana")
		before := s.timeline(source.ID)

		wanted, from := "banana", second
		if provider == "codex" {
			wanted, from = "apple", first
		}
		var made agents.AgentSession
		body := map[string]any{"sequence": from, "prompt": "recall"}
		coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+source.ID+"/forks", body, &made), http.StatusCreated)
		s.waitForState(made.ID, "idle")
		if recalled := messages(s.timeline(made.ID)); len(recalled) != 1 || !strings.HasPrefix(recalled[0], "recalls say apple | apple") ||
			strings.Contains(recalled[0], "banana") != (wanted == "banana") {
			t.Errorf("%s: the new session %q", provider, recalled)
		}
		if after := s.timeline(source.ID); len(after) != len(before) {
			t.Errorf("%s: the old session went on with %+v", provider, after[len(before):])
		}
		if provider == "claude" {
			var point agents.AgentForkPoint
			coretest.WantStatus(t, s.get("/agent-sessions/"+source.ID+"/fork-points/"+strconv.FormatInt(first, 10), &point), http.StatusOK)
			if point.Obstacle != "newest_only" {
				t.Errorf("an earlier answer of claude has the obstacle %q", point.Obstacle)
			}
			if err := os.Remove(agenttest.ConversationIn(provider, source.ID)); err != nil {
				t.Fatal(err)
			}
			coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+source.ID+"/forks", body, nil), http.StatusConflict)
		}
	}
	var page core.Page[agents.AgentSession]
	coretest.WantStatus(t, s.get("/agent-sessions", &page), http.StatusOK)
	if len(page.Items) != 4 {
		t.Errorf("there are %d sessions, want 4", len(page.Items))
	}
}
