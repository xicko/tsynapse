package heavy

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/running"
	"github.com/xicko/tsynapse/server/internal/until"
)

const actVariable = "TSYN_HEAVY_TEST"

func TestMain(m *testing.M) {
	switch os.Getenv(actVariable) {
	case "":
		if err := os.Unsetenv(insideVariable); err != nil {
			panic(err)
		}
		os.Exit(m.Run())
	case "inside":
		fmt.Print(os.Getenv(insideVariable))
	case "fail":
		os.Exit(7)
	case "hold":
		if _, err := In(os.Args[1], 1).Wait(context.Background(), Work{Command: "hold"}, unheard); err != nil {
			os.Exit(1)
		}
		fmt.Println("holds")
		<-time.After(time.Hour)
	case "run":
		streams := running.Streams{Output: os.Stdout, Errors: os.Stderr}
		if err := In(os.Args[1], 1).Run(context.Background(), Work{SessionID: os.Args[2]}, os.Args[3:], streams); err != nil {
			os.Exit(1)
		}
	}
}

func quick(t *testing.T) *Queue {
	t.Helper()
	queue := In(t.TempDir(), 1)
	queue.lookAgain = 5 * time.Millisecond
	return queue
}

func unheard(Line) {}

func TestHeavyWorkRunsOneAtATimeInItsOrder(t *testing.T) {
	t.Parallel()
	queue := quick(t)
	var running, done atomic.Int32
	var order []int
	var group sync.WaitGroup
	for index := range 6 {
		turn, err := queue.join(t.Context(), Work{Command: fmt.Sprint(index)})
		if err != nil {
			t.Fatal(err)
		}
		group.Go(func() {
			for {
				_, hasBegun, err := queue.begin(t.Context(), turn, Work{Command: fmt.Sprint(index)}, nil)
				if err != nil {
					t.Error(err)
					return
				}
				if hasBegun {
					break
				}
				time.Sleep(queue.lookAgain)
			}
			if running.Add(1) != 1 {
				t.Error("two heavy things ran at once")
			}
			order = append(order, index)
			time.Sleep(10 * time.Millisecond)
			running.Add(-1)
			done.Add(1)
			if err := turn.End(); err != nil {
				t.Error(err)
			}
		})
	}
	group.Wait()
	if fmt.Sprint(order) != "[0 1 2 3 4 5]" {
		t.Errorf("they ran in the order %v", order)
	}
	if works, err := queue.List(); err != nil || len(works) != 0 {
		t.Errorf("%v are left, %v", works, err)
	}
	if files, _ := filepath.Glob(filepath.Join(queue.folder, "*")); len(files) != 1 {
		t.Errorf("%v are left", files)
	}
}

func TestTheQueueTellsWhatRunsAndWhatWaits(t *testing.T) {
	t.Parallel()
	queue := quick(t)
	if works, err := queue.List(); err != nil || works != nil {
		t.Errorf("before the first one the queue is %v, %v", works, err)
	}
	first, err := queue.Wait(t.Context(), Work{SessionID: "a", Command: "build"}, unheard)
	if err != nil {
		t.Fatal(err)
	}
	told := make(chan Line, 5)
	ctx, stop := context.WithCancel(t.Context())
	left := make(chan error)
	go func() {
		_, err := queue.Wait(ctx, Work{SessionID: "b", Command: "test"}, func(line Line) { told <- line })
		left <- err
	}()
	if line := until.Received(t, told); len(line.Running) != 1 || line.Running[0].Command != "build" || len(line.Before) != 0 {
		t.Errorf("the second one was told %+v", line)
	}
	works, err := queue.List()
	if err != nil || len(works) != 2 || !works[0].Runs() || works[1].Runs() || works[1].SessionID != "b" {
		t.Errorf("the queue is %+v, %v", works, err)
	}
	stop()
	if err := until.Received(t, left); !errors.Is(err, context.Canceled) {
		t.Errorf("leaving gave %v", err)
	}
	if works, _ := queue.List(); len(works) != 1 {
		t.Errorf("after one left the queue is %+v", works)
	}
	if err := first.End(); err != nil {
		t.Error(err)
	}
}

func TestWorkThatNeverEndsDoesNotHoldTheQueueForever(t *testing.T) {
	t.Parallel()
	queue := quick(t)
	server, err := queue.Wait(t.Context(), Work{Command: "serve"}, unheard)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = server.End() }()
	queue.longest = 40 * time.Millisecond
	next, err := queue.Wait(t.Context(), Work{Command: "build"}, unheard)
	if err != nil {
		t.Fatal(err)
	}
	queue.longest = time.Hour
	third, err := queue.join(t.Context(), Work{Command: "test"})
	if err != nil {
		t.Fatal(err)
	}
	if line, hasBegun, err := queue.begin(t.Context(), third, Work{}, nil); err != nil || hasBegun || len(line.Running) != 2 {
		t.Errorf("the third one waits for %+v, %v", line, err)
	}
	if err := errors.Join(third.End(), next.End()); err != nil {
		t.Error(err)
	}
}

func TestShownIsOneShortLine(t *testing.T) {
	t.Parallel()
	for wanted, arguments := range map[string][]string{
		"make test":                    {"make", "test"},
		"sh -c a b":                    {"sh", "-c", "a\n\tb\x1b\u202e"},
		strings.Repeat("ä", 119) + "…": {strings.Repeat("ä", 500)},
	} {
		if got := Shown(arguments); got != wanted {
			t.Errorf("%q is shown as %q", arguments, got)
		}
	}
}

func TestRunGivesBackWhatTheCommandSaid(t *testing.T) {
	queue := quick(t)
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var output, problems bytes.Buffer
	streams := running.Streams{Output: &output, Errors: &problems}
	t.Setenv(actVariable, "inside")
	if err := queue.Run(t.Context(), Work{SessionID: "a"}, []string{program}, streams); err != nil || output.String() != "1" || problems.Len() != 0 {
		t.Errorf("the command said %q and %q, %v", output.String(), problems.String(), err)
	}
	t.Setenv(actVariable, "fail")
	var ended running.EndedError
	if err := queue.Run(t.Context(), Work{SessionID: "a"}, []string{program}, streams); !errors.As(err, &ended) || ended.Code != 7 {
		t.Errorf("a command that fails gave %v", err)
	}
	if err := queue.Run(t.Context(), Work{SessionID: "a"}, nil, streams); !errors.Is(err, ErrNoCommand) {
		t.Errorf("no command gave %v", err)
	}
	if err := queue.Run(t.Context(), Work{SessionID: "a"}, []string{"no such program"}, streams); err == nil {
		t.Error("a command that does not exist ran")
	}
	if works, err := queue.List(); err != nil || len(works) != 0 {
		t.Errorf("%v are left, %v", works, err)
	}
}

func TestRunSaysThatItWaits(t *testing.T) {
	queue := quick(t)
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	first, err := queue.Wait(t.Context(), Work{Command: "make build"}, unheard)
	if err != nil {
		t.Fatal(err)
	}
	time.AfterFunc(150*time.Millisecond, func() { _ = first.End() })
	t.Setenv(actVariable, "inside")
	var problems bytes.Buffer
	if err := queue.Run(t.Context(), Work{}, []string{program}, running.Streams{Errors: &problems}); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"waits. 1 runs now: make build (since ", "It starts now, after "} {
		if !strings.Contains(problems.String(), part) {
			t.Errorf("it said %q, want %q in it", problems.String(), part)
		}
	}
	held, err := queue.Wait(t.Context(), Work{Command: "outer"}, unheard)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = held.End() }()
	t.Setenv(insideVariable, "1")
	for alone, wanted := range map[bool]string{false: "", true: "tsynapse: --alone changes nothing here, "} {
		problems.Reset()
		if err := queue.Run(t.Context(), Work{Alone: alone}, []string{program}, running.Streams{Errors: &problems}); err != nil {
			t.Errorf("heavy work inside of heavy work gave %v", err)
		}
		if said := problems.String(); !strings.HasPrefix(said, wanted) || (said == "") == alone {
			t.Errorf("with --alone %t it said %q", alone, said)
		}
	}
}
