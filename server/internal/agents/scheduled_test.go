package agents

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (b *bench) compared(running ...string) {
	b.t.Helper()
	b.linked(workshop)
	report := nodelink.AgentSync{Instance: instance, KnowsMessages: true, KnowsQueue: true}
	for _, id := range running {
		report.Running = append(report.Running, nodelink.AgentRun{SessionID: id, Run: 1})
	}
	if err := b.link(b.t.Context(), workshop, nodelink.MethodAgentSync, report, nil); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) planner() {
	b.t.Helper()
	b.compared()
}

func scheduledFor(sessionID string) core.ScheduledPrompt {
	wanted := core.ScheduledPrompt{RunID: uuid.Must(uuid.NewV7()), Maker: phone, Text: "check the logs", Title: "Night", SessionID: sessionID}
	if sessionID == "" {
		wanted.NodeID, wanted.Provider, wanted.Directory, wanted.ApprovalPolicy = workshop, "claude", "/work/app", "ask"
	}
	return wanted
}

func (b *bench) hand(wanted core.ScheduledPrompt) core.PromptProgress {
	b.t.Helper()
	progress, err := b.service.DeliverPrompt(b.t.Context(), wanted)
	if err != nil {
		b.t.Fatal(err)
	}
	if progress.Away != (progress.NodeID == workshop) {
		b.t.Fatalf("the prompt does not say which computer it waits for: %+v", progress)
	}
	return progress
}

func (b *bench) wantProgress(wanted core.ScheduledPrompt, state core.PromptState, reason string) core.PromptProgress {
	b.t.Helper()
	progress := b.hand(wanted)
	if progress.State != state || progress.Reason != reason {
		b.t.Fatalf("the prompt %s because of %q, want %s because of %q", progress.State, progress.Reason, state, reason)
	}
	return progress
}

func (b *bench) refuseStarts(err error) {
	b.node.mutex.Lock()
	defer b.node.mutex.Unlock()
	b.node.startErr = func(string) error { return err }
}

func (b *bench) prompted(id, messageID string, number int64) {
	b.t.Helper()
	b.deliver(id, nodelink.AgentEvent{Number: number, Run: 1, Kind: "prompt", Text: "check the logs", MessageID: messageID}, state(number+1, 1, stateWorking))
}

func TestAScheduledPromptStartsOneSession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	wanted := scheduledFor("")
	id := b.wantProgress(wanted, core.PromptWorks, "").SessionID
	b.hand(wanted)
	b.planner()
	b.compared(id)
	b.hand(wanted)
	if started := b.wantStarts(1); started.SessionID != id || started.Prompt != "check the logs" || started.Run != 1 {
		t.Fatalf("the computer was asked for %+v", started)
	}
	if session := b.session(id); session.BegunBy != "schedule" || session.CreatedBy != phone.DeviceID || session.Title != "Night" {
		t.Fatalf("the session is %+v", session)
	}
	b.prompted(id, "", 1)
	if prompt := b.events(id)[0]; prompt.Detail != "scheduled" {
		t.Fatalf("the prompt is shown as %q", prompt.Detail)
	}
	b.wantProgress(wanted, core.PromptWorks, "")
	b.fixture.Security.WantNoted(t)
	b.deliver(id, state(3, 1, stateIdle))
	if done := b.wantProgress(wanted, core.PromptFinished, ""); !done.Sent {
		t.Fatal("a prompt that is done was not sent")
	}
}

func TestAStartThatGotLostIsRepeatedWithTheSameSession(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	b.refuseStarts(nodelink.ErrDisconnected)
	wanted := scheduledFor("")
	id := b.wantProgress(wanted, core.PromptWaits, notReadyReason).SessionID
	b.linked()
	b.wantProgress(wanted, core.PromptWaits, awayReason)
	b.serve()
	b.refuseStarts(nil)
	b.linked(workshop)
	if err := b.service.launchLate(t.Context()); err != nil {
		t.Fatal(err)
	}
	b.wantStarts(1)
	b.compared()
	b.wantState(id, stateStarting)
	if err := b.service.launchLate(t.Context()); err != nil {
		t.Fatal(err)
	}
	if again := b.wantStarts(2); again.SessionID != id || again.Run != 1 {
		t.Fatalf("the second start is %+v", again)
	}
	b.wantProgress(wanted, core.PromptWorks, "")
	if len(b.node.stops()) > 0 {
		t.Fatal("a start that is repeated was stopped")
	}
}

func TestAScheduledStartThatIsRefusedFails(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	b.refuseStarts(nodelink.Errorf(nodelink.CodeForbidden, "this folder is not allowed for agents"))
	wanted := scheduledFor("")
	failed := b.hand(wanted)
	if failed.State != core.PromptFailed || failed.Reason == "" {
		t.Fatalf("the prompt is %+v", failed)
	}
	b.wantState(failed.SessionID, stateFailed)
	b.hand(wanted)
	b.wantStarts(1)
}

func TestAScheduledPromptWaitsForItsComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	b.linked()
	wanted := scheduledFor("")
	if away := b.wantProgress(wanted, core.PromptWaits, awayReason); !away.Away || away.SessionID != "" {
		t.Fatalf("the prompt is %+v", away)
	}
	b.serve()
	b.linked(workshop)
	b.wantProgress(wanted, core.PromptWaits, awayReason)
	b.compared()
	b.wantProgress(wanted, core.PromptWorks, "")
	b.wantStarts(1)
}

func TestNoSecondAgentStartsWhereAnotherOneWorks(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	asked := b.makesWorktrees()
	first := b.startOne().ID
	b.deliver(first, state(1, 1, stateWorking))
	wanted := scheduledFor("")
	b.wantProgress(wanted, core.PromptWaits, folderTaken)
	for _, folder := range []string{"/work", "/work/app/", "/work/app/web", "/WORK/App"} {
		near := scheduledFor("")
		near.Directory = folder
		b.wantProgress(near, core.PromptWaits, folderTaken)
	}
	b.wantStarts(1)
	for _, change := range []func(*core.ScheduledPrompt){
		func(other *core.ScheduledPrompt) { other.Directory = "/work/app2" },
		func(other *core.ScheduledPrompt) { other.ApprovalPolicy = readOnlyPolicy },
		func(other *core.ScheduledPrompt) { other.WorktreeFrom = "main" },
	} {
		other := scheduledFor("")
		change(&other)
		b.wantProgress(other, core.PromptWorks, "")
	}
	b.wantStarts(3)
	if len(*asked) != 1 {
		t.Fatalf("%d agents started in a worktree", len(*asked))
	}
	b.deliver(first, state(2, 1, stateIdle))
	b.wantProgress(wanted, core.PromptWorks, "")
	b.wantStarts(4)
}

func TestTwoPromptsForOneFolderDoNotStartTogether(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	results := make(chan core.PromptProgress, 4)
	for range cap(results) {
		go func() {
			progress, err := b.service.DeliverPrompt(context.WithoutCancel(t.Context()), scheduledFor(""))
			if err != nil {
				t.Error(err)
			}
			results <- progress
		}()
	}
	var states []core.PromptState
	for range cap(results) {
		states = append(states, until.Received(t, results).State)
	}
	slices.Sort(states)
	if want := []core.PromptState{core.PromptWaits, core.PromptWaits, core.PromptWaits, core.PromptWorks}; !slices.Equal(states, want) {
		t.Fatalf("four prompts for one folder are %q", states)
	}
	b.wantStarts(1)
}

func TestAWorkingSessionGetsItsPromptAfterTheTurn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	wanted := scheduledFor(id)
	b.wantProgress(wanted, core.PromptWaits, stillInTurn)
	b.hand(wanted)
	b.wantWaiting(id, "check the logs")
	b.wantSent()
	b.deliver(id, state(2, 1, stateIdle))
	b.deliverAll()
	b.wantSent("check the logs")
	b.wantProgress(wanted, core.PromptWorks, "")
	b.prompted(id, wanted.RunID.String(), 3)
	b.wantProgress(wanted, core.PromptWorks, "")
	b.deliver(id, state(5, 1, stateIdle))
	b.wantProgress(wanted, core.PromptFinished, "")
	if events := b.events(id); !slices.ContainsFunc(events, func(event AgentEvent) bool { return event.Kind == "prompt" && event.Detail == "scheduled" }) {
		t.Fatalf("the timeline does not say who sent the prompt: %+v", events)
	}
}

func TestAnIdleSessionGetsItsPromptAtOnceAndOnce(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking), state(2, 1, stateIdle))
	wanted := scheduledFor(id)
	b.refuseNext(context.DeadlineExceeded)
	b.hand(wanted)
	b.serve()
	b.compared(id)
	b.refuseNext(nil)
	b.deliverAll()
	b.hand(wanted)
	b.node.mutex.Lock()
	defer b.node.mutex.Unlock()
	if len(b.node.sent) != 2 {
		t.Fatalf("the computer was asked %d times", len(b.node.sent))
	}
	for _, sent := range b.node.sent {
		if sent.MessageID != wanted.RunID.String() {
			t.Fatalf("the prompt has the id %q, which the computer cannot know", sent.MessageID)
		}
	}
}

func TestAPromptForASessionWaitsForItsFolder(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking), state(2, 1, stateIdle))
	other := b.startOne().ID
	b.deliver(other, state(1, 1, stateWorking))
	wanted := scheduledFor(id)
	b.wantProgress(wanted, core.PromptWaits, folderTaken)
	b.wantSent()
	b.deliver(other, state(2, 1, stateIdle))
	b.wantProgress(wanted, core.PromptWorks, "")
	b.wantSent("check the logs")
}

func TestHowAScheduledTurnEnds(t *testing.T) {
	t.Parallel()
	endings := map[string]struct {
		event  nodelink.AgentEvent
		reason string
	}{
		"stopped": {state(3, 1, stateStopped), stoppedReason},
		"failed":  {nodelink.AgentEvent{Number: 3, Run: 1, Kind: "state", State: stateFailed, Detail: "it broke"}, "it broke"},
	}
	for name, ending := range endings {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t)
			b.planner()
			wanted := scheduledFor("")
			id := b.hand(wanted).SessionID
			b.prompted(id, "", 1)
			b.deliver(id, ending.event)
			b.wantProgress(wanted, core.PromptFailed, ending.reason)
		})
	}
}

func TestAPromptKnowsItsComputer(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	for name, wanted := range map[string]core.ScheduledPrompt{"new": scheduledFor(""), "going on": scheduledFor(b.startOne().ID)} {
		if computer, err := b.service.ComputerOf(t.Context(), wanted); err != nil || computer != workshop {
			t.Errorf("%s: ComputerOf = %q, %v", name, computer, err)
		}
	}
	if _, err := b.service.ComputerOf(t.Context(), scheduledFor(uuid.Must(uuid.NewV7()).String())); err == nil {
		t.Error("a session that is gone has a computer")
	}
}

func TestAPromptOfADeletedSessionIsGone(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	if gone := b.wantProgress(scheduledFor(uuid.Must(uuid.NewV7()).String()), core.PromptFailed, sessionGone); !gone.Gone {
		t.Fatalf("the prompt is %+v", gone)
	}
	fresh := scheduledFor("")
	id := b.hand(fresh).SessionID
	b.prompted(id, "", 1)
	b.deliver(id, state(3, 1, stateStopped))
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+id).Code, http.StatusNoContent)
	fresh.Begun = true
	if gone := b.wantProgress(fresh, core.PromptFailed, sessionGone); gone.Gone {
		t.Fatal("the end of one session ends a schedule that starts new ones")
	}
	b.wantStarts(1)
}

func TestAScheduledPromptCanBeCalledOff(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	callOff := func(wanted core.ScheduledPrompt, want bool) {
		t.Helper()
		calledOff, err := b.service.CallOffPrompt(t.Context(), wanted.RunID, "its schedule was turned off")
		if err != nil || calledOff != want {
			t.Fatalf("called off %v, %v, want %v", calledOff, err, want)
		}
	}
	callOff(scheduledFor(""), true)

	b.refuseStarts(nodelink.ErrDisconnected)
	unlaunched := scheduledFor("")
	id := b.hand(unlaunched).SessionID
	callOff(unlaunched, true)
	if failed := b.wantState(id, stateFailed); failed.Failure != "not started, because its schedule was turned off" {
		t.Fatalf("the session failed because of %q", failed.Failure)
	}
	b.refuseStarts(nil)

	working := b.startOne().ID
	b.deliver(working, state(1, 1, stateWorking))
	queued := scheduledFor(working)
	b.hand(queued)
	callOff(queued, true)
	b.wantWaiting(working)
	b.wantProgress(queued, core.PromptDropped, takenBack)
	b.deliver(working, state(2, 1, stateIdle))
	b.deliverAll()
	b.wantSent()

	atWork := scheduledFor("")
	b.hand(atWork)
	callOff(atWork, false)
}

func TestAPromptThatTheOwnerTakesBackIsNotSent(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	wanted := scheduledFor(id)
	b.hand(wanted)
	coretest.WantStatus(t, b.phone.Delete("/agent-sessions/"+id+"/messages/"+wanted.RunID.String()).Code, http.StatusNoContent)
	b.wantProgress(wanted, core.PromptDropped, takenBack)
}

func TestAPromptOfADeviceThatLostItsPlaceIsNotSent(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	b.service.mayUse = func(caller identity.Caller) bool { return caller.Login != phone.Login }
	b.wantProgress(scheduledFor(""), core.PromptFailed, notAllowedReason)
	b.wantNoStart()
}

func (b *bench) wantNoStart() {
	b.t.Helper()
	if starts := b.starts(); len(starts) > 0 {
		b.t.Fatalf("the computer was asked for %d starts", len(starts))
	}
}

func TestAPromptIsCheckedBeforeItsTime(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.planner()
	id := b.startOne().ID
	if checked, err := b.service.CheckPrompt(t.Context(), scheduledFor(id)); err != nil || checked != (core.CheckedPrompt{About: b.session(id).Title}) {
		t.Fatalf("the prompt is %+v, %v", checked, err)
	}
	if checked, err := b.service.CheckPrompt(t.Context(), scheduledFor("")); err != nil || checked != (core.CheckedPrompt{About: "claude in app", ApprovalPolicy: "ask"}) {
		t.Fatalf("the prompt is %+v, %v", checked, err)
	}
	for field, wrong := range map[string]core.ScheduledPrompt{
		"nodeId":         {Provider: "claude", Directory: "/work/app", ApprovalPolicy: "ask"},
		"provider":       {NodeID: workshop, Directory: "/work/app", ApprovalPolicy: "ask"},
		"directory":      {NodeID: workshop, Provider: "claude", ApprovalPolicy: "ask"},
		"approvalPolicy": {NodeID: workshop, Provider: "claude", Directory: "/work/app", ApprovalPolicy: "everything"},
		"sessionId":      {SessionID: uuid.Must(uuid.NewV7()).String()},
	} {
		_, err := b.service.CheckPrompt(t.Context(), wrong)
		var refused *core.RefusedPromptError
		if !errors.As(err, &refused) || refused.Field != field {
			t.Errorf("%s: refused with %v", field, err)
		}
	}
}
