//go:build darwin || linux

package agents_test

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (s *system) placeOf(id, text string) int64 {
	s.t.Helper()
	for _, event := range s.timeline(id) {
		if event.Kind == "prompt" && event.Text == text {
			if !event.Rewindable {
				s.t.Fatalf("nobody can go back to %+v", event)
			}
			return event.Sequence
		}
	}
	s.t.Fatalf("there is no message %q", text)
	return 0
}

func TestASessionGoesBackToAnEarlierMessage(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	workshop := agenttest.Install(t)
	s.startNode("workshop", workshop)
	for _, provider := range []string{"claude", "codex"} {
		folder := workshop.Repository(provider, map[string]string{"main.go": "package main\n"})
		wanted := target("workshop", provider, folder)
		wanted.WorktreeFrom = "main"
		second := "run echo two >> main.go\nsay banana"
		session := s.start("run echo one >> main.go\nsay apple", wanted)[0]
		s.answerWith(session.ID, "apple")
		coretest.WantStatus(t, s.say(session.ID, second), http.StatusAccepted)
		s.answerWith(session.ID, "banana")
		coretest.WantStatus(t, s.say(session.ID, "run echo three >> main.go\nsay cherry"), http.StatusAccepted)
		s.answerWith(session.ID, "cherry")

		sequence := s.placeOf(session.ID, second)
		path := "/agent-sessions/" + session.ID + "/rewinds"
		var look, done, again agents.AgentRewind
		until.True(t, "the files can go back", func() bool {
			coretest.WantStatus(t, s.get(fmt.Sprintf("%s/%d", path, sequence), &look), http.StatusOK)
			return look.Files != nil && look.Files.Obstacle == ""
		})
		if look.Obstacle != "" || look.Rewound || look.Messages != 2 || len(look.Files.Files) != 1 || look.Files.Removed != 2 {
			t.Fatalf("%s: the look gives %+v, %+v", provider, look, look.Files)
		}
		body := map[string]any{"sequence": sequence, "filesState": look.Files.State}
		coretest.WantStatus(t, s.request(http.MethodPost, path, body, &done), http.StatusOK)
		if !done.Rewound || done.Files == nil || !done.Files.TakenBack {
			t.Fatalf("%s: going back gives %+v, %+v", provider, done, done.Files)
		}
		coretest.WantStatus(t, s.request(http.MethodPost, path, body, &again), http.StatusOK)
		if !again.Rewound {
			t.Fatalf("%s: the same request again gives %+v", provider, again)
		}
		if content, err := os.ReadFile(filepath.Join(session.Worktree.Directory, "main.go")); err != nil || string(content) != "package main\none\n" {
			t.Fatalf("%s: the file holds %q, %v", provider, content, err)
		}
		forgot := s.waitForState(session.ID, "idle").Rewound
		if !slices.Equal(forgot, []agents.AgentRewoundPart{{From: sequence, Through: s.timeline(session.ID)[len(s.timeline(session.ID))-1].Sequence}}) {
			t.Fatalf("%s: the session forgot %+v", provider, forgot)
		}

		coretest.WantStatus(t, s.say(session.ID, "recall\nsay pear"), http.StatusAccepted)
		s.answerWith(session.ID, "pear")
		events := s.timeline(session.ID)
		recalled := messages(events)[3]
		if !strings.Contains(recalled, "say apple") || strings.Contains(recalled, "banana") || strings.Contains(recalled, "cherry") || !strings.Contains(recalled, "back to here") {
			t.Fatalf("%s: the agent %s", provider, recalled)
		}
		if told := prompts(events); told[len(told)-1] != "recall\nsay pear" || len(told) != 4 {
			t.Fatalf("%s: the messages are %q", provider, told)
		}
	}
}
