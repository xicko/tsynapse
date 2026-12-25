package agents

import (
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) branch(id string) AgentSessionBranch {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + id + "/branch")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentSessionBranch](b.t, response.Body.Bytes())
}

func TestTheBranchOfASessionComesFromItsNode(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	files := int64(2)
	found := nodelink.AgentBranchState{
		Name: "fix", Main: "main", Uncommitted: &files, Unpushed: 1,
		PullRequest: &nodelink.AgentPullRequest{
			Number: 12, Title: "Fix the cart", URL: "https://github.com/someone/shop/pull/12", State: "open", Review: "something new", Base: "main", Passed: 3, Failed: -1, Running: 2,
		},
	}
	asked := b.answerWith(nodelink.MethodAgentBranch, found, nil)
	wanted := AgentSessionBranch{
		Name: "fix", Main: "main", Uncommitted: &files, Unpushed: 1,
		PullRequest: &AgentPullRequest{
			Number: 12, Title: "Fix the cart", URL: "https://github.com/someone/shop/pull/12", State: "open", Base: "main", Checks: AgentPullRequestChecks{Passed: 3, Running: 2},
		},
	}
	if shown := b.branch(id); !reflect.DeepEqual(shown, wanted) {
		t.Fatalf("the phone received %+v with %+v", shown, shown.PullRequest)
	}
	if !slices.Equal(*asked, []any{nodelink.AgentBranchAsk{Directory: "/work/app"}}) {
		t.Fatalf("the node was asked %+v", *asked)
	}
	if b.tableCount("Fix the cart") != 0 {
		t.Fatal("the hub stores the pull request")
	}

	found.PullRequest.URL = "https://github.example.com/someone/shop/pull/12"
	b.answerWith(nodelink.MethodAgentBranch, found, nil)
	if shown := b.branch(id); shown.PullRequest != nil {
		t.Fatalf("a link to another place came through: %+v", shown.PullRequest)
	}
	b.answerWith(nodelink.MethodAgentBranch, nodelink.AgentBranchState{Name: "fix", Unknown: "signed_out"}, nil)
	if shown := b.branch(id); shown.Unknown != "signed_out" || shown.Uncommitted != nil {
		t.Fatalf("without a login the phone received %+v", shown)
	}
	b.answerWith(nodelink.MethodAgentBranch, nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"))
	response := b.phone.Get("/agent-sessions/" + id + "/branch")
	coretest.WantStatus(t, response.Code, http.StatusConflict)
	if problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); problem.Type != "urn:tsynapse:"+olderNode {
		t.Fatalf("an older node is a problem of the type %q", problem.Type)
	}
}

func TestTheBranchIsTheOneOfTheWorktree(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.makesWorktrees()
	id := b.start(apart())[0].ID
	asked := b.answerWith(nodelink.MethodAgentBranch, nodelink.AgentBranchState{Name: "agent-fix-12345678"}, nil)
	if shown := b.branch(id); shown.Name != "agent-fix-12345678" || !slices.Equal(*asked, []any{nodelink.AgentBranchAsk{Directory: apartFolder}}) {
		t.Fatalf("the phone received %+v after %+v", shown, *asked)
	}
	event := state(1, 1, stateIdle)
	event.ResumeToken = "token"
	b.deliver(id, event)
	b.answerWith(nodelink.MethodAgentRemoveWorktree, nodelink.AgentWorktreeLeft{Removed: true}, nil)
	if status, _ := b.removeWorktree(id, true); status != http.StatusOK {
		t.Fatalf("the worktree gave %d", status)
	}
	if shown := b.branch(id); shown.Obstacle != nodelink.ObstacleNoFolder || len(*asked) != 1 {
		t.Fatalf("without its worktree the session shows %+v after %d questions", shown, len(*asked))
	}
}
