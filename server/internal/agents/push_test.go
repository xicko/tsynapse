package agents

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) push(seen string) (int, []byte) {
	b.t.Helper()
	response := b.phone.Post("/unfinished-code/push", map[string]any{"nodeId": workshop, "folder": "/work/shop", "seen": seen})
	return response.Code, response.Body.Bytes()
}

func TestWorkIsPushedOnlyAfterAYes(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	told := nodelink.AgentPush{
		Address: "example.com/someone/shop", Branch: "unfinished/main-1a2b3c4d", Commits: 1, Files: []string{"secret-cart.txt"}, FileCount: 1,
		Omitted: []nodelink.PushOmitted{{Path: ".env", Reason: nodelink.OmittedSecret}, {Path: "a", Reason: "something new"}}, OmittedCount: 2, Seal: "this-work",
	}
	b.answerWith(nodelink.MethodAgentPush, told, nil)
	status, body := b.push("")
	coretest.WantStatus(t, status, http.StatusOK)
	wanted := UnfinishedCodePush{
		Address: "example.com/someone/shop", Branch: "unfinished/main-1a2b3c4d", Commits: 1, Files: []string{"secret-cart.txt"}, FileCount: 1,
		Omitted: []OmittedFromPush{{Path: ".env", Reason: nodelink.OmittedSecret}, {Path: "a", Reason: nodelink.OmittedLarge}}, OmittedCount: 2, Seal: "this-work",
	}
	if shown := coretest.Decode[UnfinishedCodePush](t, body); !reflect.DeepEqual(shown, wanted) {
		t.Fatalf("the phone received %+v, not %+v", shown, wanted)
	}
	if entries := b.fixture.Audit.Entries(); len(entries) != 0 {
		t.Fatalf("a question was recorded: %v", entries)
	}
	told.Pushed = true
	b.answerWith(nodelink.MethodAgentPush, told, nil)
	status, body = b.push("this-work")
	coretest.WantStatus(t, status, http.StatusOK)
	if shown := coretest.Decode[UnfinishedCodePush](t, body); !shown.Pushed {
		t.Fatalf("the phone received %+v", shown)
	}
	b.answerWith(nodelink.MethodAgentPush, nodelink.AgentPush{Obstacle: nodelink.PushRefused, Address: "example.com/someone/shop", Reason: "This place\nis full."}, nil)
	status, body = b.push("this-work")
	coretest.WantStatus(t, status, http.StatusConflict)
	if problem := coretest.Decode[huma.ErrorModel](t, body); problem.Detail != "The branch was refused by example.com/someone/shop: This place is full." {
		t.Fatalf("the phone reads %q", problem.Detail)
	}
	if entries := b.fixture.Audit.Entries(); !slices.Equal(entries, []coretest.AuditEntry{
		{Action: pushAction, Target: workshop, Outcome: core.Succeeded}, {Action: pushAction, Target: workshop, Outcome: core.Failed},
	}) {
		t.Fatalf("recorded were %v", entries)
	}
	if b.tableCount("secret-cart") != 0 {
		t.Error("the hub stores the names of files")
	}
}

func TestEachObstacleOfAPushHasItsSentence(t *testing.T) {
	t.Parallel()
	seen := map[string]string{}
	for _, obstacle := range []string{
		nodelink.ObstacleNoGit, nodelink.ObstacleSlow, nodelink.ObstacleAbove, nodelink.ObstacleUnreadable, nodelink.PushNoRemote, nodelink.PushOtherAddress,
		nodelink.PushAllSent, nodelink.PushSignedOut, nodelink.PushLoginWaits, nodelink.PushUnknownHost, nodelink.PushUnreachable, nodelink.PushRefused,
	} {
		sentence := whyNotPushed(nodelink.AgentPush{Obstacle: obstacle})
		if other, isTaken := seen[sentence]; isTaken || !strings.HasSuffix(sentence, ".") {
			t.Errorf("%s says %q, like %s", obstacle, sentence, other)
		}
		seen[sentence] = obstacle
	}
}
