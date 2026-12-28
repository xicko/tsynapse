//go:build darwin || linux

package agents_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func TestAnAgentThatIsEndedWhileItAsksDoesNotGoOn(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	computer := agenttest.Install(t)
	s.startNode("workshop", computer)
	for _, provider := range []string{"claude", "codex"} {
		id := s.start("use Bash {\"command\":\"make\"}\nsay I found another way", target("workshop", provider, computer.Folder(provider)))[0].ID
		s.pending(1)
		coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions/"+id+"/stop", nil, nil), http.StatusAccepted)
		s.waitForState(id, "stopped")
		coretest.WantStatus(t, s.say(id, "say again"), http.StatusAccepted)
		s.hears(id, "again")
		if got := messages(s.timeline(id)); !slices.Equal(got, []string{"again"}) {
			t.Errorf("%s: messages = %q", provider, got)
		}
	}
}
