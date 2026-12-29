//go:build darwin || linux

package processes

import (
	"bufio"
	"context"
	"math"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

func TestProcessesAreListedWithTheirMark(t *testing.T) {
	t.Parallel()
	marked := follow(t, "wait")
	marked.hears(t, "waits")
	find := func(withMarks bool, id int) member {
		processes, err := listProcesses(withMarks)
		if err != nil {
			t.Fatal(err)
		}
		index := slices.IndexFunc(processes, func(process member) bool { return process.id == id })
		if index < 0 {
			t.Fatalf("process %d is not listed", id)
		}
		return processes[index]
	}
	if self := find(true, os.Getpid()); self.parent != os.Getppid() || self.started == 0 {
		t.Errorf("this process is described as %+v", self)
	}
	if child := find(true, marked.id); child.mark != uniqueMark(t) || child.parent != os.Getpid() || child.group != marked.id {
		t.Errorf("a marked process is described as %+v", child)
	}
	if child := find(false, marked.id); child.mark != "" {
		t.Errorf("a mark was read that nobody asked for: %+v", child)
	}
}

func wantClose(t *testing.T, what string, got, want time.Duration) {
	t.Helper()
	if difference := math.Abs(float64(got-want)) / float64(want); difference > 0.15 {
		t.Errorf("%s: measured %s, want %s", what, got, want)
	}
}

func TestTheTimeOfAProcessIsTheOneThatItKnowsItself(t *testing.T) {
	t.Parallel()
	alone := follow(t, "burn", "700ms", "stay")
	spent := alone.hears(t, "burnt")
	used := alone.measure(t)
	wantClose(t, "one process", used.Processor, spent)
	if used.Processes != 1 || used.Memory < 1<<20 || used.Memory > 1<<30 {
		t.Errorf("one process is measured as %+v", used)
	}
}

func TestProcessesThatEndedStillCount(t *testing.T) {
	t.Parallel()
	several := follow(t, "together", "burn,400ms", "burn,400ms")
	spent := several.hears(t, "burnt") + several.hears(t, "burnt")
	spent += several.hears(t, "together")
	used := several.measure(t)
	wantClose(t, "two that ended and their parent", used.Processor, spent)
	if used.Processes != 1 {
		t.Errorf("%d processes, want the parent", used.Processes)
	}
}

func TestAProcessThatLeftIsMeasured(t *testing.T) {
	t.Parallel()
	gone := follow(t, "leave", "burn,600ms,stay")
	gone.measure(t)
	spent := gone.hears(t, "burnt")
	wantClose(t, "a process in a session of its own", gone.measure(t).Processor, spent)
	until.Equal(t, "the number of processes after its parent has ended", 1, func() int { return gone.measure(t).Processes })
}

func TestAProcessIsFoundWhenItsParentEndedBeforeTheFirstLook(t *testing.T) {
	t.Parallel()
	parent := helper("leave", "wait")
	parent.Env = append(parent.Env, Mark(uniqueMark(t)))
	parent.Stdout = nil
	output, err := parent.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	Prepare(parent)
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	leader := ProcessOf(parent.Process.Pid)
	late := &Tree{mark: uniqueMark(t), leader: leader.ID, orphans: orphans{since: leader.Started}}
	t.Cleanup(late.Kill)
	if _, err := bufio.NewReader(output).ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	if err := parent.Wait(); err != nil {
		t.Fatal(err)
	}
	for _, what := range []string{"the first look", "the next look"} {
		seen, err := Look()
		if err != nil {
			t.Fatal(err)
		}
		if members := late.Members(seen); len(members) != 1 {
			t.Fatalf("%s finds %+v, want the process that was left behind", what, members)
		}
	}
}

func TestWorkIsFoundAfterItsShellHasEnded(t *testing.T) {
	t.Parallel()
	agent := follow(t, "abandon")
	agent.hears(t, "abandoned")
	const withoutMarks = ""
	late, err := Follow(agent.command, withoutMarks, func(map[int]int64) {})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(late.Close)
	seen, err := Look()
	if err != nil {
		t.Fatal(err)
	}
	if used := late.Measure(seen); used.Processes != 2 {
		t.Errorf("%d processes are found, want the agent and what its shell left behind", used.Processes)
	}
}

func TestALookFromBeforeAProcessBeganForgetsNothing(t *testing.T) {
	t.Parallel()
	before, err := Look()
	if err != nil {
		t.Fatal(err)
	}
	unmarked := follow(t, "burn", "400ms", "stay")
	marks := func(name string) {
		unmarked.tree.mutex.Lock()
		defer unmarked.tree.mutex.Unlock()
		unmarked.tree.mark = name
	}
	marks("")
	t.Cleanup(func() { marks(uniqueMark(t)) })
	spent := unmarked.hears(t, "burnt")
	unmarked.measure(t)
	if used := unmarked.tree.Measure(before); used.Processes != 1 {
		t.Errorf("%d processes are measured with a look from before, want 1", used.Processes)
	}
	if members := unmarked.tree.Members(before); len(members) != 1 || members[0].ID != unmarked.id {
		t.Errorf("a look from before finds %+v, want process %d", members, unmarked.id)
	}
	used := unmarked.measure(t)
	wantClose(t, "a process after a look from before", used.Processor, spent)
	if used.Processes != 1 {
		t.Errorf("%d processes are left after a look from before, want 1", used.Processes)
	}
}

func TestSharesAreOfTheWholeComputer(t *testing.T) {
	t.Parallel()
	computer, err := ReadComputer(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if computer.Processors < 1 || computer.Memory < 1<<28 || computer.MemoryInUse <= 0 || computer.MemoryInUse >= computer.Memory || computer.Busy <= 0 {
		t.Fatalf("the computer is described as %+v", computer)
	}
	begun := time.Now()
	before := &look{at: begun, computer: Computer{Processors: 4, Busy: time.Minute, Rested: time.Minute}, uses: map[string]Use{"old": {Processor: 10 * time.Second}}}
	after := &look{
		at:       begun.Add(2 * time.Second),
		computer: Computer{Processors: 4, Busy: time.Minute + 6*time.Second, Rested: time.Minute + 2*time.Second},
		uses:     map[string]Use{"old": {Processor: 14 * time.Second, Memory: 5, Processes: 3}, "new": {Processor: time.Second}, "calm": {}},
	}
	got := after.since(before)
	if got.Busy != 75 || got.Over != 2*time.Second || got.Shares["old"] != (Share{Processor: 50, Memory: 5, Processes: 3}) || got.Shares["new"].Processor != 12.5 || got.Shares["calm"].Processor != 0 {
		t.Fatalf("the shares are %+v", got)
	}
}

func TestReadingTwiceLooksOnce(t *testing.T) {
	t.Parallel()
	working := follow(t, "burn", "1h")
	trees := map[string]*Tree{"one": working.tree}
	meter := &Meter{}
	first, err := meter.Read(t.Context(), trees)
	if err != nil {
		t.Fatal(err)
	}
	if share := first.Shares["one"]; share.Processor <= 0 || first.Busy <= 0 || first.Over < firstLook {
		t.Fatalf("the first reading is %+v", first)
	}
	meter.last.at = time.Now()
	again, err := meter.Read(t.Context(), trees)
	if err != nil || again.Over != first.Over || again.Shares["one"] != first.Shares["one"] {
		t.Fatalf("a second reading right after it is %+v, %v", again, err)
	}
	meter.last.at = meter.last.at.Add(-shortestLook)
	later, err := meter.Read(t.Context(), trees)
	if err != nil || later.Over == first.Over {
		t.Fatalf("a later reading is %+v, %v", later, err)
	}
	meter.last.at = meter.last.at.Add(-2 * longestLook)
	if fresh, err := meter.Read(t.Context(), trees); err != nil || fresh.Over > longestLook {
		t.Fatalf("after a long rest the reading covers %s, %v", fresh.Over, err)
	}
	ended, cancel := context.WithCancel(t.Context())
	cancel()
	for range 20 {
		slow := &Meter{last: &look{at: time.Now().Add(-firstLook)}}
		if _, err := slow.Read(ended, nil); err == nil {
			t.Fatal("a reading that nobody waits for was taken")
		}
	}
}
