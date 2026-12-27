package agents

import (
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) pullRequests(projectID, query string) AgentPullRequestList {
	b.t.Helper()
	response := b.phone.Get("/agent-projects/" + projectID + "/pull-requests" + query)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentPullRequestList](b.t, response.Body.Bytes())
}

func (b *bench) projectOnTwoComputers() string {
	b.t.Helper()
	b.disks(map[string]disk{
		"laptop": {"/laptop/app": repository("/laptop/app", sharedAddress)},
		"studio": {"/studio/app": repository("/studio/app", sharedAddress)},
	})
	b.startAt("laptop", "/laptop/app")
	b.startAt("studio", "/studio/app")
	return b.onlyProject().ID
}

func (b *bench) tells(answers map[string]any) *[]string {
	var asked []string
	b.fixture.Nodes.Handlers[nodelink.MethodAgentPullRequests] = func(nodeID string, _ any) (any, error) {
		asked = append(asked, nodeID)
		if failure, isFailure := answers[nodeID].(error); isFailure {
			return nil, failure
		}
		return answers[nodeID], nil
	}
	return &asked
}

func TestTheComputerThatCanAsksForThePullRequests(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	projectID := b.projectOnTwoComputers()
	changedAt := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	one := nodelink.AgentOpenPullRequest{
		AgentPullRequest: nodelink.AgentPullRequest{Number: 12, Title: "Fix the cart", URL: "https://github.com/team/app/pull/12", State: "open", Base: "main", Passed: 3, Failed: -1},
		Branch:           "fix/cart", Author: "someone", ChangedAt: changedAt, Added: 20, Removed: -4,
	}
	elsewhere := one
	elsewhere.URL = "https://github.example.com/team/app/pull/13"
	asked := b.tells(map[string]any{
		"laptop": nodelink.AgentPullRequests{Obstacle: "signed_out"},
		"studio": nodelink.AgentPullRequests{Total: 9, Next: "next-page", Items: []nodelink.AgentOpenPullRequest{one, elsewhere}},
	})
	wanted := AgentPullRequestList{NodeID: "studio", Total: 9, NextCursor: "next-page", Items: []AgentOpenPullRequest{{
		AgentPullRequest: AgentPullRequest{Number: 12, Title: "Fix the cart", URL: one.URL, State: "open", Base: "main", Checks: AgentPullRequestChecks{Passed: 3}},
		Branch:           "fix/cart", Author: "someone", ChangedAt: changedAt, Added: 20,
	}}}
	if shown := b.pullRequests(projectID, ""); !reflect.DeepEqual(shown, wanted) {
		t.Fatalf("the phone received %+v", shown)
	}
	if !slices.Equal(*asked, []string{"laptop", "studio"}) {
		t.Fatalf("asked were %v", *asked)
	}
	if b.tableCount("Fix the cart") != 0 {
		t.Fatal("the hub stores a pull request")
	}
	parameters := b.answerWith(nodelink.MethodAgentPullRequests, nodelink.AgentPullRequests{}, nil)
	b.pullRequests(projectID, "?limit=5&cursor=next-page")
	if !slices.Equal(*parameters, []any{nodelink.AgentPullRequestsAsk{Directory: "/laptop/app", Limit: 5, After: "next-page"}}) {
		t.Fatalf("the next page was asked with %+v", *parameters)
	}
}

func TestTheObstacleThatIsTheEasiestToSolveIsShown(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	projectID := b.projectOnTwoComputers()
	older := nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown")
	for name, one := range map[string]struct {
		laptop, studio   any
		nodeID, obstacle string
	}{
		"a login before a program":     {nodelink.AgentPullRequests{Obstacle: "no_program"}, nodelink.AgentPullRequests{Obstacle: "signed_out"}, "studio", "signed_out"},
		"what passes before an update": {older, nodelink.AgentPullRequests{Obstacle: "unreachable"}, "studio", "unreachable"},
		"a late answer before a login": {nodelink.AgentPullRequests{Obstacle: "signed_out"}, nodelink.AgentPullRequests{Obstacle: "slow"}, "studio", "slow"},
		"an update before no computer": {older, nodelink.ErrDisconnected, "laptop", olderComputer},
		"a reason of a later version":  {nodelink.AgentPullRequests{Obstacle: "something new"}, nodelink.ErrDisconnected, "laptop", "unreachable"},
		"nobody is there":              {nodelink.ErrDisconnected, nodelink.ErrDisconnected, "", noComputer},
	} {
		b.tells(map[string]any{"laptop": one.laptop, "studio": one.studio})
		if shown := b.pullRequests(projectID, ""); shown.Obstacle != one.obstacle || shown.NodeID != one.nodeID || len(shown.Items) != 0 {
			t.Errorf("%s: the phone received %+v", name, shown)
		}
	}
	b.connected()
	if shown := b.pullRequests(projectID, ""); shown.Obstacle != noComputer {
		t.Errorf("without a computer the phone received %+v", shown)
	}
	coretest.WantStatus(t, b.phone.Get("/agent-projects/00000000-0000-7000-8000-000000000000/pull-requests").Code, http.StatusNotFound)
}
