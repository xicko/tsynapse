package agents

import (
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestAManagerHearsThatTheComputerOfAWorkerIsOffline(t *testing.T) {
	t.Parallel()
	b := newCrewBench(t)
	asleep, awake := b.hired("attic", "asleep"), b.hired("workshop", "awake")
	b.reports(attic, asleep, state(1, 1, stateWorking))
	b.reports(workshop, awake, state(1, 1, stateWorking))
	b.connected(workshop)
	if err := b.service.tellOfSilence(t.Context()); err != nil {
		t.Fatal(err)
	}
	b.clock.advance(20 * time.Minute)
	const offline = ") on attic, Claude Code: cannot go on now, because its computer has not been connected for about 20 minutes, and continues by itself when it is back; branch agent-1"
	b.manage(nodelink.CrewListWorkers, nil, offline, ") on workshop, Claude Code: works")
	b.manage(nodelink.CrewReadWorker, nodelink.CrewRead{Worker: "asleep"}, offline)
	b.manage(nodelink.CrewWaitForWorkers, nodelink.CrewWait{Seconds: 1}, "There are no news yet. Not connected now", "asleep (")

	b.reports(workshop, awake, said(2, "Done."), state(3, 1, stateIdle))
	b.manage(nodelink.CrewWaitForWorkers, nil, "awake (", "ended its turn")
	b.manage(nodelink.CrewWaitForWorkers, nil, "There are no news. Not connected now", "asleep (", "End your turn")

	b.connected(workshop, attic)
	if said := b.manage(nodelink.CrewListWorkers, nil); strings.Contains(said, "cannot go on") {
		t.Fatalf("the computer is back, and the manager reads %s", said)
	}
}
