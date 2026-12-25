//go:build darwin || linux

package throttle

import (
	"log/slog"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const (
	busyLoop = "while :; do :; done"
	detached = `trap '' HUP; "$SHELL_OF_TEST" -c 'set -m; (` + busyLoop + `) & (` + busyLoop + `) &' ; ` + busyLoop
)

type worker struct {
	t     *testing.T
	tree  *processes.Tree
	place *Place
}

func quiet() *slog.Logger { return slog.New(slog.DiscardHandler) }

func work(t *testing.T, throttle *Throttle, project, name, script string) *worker {
	t.Helper()
	command := exec.CommandContext(t.Context(), "sh", "-c", script)
	command.Env = append(os.Environ(), processes.Mark(t.Name()+name), "SHELL_OF_TEST=bash")
	processes.Prepare(command)
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	place := throttle.Enter(t.Context(), project, name, command.Process.Pid)
	tree, err := processes.Follow(command, t.Name()+name, func(map[int]int64) {})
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
	return &worker{t: t, tree: tree, place: place}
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

func percentFor(processorsWanted float64) (percent int, reached float64) {
	percent = max(1, int(processorsWanted*Unlimited/float64(processes.Processors())))
	return percent, float64(percent*processes.Processors()) / Unlimited
}

func checkLimit(t *testing.T, throttle *Throttle) {
	t.Helper()
	percent, wanted := percentFor(1)
	throttle.Set(t.Context(), percent)
	one := work(t, throttle, "shop", "one", detached)
	time.Sleep(700 * time.Millisecond)
	if members := one.use().Processes; members < 3 {
		t.Fatalf("%d processes work, want the detached ones, too", members)
	}
	if got := processorsOf(3*time.Second, one)[0]; got > 1.2*wanted || got < 0.4*wanted {
		t.Errorf("%d%% let through %.2f processors, want %.2f", percent, got, wanted)
	}
}

func checkSharing(t *testing.T, throttle *Throttle) {
	t.Helper()
	percent, wanted := percentFor(1)
	throttle.Set(t.Context(), percent)
	crowd := work(t, throttle, "shop", "one", detached)
	alone := work(t, throttle, "engine", "two", busyLoop)
	time.Sleep(time.Second)
	got := processorsOf(4*time.Second, crowd, alone)
	if sum := got[0] + got[1]; sum > 1.2*wanted || got[0] < 0.3*sum || got[1] < 0.3*sum {
		t.Errorf("two projects got %.2f and %.2f of %.2f processors", got[0], got[1], wanted)
	}
	alone.place.Leave()
	alone.tree.Kill()
	time.Sleep(500 * time.Millisecond)
	if left := processorsOf(3*time.Second, crowd)[0]; left < 1.2*got[0] {
		t.Errorf("a project got %.2f beside another one and %.2f alone", got[0], left)
	}
}

func checkPause(t *testing.T, throttle *Throttle) {
	t.Helper()
	percent, _ := percentFor(1)
	throttle.Set(t.Context(), percent)
	before := work(t, throttle, "shop", "one", detached)
	time.Sleep(700 * time.Millisecond)
	throttle.Set(t.Context(), Paused)
	during := work(t, throttle, "shop", "two", busyLoop)
	time.Sleep(200 * time.Millisecond)
	if got := processorsOf(1500*time.Millisecond, before, during); got[0]+got[1] > 0.05 {
		t.Errorf("paused agents took %.2f and %.2f processors", got[0], got[1])
	}
	if count := before.use().Processes; count < 3 {
		t.Errorf("%d processes are left after the pause began", count)
	}
	throttle.Set(t.Context(), percent)
	if got := processorsOf(3*time.Second, before, during); got[0]+got[1] < 0.3 {
		t.Errorf("after the pause the agents took %.2f and %.2f processors", got[0], got[1])
	}
	throttle.Set(t.Context(), Paused)
	during.place.Leave()
	if got := processorsOf(time.Second, during)[0]; got < 0.1 {
		t.Errorf("an agent that left during a pause took %.2f processors", got)
	}
}
