//go:build darwin || linux

package agents_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func (s *system) queue(id, key, text string, attachments ...string) {
	s.t.Helper()
	encoded, err := json.Marshal(map[string]any{"text": text, "when": "after_turn", "attachments": append([]string{}, attachments...)})
	if err != nil {
		s.t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(s.t.Context(), http.MethodPost, s.phone.URL+httpx.BasePath+"/agent-sessions/"+id+"/messages", bytes.NewReader(encoded))
	if err != nil {
		s.t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", key)
	response, err := s.phone.Client().Do(request)
	if err != nil {
		s.t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	coretest.WantStatus(s.t, response.StatusCode, http.StatusAccepted)
}

func (s *system) queued(id string) agents.WaitingMessageList {
	s.t.Helper()
	var list agents.WaitingMessageList
	coretest.WantStatus(s.t, s.get("/agent-sessions/"+id+"/messages", &list), http.StatusOK)
	return list
}

func prompts(events []agents.AgentEvent) []string {
	var texts []string
	for _, event := range events {
		if event.Kind == "prompt" && event.Detail != "automatic" {
			texts = append(texts, event.Text)
		}
	}
	return texts
}

func states(events []agents.AgentEvent) []string {
	var lines []string
	for _, event := range events {
		if event.Kind == "state" || event.Kind == "prompt" {
			lines = append(lines, event.Kind+" "+event.Text)
		}
	}
	return lines
}

func TestTheQueueGoesOutByItselfTurnByTurn(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for provider, mediaType := range map[string]string{"claude": "image/png", "codex": "localImage"} {
		id := s.start("use Bash {\"command\":\"make\"}\nsay one", target("workshop", provider, computer.Folder(provider)))[0].ID
		approval := s.pending(1)[0]
		s.queue(id, "queued-two-"+provider, "say private two")
		s.queue(id, "queued-shot-"+provider, "", s.upload("shot.png", screenshot(t)))
		s.queue(id, "queued-three-"+provider, "say three")
		if waiting := s.queued(id); len(waiting.Items) != 3 || len(waiting.Items[1].Attachments) != 1 || waiting.Held != "" {
			t.Fatalf("%s: %+v waits", provider, waiting)
		}
		coretest.WantStatus(t, s.decide(approval.ID, "allow"), http.StatusOK)
		s.hears(id, "three")
		s.waitForState(id, "idle")
		if got := messages(s.timeline(id)); !slices.Equal(got, []string{"one", "private two", agenttest.Seen(mediaType, screenshot(t)), "three"}) {
			t.Fatalf("%s: messages = %q", provider, got)
		}
		if got := states(s.timeline(id)); !strings.HasSuffix(strings.Join(got, "|"), "state idle|prompt say private two|state working|state idle|prompt |state working|state idle|prompt say three|state working|state idle") {
			t.Fatalf("%s: a queued message went into a running turn: %q", provider, got)
		}
		if waiting := s.queued(id); len(waiting.Items) != 0 {
			t.Fatalf("%s: %+v still waits", provider, waiting)
		}
	}
	if strings.Contains(s.log.String(), "private") {
		t.Fatal("the log holds a queued message")
	}
}

func TestAStoppedTurnHoldsTheQueue(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for _, provider := range []string{"claude", "codex"} {
		id := s.start("say one\nhang", target("workshop", provider, computer.Folder(provider)))[0].ID
		s.hears(id, "one")
		s.queue(id, "queued-two-"+provider, "say two")
		s.queue(id, "queued-three-"+provider, "say three")
		coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+id+"/interrupt", nil, nil), http.StatusAccepted)
		s.waitForState(id, "idle")
		waiting := s.queued(id)
		if len(waiting.Items) != 2 || waiting.Held != "stopped" {
			t.Fatalf("%s: after the stop %+v waits", provider, waiting)
		}
		coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+id+"/messages/"+waiting.Items[0].ID+"/send", nil, nil), http.StatusAccepted)
		s.hears(id, "three")
		if got := messages(s.timeline(id)); !slices.Equal(got, []string{"one", "two", "three"}) {
			t.Fatalf("%s: messages = %q", provider, got)
		}
	}
}

func TestAQueueSurvivesRestartsAndArrivesOnce(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	stop := s.startNode("workshop", computer)
	id := s.start("use Bash {\"command\":\"make\"}\nsay 0", target("workshop", "claude", computer.Folder("app")))[0].ID
	approval := s.pending(1)[0]
	var wanted []string
	for number := range 8 {
		text := fmt.Sprintf("say number %d", number+1)
		s.queue(id, fmt.Sprintf("queued-%d", number+1), text)
		wanted = append(wanted, text)
	}
	coretest.WantStatus(t, s.decide(approval.ID, "allow"), http.StatusOK)
	for pause := range 4 {
		time.Sleep(time.Duration(pause*40+20) * time.Millisecond)
		s.stopHub()
		time.Sleep(20 * time.Millisecond)
		s.startHub()
		if pause == 2 {
			stop()
			stop = s.startNode("workshop", computer)
		}
	}
	s.waitForAgents("workshop")
	until.True(t, "the queue is empty", func() bool {
		waiting := s.queued(id)
		if waiting.Held != "" {
			t.Fatalf("the queue is held: %s", waiting.Held)
		}
		return len(waiting.Items) == 0
	})
	until.True(t, "the last message is answered", func() bool { return slices.Contains(messages(s.timeline(id)), "number 8") })
	if got := prompts(s.timeline(id))[1:]; !slices.Equal(got, wanted) {
		t.Fatalf("the agent got %q, want %q", got, wanted)
	}
}
