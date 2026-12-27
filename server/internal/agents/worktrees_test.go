package agents

import (
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const apartFolder = "/work/.worktrees/fix-12345678"

func (b *bench) makesWorktrees() *[]nodelink.AgentStart {
	var asked []nodelink.AgentStart
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStartWorktree] = func(_ string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.AgentStart)
		asked = append(asked, request)
		return nodelink.AgentStarted{Instance: instance, Worktree: &nodelink.AgentWorktree{Directory: apartFolder, Branch: "agent-fix-12345678"}}, nil
	}
	return &asked
}

func apart() map[string]any {
	wanted := target(workshop)
	wanted["worktreeFrom"] = "main"
	return wanted
}

func (b *bench) removeWorktree(id string, force bool) (int, AgentWorktreeRemoval) {
	b.t.Helper()
	response := b.phone.Post("/agent-sessions/"+id+"/remove-worktree", map[string]any{"force": force})
	if response.Code != http.StatusOK {
		return response.Code, AgentWorktreeRemoval{}
	}
	return response.Code, coretest.Decode[AgentWorktreeRemoval](b.t, response.Body.Bytes())
}

func TestASessionInAWorktreeKeepsItsFolder(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.makesWorktrees()
	session := b.start(apart())[0]
	if session.Directory != "/work/app" || *session.Worktree != (AgentWorktree{From: "main", Directory: apartFolder, Branch: "agent-fix-12345678"}) {
		t.Fatalf("the session is %+v in %+v", session, session.Worktree)
	}
	if first := (*asked)[0]; first.Directory != "/work/app" || *first.Worktree != (nodelink.AgentWorktreeWish{Name: "claude in app", From: "main"}) {
		t.Fatalf("the node was asked for %+v with %+v", first, first.Worktree)
	}
	event := state(1, 1, stateIdle)
	event.ResumeToken = "token"
	b.deliver(session.ID, event, state(2, 1, stateStopped))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+session.ID+"/messages", map[string]any{"text": "go on"}).Code, http.StatusAccepted)
	if len(*asked) != 2 || (*asked)[1].Run != 2 || (*asked)[1].Worktree == nil {
		t.Fatalf("the second run was asked as %+v", *asked)
	}
	if plain := b.startOne(); plain.Worktree != nil {
		t.Fatalf("a session in the folder has the worktree %+v", plain.Worktree)
	}
}

func TestAnOlderNodeNeverWorksInTheFolderInstead(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answerWith(nodelink.MethodAgentStartWorktree, nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"))
	session := b.start(apart())[0]
	if session.State != stateFailed || session.Failure != errNoWorktrees.Error() || len(b.node.started) != 0 {
		t.Fatalf("the session is %s (%s), and the node started %+v", session.State, session.Failure, b.node.started)
	}
}

func TestTheSameStartWithAnotherBranchIsRefused(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.makesWorktrees()
	for index, one := range []struct {
		from   string
		status int
	}{{"main", http.StatusCreated}, {"main", http.StatusCreated}, {"side", http.StatusConflict}} {
		wanted := apart()
		wanted["worktreeFrom"] = one.from
		response := b.phone.Post("/agent-sessions", "Idempotency-Key: the-same-key", map[string]any{"prompt": "fix it", "targets": []any{wanted}})
		if response.Code != one.status || len(*asked) != 1 {
			t.Fatalf("start %d gave %d after %d starts on the node", index, response.Code, len(*asked))
		}
	}
}

func TestAWorktreeGoesOnlyWhenNothingIsLost(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.makesWorktrees()
	id := b.start(apart())[0].ID
	left := nodelink.AgentWorktreeLeft{Files: 2, Commits: 1, Ignored: []string{".env"}, IgnoredCount: 1}
	var asked []nodelink.AgentWorktreeRemoval
	b.fixture.Nodes.Handlers[nodelink.MethodAgentRemoveWorktree] = func(_ string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.AgentWorktreeRemoval)
		asked = append(asked, request)
		answer := left
		answer.Removed = !request.Look && request.Force
		return answer, nil
	}
	if status, _ := b.removeWorktree(id, true); status != http.StatusConflict || len(asked) != 0 {
		t.Fatalf("the worktree of a starting agent gave %d and asked %+v", status, asked)
	}
	event := state(1, 1, stateIdle)
	event.ResumeToken = "token"
	b.deliver(id, event)
	if status, removal := b.removeWorktree(id, false); status != http.StatusOK || !reflect.DeepEqual(removal, AgentWorktreeRemoval{Files: 2, Commits: 1, Ignored: []string{".env"}, IgnoredCount: 1}) {
		t.Fatalf("without a yes the answer is %d, %+v", status, removal)
	}
	b.wantState(id, stateIdle)
	if status, removal := b.removeWorktree(id, true); status != http.StatusOK || !removal.Removed {
		t.Fatalf("after a yes the answer is %d, %+v", status, removal)
	}
	if session := b.wantState(id, stateStopped); !session.Worktree.Removed || len(b.node.stops()) != 1 {
		t.Fatalf("the session has %+v after %d stops", session.Worktree, len(b.node.stops()))
	}
	wanted := []nodelink.AgentWorktreeRemoval{{SessionID: id, Look: true}, {SessionID: id, Look: true}, {SessionID: id, Force: true}}
	if !slices.Equal(asked, wanted) {
		t.Fatalf("the node was asked %+v", asked)
	}
	if !slices.Contains(b.fixture.Audit.Entries(), coretest.AuditEntry{Action: removeWorktreeAction, Target: id, Outcome: core.Succeeded}) {
		t.Fatal("the audit log does not name the removal")
	}
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "go on"}).Code, http.StatusConflict)
	if status, _ := b.removeWorktree(b.finishOne(), false); status != http.StatusConflict {
		t.Fatalf("a session without a worktree gave %d", status)
	}
	if status, _ := b.removeWorktree(uuid.NewString(), false); status != http.StatusNotFound {
		t.Fatalf("an unknown session gave %d", status)
	}
}

func TestAWorktreeWaitsForWhoReadsInIt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.judges(nil)
	b.makesWorktrees()
	b.linked(workshop)
	id := b.start(apart())[0].ID
	b.compared(id)
	b.deliver(id, said(1, "the parser is done"), state(2, 1, stateIdle))
	asked := b.answerWith(nodelink.MethodAgentRemoveWorktree, nodelink.AgentWorktreeLeft{Removed: true}, nil)
	refuses := func(reason error) {
		t.Helper()
		response := b.phone.Post("/agent-sessions/"+id+"/remove-worktree", map[string]any{"force": true})
		coretest.WantStatus(t, response.Code, http.StatusConflict)
		if problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); problem.Detail != reason.Error() || len(*asked) != 0 {
			t.Fatalf("the removal says %q after %d questions to the node", problem.Detail, len(*asked))
		}
	}

	events := b.events(id)
	answer := events[slices.IndexFunc(events, func(event AgentEvent) bool { return event.Text == "the parser is done" })].Sequence
	opinion := b.judging(id, "codex", map[string]any{"sequence": answer}).SessionID
	b.opines(opinion)
	refuses(errWorktreeJudged)
	b.deliver(opinion, said(3, "I agree."), state(4, 1, stateIdle))

	readsIn := func(folder string) string {
		t.Helper()
		place := target(workshop)
		place["directory"] = folder
		response := b.laptop.Post("/agent-sessions", map[string]any{"prompt": "read it", "approvalPolicy": readOnlyPolicy, "targets": []any{place}})
		coretest.WantStatus(t, response.Code, http.StatusCreated)
		return coretest.Decode[AgentSessionList](t, response.Body.Bytes()).Items[0].ID
	}
	reader := readsIn(apartFolder + "/server")
	refuses(errWorktreeShared)
	b.deliver(reader, state(1, 1, stateIdle))

	readsIn("/work")
	if status, removal := b.removeWorktree(id, true); status != http.StatusOK || !removal.Removed {
		t.Fatalf("after the readers the answer is %d, %+v", status, removal)
	}
}

func TestAnIgnoredFileAloneNeedsAYes(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.makesWorktrees()
	id := b.start(apart())[0].ID
	b.deliver(id, state(1, 1, stateIdle))
	asked := b.answerWith(nodelink.MethodAgentRemoveWorktree, nodelink.AgentWorktreeLeft{Ignored: []string{"private.key"}, IgnoredCount: 1}, nil)
	if status, removal := b.removeWorktree(id, false); status != http.StatusOK || removal.Removed || !slices.Equal(removal.Ignored, []string{"private.key"}) || len(*asked) != 1 {
		t.Fatalf("the answer is %d, %+v after %d questions", status, removal, len(*asked))
	}
	b.wantState(id, stateIdle)
	if b.tableCount("private.key") != 0 {
		t.Fatal("the hub stores the name of the file")
	}
}

func TestTheBranchesOfAFolderComeFromItsNode(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	at := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	path := "/agent-branches?" + url.Values{"nodeId": {workshop}, "directory": {"/work/my app"}}.Encode()
	asked := b.answerWith(nodelink.MethodAgentBranches, nodelink.AgentBranches{Branches: []nodelink.AgentBranch{{Name: "main", Current: true, ChangedAt: at}}}, nil)
	response := b.phone.Get(path)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if found := coretest.Decode[AgentBranchList](t, response.Body.Bytes()); !slices.Equal(found.Items, []AgentBranch{{Name: "main", Current: true, ChangedAt: at}}) || found.Obstacle != "" {
		t.Fatalf("the phone received %+v", found)
	}
	if !slices.Equal(*asked, []any{nodelink.AgentBranchesAsk{Directory: "/work/my app"}}) {
		t.Fatalf("the node was asked %+v", *asked)
	}
	b.answerWith(nodelink.MethodAgentBranches, nodelink.AgentBranches{Obstacle: "no_repository"}, nil)
	if found := coretest.Decode[AgentBranchList](t, b.phone.Get(path).Body.Bytes()); found.Obstacle != "no_repository" || found.Items == nil {
		t.Fatalf("a plain folder gives %+v", found)
	}
	b.answerWith(nodelink.MethodAgentBranches, nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"))
	response = b.phone.Get(path)
	coretest.WantStatus(t, response.Code, http.StatusConflict)
	if problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); problem.Type != "urn:tsynapse:"+olderNode {
		t.Fatalf("an older node is a problem of the type %q", problem.Type)
	}
}
