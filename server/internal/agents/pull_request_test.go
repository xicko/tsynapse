package agents

import (
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestOnePullRequestIsReadThroughAComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	path := "/agent-projects/" + b.projectOnTwoComputers() + "/pull-requests/12"
	at := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	runs := []nodelink.AgentCheckRun{{Name: "test", State: "something new", URL: "javascript:alert(1)"}, {Name: "lint", State: "failed", URL: "https://ci.example.com/1"}}
	found := nodelink.AgentPullRequestRead{PullRequest: &nodelink.AgentWholePullRequest{
		AgentOpenPullRequest: nodelink.AgentOpenPullRequest{
			AgentPullRequest: nodelink.AgentPullRequest{Number: 12, Title: "Fix the cart", URL: "https://github.com/team/app/pull/12", State: "open", Base: "main"},
			Branch:           "fix/cart", ChangedAt: at,
		},
		Head: "abc", Fork: true, Files: 3, Body: "**Why:** it was empty.\x00", Runs: runs,
		Commits: []nodelink.AgentPullRequestCommit{{ID: "abc", Title: "Keep it", Author: "someone", At: at}},
		Remarks: []nodelink.AgentPullRequestRemark{{Author: "other", Review: "approved", Body: "Good", Lines: 2, URL: "https://github.com/team/app/pull/12#1", At: at}},

		CommitsInAll: 1, RemarksInAll: 1,
	}}
	asked := b.answerWith(nodelink.MethodAgentPullRequest, found, nil)
	response := b.phone.Get(path)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	wanted := AgentPullRequestAnswer{NodeID: "laptop", Directory: "/laptop/app", PullRequest: &AgentWholePullRequest{
		AgentOpenPullRequest: AgentOpenPullRequest{
			AgentPullRequest: AgentPullRequest{Number: 12, Title: "Fix the cart", URL: "https://github.com/team/app/pull/12", State: "open", Base: "main"},
			Branch:           "fix/cart", ChangedAt: at,
		},
		Head: "abc", Fork: true, Files: 3, Body: "**Why:** it was empty.",
		Runs:     []AgentCheckRun{{Name: "test", State: "running"}, {Name: "lint", State: "failed", URL: "https://ci.example.com/1"}},
		Commits:  []AgentPullRequestCommit{{ID: "abc", Title: "Keep it", Author: "someone", At: at}},
		Comments: []AgentPullRequestRemark{{Author: "other", Review: "approved", Body: "Good", Lines: 2, URL: "https://github.com/team/app/pull/12#1", At: at}},

		CommitsInAll: 1, CommentsInAll: 1,
	}}
	if shown := coretest.Decode[AgentPullRequestAnswer](t, response.Body.Bytes()); !reflect.DeepEqual(shown, wanted) {
		t.Fatalf("the phone received %+v with %+v", shown, shown.PullRequest)
	}
	if !slices.Equal(*asked, []any{nodelink.AgentPullRequestAsk{Directory: "/laptop/app", Number: 12}}) {
		t.Fatalf("the computer was asked %+v", *asked)
	}

	b.answerWith(nodelink.MethodAgentPullRequest, nil, nodelink.Errorf(nodelink.CodeNotFound, "there is none"))
	coretest.WantStatus(t, b.phone.Get(path).Code, http.StatusNotFound)
	b.answerWith(nodelink.MethodAgentPullRequest, nodelink.AgentPullRequestRead{Obstacle: "signed_out"}, nil)
	if shown := coretest.Decode[AgentPullRequestAnswer](t, b.phone.Get(path).Body.Bytes()); shown.Obstacle != "signed_out" || shown.PullRequest != nil {
		t.Fatalf("without a login the phone received %+v", shown)
	}
	coretest.WantStatus(t, b.phone.Get(strings.TrimSuffix(path, "12")+"0").Code, http.StatusUnprocessableEntity)
}

func TestTheFilesOfAPullRequestStayInsideTheLimits(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	path := "/agent-projects/" + b.projectOnTwoComputers() + "/pull-requests/12/files"
	files := []nodelink.AgentPullRequestFile{
		{AgentChange: nodelink.AgentChange{Kind: "move", Path: "new.go", From: "old.go", Added: 1, Diff: "@@ -1 +1 @@\n+one"}},
		{AgentChange: nodelink.AgentChange{Kind: "create", Path: "logo.png"}, Hidden: "binary"},
		{AgentChange: nodelink.AgentChange{Kind: "change", Path: "huge.json", Added: 2, Diff: strings.Repeat("+", fileDiffMax+1)}},
	}
	for number := range pullRequestListMax {
		files = append(files, nodelink.AgentPullRequestFile{AgentChange: nodelink.AgentChange{Kind: "change", Path: fmt.Sprintf("%d.go", number)}})
	}
	b.answerWith(nodelink.MethodAgentPullRequestFiles, nodelink.AgentPullRequestFiles{Items: files}, nil)
	response := b.phone.Get(path)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	shown := coretest.Decode[AgentPullRequestFiles](t, response.Body.Bytes())
	if len(shown.Items) != pullRequestListMax || shown.Items[0].From != "old.go" || shown.Items[1].Hidden != "binary" || shown.Items[2].Diff != "" || shown.Items[2].Omitted != 1 {
		t.Fatalf("the phone received %d files, first %+v", len(shown.Items), shown.Items[:3])
	}
}
