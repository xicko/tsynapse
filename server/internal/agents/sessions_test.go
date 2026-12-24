package agents

import (
	"context"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestOneRequestStartsTheSamePromptOnManyComputers(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.node.startErr = func(nodeID string) error {
		switch nodeID {
		case attic:
			return nodelink.ErrDisconnected
		case "n9":
			return nodelink.Errorf(nodelink.CodeForbidden, "/work/app is outside the folders where agents may work")
		case "n10":
			return context.DeadlineExceeded
		}
		return nil
	}
	sessions := b.start(target(workshop), target(attic), target("n9"), target("n10"))
	want := []struct{ node, state, failure string }{
		{workshop, stateStarting, ""},
		{attic, stateFailed, "the computer is not connected"},
		{"n9", stateFailed, "/work/app is outside the folders where agents may work"},
		{"n10", stateFailed, "the computer did not answer in time"},
	}
	for index, session := range sessions {
		if session.NodeID != want[index].node || session.State != want[index].state || session.Failure != want[index].failure {
			t.Errorf("session %d is %+v, want %+v", index, session, want[index])
		}
		if session.GroupID == "" || session.GroupID != sessions[0].GroupID || session.Prompt != "fix the private bug" || session.CreatedBy != coretest.Caller.DeviceID {
			t.Errorf("unexpected session %+v", session)
		}
		if (session.EndedAt != nil) != (session.State == stateFailed) {
			t.Errorf("session %d ended at %v", index, session.EndedAt)
		}
	}
	listed := coretest.Decode[core.Page[AgentSession]](t, b.phone.Get("/agent-sessions?groupId="+sessions[0].GroupID+"&state=failed").Body.Bytes())
	if len(listed.Items) != 3 {
		t.Fatalf("listed %d failed sessions of the group", len(listed.Items))
	}
	if started := b.node.started; len(started) != 4 || started[0].Prompt != "fix the private bug" || started[0].ApprovalPolicy != defaultPolicy {
		t.Fatalf("the computers were told %+v", started)
	}
	stops := b.node.stops()
	if len(stops) != 2 {
		t.Fatalf("only the two starts without a clear answer need a stop, got %+v", stops)
	}
}

func TestTheTitleNeverComesFromThePrompt(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	if title := b.startOne().Title; title != "claude in app" {
		t.Fatalf("title = %q", title)
	}
	response := b.laptop.Post("/agent-sessions", map[string]any{"prompt": "fix", "title": " Night\nwork ", "targets": []any{target(workshop)}})
	if title := coretest.Decode[AgentSessionList](t, response.Body.Bytes()).Items[0].Title; title != "Night work" {
		t.Fatalf("title = %q", title)
	}
}

func TestEventsAreOrderedWithoutGapsOrRepeats(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	if last := b.deliver(id, state(1, 1, stateWorking), said(2, "one")); last != 2 {
		t.Fatalf("receipt = %d, want 2", last)
	}
	if last := b.deliver(id, said(2, "one"), said(3, "two")); last != 3 {
		t.Fatalf("receipt = %d, want 3", last)
	}
	if last := b.deliver(id, said(5, "four")); last != 3 {
		t.Fatalf("a gap was accepted up to %d", last)
	}
	if last := b.deliver(id, said(4, "three\x00"), nodelink.AgentEvent{Number: 5, Run: 1, Kind: "unknown"}, said(6, "five")); last != 6 {
		t.Fatalf("receipt = %d, want 6", last)
	}
	want := []string{"state working", "message one", "message two", "message three", "message five"}
	if got := outline(b.events(id)); !slices.Equal(got, want) {
		t.Fatalf("events = %q, want %q", got, want)
	}
	if newest := b.session(id).LastSequence; newest != int64(len(want)) {
		t.Fatalf("the newest event is %d, want %d", newest, len(want))
	}
	page := coretest.Decode[AgentEventList](t, b.phone.Get("/agent-sessions/"+id+"/events?after=2&limit=2").Body.Bytes()).Items
	if got := outline(page); !slices.Equal(got, want[2:4]) {
		t.Fatalf("events after 2 = %q", got)
	}
}

func TestConcurrentBatchesDoNotBreakTheOrder(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	var group sync.WaitGroup
	for range 4 {
		group.Go(func() {
			for last := int64(0); last < 40; {
				var receipt nodelink.AgentReceipt
				batch := nodelink.AgentEvents{SessionID: id, Events: []nodelink.AgentEvent{said(last+1, "text"), said(last+2, "text")}}
				if err := b.link(t.Context(), workshop, nodelink.MethodAgentEvents, batch, &receipt); err != nil {
					t.Error(err)
					return
				}
				last = receipt.LastEvent
			}
		})
	}
	group.Wait()
	if events := b.events(id); len(events) < 40 || len(events) > 42 {
		t.Fatalf("stored %d events", len(events))
	}
}

func TestOnlyTheSessionsComputerMayReport(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	for _, sessionID := range []string{id, uuid.NewString()} {
		batch := nodelink.AgentEvents{SessionID: sessionID, Events: []nodelink.AgentEvent{said(1, "forged")}}
		if err := b.link(t.Context(), attic, nodelink.MethodAgentEvents, batch, nil); !refusedWith(err, nodelink.CodeNotFound) {
			t.Errorf("events = %v", err)
		}
		asked := nodelink.AgentApproval{ID: uuid.NewString(), SessionID: sessionID, Run: 1, Tool: "Bash"}
		if err := b.link(t.Context(), attic, nodelink.MethodAgentApproval, asked, nil); !refusedWith(err, nodelink.CodeNotFound) {
			t.Errorf("approval = %v", err)
		}
	}
	if len(b.events(id))+len(b.approvals("")) != 0 {
		t.Fatal("another computer changed the session")
	}
	for _, method := range []string{nodelink.MethodAgentEvents, nodelink.MethodAgentApproval, nodelink.MethodAgentSync} {
		if err := b.link(t.Context(), workshop, method, "nonsense", nil); !refusedWith(err, nodelink.CodeInvalid) {
			t.Errorf("%s = %v", method, err)
		}
	}
}

func TestStateFollowsTheAgent(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	b.wantState(id, stateWorking)
	b.deliver(id, state(2, 1, stateIdle))
	b.wantState(id, stateIdle)
	failed := state(3, 1, stateFailed)
	failed.Detail = "no credit"
	b.deliver(id, failed)
	if session := b.wantState(id, stateFailed); session.Failure != "no credit" || session.EndedAt == nil {
		t.Fatalf("unexpected session %+v", session)
	}
	b.deliver(id, state(4, 1, stateWorking))
	b.wantState(id, stateFailed)
}

func TestStoppingDeniesWhatStillWaits(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	asked := b.ask(id)
	b.wantState(id, stateWaiting)
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
	if decision := asked.wait(t); decision.Allowed {
		t.Fatal("the stopped session was allowed to go on")
	}
	session := b.wantState(id, stateStopped)
	if session.EndedAt == nil || session.Failure != "" {
		t.Fatalf("unexpected session %+v", session)
	}
	if stops := b.node.stops(); len(stops) != 1 || stops[0] != (nodelink.AgentStop{SessionID: id, Run: 1}) {
		t.Fatalf("the computer was told %+v", stops)
	}
	before := len(b.events(id))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
	b.deliver(id, state(1, 1, stateStopped))
	if after := len(b.events(id)); after != before {
		t.Fatalf("a second stop added %d events", after-before)
	}
	if status := b.decide(b.phone, asked.id, "allow", ""); status != http.StatusConflict {
		t.Fatalf("allowing after the stop = %d", status)
	}
}

func TestAnUnconfirmedStopIsVisible(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.node.stopErr = nodelink.ErrDisconnected
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
	b.wantState(id, stateStopped)
	events := b.events(id)
	if last := events[len(events)-1]; last.Kind != kindError || !strings.Contains(last.Text, "did not confirm") {
		t.Fatalf("the last event is %+v", last)
	}
	var result nodelink.AgentSyncResult
	report := nodelink.AgentSync{Instance: instance, Running: []nodelink.AgentRun{{SessionID: id, Run: 1}}}
	if err := b.link(t.Context(), workshop, nodelink.MethodAgentSync, report, &result); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(result.Stop, report.Running) {
		t.Fatalf("the returning computer must stop %+v, was told %+v", report.Running, result.Stop)
	}
}

func TestAStopDuringTheStartReachesTheComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.node.startErr = func(string) error {
		listed := coretest.Decode[core.Page[AgentSession]](t, b.phone.Get("/agent-sessions").Body.Bytes())
		_, err := b.service.change(t.Context(), uuid.MustParse(listed.Items[0].ID), func(ctx context.Context, made *change) error {
			return made.end(ctx, stateStopped, "")
		})
		return err
	}
	session := b.startOne()
	if session.State != stateStopped {
		t.Fatalf("the session is %s", session.State)
	}
	if stops := b.node.stops(); len(stops) != 1 {
		t.Fatalf("the started agent was not stopped: %+v", stops)
	}
}

func TestMessagesReachOrResumeTheAgent(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	send := func(text string) int {
		return b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": text}).Code
	}
	coretest.WantStatus(t, send("look here"), http.StatusAccepted)
	if sent := b.node.sent; len(sent) != 1 || !reflect.DeepEqual(sent[0], nodelink.AgentSend{SessionID: id, Run: 1, Text: "look here"}) {
		t.Fatalf("the computer was told %+v", sent)
	}
	b.node.sendErr = nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
	coretest.WantStatus(t, send("too early"), http.StatusConflict)

	b.deliver(id, state(1, 1, stateWorking), state(2, 1, stateIdle))
	coretest.WantStatus(t, send("go on"), http.StatusAccepted)
	resumed := b.node.started[len(b.node.started)-1]
	if resumed.Run != 2 || resumed.ResumeToken != "token" || resumed.Prompt != "go on" || resumed.LastEvent != 2 {
		t.Fatalf("the computer was told %+v", resumed)
	}
	b.wantState(id, stateStarting)
	b.deliver(id, state(3, 1, stateFailed))
	b.wantState(id, stateStarting)
	b.deliver(id, state(4, 2, stateWorking))
	b.wantState(id, stateWorking)

	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
	coretest.WantStatus(t, send("once more"), http.StatusAccepted)
	if session := b.wantState(id, stateStarting); session.EndedAt != nil {
		t.Fatalf("a resumed session still ended at %v", session.EndedAt)
	}
}

func TestAMessageToAnOfflineComputerChangesNothing(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking), state(2, 1, stateIdle))
	coretest.WantStatus(t, b.phone.Post("/agent-sessions/"+id+"/stop").Code, http.StatusAccepted)
	before, events := b.session(id), len(b.events(id))
	b.node.startErr = func(string) error { return nodelink.ErrDisconnected }
	response := b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "go on"})
	coretest.WantStatus(t, response.Code, http.StatusServiceUnavailable)
	after := b.session(id)
	if after.State != before.State || after.EndedAt == nil || !after.EndedAt.Equal(*before.EndedAt) || len(b.events(id)) != events {
		t.Fatalf("the session changed from %+v to %+v", before, after)
	}
}

func TestTwoMessagesResumeASessionOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking), state(2, 1, stateIdle))
	handlers := b.node.handlers()
	send := handlers[nodelink.MethodAgentSend]
	handlers[nodelink.MethodAgentSend] = func(nodeID string, parameters any) (any, error) {
		if request, _ := parameters.(nodelink.AgentSend); request.Run == 1 {
			return nil, nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
		}
		return send(nodeID, parameters)
	}
	b.fixture.Nodes.Handlers = handlers
	var group sync.WaitGroup
	for range 5 {
		group.Go(func() {
			if code := b.phone.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": "go on"}).Code; code != http.StatusAccepted {
				t.Errorf("status = %d", code)
			}
		})
	}
	group.Wait()
	if len(b.node.started) != 2 || len(b.node.sent) != 4 {
		t.Fatalf("%d starts and %d messages, want 2 and 4", len(b.node.started), len(b.node.sent))
	}
}

func TestANodeRestartEndsWhatItRan(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	working, fresh, idle, kept := b.startOne().ID, b.startOne().ID, b.startOne().ID, b.startOne().ID
	b.deliver(working, state(1, 1, stateWorking))
	b.deliver(idle, state(1, 1, stateWorking), state(2, 1, stateIdle))
	asked := b.ask(working)
	asked.cancel()

	var result nodelink.AgentSyncResult
	report := nodelink.AgentSync{Instance: "second", Running: []nodelink.AgentRun{{SessionID: kept, Run: 1}}}
	if err := b.link(t.Context(), workshop, nodelink.MethodAgentSync, report, &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Stop) != 0 {
		t.Fatalf("the computer must stop %+v", result.Stop)
	}
	if session := b.wantState(working, stateFailed); session.Failure != lostWithResume {
		t.Fatalf("failure = %q", session.Failure)
	}
	if session := b.wantState(fresh, stateFailed); session.Failure != lostReason {
		t.Fatalf("failure = %q", session.Failure)
	}
	b.wantState(idle, stateIdle)
	b.wantState(kept, stateStarting)
	if approvals := b.approvals(statusDenied); len(approvals) != 1 || approvals[0].ID != asked.id {
		t.Fatalf("denied approvals = %+v", approvals)
	}
	report.Running = nil
	if err := b.link(t.Context(), attic, nodelink.MethodAgentSync, report, &result); err != nil {
		t.Fatal(err)
	}
	b.wantState(kept, stateStarting)
}

func TestTheSameNodeComingBackKeepsItsSessions(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	b.serve()
	report := nodelink.AgentSync{Instance: instance, Running: []nodelink.AgentRun{{SessionID: id, Run: 1}, {SessionID: uuid.NewString(), Run: 1}, {SessionID: id, Run: 2}}}
	var result nodelink.AgentSyncResult
	if err := b.link(t.Context(), workshop, nodelink.MethodAgentSync, report, &result); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(result.Stop, report.Running[1:]) {
		t.Fatalf("the computer must stop %+v", result.Stop)
	}
	b.wantState(id, stateWorking)
	if last := b.deliver(id, said(1, "again"), said(2, "after the restart")); last != 2 {
		t.Fatalf("receipt = %d", last)
	}
	if got := outline(b.events(id)); !slices.Equal(got, []string{"state working", "message after the restart"}) {
		t.Fatalf("events = %q", got)
	}
}

func TestProvidersAreListedWhenSomeComputersAreSilent(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.fixture.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityAgent: {attic, workshop, "n9"}}
	handlers := b.node.handlers()
	handlers[nodelink.MethodAgentList] = func(nodeID string, _ any) (any, error) {
		switch nodeID {
		case attic:
			return nil, nodelink.ErrDisconnected
		case "n9":
			return nil, context.DeadlineExceeded
		}
		return nodelink.AgentProviders{
			Providers: []nodelink.AgentProvider{{Name: "codex", Version: "1"}, {Name: "claude", Version: "2"}},
			Roots:     []string{"/work"},
		}, nil
	}
	b.fixture.Nodes.Handlers = handlers
	list := coretest.Decode[AgentProviderList](t, b.phone.Get("/agent-providers").Body.Bytes())
	if len(list.Items) != 2 || list.Items[0].Name != "claude" || list.Items[0].NodeID != workshop || !slices.Equal(list.Items[0].Directories, []string{"/work"}) {
		t.Fatalf("providers = %+v", list.Items)
	}
	want := []AgentProviderProblem{{attic, "the computer is not connected"}, {"n9", "the computer did not answer in time"}}
	if !slices.Equal(list.Problems, want) {
		t.Fatalf("problems = %+v", list.Problems)
	}
}

func TestBadRequestsAreRefused(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.startOne().ID
	missing := uuid.NewString()
	bodies := map[string]map[string]any{
		"blank prompt": {"prompt": " \n", "targets": []any{target(workshop)}},
		"no target":    {"prompt": "fix", "targets": []any{}},
		"no approval":  {"prompt": "fix", "targets": []any{target(workshop)}, "approvalPolicy": "bypassPermissions"},
		"long prompt":  {"prompt": strings.Repeat("a", 100001), "targets": []any{target(workshop)}},
	}
	for name, body := range bodies {
		if code := b.laptop.Post("/agent-sessions", body).Code; code != http.StatusUnprocessableEntity {
			t.Errorf("%s: status = %d", name, code)
		}
	}
	paths := map[string]int{
		"/agent-sessions/" + missing:             http.StatusNotFound,
		"/agent-sessions/" + missing + "/events": http.StatusNotFound,
		"/agent-sessions?cursor=!!":              http.StatusBadRequest,
		"/agent-sessions?state=gone":             http.StatusUnprocessableEntity,
		"/agent-sessions?order=alphabet":         http.StatusUnprocessableEntity,
		"/agent-approvals?cursor=!!":             http.StatusBadRequest,
	}
	for path, want := range paths {
		if code := b.laptop.Get(path).Code; code != want {
			t.Errorf("GET %s = %d, want %d", path, code, want)
		}
	}
	coretest.WantStatus(t, b.laptop.Post("/agent-sessions/"+missing+"/stop").Code, http.StatusNotFound)
	coretest.WantStatus(t, b.laptop.Post("/agent-sessions/"+missing+"/messages", map[string]any{"text": "go"}).Code, http.StatusNotFound)
	coretest.WantStatus(t, b.laptop.Post("/agent-sessions/"+id+"/messages", map[string]any{"text": " "}).Code, http.StatusUnprocessableEntity)
	coretest.WantStatus(t, b.laptop.Post("/agent-approvals/"+missing+"/decision", map[string]any{"decision": "allow"}).Code, http.StatusNotFound)
	coretest.WantStatus(t, b.laptop.Post("/agent-approvals/"+missing+"/decision", map[string]any{"decision": "always"}).Code, http.StatusUnprocessableEntity)
}

func TestSessionsAreListedInPages(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	var want []string
	for range 3 {
		want = append([]string{b.startOne().ID}, want...)
	}
	var got []string
	path := "/agent-sessions?limit=2"
	for {
		page := coretest.Decode[core.Page[AgentSession]](t, b.phone.Get(path).Body.Bytes())
		for _, session := range page.Items {
			got = append(got, session.ID)
		}
		if page.NextCursor == "" {
			break
		}
		path = "/agent-sessions?limit=2&cursor=" + page.NextCursor
	}
	if !slices.Equal(got, want) {
		t.Fatalf("listed %v, want %v", got, want)
	}
}

func TestALockIsTakenInTurnAndForgotten(t *testing.T) {
	t.Parallel()
	held := newLocks()
	id := uuid.New()
	release, err := held.acquire(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if _, err := held.acquire(ctx, id); err == nil {
		t.Fatal("two callers hold one lock")
	}
	release()
	again, err := held.acquire(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	again()
	if len(held.held) != 0 {
		t.Fatalf("%d locks are remembered", len(held.held))
	}
}
