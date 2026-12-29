package agents

import (
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAManagerStartsAWorkerOnAnotherComputer(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	b.manage(nodelink.CrewListComputers, nil, "workshop (you work here): a worker can start there, in /work/app", "- attic: a worker can start there, in /home/me/app", "codex (not usable: it is not logged in)")
	said := b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "Attic", Name: "login page", Task: "Fix the login.\nThen push it."},
		"login page (", ") on attic", "a worktree from main on the new branch agent-1", "changes files on its own")
	request, nodeID := b.begun.last(t)
	if nodeID != attic || request.Directory != atticFolder || request.Crew != nodelink.CrewWorker || request.ApprovalPolicy != "edit" || *request.Worktree != (nodelink.AgentWorktreeWish{Name: "login page", From: "main"}) {
		t.Fatalf("%s started %+v with %+v", nodeID, request, request.Worktree)
	}
	if want := taskOpening + "\n\n> Fix the login.\n> Then push it."; request.Prompt != want {
		t.Fatalf("the worker was told %q, want %q", request.Prompt, want)
	}
	worker := b.worker("login page")
	if worker.Role != roleWorker || worker.BegunBy != begunByManager || worker.ProjectID != b.session(b.manager.ID).ProjectID || worker.CreatedBy != b.session(b.manager.ID).CreatedBy {
		t.Fatalf("the worker is %+v", worker)
	}
	project := b.onlyProject()
	b.wantManager(project.ID, b.manager.ID)
	if project.Workers.Total != 1 || len(project.Computers) != 2 {
		t.Fatalf("the project is %+v", project)
	}
	b.reports(attic, worker, nodelink.AgentEvent{Number: 1, Run: 1, Kind: kindPrompt, Text: request.Prompt})
	if first := b.events(worker.ID)[0]; first.Detail != managerPrompt {
		t.Fatalf("the task looks as if it came from %q", first.Detail)
	}
	handle := said[strings.Index(said, "(")+1 : strings.Index(said, ")")]
	b.manage(nodelink.CrewReadWorker, nodelink.CrewRead{Worker: handle}, "login page ("+handle+")", "It has not written anything yet.")
}

func TestTheRepositoryIsFoundOnAComputerWithoutSessions(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	if places := len(b.onlyProject().Computers); places != 1 {
		t.Fatalf("the project is on %d computers", places)
	}
	b.answerWith(nodelink.MethodAgentFolders, nodelink.AgentFolders{Folders: []nodelink.AgentFolder{{Path: "/home/me/other"}}}, nil)
	b.manage(nodelink.CrewListComputers, nil, "- attic: no worker can start there, because this repository is not on it")
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "x", Task: "x"}, "this repository is not on it")
	b.connected(workshop)
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "x", Task: "x"}, "no such computer")
}

func TestAWorkerNeverMayMoreThanItsManager(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct{ manager, setting, wanted, want string }{
		"the same as the manager":      {"edit", "", "", "edit"},
		"less on wish":                 {"edit", "", "ask", "ask"},
		"never more on wish":           {"ask", "", "auto", "ask"},
		"never more by the settings":   {"ask", "auto", "", "ask"},
		"less by the settings":         {"auto", "ask", "", "ask"},
		"the settings hold for a wish": {"auto", "ask", "edit", "ask"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newCrewBench(t, map[string]any{"approvalPolicy": test.manager})
			if test.setting != "" {
				b.fixture.Settings.Values.AgentPolicyExceptions = map[string]string{attic: test.setting}
			}
			b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "fix", Task: "fix it", Permissions: test.wanted})
			if request, _ := b.begun.last(t); request.ApprovalPolicy != test.want || b.worker("fix").ApprovalPolicy != test.want {
				t.Fatalf("the worker may %s, want %s", request.ApprovalPolicy, test.want)
			}
		})
	}
}

func TestAnAutoThatDoesNotHoldIsNotHandedOn(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t, map[string]any{"approvalPolicy": "auto"})
	b.deliver(b.manager.ID, nodelink.AgentEvent{Number: 2, Run: 1, Kind: "state", Acting: &nodelink.AgentActing{Policy: "ask", Because: nodelink.AgentModelHasNoAuto}})
	b.hired("attic", "fix")
	if request, _ := b.begun.last(t); request.ApprovalPolicy != "ask" {
		t.Fatalf("the worker may %s", request.ApprovalPolicy)
	}
}

func TestOnlyTheRightAgentUsesATool(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	worker := b.hired("attic", "fix")
	other := b.startAt(workshop, shopFolder)
	stranger := b.startAt(attic, "/home/me/other")
	reader := b.startAt(attic, "/home/me/other", map[string]any{"approvalPolicy": "read_only", "asManager": true})
	for name, test := range map[string]struct {
		nodeID  string
		session AgentSession
		tool    string
		want    error
	}{
		"a worker cannot stop":                 {attic, worker, nodelink.CrewStopWorker, errOnlyManager},
		"a manager is no worker":               {workshop, b.manager, nodelink.CrewMessageManager, errOnlyWorker},
		"another conversation has none":        {workshop, other, nodelink.CrewListWorkers, errNoTools},
		"another computer cannot speak for it": {attic, b.manager, nodelink.CrewListWorkers, errNoTools},
		"one that only reads has none":         {attic, reader, nodelink.CrewListWorkers, errNoTools},
		"an unknown tool":                      {workshop, b.manager, "delete_everything", errUnknownTool},
	} {
		if answer := b.use(test.nodeID, test.session, test.tool, map[string]any{"worker": "fix", "text": "hi"}); !answer.Failed || answer.Text != test.want.Error() {
			t.Errorf("%s: %+v, want %q", name, answer, test.want)
		}
	}
	b.organized(stranger.ID, map[string]any{"role": roleManager}, http.StatusOK)
	for _, named := range []string{worker.ID, "fix", b.manager.ID} {
		if answer := b.use(attic, stranger, nodelink.CrewStopWorker, nodelink.CrewStop{Worker: named}); !answer.Failed || !strings.Contains(answer.Text, "no such worker") {
			t.Fatalf("the manager of another project reached %s: %+v", named, answer)
		}
	}
	b.refused(nodelink.CrewReadWorker, nodelink.CrewRead{Worker: other.ID}, "no such worker")
	b.ends(b.manager.ID)
	if answer := b.use(workshop, b.manager, nodelink.CrewListWorkers, nil); !answer.Failed {
		t.Fatalf("a stopped manager still manages: %+v", answer)
	}
}

func TestAManagerThatPlansStartsNoWorker(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t, map[string]any{"planFirst": true})
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "x", Task: "x"}, "has not approved your plan")
	b.manage(nodelink.CrewListWorkers, nil, "no workers yet")
}

func TestAWorkerBeginsWhereItIsTold(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "one", Task: "x", Branch: "feature"}, "a worktree from feature")
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "two", Task: "x", Branch: "gone"}, "attic has no such branch. It has feature, main.")
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "two", Task: "x", Agent: "codex"}, "Codex cannot work on attic (not usable: it is not logged in)")
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "two", Task: "x", Agent: "other"}, "Agents: claude, codex")
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "two", Task: " "}, "Say what the worker has to do")
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "two", Task: "x", Permissions: "root"}, "read_only, ask, edit, auto")
	b.answerWith(nodelink.MethodAgentBranches, nodelink.AgentBranches{Obstacle: nodelink.ObstacleNoCommit}, nil)
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "two", Task: "x"}, "the repository has no commit yet")
	b.answerWith(nodelink.MethodAgentStartWorktree, nil, nodelink.Errorf(nodelink.CodeInvalid, "the model is not known"))
	b.answerWith(nodelink.MethodAgentBranches, nodelink.AgentBranches{Branches: []nodelink.AgentBranch{{Name: "main", Current: true}}}, nil)
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "two", Task: "x"}, "The worker did not start on attic: the model is not known.")
	b.rests()
	b.tells()
	if sent := b.sentTo(b.manager); len(sent) != 0 {
		t.Fatalf("the manager was told again: %q", sent)
	}
}

func TestWithoutGitOnlyOneWritesInAFolder(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	b.disks(map[string]disk{workshop: {"/notes": {Kind: nodelink.PlaceFolder, Main: "/notes"}}, attic: {}})
	b.manager = b.startAt(workshop, "/notes", map[string]any{"approvalPolicy": "edit"})
	b.manage(nodelink.CrewListComputers, nil, "It has no Git repository, so only one worker can change files there at a time", "- attic: no worker can start there")
	b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "workshop", Name: "write", Task: "x"}, "changes files on its own")
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "workshop", Name: "write too", Task: "x"}, "Another agent works in this folder")
	b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "workshop", Name: "look", Task: "x", Permissions: "read_only"}, "only reads")
	if worker := b.worker("look"); worker.Worktree != nil || worker.Role != roleWorker {
		t.Fatalf("the worker is %+v", worker)
	}
}

func TestTheRoleIsToldWhenItChanges(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	var mutex sync.Mutex
	var told []nodelink.AgentCrewRole
	b.fixture.Nodes.Handlers[nodelink.MethodAgentCrewRole] = func(_ string, parameters any) (any, error) {
		role, _ := parameters.(nodelink.AgentCrewRole)
		mutex.Lock()
		defer mutex.Unlock()
		told = append(told, role)
		return nil, nil
	}
	next := b.startAt(workshop, shopFolder)
	started := b.node.started
	if started[0].Crew != nodelink.CrewManager || started[1].Crew != nodelink.CrewNone {
		t.Fatalf("the agents started as %q and %q", started[0].Crew, started[1].Crew)
	}
	wants := func(want ...nodelink.AgentCrewRole) {
		t.Helper()
		told = nil
		for range 2 {
			if err := b.service.tellRoles(t.Context()); err != nil {
				t.Fatal(err)
			}
		}
		slices.SortFunc(told, func(left, right nodelink.AgentCrewRole) int { return strings.Compare(left.SessionID, right.SessionID) })
		if !slices.Equal(told, want) {
			t.Fatalf("the computer was told %+v, want %+v", told, want)
		}
	}
	wants()
	coretest.WantStatus(t, b.phone.Patch("/agent-projects/"+b.onlyProject().ID, map[string]any{"managerId": next.ID}).Code, http.StatusOK)
	wants(nodelink.AgentCrewRole{SessionID: b.manager.ID, Run: 1, Role: nodelink.CrewNone}, nodelink.AgentCrewRole{SessionID: next.ID, Run: 1, Role: nodelink.CrewManager})
	b.organized(b.manager.ID, map[string]any{"role": roleWorker}, http.StatusOK)
	wants(nodelink.AgentCrewRole{SessionID: b.manager.ID, Run: 1, Role: nodelink.CrewWorker})
}
