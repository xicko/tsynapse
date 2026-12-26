//go:build darwin || linux

package agents_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func TestAPhoneReadsWhatEachTurnChanged(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	workshop := agenttest.Install(t)
	s.startNode("workshop", workshop)
	folder := workshop.Repository("app", map[string]string{"main.go": "package main\n"})
	id := s.start("run echo '// first-line' >> main.go", target("workshop", "claude", folder))[0].ID
	turnsAre := func(wanted int) agents.AgentTurnList {
		t.Helper()
		var list agents.AgentTurnList
		until.True(t, "the turn is over", func() bool {
			coretest.WantStatus(t, s.get("/agent-sessions/"+id+"/turns", &list), http.StatusOK)
			return len(list.Items) == wanted && list.Items[wanted-1].EndedAt != nil
		})
		return list
	}
	turnsAre(1)
	s.queue(id, "second-turn", "run echo '// second-line' >> main.go && echo hi > hidden-name.txt")
	list := turnsAre(2)
	if second := list.Items[1]; second.Number != 2 || second.Files != 2 || second.Added != 2 || !strings.HasPrefix(second.Prompt, "run echo '// second-line'") {
		t.Fatalf("the second turn is %+v", second)
	}
	for query, wanted := range map[string]string{"": "hidden-name.txt main.go", "?turn=1": "main.go", "?turn=2": "hidden-name.txt main.go", "?after=1": "hidden-name.txt main.go", "?after=2": ""} {
		var found agents.AgentFolderChanges
		coretest.WantStatus(t, s.get("/agent-sessions/"+id+"/changes"+query, &found), http.StatusOK)
		var paths []string
		for _, file := range found.Files {
			paths = append(paths, file.Path)
		}
		if strings.Join(paths, " ") != wanted || found.Since == nil {
			t.Errorf("%q gives %+v", query, found)
		}
	}
	var change agents.AgentChange
	coretest.WantStatus(t, s.get("/agent-sessions/"+id+"/changes/file?path=main.go&turn=2", &change), http.StatusOK)
	if change.Diff != "@@ -1,2 +1,3 @@\n package main\n // first-line\n+// second-line" {
		t.Fatalf("the phone received %+v", change)
	}
	coretest.WantStatus(t, s.get("/agent-sessions/"+id+"/changes?turn=9", nil), http.StatusNotFound)
	for _, private := range []string{"first-line", "second-line", "hidden-name", "main.go"} {
		if strings.Contains(s.log.String(), private) {
			t.Errorf("the log has %q", private)
		}
	}
}
