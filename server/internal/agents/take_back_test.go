package agents

import (
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) takeBack(id, state string) AgentTakeBack {
	b.t.Helper()
	path := "/agent-sessions/" + id + "/take-back"
	if state == "" {
		response := b.phone.Get(path)
		coretest.WantStatus(b.t, response.Code, http.StatusOK)
		return coretest.Decode[AgentTakeBack](b.t, response.Body.Bytes())
	}
	response := b.phone.Post(path, map[string]any{"state": state})
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentTakeBack](b.t, response.Body.Bytes())
}

func (b *bench) restingApart() string {
	b.t.Helper()
	b.makesWorktrees()
	id := b.start(apart())[0].ID
	event := state(1, 1, stateIdle)
	event.ResumeToken = "token"
	b.deliver(id, event)
	return id
}

func TestATurnIsTakenBackAfterALook(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.restingApart()
	began := time.Date(2026, 12, 26, 20, 0, 0, 0, time.UTC)
	var asked []nodelink.AgentTakeBackAsk
	b.fixture.Nodes.Handlers[nodelink.MethodAgentTakeBack] = func(_ string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.AgentTakeBackAsk)
		asked = append(asked, request)
		return nodelink.AgentTakeBack{
			Done: request.State == "2.a.b", State: "2.a.b", Turn: 2, Prompt: strings.Repeat("ä", turnPromptMax+1), Began: began,
			Changes: nodelink.AgentChanges{Files: []nodelink.AgentChangedFile{{Kind: "delete", Path: "a.go", Removed: 4}}, Removed: 4},
			Stays:   []nodelink.AgentStaying{{Path: "film.mp4", Reason: nodelink.StaysLarge}, {Path: "b.go", Reason: "a new reason"}},
			Arrived: 640, Commits: 2, Pushed: 1,
		}, nil
	}
	wanted := AgentTakeBack{
		State: "2.a.b", Turn: 2, Prompt: strings.Repeat("ä", turnPromptMax-1) + "…", BeganAt: &began,
		Files: []AgentChangedFile{{Kind: "delete", Path: "a.go", Removed: 4}}, Removed: 4,
		Stays:   []AgentStayingFile{{Path: "film.mp4", Reason: "large"}, {Path: "b.go", Reason: "in_the_way"}},
		Arrived: 640, Commits: 2, Pushed: 1,
	}
	if look := b.takeBack(id, ""); !reflect.DeepEqual(look, wanted) {
		t.Fatalf("the look is %+v", look)
	}
	if old := b.takeBack(id, "1.a.b"); !reflect.DeepEqual(old, wanted) {
		t.Fatalf("an old look gives %+v", old)
	}
	entry := coretest.AuditEntry{Action: takeBackAction, Target: id, Outcome: core.Succeeded}
	if slices.Contains(b.fixture.Audit.Entries(), entry) {
		t.Fatal("the audit log names a taking back that did not happen")
	}
	wanted.TakenBack = true
	if done := b.takeBack(id, "2.a.b"); !reflect.DeepEqual(done, wanted) {
		t.Fatalf("the taking back gives %+v", done)
	}
	if !slices.Contains(b.fixture.Audit.Entries(), entry) {
		t.Fatal("the audit log does not name the taking back")
	}
	if !reflect.DeepEqual(asked, []nodelink.AgentTakeBackAsk{{SessionID: id}, {SessionID: id, State: "1.a.b"}, {SessionID: id, State: "2.a.b"}}) {
		t.Fatalf("the node was asked %+v", asked)
	}
}

func TestATurnStaysWhereTakingItBackIsNotSafe(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.answerWith(nodelink.MethodAgentTakeBack, nodelink.AgentTakeBack{Done: true}, nil)
	resting := b.restingApart()
	working := b.start(apart())[0].ID
	for id, wanted := range map[string]string{working: "at_work", resting: "shared"} {
		for _, state := range []string{"", "2.a.b"} {
			if answer := b.takeBack(id, state); answer.Obstacle != wanted || answer.TakenBack {
				t.Errorf("instead of %s the answer is %+v", wanted, answer)
			}
		}
	}
	if len(*asked) != 0 {
		t.Fatalf("the node was asked %+v", *asked)
	}
	path := "/agent-sessions/" + uuid.NewString() + "/take-back"
	coretest.WantStatus(t, b.phone.Get(path).Code, http.StatusNotFound)
	coretest.WantStatus(t, b.phone.Post(path, map[string]any{"state": "1.a.b"}).Code, http.StatusNotFound)
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+resting+"/take-back", map[string]any{"state": ""}).Code, http.StatusUnprocessableEntity)
}

func TestAWorktreeMadeByHandCountsWhenNobodyElseIsThere(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.finishOne()
	asked := b.answerWith(nodelink.MethodAgentTakeBack, nodelink.AgentTakeBack{Done: true}, nil)
	if done := b.takeBack(id, "2.a.b"); !done.TakenBack {
		t.Fatalf("the taking back gives %+v", done)
	}
	other := b.restingApart()
	reads := map[string]any{"prompt": "look at it", "approvalPolicy": readOnlyPolicy, "targets": []map[string]any{target(workshop)}}
	coretest.WantStatus(t, b.phone.Post("/agent-sessions", reads).Code, http.StatusCreated)
	b.takeBack(id, "")
	coretest.WantStatus(t, b.phone.Patch("/agent-sessions/"+other, map[string]any{"archived": true}).Code, http.StatusOK)
	b.takeBack(id, "")
	folders := func(index int) []string {
		request, _ := (*asked)[index].(nodelink.AgentTakeBackAsk)
		if !request.AnyWorktree {
			t.Errorf("the node was asked %+v", request)
		}
		return request.Others
	}
	if alone, two, again := folders(0), folders(1), folders(2); len(alone) != 0 || len(two) != 1 || !strings.Contains(two[0], "worktree") || len(again) != 0 {
		t.Errorf("the node heard of the folders %q, %q and %q", alone, two, again)
	}
	for told, wanted := range map[string]string{nodelink.ObstacleMainFolder: "no_worktree", nodelink.ObstacleNotAlone: "not_alone"} {
		b.answerWith(nodelink.MethodAgentTakeBack, nodelink.AgentTakeBack{Obstacle: told}, nil)
		if answer := b.takeBack(id, ""); answer.Obstacle != wanted {
			t.Errorf("instead of %s the answer is %+v", wanted, answer)
		}
	}
	b.answerWith(nodelink.MethodAgentTakeBack, nodelink.AgentTakeBack{Obstacle: nodelink.ObstacleNoWorktree}, nil)
	response := b.phone.Get("/agent-sessions/" + id + "/take-back")
	coretest.WantStatus(t, response.Code, http.StatusConflict)
	if problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); problem.Type != "urn:tsynapse:"+olderNode || !strings.Contains(problem.Detail, "made by hand") {
		t.Fatalf("the problem is %+v", problem)
	}
}

func TestAnOlderComputerTakesNothingBack(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.restingApart()
	unknown := nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown")
	b.answerWith(nodelink.MethodAgentTakeBack, nil, unknown)
	b.answerWith(nodelink.MethodAgentTakeAllBack, nil, unknown)
	for path, wanted := range map[string]string{"/take-back": "take back a turn", "/take-all-back": "take back a whole session"} {
		response := b.phone.Get("/agent-sessions/" + id + path)
		coretest.WantStatus(t, response.Code, http.StatusConflict)
		if problem := coretest.Decode[huma.ErrorModel](t, response.Body.Bytes()); problem.Type != "urn:tsynapse:"+olderNode || !strings.Contains(problem.Detail, wanted) {
			t.Fatalf("the problem is %+v", problem)
		}
	}
}

func TestAWholeSessionIsTakenBackAfterALook(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.restingApart()
	b.answerWith(nodelink.MethodAgentTakeBack, nil, nodelink.Errorf(nodelink.CodeInternal, "only the last turn"))
	b.fixture.Nodes.Handlers[nodelink.MethodAgentTakeAllBack] = func(_ string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.AgentTakeBackAsk)
		return nodelink.AgentTakeBack{Done: request.State == "3.a.b", State: "3.a.b", Turn: 1}, nil
	}
	path := "/agent-sessions/" + id + "/take-all-back"
	response := b.phone.Get(path)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	look := coretest.Decode[AgentTakeBack](t, response.Body.Bytes())
	response = b.phone.Post(path, map[string]any{"state": look.State})
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if done := coretest.Decode[AgentTakeBack](t, response.Body.Bytes()); look.TakenBack || !done.TakenBack {
		t.Fatalf("the look gives %+v and the taking back %+v", look, done)
	}
	if !slices.Contains(b.fixture.Audit.Entries(), coretest.AuditEntry{Action: takeAllBackAction, Target: id, Outcome: core.Succeeded}) {
		t.Fatal("the audit log does not name the taking back")
	}
}
