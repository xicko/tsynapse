//go:build darwin || linux

package agents_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func (s *system) skills(nodeID string) agents.AgentSkillList {
	s.t.Helper()
	var list agents.AgentSkillList
	coretest.WantStatus(s.t, s.get("/agent-skills?nodeId="+nodeID, &list), http.StatusOK)
	return list
}

func TestTheOwnerChoosesTheSkillsOfCodex(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	workshop := agenttest.Install(t)
	workshop.Skill("tidy", "name: tidy", "description: Tidies up")
	workshop.Skill("secret-plan")
	s.startNode("workshop", workshop)
	folder := workshop.Folder("app")
	list := s.skills("workshop")
	if len(list.Items) != 2 || !list.Items[0].Enabled || !list.Items[1].Enabled || list.Items[1].About != "Tidies up" {
		t.Fatalf("the phone received %+v", list)
	}
	before := s.start("skills", target("workshop", "codex", folder))[0]
	s.hears(before.ID, "secret-plan tidy")
	choice := map[string]any{"enabled": map[string]bool{"secret-plan": false}}
	coretest.WantStatus(t, s.request(http.MethodPatch, "/agent-skills?nodeId=workshop", choice, nil), http.StatusNoContent)
	if items := s.skills("workshop").Items; items[0].Enabled || !items[1].Enabled {
		t.Fatalf("after the choice the phone received %+v", items)
	}
	after := s.start("skills", target("workshop", "codex", folder))[0]
	s.hears(after.ID, "tidy")
	var commands agents.AgentCommandList
	coretest.WantStatus(t, s.get("/agent-sessions/"+after.ID+"/commands", &commands), http.StatusOK)
	for name, want := range map[string]bool{"tidy": true, "secret-plan": false} {
		if slices.ContainsFunc(commands.Items, func(command agents.AgentCommand) bool { return command.Insert == "$"+name }) != want {
			t.Errorf("the commands are %+v", commands.Items)
		}
	}
	if strings.Contains(s.log.String(), "secret-plan") {
		t.Fatal("the log names a skill")
	}
}
