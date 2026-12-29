package agents

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) stopAll() StoppedAgents {
	b.t.Helper()
	response := b.phone.Post("/agents/stop")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[StoppedAgents](b.t, response.Body.Bytes())
}

func TestOnePressStopsEveryAgentThatRunsOrWouldGoOn(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	working, asking, background, finished := b.startOne().ID, b.startOne().ID, b.startOne().ID, b.startOne().ID
	b.deliver(working, state(1, 1, stateWorking))
	b.deliver(asking, state(1, 1, stateWorking))
	b.ask(asking)
	b.deliver(background, state(1, 1, stateIdle), behind(2, 1, ""))
	b.deliver(finished, state(1, 1, stateIdle))
	pushed := len(b.fixture.Push.Sent())

	if answer := b.stopAll(); answer.Stopped != 3 || answer.Unconfirmed == nil || len(answer.Unconfirmed) > 0 {
		t.Fatalf("the hub answers %+v", answer)
	}
	for _, id := range []string{working, asking, background} {
		b.wantState(id, stateStopped)
		if !slices.Contains(b.node.stops(), nodelink.AgentStop{SessionID: id, Run: 1}) {
			t.Fatalf("the node stopped %+v", b.node.stops())
		}
	}
	b.wantState(finished, stateIdle)
	if pending := b.approvals(statusPending); len(pending) > 0 {
		t.Fatalf("%d requests still wait", len(pending))
	}
	if told := len(b.fixture.Push.Sent()) - pushed; told > 0 {
		t.Fatalf("the owner got %d messages about what they did", told)
	}
	entries := b.fixture.Audit.Entries()
	if last := entries[len(entries)-1]; last.Action != stopAllAction || last.Outcome != core.Succeeded {
		t.Fatalf("the audit log ends with %+v", last)
	}
	if slices.ContainsFunc(entries, func(entry coretest.AuditEntry) bool { return entry.Action == stopAction }) {
		t.Fatal("the audit log has a line for each agent")
	}
	if answer := b.stopAll(); answer.Stopped != 0 {
		t.Fatalf("a second press stopped %d agents", answer.Stopped)
	}
}

func TestStoppingAllNamesTheComputersThatDidNotConfirm(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id, other := b.startOne().ID, b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	b.node.stopErr = nodelink.ErrDisconnected
	if answer := b.stopAll(); answer.Stopped != 2 || !slices.Equal(answer.Unconfirmed, []string{workshop}) {
		t.Fatalf("the hub answers %+v", answer)
	}
	for _, stopped := range []string{id, other} {
		b.wantState(stopped, stateStopped)
		events := b.events(stopped)
		if last := events[len(events)-1]; !strings.Contains(last.Text, "did not confirm") {
			t.Fatalf("the timeline ends with %+v", last)
		}
	}
}

func TestNoManagerWakesWhenAllAreStopped(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	worker := b.hired("attic", "fix")
	b.reports(attic, worker, state(1, 1, stateWorking))
	b.rests()
	before := len(b.sentTo(b.manager))
	if answer := b.stopAll(); answer.Stopped != 1 {
		t.Fatalf("the hub answers %+v", answer)
	}
	b.tells()
	if after := b.sentTo(b.manager); len(after) != before {
		t.Fatalf("the manager was told %q", after[before:])
	}
	b.wantState(b.manager.ID, stateIdle)
}

func TestAnInterruptedAgentDoesNotGoOnWhenAllAreStopped(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	id := b.work()
	b.deliver(id, interrupted(4, 1, b.clock.read()))
	if answer := b.stopAll(); answer.Stopped != 1 {
		t.Fatalf("the hub answers %+v", answer)
	}
	b.goOn()
	if stopped := b.wantState(id, stateStopped); stopped.Continues != "" {
		t.Fatalf("the stopped session is %+v", stopped)
	}
	b.wantStarts(1)
}

func TestStoppingAllCountsForWorkersWithWaitingMessages(t *testing.T) {
	t.Parallel()
	b, known, worker := newFullBench(t)
	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "And the tests."}, "waits in the hub")
	if answer := b.stopAll(); answer.Stopped != 3 {
		t.Fatalf("the hub answers %+v", answer)
	}
	b.wantState(worker.ID, stateStopped)
	known.set(attic, loaded(10, 30))
	b.delivers()
	b.wantSent(worker)
	b.goesOn()
	b.manage(nodelink.CrewListWorkers, nil, "fix ("+worker.ID[len(worker.ID)-handleLength:]+") on attic, Claude Code: was stopped by the owner")
	b.refused(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "Go on."}, "The owner stopped fix")
}

func TestStoppingAllOutweighsAnEarlierStopOfTheManager(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	worker := b.hired("attic", "fix")
	b.reports(attic, worker, state(1, 1, stateWorking))
	b.manage(nodelink.CrewStopWorker, nodelink.CrewStop{Worker: "fix"})
	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "Go on after all."})
	b.stopAll()
	b.goesOn()
	b.refused(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "Go on."}, "The owner stopped fix")
}

func (b *crewBench) goesOn() {
	b.t.Helper()
	coretest.WantStatus(b.t, b.phone.Post("/agent-sessions/"+b.manager.ID+"/messages", map[string]any{"text": "Go on."}).Code, http.StatusAccepted)
	run := b.runOf(b.manager.ID)
	b.deliver(b.manager.ID, state(1, run, stateWorking))
}
