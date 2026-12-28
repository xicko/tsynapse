//go:build darwin || linux

package agents_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (s *system) stopTurn(id string) {
	s.t.Helper()
	coretest.WantStatus(s.t, s.request(http.MethodPost, "/agent-sessions/"+id+"/interrupt", nil, nil), http.StatusAccepted)
}

func TestAStopAfterTheTurnEndsWhatAHelperAsks(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	id := s.start("delegate\nsay one", target("workshop", "claude", computer.Folder("app")))[0].ID
	approval := s.pending(1)[0]
	until.True(t, "the turn is over", func() bool { return s.hasPushed("Finished on workshop") })
	s.waitForState(id, "waiting")
	s.queue(id, "queued-two", "say two")

	s.stopTurn(id)
	s.waitForState(id, "idle")
	coretest.WantStatus(t, s.decide(approval.ID, "allow"), http.StatusConflict)
	waiting := s.queued(id)
	if len(waiting.Items) != 1 || waiting.Held != "stopped" {
		t.Fatalf("after the stop %+v waits", waiting)
	}
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+id+"/messages/"+waiting.Items[0].ID+"/send", nil, nil), http.StatusAccepted)
	s.hears(id, "two")
	if got := messages(s.timeline(id)); !slices.Equal(got, []string{"one", "two"}) {
		t.Fatalf("messages = %q", got)
	}
}

func (s *system) hasPushed(text string) bool {
	return slices.ContainsFunc(s.current.Load().fixture.Push.Sent(), func(message core.Message) bool { return message.Body.String() == text })
}
