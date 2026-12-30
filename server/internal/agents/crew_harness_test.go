package agents

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	shopFolder  = "/work/app"
	atticFolder = "/home/me/app"
)

type crewBench struct {
	*bench
	manager AgentSession
	begun   *begunWorkers
	givers  giving
}

type begunWorkers struct {
	mutex    sync.Mutex
	requests []nodelink.AgentStart
	nodes    []string
}

func (w *begunWorkers) last(t *testing.T) (nodelink.AgentStart, string) {
	t.Helper()
	w.mutex.Lock()
	defer w.mutex.Unlock()
	if len(w.requests) == 0 {
		t.Fatal("no computer was asked to start a worker")
	}
	return w.requests[len(w.requests)-1], w.nodes[len(w.nodes)-1]
}

func newCrewBench(t *testing.T, also ...map[string]any) *crewBench {
	t.Helper()
	b := newBench(t)
	b.fixture.Devices.Items = append(b.fixture.Devices.Items, core.Device{ID: attic, Name: "attic.example.ts.net"})
	b.disks(map[string]disk{
		workshop: {shopFolder: repository(shopFolder, sharedAddress)},
		attic:    {atticFolder: repository(atticFolder, sharedAddress), "/home/me/other": repository("/home/me/other", "example.com/me/other")},
	})
	b.answerWith(nodelink.MethodAgentList, nodelink.AgentProviders{Providers: []nodelink.AgentProvider{{Name: "claude"}, {Name: "codex", Problem: "it is not logged in"}}}, nil)
	b.answerWith(nodelink.MethodAgentFolders, nodelink.AgentFolders{Folders: []nodelink.AgentFolder{{Path: "/home/me/other"}, {Path: atticFolder}}}, nil)
	b.answerWith(nodelink.MethodAgentBranches, nodelink.AgentBranches{Branches: []nodelink.AgentBranch{{Name: "feature"}, {Name: "main", Current: true}}}, nil)
	b.answerWith(nodelink.MethodAgentCrewRole, nil, nil)
	b.answerWith(nodelink.MethodAgentAdjust, nil, nil)
	begun := &begunWorkers{}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStartWorktree] = func(nodeID string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.AgentStart)
		begun.mutex.Lock()
		defer begun.mutex.Unlock()
		begun.requests, begun.nodes = append(begun.requests, request), append(begun.nodes, nodeID)
		folder := fmt.Sprintf("/work/.worktrees/%d", len(begun.requests))
		return nodelink.AgentStarted{Instance: instance, Worktree: &nodelink.AgentWorktree{Directory: folder, Branch: fmt.Sprintf("agent-%d", len(begun.requests))}}, nil
	}
	for _, nodeID := range []string{workshop, attic} {
		if err := b.link(t.Context(), nodeID, nodelink.MethodAgentSync, nodelink.AgentSync{Instance: instance, KnowsMessages: true, KnowsQueue: true}, nil); err != nil {
			t.Fatal(err)
		}
	}
	policy := map[string]any{"approvalPolicy": "edit"}
	manager := b.startAt(workshop, shopFolder, append([]map[string]any{policy}, also...)...)
	b.deliver(manager.ID, state(1, 1, stateWorking))
	made := &crewBench{bench: b, manager: manager, begun: begun}
	made.allowsWorkersOn(attic)
	return made
}

func (b *crewBench) allowsWorkersOn(nodeID string) {
	b.t.Helper()
	b.run("INSERT INTO nodes (id, name, version, os, arch, capabilities, connected_at) VALUES ($1, $1, '1', 'linux', 'amd64', '{agent}', now()) ON CONFLICT DO NOTHING", nodeID)
	b.run(`INSERT INTO agent_approval_rules (id, key, node_id, project_id, line, repository, main, folder, policy, made_by, made_at)
		SELECT gen_random_uuid(), 'workers ' || project_id || ' ' || $1::text, $1, project_id, '', '', '', '', '', 'phone', now()
		FROM agent_sessions WHERE id = $2 AND project_id IS NOT NULL`, nodeID, b.manager.ID)
}

func (b *crewBench) run(statement string, arguments ...any) {
	b.t.Helper()
	if _, err := b.fixture.Dependencies.Database.Exec(b.t.Context(), statement, arguments...); err != nil {
		b.t.Fatal(err)
	}
}

func (b *crewBench) use(nodeID string, session AgentSession, tool string, arguments any) nodelink.AgentCrewAnswer {
	b.t.Helper()
	encoded, err := json.Marshal(arguments)
	if err != nil {
		b.t.Fatal(err)
	}
	var answer nodelink.AgentCrewAnswer
	ask := nodelink.AgentCrewAsk{SessionID: session.ID, Run: b.runOf(session.ID), Tool: tool, Arguments: encoded}
	if err := b.link(b.t.Context(), nodeID, nodelink.MethodAgentCrew, ask, &answer); err != nil {
		b.t.Fatal(err)
	}
	return answer
}

func (b *crewBench) runOf(id string) int64 {
	b.t.Helper()
	var run int64
	if err := b.fixture.Dependencies.Database.QueryRow(b.t.Context(), "SELECT run FROM agent_sessions WHERE id = $1", id).Scan(&run); err != nil {
		b.t.Fatal(err)
	}
	return run
}

func (b *crewBench) manage(tool string, arguments any, parts ...string) string {
	b.t.Helper()
	answer := b.use(workshop, b.manager, tool, arguments)
	if answer.Failed {
		b.t.Fatalf("%s failed: %s", tool, answer.Text)
	}
	wantParts(b.t, answer.Text, parts...)
	return answer.Text
}

func (b *crewBench) refused(tool string, arguments any, parts ...string) {
	b.t.Helper()
	answer := b.use(workshop, b.manager, tool, arguments)
	if !answer.Failed {
		b.t.Fatalf("%s was done: %s", tool, answer.Text)
	}
	wantParts(b.t, answer.Text, parts...)
}

func wantParts(t *testing.T, text string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(text, part) {
			t.Fatalf("the text is\n%s\nand lacks %q", text, part)
		}
	}
}

func (b *crewBench) hired(computer, name string) AgentSession {
	b.t.Helper()
	b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: computer, Name: name, Task: "do " + name})
	return b.worker(name)
}

func (b *crewBench) worker(name string) AgentSession {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions?projectId=" + b.session(b.manager.ID).ProjectID)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	sessions := coretest.Decode[core.Page[AgentSession]](b.t, response.Body.Bytes()).Items
	index := slices.IndexFunc(sessions, func(session AgentSession) bool { return session.Title == name })
	if index < 0 {
		b.t.Fatalf("there is no session called %s", name)
	}
	return sessions[index]
}

func (b *crewBench) reports(nodeID string, session AgentSession, events ...nodelink.AgentEvent) {
	b.t.Helper()
	if err := b.link(b.t.Context(), nodeID, nodelink.MethodAgentEvents, nodelink.AgentEvents{SessionID: session.ID, Events: events}, nil); err != nil {
		b.t.Fatal(err)
	}
}

func (b *crewBench) finishes(session AgentSession, text string) {
	b.t.Helper()
	b.reports(session.NodeID, session, state(1, 1, stateWorking), said(2, text), state(3, 1, stateIdle))
}

func (b *crewBench) notes(which string) int {
	b.t.Helper()
	count := 0
	if err := b.fixture.Dependencies.Database.QueryRow(b.t.Context(), "SELECT count(*) FROM agent_crew_notes WHERE "+which).Scan(&count); err != nil {
		b.t.Fatal(err)
	}
	return count
}

func (b *crewBench) wantWaiting() {
	b.t.Helper()
	until.True(b.t, "the manager waits", func() bool {
		b.service.crew.mutex.Lock()
		defer b.service.crew.mutex.Unlock()
		return len(b.service.crew.bells) > 0
	})
}

func (b *crewBench) rests() {
	b.t.Helper()
	b.deliver(b.manager.ID, state(2, 1, stateIdle))
}

func (b *crewBench) tells() {
	b.t.Helper()
	if err := b.service.tellManagers(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *crewBench) sentTo(session AgentSession) []string {
	b.t.Helper()
	b.node.mutex.Lock()
	defer b.node.mutex.Unlock()
	var texts []string
	for _, sent := range b.node.sent {
		if sent.SessionID == session.ID {
			if strings.HasPrefix(sent.Text, newsOpening) && len(newsIn(sent.Text)) == 0 {
				b.t.Errorf("the app cannot show these news by worker: %q", sent.Text)
			}
			texts = append(texts, sent.Text)
		}
	}
	return texts
}
