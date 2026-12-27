//go:build darwin || linux

package agents_test

import (
	"net/http"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func TestOneYesCountsForEveryAgentOnTheChosenComputers(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	folders := map[string]string{}
	for _, name := range []string{"workshop", "attic"} {
		computer := agenttest.Install(t)
		s.startNode(name, computer)
		folder := computer.Repository("shop-on-"+name, map[string]string{"web/a.txt": "one\n"})
		computer.Git(folder, "remote", "add", "origin", "https://example.com/me/shop.git")
		folders[name] = filepath.Join(folder, "web")
	}
	script := "use Bash {\"command\":\"make\"}\nsay done"
	first := s.start(script, target("workshop", "claude", folders["workshop"]))[0].ID
	approval := s.pending(1)[0]
	wanted := agents.AgentApprovalCommand{Line: "make", Place: "shop", Folder: "web", Shared: true, Policy: "ask", Days: 90}
	if approval.Command == nil || *approval.Command != wanted {
		t.Fatalf("the owner is asked for %+v", approval.Command)
	}
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-approvals/"+approval.ID+"/decision", map[string]any{
		"decision": "allow", "always": map[string]any{"nodeIds": []string{"workshop", "attic"}},
	}, nil), http.StatusOK)
	s.waitForState(first, "idle")

	second := s.start(script, target("attic", "codex", folders["attic"]))[0].ID
	s.waitForState(second, "idle")
	if !agenttest.Used(t, folders["attic"], "Bash") {
		t.Fatal("the command did not run on the other computer")
	}
	s.pending(0)

	var rules agents.AgentApprovalRuleList
	coretest.WantStatus(t, s.get("/agent-approval-rules", &rules), http.StatusOK)
	if len(rules.Items) != 2 {
		t.Fatalf("the rules are %+v", rules.Items)
	}
	for _, rule := range rules.Items {
		if uses := map[string]int64{"workshop": 0, "attic": 1}; rule.Uses != uses[rule.NodeID] {
			t.Errorf("a rule is %+v", rule)
		}
		coretest.WantStatus(t, s.request(http.MethodDelete, "/agent-approval-rules/"+rule.ID, nil, nil), http.StatusNoContent)
	}
	s.start(script, target("attic", "codex", folders["attic"]))
	s.pending(1)
}
