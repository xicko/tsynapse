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

func (b *bench) answerChanges(answer error) *[]nodelink.AgentAdjust {
	var asked []nodelink.AgentAdjust
	b.fixture.Nodes.Handlers[nodelink.MethodAgentAdjust] = func(_ string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.AgentAdjust)
		asked = append(asked, request)
		return nil, answer
	}
	return &asked
}

func (b *bench) answerWithEvent(number int64) {
	b.fixture.Nodes.Handlers[nodelink.MethodAgentAdjust] = func(string, any) (any, error) {
		return nodelink.AgentAdjusted{Event: number}, nil
	}
}

func (b *bench) changeTo(id string, wanted map[string]any) (int, AgentSession, huma.ErrorModel) {
	b.t.Helper()
	response := b.phone.Patch("/agent-sessions/"+id+"/settings", wanted)
	if response.Code != http.StatusOK {
		return response.Code, AgentSession{}, coretest.Decode[huma.ErrorModel](b.t, response.Body.Bytes())
	}
	return response.Code, coretest.Decode[AgentSession](b.t, response.Body.Bytes()), huma.ErrorModel{}
}

func TestTheSettingsOfASessionChange(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.answerChanges(nil)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, "idle"))
	status, changed, _ := b.changeTo(id, map[string]any{"model": "opus", "effort": "high", "approvalPolicy": "edit"})
	coretest.WantStatus(t, status, http.StatusOK)
	if changed.Model != "opus" || changed.Effort != "high" || changed.ApprovalPolicy != "edit" || changed.BegunPolicy != "ask" || changed.State != "idle" {
		t.Fatalf("the session is %+v", changed)
	}
	want := []nodelink.AgentAdjust{{SessionID: id, Run: 1, Model: "opus", Effort: "high", ApprovalPolicy: "edit"}}
	if !slices.Equal(*asked, want) {
		t.Fatalf("the node was asked %+v", *asked)
	}
	events := b.events(id)
	if last := events[len(events)-1]; last.Kind != "state" || last.Text != "idle" || last.Detail != "changed to opus, high effort, changes files on its own" {
		t.Fatalf("the timeline ends with %+v", last)
	}
	status, _, _ = b.changeTo(id, map[string]any{"model": "opus"})
	coretest.WantStatus(t, status, http.StatusOK)
	if len(*asked) != 1 || len(b.events(id)) != len(events) {
		t.Fatal("a change to what already is was passed on")
	}
	if entries := b.fixture.Audit.Entries(); !slices.ContainsFunc(entries, func(entry coretest.AuditEntry) bool {
		return entry.Action == settingsAction && entry.Target == id && entry.Outcome == core.Succeeded
	}) {
		t.Fatalf("the audit log has %+v", entries)
	}
}

func TestNewSettingsOutliveTheProgram(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answerChanges(nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running"))
	id := b.startOne().ID
	b.deliver(id, state(1, 1, "working"), state(2, 1, "failed"))
	status, _, _ := b.changeTo(id, map[string]any{"model": "opus", "effort": "low", "approvalPolicy": "read_only"})
	coretest.WantStatus(t, status, http.StatusOK)
	b.wantState(id, "failed")
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "go on"}).Code, http.StatusAccepted)
	last := b.node.started[len(b.node.started)-1]
	if last.Run != 2 || last.Model != "opus" || last.Effort != "low" || last.ApprovalPolicy != "read_only" {
		t.Fatalf("the next run started with %+v", last)
	}
}

func TestAChangeThatCannotBeMadeSaysWhy(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		answer error
		status int
		kind   string
	}{
		"an older node":     {nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"), http.StatusConflict, "urn:tsynapse:" + olderNode},
		"a working agent":   {nodelink.Errorf(nodelink.CodeUnavailable, "works"), http.StatusConflict, "urn:tsynapse:" + onlyAtRest},
		"a computer away":   {nodelink.ErrDisconnected, http.StatusServiceUnavailable, ""},
		"a name that is no": {nodelink.Errorf(nodelink.CodeInvalid, "the model name is not valid"), http.StatusUnprocessableEntity, ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.answerChanges(test.answer)
			id := b.startOne().ID
			b.deliver(id, state(1, 1, "working"))
			before := b.events(id)
			status, _, problem := b.changeTo(id, map[string]any{"approvalPolicy": "edit"})
			coretest.WantStatus(t, status, test.status)
			if test.kind != "" && problem.Type != test.kind {
				t.Fatalf("the problem is %+v", problem)
			}
			if session := b.session(id); session.ApprovalPolicy != "ask" || len(b.events(id)) != len(before) {
				t.Fatalf("the session changed all the same: %+v", session)
			}
		})
	}
	b := newBench(t)
	b.answerChanges(nil)
	id := b.startOne().ID
	b.deliver(id, nodelink.AgentEvent{Number: 1, Run: 1, Kind: "state", State: "failed"})
	status, _, _ := b.changeTo(id, map[string]any{"model": "opus"})
	coretest.WantStatus(t, status, http.StatusConflict)
	status, _, _ = b.changeTo("0190a1b2-0000-7000-8000-000000000000", map[string]any{"model": "opus"})
	coretest.WantStatus(t, status, http.StatusNotFound)
	for _, wrong := range []map[string]any{{"model": ""}, {"effort": "Very High"}, {"approvalPolicy": "everything"}} {
		status, _, _ = b.changeTo(id, wrong)
		coretest.WantStatus(t, status, http.StatusUnprocessableEntity)
	}
}

func TestTheSameStartIsKnownAfterAChange(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answerChanges(nil)
	start := func(effort string) (int, []AgentSession) {
		wanted := target(workshop)
		wanted["model"], wanted["effort"] = "haiku", effort
		response := b.laptop.Post("/agent-sessions", "Idempotency-Key: start-000001", map[string]any{"prompt": "fix it", "targets": []map[string]any{wanted}})
		return response.Code, coretest.Decode[AgentSessionList](t, response.Body.Bytes()).Items
	}
	_, first := start("low")
	if first[0].Effort != "low" || b.node.started[0].Effort != "low" {
		t.Fatalf("the agent started with %+v", b.node.started[0])
	}
	status, _, _ := b.changeTo(first[0].ID, map[string]any{"model": "opus", "effort": "high", "approvalPolicy": "edit"})
	coretest.WantStatus(t, status, http.StatusOK)
	status, again := start("low")
	coretest.WantStatus(t, status, http.StatusCreated)
	if len(again) != 1 || again[0].ID != first[0].ID {
		t.Fatalf("the same start made %+v", again)
	}
	status, _ = start("high")
	coretest.WantStatus(t, status, http.StatusConflict)
	status, _ = start("Very High")
	coretest.WantStatus(t, status, http.StatusUnprocessableEntity)
}

func TestTheRoomOfAConversationIsKept(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, "working"))
	before := len(b.events(id))
	room := func(number, used, size int64) nodelink.AgentEvent {
		return nodelink.AgentEvent{Number: number, Run: 1, Kind: "state", Room: &nodelink.AgentRoom{Used: used, Size: size}}
	}
	b.deliver(id, room(2, 50_000, 200_000), room(3, 1, 0), room(4, -1, 10))
	session := b.session(id)
	if session.Room == nil || *session.Room != (AgentRoom{Used: 50_000, Size: 200_000}) || session.State != "working" || len(b.events(id)) != before {
		t.Fatalf("the session is %+v", session)
	}
	if b.startOne().Room != nil {
		t.Fatal("a new session knows its room")
	}
}

func runs(number, run int64, model, effort string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: run, Kind: "state", Running: &nodelink.AgentRunning{Model: model, Effort: effort}}
}

func (b *bench) wantRunning(id, model, effort string) {
	b.t.Helper()
	if session := b.session(id); session.RunningModel != model || session.RunningEffort != effort {
		b.t.Fatalf("the session runs %q with %q, want %q with %q", session.RunningModel, session.RunningEffort, model, effort)
	}
}

func TestTheModelThatRunsIsKept(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answerChanges(nil)
	id := b.startOne().ID
	b.wantRunning(id, "", "")
	b.deliver(id, state(1, 1, "working"))
	before := len(b.events(id))
	b.deliver(id, runs(2, 1, "claude-fable-5-2", ""), runs(3, 1, "claude-opus-5-6", "xhigh"))
	b.wantRunning(id, "claude-opus-5-6", "xhigh")
	b.deliver(id, runs(4, 7, "claude-of-another-run", "low"), runs(5, 1, "", "low"), runs(6, 1, strings.Repeat("m", modelLimit+1), "low"))
	b.wantRunning(id, "claude-opus-5-6", "xhigh")
	if session := b.session(id); session.Model != "" || session.Effort != "" || session.State != "working" || len(b.events(id)) != before {
		t.Fatalf("the session is %+v", session)
	}
	for _, change := range []struct {
		wanted        map[string]any
		model, effort string
	}{
		{map[string]any{"approvalPolicy": "edit"}, "claude-opus-5-6", "xhigh"},
		{map[string]any{"effort": "low"}, "claude-opus-5-6", ""},
		{map[string]any{"model": "sonnet"}, "", ""},
	} {
		status, _, _ := b.changeTo(id, change.wanted)
		coretest.WantStatus(t, status, http.StatusOK)
		b.wantRunning(id, change.model, change.effort)
	}
	b.deliver(id, runs(7, 1, "claude-sonnet-5-6", "low"), state(8, 1, "stopped"))
	b.wantRunning(id, "claude-sonnet-5-6", "low")
	b.deliver(id, runs(9, 1, "claude-too-late", "low"))
	b.wantRunning(id, "claude-sonnet-5-6", "low")
}

func TestWhatAnAgentOffersIsPassedOn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentList] = func(string, any) (any, error) {
		return nodelink.AgentProviders{Providers: []nodelink.AgentProvider{
			{
				Name: "claude", Version: "2", Models: []nodelink.AgentModel{{ID: "opus", Name: "Opus", Efforts: []string{"low", ""}}},
				Efforts: []string{"low", "high"}, Offers: []string{nodelink.AgentOffersSettings}, Limits: []nodelink.AgentLimit{{Name: "5 hours", Used: 41.6}, {Name: "7 days", Used: 400}},
			},
			{Name: "codex", Version: "1"},
		}}, nil
	}
	response := b.phone.Get("/agent-providers")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	list := coretest.Decode[AgentProviderList](t, response.Body.Bytes()).Items
	if len(list) != 2 || list[1].Offers != nil || list[1].Efforts != nil || list[1].Limits != nil {
		t.Fatalf("the list is %+v", list)
	}
	rich := list[0]
	if !slices.Equal(rich.Efforts, []string{"low", "high"}) || !slices.Equal(rich.Offers, []string{"settings"}) || !slices.Equal(rich.Models[0].Efforts, []string{"low"}) {
		t.Fatalf("claude offers %+v", rich)
	}
	if !reflect.DeepEqual(rich.Limits, []AgentLimit{{Name: "5 hours", Used: 42}, {Name: "7 days", Used: 100}}) {
		t.Fatalf("the limits are %+v", rich.Limits)
	}
}

func TestCommandsAndFilesComeFromTheFolderOfTheSession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	var commandsOf nodelink.AgentCommandsWanted
	var filesOf nodelink.AgentFilesWanted
	commands, files := "/agent-sessions/"+id+"/commands", "/agent-sessions/"+id+"/files"
	coretest.WantStatus(t, b.choose(workshop, map[string]bool{"loud": false}), http.StatusNoContent)
	coretest.WantStatus(t, b.phone.Get(commands).Code, http.StatusServiceUnavailable)
	coretest.WantStatus(t, b.phone.Get(files).Code, http.StatusServiceUnavailable)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentCommands] = func(_ string, parameters any) (any, error) {
		commandsOf, _ = parameters.(nodelink.AgentCommandsWanted)
		return nodelink.AgentCommands{Commands: []nodelink.AgentCommand{{Name: "review", About: "Look\nat it", Insert: "/review"}, {Name: "empty"}}}, nil
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentFiles] = func(_ string, parameters any) (any, error) {
		filesOf, _ = parameters.(nodelink.AgentFilesWanted)
		return nodelink.AgentFiles{Files: []nodelink.AgentFile{{Path: "a.go", Insert: "@a.go"}, {Path: "b.go", Insert: "@b.go"}, {Path: "c.go", Insert: "@c.go"}}, Complete: true}, nil
	}
	response := b.phone.Get(commands)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if list := coretest.Decode[AgentCommandList](t, response.Body.Bytes()).Items; !slices.Equal(list, []AgentCommand{{Name: "review", About: "Look at it", Insert: "/review"}}) {
		t.Fatalf("the commands are %+v", list)
	}
	response = b.phone.Get(files + "?query=.go&limit=2")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if list := coretest.Decode[AgentFileList](t, response.Body.Bytes()); !list.Complete || !slices.Equal(list.Items, []AgentFile{{Path: "a.go", Insert: "@a.go"}, {Path: "b.go", Insert: "@b.go"}}) {
		t.Fatalf("the files are %+v", list)
	}
	if !reflect.DeepEqual(commandsOf, nodelink.AgentCommandsWanted{Provider: "claude", Directory: "/work/app", SkillsOff: []string{"loud"}}) || filesOf != (nodelink.AgentFilesWanted{Provider: "claude", Directory: "/work/app", Query: ".go", Limit: 2}) {
		t.Fatalf("the node was asked %+v and %+v", commandsOf, filesOf)
	}
	coretest.WantStatus(t, b.phone.Get("/agent-sessions/0190a1b2-0000-7000-8000-000000000000/files").Code, http.StatusNotFound)
	coretest.WantStatus(t, b.phone.Get("/agent-sessions/0190a1b2-0000-7000-8000-000000000000/commands").Code, http.StatusNotFound)
}

func TestCommandsAndFilesForTheFirstPromptComeFromTheChosenFolder(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	place := "?nodeId=" + workshop + "&provider=codex&directory=%2Fwork%2Fmy%20shop"
	coretest.WantStatus(t, b.choose(workshop, map[string]bool{"loud": false}), http.StatusNoContent)
	coretest.WantStatus(t, b.phone.Get("/agent-commands"+place).Code, http.StatusServiceUnavailable)
	coretest.WantStatus(t, b.phone.Get("/agent-files"+place).Code, http.StatusServiceUnavailable)
	b.fixture.Nodes.Handlers[nodelink.MethodAgentCommands] = func(nodeID string, parameters any) (any, error) {
		wanted := nodelink.AgentCommandsWanted{Provider: "codex", Directory: "/work/my shop", SkillsOff: []string{"loud"}}
		if nodeID != workshop || !reflect.DeepEqual(parameters, wanted) {
			t.Errorf("%s was asked for %+v", nodeID, parameters)
		}
		return nodelink.AgentCommands{Commands: []nodelink.AgentCommand{{Name: "review", Insert: "$review"}}}, nil
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentFiles] = func(nodeID string, parameters any) (any, error) {
		if wanted := (nodelink.AgentFilesWanted{Provider: "codex", Directory: "/work/my shop", Query: "a", Limit: 20}); nodeID != workshop || parameters != wanted {
			t.Errorf("%s was asked for %+v", nodeID, parameters)
		}
		return nodelink.AgentFiles{Files: []nodelink.AgentFile{{Path: "a.go", Insert: "a.go"}}, Complete: true}, nil
	}
	response := b.phone.Get("/agent-commands" + place)
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if list := coretest.Decode[AgentCommandList](t, response.Body.Bytes()).Items; !slices.Equal(list, []AgentCommand{{Name: "review", Insert: "$review"}}) {
		t.Fatalf("the commands are %+v", list)
	}
	response = b.phone.Get("/agent-files" + place + "&query=a")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	if list := coretest.Decode[AgentFileList](t, response.Body.Bytes()); !list.Complete || !slices.Equal(list.Items, []AgentFile{{Path: "a.go", Insert: "a.go"}}) {
		t.Fatalf("the files are %+v", list)
	}
	coretest.WantStatus(t, b.phone.Get("/agent-commands?nodeId="+workshop+"&provider=codex").Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.phone.Get("/agent-files?directory=%2Fwork").Code, http.StatusUnprocessableEntity)
}

func settled(number, run int64, policy string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: run, Kind: "state", Settings: &nodelink.AgentSettings{Model: "opus", ApprovalPolicy: policy}}
}

func TestTheLastSettingsOfTheAgentCount(t *testing.T) {
	t.Parallel()
	change := map[string]any{"model": "opus"}
	for name, test := range map[string]struct {
		answer    func(b *bench)
		delivered []nodelink.AgentEvent
		policy    string
		lines     int
	}{
		"the answer was lost":            {func(b *bench) { b.answerChanges(nodelink.ErrDisconnected) }, []nodelink.AgentEvent{settled(2, 1, "edit")}, "edit", 1},
		"the event comes after another":  {func(b *bench) { b.answerWithEvent(3) }, []nodelink.AgentEvent{settled(2, 1, "edit"), settled(3, 1, "ask")}, "ask", 1},
		"the program ended in between":   {func(b *bench) { b.answerChanges(nodelink.Errorf(nodelink.CodeNotFound, "ended")) }, []nodelink.AgentEvent{settled(2, 1, "edit")}, "ask", 1},
		"the event is of an earlier run": {func(b *bench) { b.answerChanges(nodelink.ErrDisconnected) }, []nodelink.AgentEvent{settled(2, 7, "edit")}, "ask", 0},
		"the policy is not known":        {func(b *bench) { b.answerChanges(nodelink.ErrDisconnected) }, []nodelink.AgentEvent{settled(2, 1, "everything")}, "ask", 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			test.answer(b)
			id := b.startOne().ID
			b.deliver(id, state(1, 1, "idle"))
			before := len(b.events(id))
			b.changeTo(id, change)
			b.deliver(id, test.delivered...)
			if session := b.session(id); session.ApprovalPolicy != test.policy {
				t.Fatalf("the session shows %+v", session)
			}
			if lines := b.events(id)[before:]; len(lines) != test.lines {
				t.Fatalf("the timeline has %+v", lines)
			}
		})
	}
}

func TestAnAgentThatPlansDoesNotBecomeReadOnly(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	asked := b.answerChanges(nil)
	response := b.laptop.Post("/agent-sessions", map[string]any{"prompt": "fix it", "targets": []map[string]any{target(workshop)}, "planFirst": true})
	id := coretest.Decode[AgentSessionList](t, response.Body.Bytes()).Items[0].ID
	b.deliver(id, state(1, 1, "working"))
	status, _, problem := b.changeTo(id, map[string]any{"approvalPolicy": "read_only"})
	coretest.WantStatus(t, status, http.StatusConflict)
	if len(*asked) != 0 || problem.Detail == "" {
		t.Fatalf("the node was asked %+v", *asked)
	}
	status, _, _ = b.changeTo(id, map[string]any{"approvalPolicy": "edit"})
	coretest.WantStatus(t, status, http.StatusOK)
}
