//go:build darwin || linux

package throttle

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	busyLoop = "while :; do :; done"
	detached = `trap '' HUP; "$SHELL_OF_TEST" -c 'set -m; (` + busyLoop + `) & (` + busyLoop + `) &' ; ` + busyLoop

	detachedCount = 2
	withDetached  = 1 + detachedCount

	busyPatience = 45 * time.Second
	busyLooks    = 8

	fewProcessors = 0.3
)

type worker struct {
	t      *testing.T
	leader int
	tree   *processes.Tree
	place  *Place
}

func quiet() *slog.Logger { return slog.New(slog.DiscardHandler) }

func work(t *testing.T, throttle *Throttle, project, name, script string) *worker {
	t.Helper()
	mark := fmt.Sprintf("%s-%s-%d", t.Name(), name, os.Getpid())
	command := exec.CommandContext(t.Context(), "sh", "-c", script)
	command.Env = append(os.Environ(), processes.Mark(mark), "SHELL_OF_TEST=bash")
	processes.Prepare(command)
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	place := throttle.Enter(t.Context(), project, name, command.Process.Pid)
	tree, err := processes.Follow(command, mark, func(map[int]int64) {})
	if err != nil {
		t.Fatal(err)
	}
	place.Follow(tree)
	t.Cleanup(func() {
		place.Leave()
		tree.Kill()
		_ = command.Wait()
		tree.Close()
	})
	if place == nil {
		t.Fatal("the worker has no place")
	}
	return &worker{t: t, leader: command.Process.Pid, tree: tree, place: place}
}

func childrenOf(t *testing.T, parent *worker) (children []processes.Member) {
	t.Helper()
	seen, err := processes.Look()
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range parent.tree.Members(seen) {
		if member.ID != parent.leader {
			children = append(children, member)
		}
	}
	return children
}

func (w *worker) use() processes.Use {
	w.t.Helper()
	seen, err := processes.Look()
	if err != nil {
		w.t.Fatal(err)
	}
	return w.tree.Measure(seen)
}

func processorsOf(length time.Duration, workers ...*worker) []float64 {
	began := time.Now()
	before := make([]time.Duration, len(workers))
	for index, one := range workers {
		before[index] = one.use().Processor
	}
	time.Sleep(length)
	busy := make([]float64, len(workers))
	for index, one := range workers {
		busy[index] = (one.use().Processor - before[index]).Seconds() / time.Since(began).Seconds()
	}
	return busy
}

func waitForWork(t *testing.T, amount time.Duration, workers ...*worker) {
	t.Helper()
	spent := func() (total time.Duration) {
		for _, one := range workers {
			total += one.use().Processor
		}
		return total
	}
	before, began := spent(), time.Now()
	for spent()-before < amount {
		if time.Since(began) > busyPatience {
			t.Fatalf("the agents did not get %s of the processors in %s", amount, busyPatience)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func waitForDetached(t *testing.T, one *worker) {
	t.Helper()
	seat := one.place.seat.(interface{ reaches(processes.Member) bool })
	isOutside := func(child processes.Member) bool { return !seat.reaches(child) }
	until.True(t, "the detached processes work inside of the limit", func() bool {
		children := childrenOf(t, one)
		return len(children) >= detachedCount && !slices.ContainsFunc(children, isOutside)
	})
}

func percentFor(processorsWanted float64) (percent int, reached float64) {
	percent = max(1, int(processorsWanted*Unlimited/float64(processes.Processors())))
	return percent, float64(percent*processes.Processors()) / Unlimited
}

func checkLimit(t *testing.T, throttle *Throttle) {
	t.Helper()
	percent, wanted := percentFor(1)
	throttle.Set(t.Context(), percent)
	one := work(t, throttle, "shop", "one", detached)
	waitForDetached(t, one)
	if got := processorsOf(3*time.Second, one)[0]; got > 1.2*wanted {
		t.Errorf("%d%% let through %.2f processors, want %.2f", percent, got, wanted)
	}
	waitForWork(t, inSeconds(wanted), one)
}

func checkSharing(t *testing.T, throttle *Throttle) {
	t.Helper()
	percent, wanted := percentFor(fewProcessors)
	throttle.Set(t.Context(), percent)
	crowd := work(t, throttle, "shop", "one", detached)
	alone := work(t, throttle, "engine", "two", busyLoop)
	waitForDetached(t, crowd)
	got := sharedEvenly(t, throttle, wanted, crowd, alone)
	alone.place.Leave()
	alone.tree.Kill()
	time.Sleep(500 * time.Millisecond)
	left := 0.0
	for range busyLooks {
		if left = processorsOf(3*time.Second, crowd)[0]; left >= 1.2*got {
			return
		}
	}
	throttle.Set(t.Context(), Unlimited)
	if free := processorsOf(3*time.Second, crowd)[0]; free < 1.2*got {
		t.Skipf("this computer is too busy to see a project alone, it got %.2f beside another one and %.2f without a limit", got, free)
	}
	t.Errorf("a project got %.2f beside another one and %.2f alone", got, left)
}

func sharedEvenly(t *testing.T, throttle *Throttle, wanted float64, crowd, alone *worker) (ofCrowd float64) {
	t.Helper()
	var got []float64
	isOver := false
	for range busyLooks {
		got = processorsOf(4*time.Second, crowd, alone)
		sum := got[0] + got[1]
		isOver = sum > 1.2*wanted
		if !isOver && sum > 0.7*wanted && min(got[0], got[1]) >= 0.3*sum {
			return got[0]
		}
	}
	if isOver {
		t.Fatalf("two projects got %.2f and %.2f of %.2f processors", got[0], got[1], wanted)
	}
	throttle.Set(t.Context(), Unlimited)
	if free := processorsOf(3*time.Second, alone)[0]; free < 1.5*got[1] {
		t.Skipf("this computer is too busy to see a limit shared, a project got %.2f processors with it and %.2f without", got[1], free)
	}
	t.Fatalf("two projects got %.2f and %.2f of %.2f processors", got[0], got[1], wanted)
	return 0
}

func checkPause(t *testing.T, throttle *Throttle) {
	t.Helper()
	percent, _ := percentFor(1)
	throttle.Set(t.Context(), percent)
	before := work(t, throttle, "shop", "one", detached)
	waitForDetached(t, before)
	throttle.Set(t.Context(), Paused)
	during := work(t, throttle, "shop", "two", busyLoop)
	time.Sleep(200 * time.Millisecond)
	if got := processorsOf(1500*time.Millisecond, before, during); got[0]+got[1] > 0.05 {
		t.Errorf("paused agents took %.2f and %.2f processors", got[0], got[1])
	}
	if count := before.use().Processes; count < withDetached {
		t.Errorf("%d processes are left after the pause began", count)
	}
	throttle.Set(t.Context(), percent)
	waitForWork(t, 200*time.Millisecond, before)
	waitForWork(t, 200*time.Millisecond, during)
	throttle.Set(t.Context(), Paused)
	during.place.Leave()
	waitForWork(t, 200*time.Millisecond, during)
}
