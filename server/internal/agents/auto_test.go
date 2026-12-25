package agents

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func acting(number, run int64, policy, because string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: run, Kind: "state", Acting: &nodelink.AgentActing{Policy: policy, Because: because}}
}

func codexIn(nodeID string) map[string]any {
	wanted := target(nodeID)
	wanted["provider"] = "codex"
	return wanted
}

func (b *bench) startAuto() string {
	b.t.Helper()
	b.fixture.Settings.Values.AgentPolicies = map[string]string{"claude": autoPolicy}
	b.fixture.Dependencies.Config.AllowedLogins = []string{phone.Login, coretest.Caller.Login}
	b.serve()
	b.linked(workshop)
	return b.startOne().ID
}

func (b *bench) knowsNoAuto() {
	b.node.mutex.Lock()
	defer b.node.mutex.Unlock()
	b.node.startErr = func(string) error {
		if last := b.node.started[len(b.node.started)-1]; last.ApprovalPolicy == autoPolicy {
			return nodelink.Errorf(nodelink.CodeInvalid, unknownPolicy)
		}
		return nil
	}
}

func (b *bench) wantActing(id, policy, because string) {
	b.t.Helper()
	if session := b.session(id); session.ApprovalPolicy != autoPolicy || session.RunningPolicy != policy || session.WithoutAuto != because {
		b.t.Fatalf("the session is meant to be %s and runs with %q because of %q", session.ApprovalPolicy, session.RunningPolicy, session.WithoutAuto)
	}
}

func TestNewSessionsTakeThePolicyOfTheSettings(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	first := b.start(target(workshop), codexIn(workshop))
	b.fixture.Settings.Values.AgentPolicies = map[string]string{"claude": autoPolicy}
	b.fixture.Settings.Values.AgentPolicyExceptions = map[string]string{attic: readOnlyPolicy}
	var got []string
	for _, session := range b.start(target(workshop), codexIn(workshop), target(attic), codexIn(attic)) {
		got = append(got, session.ApprovalPolicy+" "+session.BegunPolicy)
	}
	if want := []string{"auto auto", "ask ask", "read_only read_only", "read_only read_only"}; !slices.Equal(got, want) {
		t.Fatalf("the new sessions got %q", got)
	}
	for _, session := range first {
		if kept := b.session(session.ID); kept.ApprovalPolicy != askPolicy {
			t.Fatalf("an existing session changed to %s", kept.ApprovalPolicy)
		}
	}
	response := b.phone.Post("/agent-sessions", map[string]any{"prompt": "fix it", "approvalPolicy": "ask", "targets": []map[string]any{target(workshop)}})
	coretest.WantStatus(t, response.Code, http.StatusCreated)
	if last := b.wantStarts(7); last.ApprovalPolicy != askPolicy {
		t.Fatalf("the chosen policy lost against the settings: %+v", last)
	}
}

func TestTheSameStartIsKnownAfterTheSettingsChanged(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	start := func(change map[string]any) (int, []AgentSession) {
		wanted := map[string]any{"prompt": "fix it", "targets": []map[string]any{target(workshop)}}
		for name, value := range change {
			wanted[name] = value
		}
		response := b.laptop.Post("/agent-sessions", "Idempotency-Key: start-000002", wanted)
		return response.Code, coretest.Decode[AgentSessionList](t, response.Body.Bytes()).Items
	}
	_, first := start(nil)
	b.fixture.Settings.Values.AgentPolicies = map[string]string{"claude": autoPolicy}
	status, again := start(nil)
	coretest.WantStatus(t, status, http.StatusCreated)
	if len(again) != 1 || again[0].ID != first[0].ID || again[0].ApprovalPolicy != askPolicy {
		t.Fatalf("the same start made %+v", again)
	}
	status, _ = start(map[string]any{"approvalPolicy": "auto"})
	coretest.WantStatus(t, status, http.StatusConflict)
}

func TestAPlanNeedsMoreThanReading(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Settings.Values.AgentPolicyExceptions = map[string]string{attic: readOnlyPolicy}
	wanted := map[string]any{"prompt": "fix it", "planFirst": true, "targets": []map[string]any{target(attic)}}
	if status := b.laptop.Post("/agent-sessions", wanted).Code; status < http.StatusBadRequest || status >= http.StatusInternalServerError {
		t.Fatalf("a plan that nothing can follow was taken with %d", status)
	}
	if len(b.starts()) > 0 {
		t.Fatal("the agent started")
	}
}

func TestASessionSaysWhatRunsInsteadOfAuto(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answerChanges(nil)
	id := b.startAuto()
	b.deliver(id, state(1, 1, "working"), acting(2, 1, autoPolicy, ""))
	b.wantActing(id, "", "")
	before := len(b.events(id))
	b.deliver(id, acting(3, 1, askPolicy, nodelink.AgentModelHasNoAuto), acting(4, 1, askPolicy, nodelink.AgentModelHasNoAuto))
	b.wantActing(id, askPolicy, "model")
	b.deliver(id, acting(5, 1, "everything", "x"))
	b.wantActing(id, askPolicy, "model")
	b.deliver(id, acting(6, 1, "edit", "a word from a later version"))
	b.wantActing(id, "edit", nodelink.AgentRefusesAuto)
	b.deliver(id, acting(7, 1, autoPolicy, ""))
	b.wantActing(id, "", "")
	var lines []string
	for _, event := range b.events(id)[before:] {
		lines = append(lines, event.Detail)
	}
	want := []string{
		"asks first, because this model has no Auto",
		"changes files on its own, because the agent offers no Auto here at the moment",
		againInAuto,
	}
	if !slices.Equal(lines, want) {
		t.Fatalf("the timeline says %q", lines)
	}
	b.deliver(id, acting(8, 1, askPolicy, nodelink.AgentModelHasNoAuto))
	if status, changed, _ := b.changeTo(id, map[string]any{"approvalPolicy": "ask"}); status != http.StatusOK || changed.RunningPolicy != "" || changed.WithoutAuto != "" {
		t.Fatalf("a session that is meant to ask is %+v", changed)
	}
}

func TestWhatAnAgentStopsIsALineOfItsTimeline(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startAuto()
	b.deliver(id, state(1, 1, "working"), nodelink.AgentEvent{Number: 2, Run: 1, Kind: "state", Detail: "stopped by Claude Code: it cannot be undone"})
	if last := b.lastEvent(id); last.Kind != "state" || last.Tool != "" || last.Detail != "stopped by Claude Code: it cannot be undone" {
		t.Fatalf("the timeline ends with %+v", last)
	}
	if pushed := b.pushed(); len(pushed) > 0 || len(b.approvals("")) > 0 {
		t.Fatalf("a stopped action reached the phone as %q", pushed)
	}
}

func TestAnOlderComputerAsksUntilItsUpdate(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.knowsNoAuto()
	id := b.startAuto()
	if starts := b.starts(); len(starts) != 2 || starts[0].ApprovalPolicy != autoPolicy || starts[1].ApprovalPolicy != askPolicy {
		t.Fatalf("the computer was asked for %+v", starts)
	}
	b.wantActing(id, askPolicy, computerHasNoAuto)
	if last := b.lastEvent(id); !strings.Contains(last.Detail, "tsyn on this computer needs an update") {
		t.Fatalf("the timeline ends with %+v", last)
	}
	told := nodelink.AgentEvent{Number: 2, Run: 1, Kind: "state", Settings: &nodelink.AgentSettings{Model: "opus", ApprovalPolicy: askPolicy}}
	b.deliver(id, state(1, 1, "idle"), told)
	b.wantActing(id, askPolicy, computerHasNoAuto)

	var asked []nodelink.AgentAdjust
	b.fixture.Nodes.Handlers[nodelink.MethodAgentAdjust] = func(_ string, parameters any) (any, error) {
		request, _ := parameters.(nodelink.AgentAdjust)
		asked = append(asked, request)
		if request.ApprovalPolicy == autoPolicy {
			return nil, nodelink.Errorf(nodelink.CodeInvalid, unknownPolicy)
		}
		return nodelink.AgentAdjusted{Event: 3}, nil
	}
	status, _, _ := b.changeTo(id, map[string]any{"effort": "high"})
	coretest.WantStatus(t, status, http.StatusOK)
	if len(asked) != 2 || asked[1].ApprovalPolicy != askPolicy || asked[1].Effort != "high" {
		t.Fatalf("the computer was asked to change to %+v", asked)
	}
	b.wantActing(id, askPolicy, computerHasNoAuto)

	b.node.mutex.Lock()
	b.node.startErr = nil
	b.node.mutex.Unlock()
	told = nodelink.AgentEvent{Number: 3, Run: 1, Kind: "state", Settings: &nodelink.AgentSettings{Model: "opus", Effort: "high", ApprovalPolicy: askPolicy}}
	b.deliver(id, told, state(4, 1, "stopped"))
	b.wantActing(id, askPolicy, computerHasNoAuto)
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "go on"}).Code, http.StatusAccepted)
	if last := b.wantStarts(3); last.Run != 2 || last.ApprovalPolicy != autoPolicy {
		t.Fatalf("after the update the agent started with %+v", last)
	}
	b.deliver(id, state(5, 2, "working"), acting(6, 2, autoPolicy, ""))
	b.wantActing(id, "", "")
}

func TestAnOlderComputerRefusesAChangeToAuto(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.answerChanges(nodelink.Errorf(nodelink.CodeInvalid, unknownPolicy))
	id := b.idle()
	status, _, problem := b.changeTo(id, map[string]any{"approvalPolicy": "auto"})
	coretest.WantStatus(t, status, http.StatusConflict)
	if problem.Type != "urn:tsynapse:"+olderNode || !strings.Contains(problem.Detail, "Auto") {
		t.Fatalf("the problem is %+v", problem)
	}
	if session := b.session(id); session.ApprovalPolicy != askPolicy {
		t.Fatalf("the session is %+v", session)
	}
}

func TestAutoOutlivesARestart(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startAuto()
	b.deliver(id, state(1, 1, "working"))
	b.fixture.Settings.Values.AgentPolicies = nil
	b.deliver(id, interrupted(2, 1, b.clock.read()))
	b.comesBack()
	b.goOn()
	if last := b.wantStarts(2); last.Run != 2 || last.ApprovalPolicy != autoPolicy {
		t.Fatalf("the agent went on with %+v", last)
	}
}
