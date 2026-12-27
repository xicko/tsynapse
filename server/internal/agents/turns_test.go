package agents

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheTurnsOfASessionComeFromItsNode(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	since := time.Date(2026, 12, 24, 10, 0, 0, 0, time.UTC)
	asked := b.answerWith(nodelink.MethodAgentTurns, nodelink.AgentTurns{Since: since, Apart: true, Turns: []nodelink.AgentTurn{
		{Number: 1, Last: 2, Prompt: "secret words", Began: since, Ended: since.Add(time.Minute), Files: 3, Added: 4, Removed: 5},
		{Number: 3, Prompt: strings.Repeat("ä", turnPromptMax+1), Began: since.Add(time.Hour)},
	}}, nil)
	response := b.phone.Get("/agent-sessions/" + id + "/turns")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if kept := response.Header().Get("Cache-Control"); kept != "no-store" {
		t.Fatalf("the answer may be kept: %q", kept)
	}
	found := coretest.Decode[AgentTurnList](t, response.Body.Bytes())
	if len(found.Items) != 2 || !found.Since.Equal(since) || !found.Apart {
		t.Fatalf("the phone received %+v", found)
	}
	first, second := found.Items[0], found.Items[1]
	if first.Number != 1 || first.Last != 2 || first.Prompt != "secret words" || !first.EndedAt.Equal(since.Add(time.Minute)) || first.Files != 3 || first.Added != 4 || first.Removed != 5 {
		t.Errorf("the first turn is %+v", first)
	}
	if second.Last != 3 || second.EndedAt != nil || len([]rune(second.Prompt)) != turnPromptMax {
		t.Errorf("the second turn is %+v", second)
	}
	if !slices.Equal(*asked, []any{nodelink.AgentTurnsAsk{SessionID: id}}) {
		t.Fatalf("the node was asked %+v", *asked)
	}
	if b.tableCount("secret words") != 0 {
		t.Error("the hub stores the turns")
	}
}

func TestTheChangesOfOneTurnAreAskedApart(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	everything := b.answerWith(nodelink.MethodAgentChanges, nodelink.AgentChanges{}, nil)
	turns := b.answerWith(nodelink.MethodAgentTurnChanges, nodelink.AgentChanges{Files: []nodelink.AgentChangedFile{{Kind: "change", Path: "a.go"}}}, nil)
	files := b.answerWith(nodelink.MethodAgentTurnDiff, nodelink.AgentChange{Kind: "change", Diff: "@@ -1 +1 @@\n-a\n+b"}, nil)
	for _, query := range []string{"", "?turn=3", "?after=2"} {
		response := b.phone.Get("/agent-sessions/" + id + "/changes" + query)
		coretest.WantStatus(t, response.Code, http.StatusOK)
		if found := coretest.Decode[AgentFolderChanges](t, response.Body.Bytes()); (len(found.Files) == 1) != (query != "") {
			t.Errorf("%q gives %+v", query, found)
		}
	}
	response := b.phone.Get("/agent-sessions/" + id + "/changes/file?path=a.go&from=b.go&turn=3")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if change := coretest.Decode[AgentChange](t, response.Body.Bytes()); change.Diff != "@@ -1 +1 @@\n-a\n+b" || change.Path != "a.go" {
		t.Errorf("the phone received %+v", change)
	}
	if len(*everything) != 1 {
		t.Errorf("the node was asked for everything %d times", len(*everything))
	}
	if !slices.Equal(*turns, []any{
		nodelink.AgentTurnChangesAsk{SessionID: id, AgentSpan: nodelink.AgentSpan{Turn: 3}},
		nodelink.AgentTurnChangesAsk{SessionID: id, AgentSpan: nodelink.AgentSpan{After: 2}},
	}) {
		t.Errorf("the node was asked %+v", *turns)
	}
	if !slices.Equal(*files, []any{nodelink.AgentTurnDiff{
		AgentDiff: nodelink.AgentDiff{SessionID: id, Path: "a.go", From: "b.go"}, AgentSpan: nodelink.AgentSpan{Turn: 3},
	}}) {
		t.Errorf("the node was asked %+v", *files)
	}
	for _, query := range []string{"?turn=1&after=1", "?turn=-1", "?after=x"} {
		coretest.WantStatus(t, b.phone.Get("/agent-sessions/"+id+"/changes"+query).Code, http.StatusUnprocessableEntity)
	}
}

func TestAnOlderComputerKnowsNoTurns(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	for _, method := range []string{nodelink.MethodAgentTurns, nodelink.MethodAgentTurnChanges, nodelink.MethodAgentTurnDiff} {
		b.answerWith(method, nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"))
	}
	for _, path := range []string{"/turns", "/changes?turn=1", "/changes/file?path=a.go&after=1"} {
		response := b.phone.Get("/agent-sessions/" + id + path)
		coretest.WantStatus(t, response.Code, http.StatusConflict)
		if problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); problem.Type != "urn:tsynapse:"+olderNode || !strings.Contains(problem.Detail, "a single turn") {
			t.Errorf("%s gives %+v", path, problem)
		}
	}
}
