package agents

import (
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (f *fakeLoads) set(nodeID string, load nodelink.AgentLoad) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.loads[nodeID] = load
}

func (f *fakeLoads) silence(nodeID string) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.mute = nodeID
}

func (b *crewBench) delivers() {
	b.t.Helper()
	if err := b.service.deliverQueuedToCrew(b.t.Context()); err != nil {
		b.t.Fatal(err)
	}
}

func (b *crewBench) wantSent(worker AgentSession, parts ...string) {
	b.t.Helper()
	sent := b.sentTo(worker)
	if len(sent) != len(parts) {
		b.t.Fatalf("the worker got %q, want %q", sent, parts)
	}
	for index, part := range parts {
		wantParts(b.t, sent[index], part)
	}
}

func newFullBench(t *testing.T) (b *crewBench, known *fakeLoads, resting AgentSession) {
	t.Helper()
	b, known = newPlaceBench(t, map[string]nodelink.AgentLoad{workshop: loaded(10, 30), attic: loaded(10, 30), cellar: loaded(10, 30)})
	b.service.crew.places.settling = 0
	resting = b.hired("attic", "fix")
	b.finishes(resting, "Done.")
	b.reports(attic, b.hired("attic", "other"), state(1, 1, stateWorking))
	known.set(attic, loaded(10, 3))
	return b, known, resting
}

func TestAMessageWaitsUntilThereIsRoom(t *testing.T) {
	t.Parallel()
	b, known, worker := newFullBench(t)
	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "And the tests."},
		"fix (", "cannot go on now, because its computer has no room: it is short on memory, with 3 GB of 32 GB free", "Your message waits in the hub")
	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "And the docs."}, "an earlier message waits there")
	b.manage(nodelink.CrewListWorkers, nil, "your message to it waits until its computer has room")
	b.delivers()
	b.wantSent(worker)
	known.set(attic, loaded(10, 30))
	b.delivers()
	b.delivers()
	b.wantSent(worker, "> And the tests.", "> And the docs.")
	if said := b.manage(nodelink.CrewListWorkers, nil); strings.Contains(said, "waits until") {
		t.Fatalf("the messages still wait: %s", said)
	}
	b.rests()
	b.tells()
	if news := b.sentTo(b.manager); len(news) != 1 || strings.Contains(news[0], "did not get") {
		t.Fatalf("the manager was told %q", news)
	}
}

func TestAMessageArrivesWhenNobodyElseIsAtWorkThere(t *testing.T) {
	t.Parallel()
	b, _, worker := newFullBench(t)
	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "And the tests."}, "waits in the hub")
	b.reports(attic, b.worker("other"), state(2, 1, stateIdle))
	b.delivers()
	b.wantSent(worker, "> And the tests.")
}

func TestAMessageThatFindsNoRoomComesBackToTheManager(t *testing.T) {
	t.Parallel()
	b, known, worker := newFullBench(t)
	b.rests()
	b.tells()
	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "And the tests."}, "waits in the hub")
	b.clock.advance(messageKeptFor)
	known.set(attic, loaded(10, 30))
	b.delivers()
	b.tells()
	b.wantSent(worker)
	news := b.sentTo(b.manager)
	wantParts(t, news[len(news)-1], "fix (", ") on attic did not get your message: its computer was too busy for 24 hours.")
}

func TestAStoppedWorkerGetsNoMessageThatWaited(t *testing.T) {
	t.Parallel()
	for name, stop := range map[string]func(b *crewBench, worker AgentSession){
		"by the owner": func(b *crewBench, worker AgentSession) { b.ends(worker.ID) },
		"with all":     func(b *crewBench, _ AgentSession) { b.phone.Post("/agents/stop") },
		"by the manager": func(b *crewBench, _ AgentSession) {
			b.manage(nodelink.CrewStopWorker, nodelink.CrewStop{Worker: "fix"})
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b, known, worker := newFullBench(t)
			b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "And the tests."}, "waits in the hub")
			stop(b, worker)
			known.set(attic, loaded(10, 30))
			b.delivers()
			b.wantSent(worker)
			if left := b.notes("kind = 'queued'"); left != 0 {
				t.Fatalf("%d messages still wait", left)
			}
		})
	}
}

func TestAStartNeedsRoomSomewhere(t *testing.T) {
	t.Parallel()
	b, known, _ := newFullBench(t)
	for _, computer := range []string{"workshop", "cellar"} {
		b.reports(map[string]string{"workshop": workshop, "cellar": cellar}[computer], b.hired(computer, "at "+computer), state(1, 1, stateWorking))
	}
	b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "named", Task: "x"}, "attic has no room for another worker, because it is short on memory")
	small := loaded(10, 30)
	small.Processors = 1
	small.Limit = &nodelink.AgentLimitState{Percent: 50}
	known.set(workshop, small)
	known.set(cellar, loaded(10, 1))
	for _, computer := range []string{"", "attic"} {
		b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: computer, Name: "more", Task: "x"},
			"No computer has room for another worker now.", "attic: it is short on memory", "workshop: 2 agents at work there, as many as it can take", "cellar: it is short on memory")
	}
	b.clock.advance(time.Minute)
	for _, name := range []string{"at workshop", "at cellar", "other", "named"} {
		b.reports(b.worker(name).NodeID, b.worker(name), state(2, 1, stateWorking), state(3, 1, stateIdle))
	}
	b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Name: "more", Task: "x"}, "The hub chose")
}

func TestAWaitingMessageStartsItsWorkerOnlyOnce(t *testing.T) {
	t.Parallel()
	b, known, worker := newFullBench(t)
	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "And the tests."}, "waits in the hub")
	known.set(attic, loaded(10, 30))
	b.refuseNext(nodelink.Errorf(nodelink.CodeNotFound, "the agent does not run"))
	starts := 0
	loses := func(string, any) (any, error) {
		starts++
		return nil, nodelink.ErrDisconnected
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStart], b.fixture.Nodes.Handlers[nodelink.MethodAgentStartWorktree] = loses, loses
	b.delivers()
	if left := b.notes("kind = 'queued'"); left != 1 {
		t.Fatalf("%d messages wait after the connection was lost", left)
	}
	b.refuseNext(nil)
	report := nodelink.AgentSync{Instance: "second", KnowsMessages: true, KnowsQueue: true, Running: []nodelink.AgentRun{{SessionID: worker.ID, Run: 2}}}
	var answer nodelink.AgentSyncResult
	if err := b.link(t.Context(), attic, nodelink.MethodAgentSync, report, &answer); err != nil {
		t.Fatal(err)
	}
	if len(answer.Stop) != 0 {
		t.Fatalf("the worker that has the message must stop: %+v", answer.Stop)
	}
	b.reports(attic, worker, state(4, 2, stateWorking))
	b.delivers()
	if left := b.notes("kind = 'queued'"); left != 0 {
		t.Fatalf("%d messages still wait", left)
	}
	if starts != 1 {
		t.Fatalf("the worker started %d times", starts)
	}
}

func TestAWaitingMessageOutlivesARestartOfTheHub(t *testing.T) {
	t.Parallel()
	b, known, worker := newFullBench(t)
	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "And the tests."}, "waits in the hub")
	known.set(attic, loaded(10, 30))
	b.service.compared.Delete(attic)
	b.delivers()
	b.wantSent(worker)
	report := nodelink.AgentSync{Instance: instance, KnowsMessages: true, KnowsQueue: true, Running: []nodelink.AgentRun{{SessionID: worker.ID, Run: 1}}}
	if err := b.link(t.Context(), attic, nodelink.MethodAgentSync, report, &nodelink.AgentSyncResult{}); err != nil {
		t.Fatal(err)
	}
	b.delivers()
	b.wantSent(worker, "> And the tests.")
}
