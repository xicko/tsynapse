package agents

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	cellar       = "n9"
	cellarFolder = "/srv/app"
	gigabyte     = 1 << 30
)

type fakeLoads struct {
	mutex sync.Mutex
	loads map[string]nodelink.AgentLoad
	late  string
	mute  string

	isRoomy bool
}

func (f *fakeLoads) LoadOf(ctx context.Context, nodeID string) (nodelink.AgentLoad, error) {
	if nodeID == f.late {
		<-ctx.Done()
		return nodelink.AgentLoad{}, ctx.Err()
	}
	f.mutex.Lock()
	defer f.mutex.Unlock()
	if nodeID == f.mute {
		return nodelink.AgentLoad{}, context.DeadlineExceeded
	}
	load, isMeasured := f.loads[nodeID]
	if !isMeasured {
		return load, nodelink.Errorf(nodelink.CodeUnknownMethod, "agent.load is not supported here")
	}
	if f.isRoomy {
		load.Memory = 1 << 50
	}
	return load, nil
}

func loaded(busy float64, free int64) nodelink.AgentLoad {
	return nodelink.AgentLoad{Processors: 8, Busy: busy, Memory: 32 * gigabyte, MemoryInUse: (32 - free) * gigabyte}
}

func newPlaceBench(t *testing.T, loads map[string]nodelink.AgentLoad) (*crewBench, *fakeLoads) {
	t.Helper()
	b := newCrewBench(t)
	b.fixture.Devices.Items = append(b.fixture.Devices.Items, core.Device{ID: cellar, Name: "cellar.example.ts.net"})
	b.disks(map[string]disk{
		workshop: {shopFolder: repository(shopFolder, sharedAddress)},
		attic:    {atticFolder: repository(atticFolder, sharedAddress)},
		cellar:   {cellarFolder: repository(cellarFolder, sharedAddress)},
	})
	b.answerWith(nodelink.MethodAgentFolders, nodelink.AgentFolders{Folders: []nodelink.AgentFolder{{Path: atticFolder}, {Path: cellarFolder}}}, nil)
	b.connected(workshop, attic, cellar)
	b.allowsWorkersOn(cellar)
	if err := b.link(t.Context(), cellar, nodelink.MethodAgentSync, nodelink.AgentSync{Instance: instance, KnowsMessages: true, KnowsQueue: true}, nil); err != nil {
		t.Fatal(err)
	}
	known := &fakeLoads{loads: loads}
	b.service.UseLoads(known)
	b.service.crew.places.patience = until.Patience()
	return b, known
}

func (b *crewBench) placed(name string, parts ...string) string {
	b.t.Helper()
	b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Name: name, Task: "x"}, parts...)
	_, nodeID := b.begun.last(b.t)
	return nodeID
}

func TestAWorkerGoesWhereTheMostRoomIs(t *testing.T) {
	t.Parallel()
	limited := loaded(10, 20)
	limited.Limit = &nodelink.AgentLimitState{Percent: 20}
	paused := loaded(0, 30)
	paused.Limit = &nodelink.AgentLimitState{}
	queued := loaded(10, 20)
	queued.Heavy = []nodelink.AgentHeavyWork{{Runs: true}, {}, {}}
	for name, test := range map[string]struct {
		loads map[string]nodelink.AgentLoad
		want  string
		why   string
	}{
		"the least busy one":               {map[string]nodelink.AgentLoad{workshop: loaded(60, 20), attic: loaded(70, 20), cellar: loaded(15, 20)}, cellar, "Its news come to you by themselves. The hub chose cellar. It has the most room of the 3 computers that can take this worker now: processor 15% busy, 20 GB of 32 GB memory free, 0 agents at work, no heavy work."},
		"not the one short on memory":      {map[string]nodelink.AgentLoad{workshop: loaded(90, 20), attic: loaded(1, 1), cellar: loaded(2, 2)}, workshop, "most room"},
		"the most memory when all lack it": {map[string]nodelink.AgentLoad{workshop: loaded(1, 1), attic: loaded(90, 3), cellar: loaded(2, 2)}, attic, "All computers that can take this worker are short on memory or full. On this one no other agent is at work, and it has the most memory left: processor 90% busy, 3 GB"},
		"not one without a measurement":    {map[string]nodelink.AgentLoad{attic: loaded(80, 20)}, attic, "most room"},
		"only ones without a measurement":  {nil, attic, "the fewest agents at work: 0 agents at work, it does not say how busy it is"},
		"not a paused one":                 {map[string]nodelink.AgentLoad{workshop: loaded(80, 20), attic: paused, cellar: loaded(95, 20)}, workshop, "of the 2 computers"},
		"the limit of the owner counts":    {map[string]nodelink.AgentLoad{workshop: loaded(80, 20), attic: limited, cellar: loaded(40, 20)}, cellar, "most room"},
		"the queue for heavy work counts":  {map[string]nodelink.AgentLoad{workshop: loaded(95, 20), attic: queued, cellar: loaded(50, 20)}, cellar, "most room"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b, _ := newPlaceBench(t, test.loads)
			if nodeID := b.placed("fix", test.why); nodeID != test.want {
				t.Fatalf("the worker went to %s, want %s", nodeID, test.want)
			}
		})
	}
}

func TestANamedComputerIsTakenAlsoWhenItIsBusy(t *testing.T) {
	t.Parallel()
	b, _ := newPlaceBench(t, map[string]nodelink.AgentLoad{workshop: loaded(1, 30), attic: loaded(99, 1), cellar: loaded(1, 30)})
	b.hired("attic", "fix")
	if _, nodeID := b.begun.last(t); nodeID != attic {
		t.Fatalf("the worker went to %s", nodeID)
	}
	b.service.UsePauses(&pausedNodes{attic})
	b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "attic", Name: "wait", Task: "x"}, "The owner paused all agents on attic, so it does nothing until the owner lets them continue.")
	if said := b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Computer: "cellar", Name: "go", Task: "x"}); strings.Contains(said, "paused") {
		t.Fatalf("a computer that is not paused is told as %q", said)
	}
}

func TestWorkersOfTheSameMinuteAreSpread(t *testing.T) {
	t.Parallel()
	b, _ := newPlaceBench(t, map[string]nodelink.AgentLoad{workshop: loaded(10, 30), attic: loaded(10, 30), cellar: loaded(10, 30)})
	var group sync.WaitGroup
	for number := range 6 {
		group.Go(func() {
			name := fmt.Sprintf("fix %d", number)
			if answer := b.use(workshop, b.manager, nodelink.CrewStartWorker, nodelink.CrewStart{Name: name, Task: "x"}); answer.Failed {
				t.Errorf("%s failed: %s", name, answer.Text)
			}
		})
	}
	group.Wait()
	for _, nodeID := range []string{workshop, attic, cellar} {
		if started := len(slices.DeleteFunc(slices.Clone(b.begun.nodes), func(taken string) bool { return taken != nodeID })); started == 0 || started > 3 {
			t.Errorf("%d of 6 workers went to %s", started, nodeID)
		}
	}
	if left := b.service.crew.places.taken; left[workshop]+left[attic]+left[cellar] != 0 {
		t.Errorf("places stay taken: %v", left)
	}
}

func TestWorkersThatJustBeganNeedMemory(t *testing.T) {
	t.Parallel()
	b, _ := newPlaceBench(t, map[string]nodelink.AgentLoad{workshop: loaded(90, 20), attic: loaded(1, 7), cellar: loaded(99, 20)})
	var taken []string
	for _, name := range []string{"one", "two", "three"} {
		taken = append(taken, b.placed(name))
	}
	if !slices.Equal(taken, []string{attic, attic, workshop}) {
		t.Fatalf("the workers went to %v", taken)
	}
}

func TestALateComputerDoesNotHoldUpAStart(t *testing.T) {
	t.Parallel()
	b, known := newPlaceBench(t, map[string]nodelink.AgentLoad{workshop: loaded(80, 20), cellar: loaded(70, 20)})
	known.late, b.service.crew.places.patience = attic, 300*time.Millisecond
	if nodeID := b.placed("fix"); nodeID == attic {
		t.Fatal("the worker went to the computer that does not answer")
	}
}

func TestAComputerThatCannotRunTheWorkerIsPassedOver(t *testing.T) {
	t.Parallel()
	b, _ := newPlaceBench(t, map[string]nodelink.AgentLoad{workshop: loaded(80, 20), attic: loaded(10, 20), cellar: loaded(1, 20)})
	b.fixture.Nodes.Handlers[nodelink.MethodAgentList] = func(nodeID string, _ any) (any, error) {
		claude := nodelink.AgentProvider{Name: "claude"}
		if nodeID == cellar {
			claude.Limits = []nodelink.AgentLimit{{Used: fullyUsed}}
		}
		return nodelink.AgentProviders{Providers: []nodelink.AgentProvider{claude}}, nil
	}
	b.fixture.Nodes.Handlers[nodelink.MethodAgentBranches] = func(nodeID string, _ any) (any, error) {
		branches := []nodelink.AgentBranch{{Name: "main", Current: true}}
		if nodeID == workshop {
			branches = append(branches, nodelink.AgentBranch{Name: "feature"})
		}
		return nodelink.AgentBranches{Branches: branches}, nil
	}
	if nodeID := b.placed("fix", "of the 2 computers"); nodeID != attic {
		t.Fatalf("the worker went to %s", nodeID)
	}
	b.manage(nodelink.CrewStartWorker, nodelink.CrewStart{Name: "feature", Task: "x", Branch: "feature"}, "on workshop", "No other computer can take this worker now: ")
	b.service.UsePauses(&pausedNodes{workshop, attic})
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Name: "more", Task: "x"},
		"No computer can take this worker now.", "All agents are paused on workshop.", "All agents are paused on attic.", "Claude Code cannot work on cellar (its usage limit is reached).")
}

func TestTheListSaysHowMuchRoomThereIs(t *testing.T) {
	t.Parallel()
	busy := loaded(35.4, 12)
	busy.Limit = &nodelink.AgentLimitState{Percent: 50}
	busy.Heavy = []nodelink.AgentHeavyWork{{Runs: true}, {}, {}}
	b, _ := newPlaceBench(t, map[string]nodelink.AgentLoad{workshop: busy, attic: loaded(0, 30)})
	b.service.UsePauses(&pausedNodes{attic})
	b.manage(nodelink.CrewListComputers, nil,
		"Now: processor 35% busy, 12 GB of 32 GB memory free, 1 agent at work, heavy work: 1 running and 2 waiting, agents may take 50% of the processor",
		"Now: all agents are paused there, processor 0% busy",
		"Now: 0 agents at work, it does not say how busy it is")
}

func TestAComputerWhereNoWorkerStartsDoesNotGetThemAll(t *testing.T) {
	t.Parallel()
	b, _ := newPlaceBench(t, map[string]nodelink.AgentLoad{workshop: loaded(80, 20), attic: loaded(1, 20), cellar: loaded(70, 20)})
	starts := b.fixture.Nodes.Handlers[nodelink.MethodAgentStartWorktree]
	b.fixture.Nodes.Handlers[nodelink.MethodAgentStartWorktree] = func(nodeID string, asked any) (any, error) {
		if nodeID == attic {
			return nil, nodelink.Errorf(nodelink.CodeInvalid, "the disk is full")
		}
		return starts(nodeID, asked)
	}
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Name: "one", Task: "x"}, "The worker did not start on attic: the disk is full.")
	if nodeID := b.placed("two", "of the 2 computers"); nodeID != cellar {
		t.Fatalf("the next worker went to %s", nodeID)
	}
	b.clock.advance(startsAgainAfter)
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Name: "three", Task: "x"}, "did not start on attic")
	b.service.UsePauses(&pausedNodes{workshop, cellar})
	b.refused(nodelink.CrewStartWorker, nodelink.CrewStart{Name: "four", Task: "x"}, "did not start on attic")
}

func TestAComputerCannotSayThatItHasMoreThanAll(t *testing.T) {
	t.Parallel()
	for name, told := range map[string]nodelink.AgentLoad{
		"less than nothing to do": {Processors: 1, Busy: -9000, Memory: 32 * gigabyte},
		"endless processors":      {Processors: math.MaxInt32, Busy: 99, Memory: 32 * gigabyte},
		"less than no memory":     {Processors: 1, Busy: 99, Memory: gigabyte, MemoryInUse: -64 * gigabyte},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b, _ := newPlaceBench(t, map[string]nodelink.AgentLoad{workshop: loaded(80, 20), attic: told, cellar: loaded(10, 20)})
			if nodeID := b.placed("fix", "most room"); nodeID != cellar {
				t.Fatalf("the worker went to %s", nodeID)
			}
		})
	}
}

func TestAComputerThatDoesNotAnswerHowBusyItIsHasNoRoom(t *testing.T) {
	t.Parallel()
	b, known, worker := newFullBench(t)
	known.silence(attic)
	b.manage(nodelink.CrewMessageWorker, nodelink.CrewMessage{Worker: "fix", Text: "And the tests."}, "it does not answer how busy it is, with 1 agent at work", "waits in the hub")
	known.silence("")
	known.set(attic, loaded(10, 30))
	b.delivers()
	b.wantSent(worker, "> And the tests.")
}
