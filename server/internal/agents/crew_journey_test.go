//go:build darwin || linux

package agents_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
)

func (s *system) prompts(id, sender string) []string {
	s.t.Helper()
	var texts []string
	for _, event := range s.timeline(id) {
		if event.Kind == "prompt" && event.Detail == sender {
			texts = append(texts, event.Text)
		}
	}
	return texts
}

func (s *system) projects() []agents.AgentProject {
	s.t.Helper()
	var page core.Page[agents.AgentProject]
	coretest.WantStatus(s.t, s.get("/agent-projects", &page), http.StatusOK)
	return page.Items
}

func TestAManagerLeadsAWorkerOnAnotherComputer(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	s := newSystem(t)
	folders := map[string]string{}
	for _, name := range []string{"workshop", "attic"} {
		computer := agenttest.Install(t)
		folders[name] = computer.Repository("shop", nil)
		computer.Git(folders[name], "remote", "add", "origin", "https://git.example.com/me/shop.git")
		s.startNode(name, computer)
	}
	var started agents.AgentSessionList
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-sessions", map[string]any{
		"prompt": "crew list_computers {}", "approvalPolicy": "edit", "targets": []agents.AgentTarget{target("workshop", "claude", folders["workshop"])},
	}, &started), http.StatusCreated)
	manager := started.Items[0].ID
	s.waitForState(manager, "idle")
	answered := func(parts ...string) {
		t.Helper()
		until.True(t, "the manager is told "+strings.Join(parts, " and "), func() bool {
			return slices.ContainsFunc(messages(s.timeline(manager)), func(text string) bool {
				return !slices.ContainsFunc(parts, func(part string) bool { return !strings.Contains(text, part) })
			})
		})
	}
	answered("answered: ", "workshop", "attic")
	task := `crew message_manager {\"text\":\"which private colour?\"}\nsay private painting`
	coretest.WantStatus(t, s.say(manager, `crew start_worker {"computer":"attic","name":"paint","task":"`+task+`"}`), http.StatusAccepted)
	answered("answered: The owner has to allow workers of this project on attic first")
	var asked core.Page[agents.AgentApproval]
	coretest.WantStatus(t, s.get("/agent-approvals?status=pending", &asked), http.StatusOK)
	if len(asked.Items) != 1 || asked.Items[0].Worker == nil || asked.Items[0].Worker.NodeID != "attic" {
		t.Fatalf("the owner is asked %+v", asked.Items)
	}
	coretest.WantStatus(t, s.request(http.MethodPost, "/agent-approvals/"+asked.Items[0].ID+"/decision", map[string]any{"decision": "allow"}, nil), http.StatusOK)

	var worker agents.AgentSession
	until.True(t, "the project has a worker", func() bool {
		var page core.Page[agents.AgentSession]
		coretest.WantStatus(t, s.get("/agent-sessions?projectId="+s.projects()[0].ID, &page), http.StatusOK)
		index := slices.IndexFunc(page.Items, func(session agents.AgentSession) bool { return session.Role == "worker" })
		if index >= 0 {
			worker = page.Items[index]
		}
		return index >= 0
	})
	if worker.NodeID != "attic" || worker.BegunBy != "manager" || worker.Worktree == nil || worker.ApprovalPolicy != "edit" {
		t.Fatalf("the worker is %+v", worker)
	}
	until.True(t, "the manager hears its worker", func() bool {
		heard := strings.Join(s.prompts(manager, "crew"), "\n")
		return strings.Contains(heard, "\n> which private colour?") && strings.Contains(heard, "\n> private painting")
	})
	if project := s.projects(); len(project) != 1 || project[0].Manager == nil || project[0].Manager.ID != manager || len(project[0].Computers) != 2 {
		t.Fatalf("the projects are %+v", project)
	}
	coretest.WantStatus(t, s.say(manager, `crew message_worker {"worker":"paint","text":"say blue"}`), http.StatusAccepted)
	until.True(t, "the worker goes on", func() bool { return slices.Contains(messages(s.timeline(worker.ID)), "blue") })
	if told := s.prompts(worker.ID, "manager"); len(told) != 2 || !strings.HasSuffix(told[1], "\n> say blue") {
		t.Fatalf("the worker was told %q", told)
	}
	coretest.WantStatus(t, s.say(manager, `crew read_worker {"worker":"paint"}`), http.StatusAccepted)
	answered("> blue")
	coretest.WantStatus(t, s.say(manager, `crew stop_worker {"worker":"paint"}`), http.StatusAccepted)
	s.waitForState(worker.ID, "stopped")
	if strings.Contains(s.log.String(), "private") {
		t.Fatal("the log holds what agents wrote each other")
	}
}
