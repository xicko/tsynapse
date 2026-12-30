//go:build darwin || linux

package agents_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/agents"
	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (s *system) onlyWorker() (agents.AgentSession, bool) {
	s.t.Helper()
	var page core.Page[agents.AgentSession]
	coretest.WantStatus(s.t, s.get("/agent-sessions", &page), http.StatusOK)
	workers := slices.DeleteFunc(page.Items, func(session agents.AgentSession) bool { return session.Role != "worker" })
	if len(workers) > 1 {
		s.t.Fatalf("the worker started %d times", len(workers))
	}
	if len(workers) == 0 {
		return agents.AgentSession{}, false
	}
	return workers[0], true
}

func TestAWorkerThatTheOwnerAllowedStartsOnceWhereverTheHubEnds(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	for name, isTaken := range map[string]bool{"before the worker starts": false, "after the worker started": true} {
		t.Run(name, func(t *testing.T) {
			s := newSystem(t)
			ending := &cut{stop: s.stopHub}
			s.adapt = func(executor node.Executor) node.Executor { return cutExecutor{executor, ending} }
			var folder string
			for _, name := range []string{"attic", "workshop"} {
				computer := agenttest.Install(t)
				folder = computer.Repository("shop", nil)
				computer.Git(folder, "remote", "add", "origin", "https://git.example.com/me/shop.git")
				s.startNode(name, computer)
			}
			restart := func() {
				s.startHub()
				s.waitForAgents("workshop")
				s.waitForAgents("attic")
			}
			manager := s.start(`crew start_worker {"computer":"attic","name":"paint","task":"say painted"}`, target("workshop", "claude", folder))[0].ID
			s.waitForState(manager, "idle")
			s.stopHub()
			restart()
			made := ending.arm(nodelink.MethodAgentStartWorktree, isTaken)
			coretest.WantStatus(t, s.decide(s.pending(1)[0].ID, "allow"), http.StatusOK)
			until.Received(t, made)
			restart()
			until.True(t, "the manager hears its worker", func() bool {
				return strings.Contains(strings.Join(s.prompts(manager, "crew"), "\n"), "\n> painted")
			})
			worker, isThere := s.onlyWorker()
			if !isThere || worker.NodeID != "attic" || worker.Worktree == nil || worker.Worktree.Directory == "" || !strings.HasPrefix(worker.Worktree.Branch, "agent-paint-") {
				t.Fatalf("the worker is %+v in %+v", worker, worker.Worktree)
			}
			if heard := strings.Join(s.prompts(manager, "crew"), "\n"); !strings.Contains(heard, "Its branch is "+worker.Worktree.Branch) {
				t.Fatalf("the manager heard %q", heard)
			}
		})
	}
}
