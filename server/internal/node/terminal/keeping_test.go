//go:build darwin || linux

package terminal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/tmux/tmuxtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/scrollback"
)

type fakeHub struct {
	device string
	answer nodelink.TerminalSyncResult
	err    error
	asked  chan nodelink.TerminalSync
}

func (h *fakeHub) Hub() string {
	return h.device
}

func (h *fakeHub) Call(_ context.Context, method string, parameters, result any) error {
	report, isReport := parameters.(nodelink.TerminalSync)
	if method != nodelink.MethodTerminalSync || !isReport {
		return fmt.Errorf("unexpected %s", method)
	}
	h.asked <- report
	if h.err != nil {
		return h.err
	}
	encoded, err := json.Marshal(h.answer)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, result)
}

func newExecutor(t *testing.T) *Executor {
	t.Helper()
	return executorIn(t, "")
}

func executorIn(t *testing.T, stateFolder string) *Executor {
	t.Helper()
	executor := New(config.Node{StateDir: stateFolder}, newTestLogger(t))
	executor.limits.look = 20 * time.Millisecond
	t.Cleanup(executor.Close)
	return executor
}

func eachWay(t *testing.T, test func(t *testing.T, executor *Executor)) {
	t.Run("directly", func(t *testing.T) {
		t.Parallel()
		test(t, newExecutor(t))
	})
	t.Run("in tmux", func(t *testing.T) {
		t.Parallel()
		executor := executorIn(t, tmuxtest.StateFolder(t))
		test(t, executor)
		executor.TurnOff()
	})
}

type kept struct {
	*terminal
	id    string
	place nodelink.TerminalPlace
}

func (l *link) keep(t *testing.T, script string) *kept {
	t.Helper()
	id := uuid.NewString()
	stream, err := l.hub.Open(t.Context(), nodelink.MethodTerminalOpen, nodelink.TerminalOpen{
		Command: []string{"/bin/sh", "-c", script}, Columns: 80, Rows: 24, KeepAs: id,
	})
	if err != nil {
		t.Fatal(err)
	}
	opened := &kept{terminal: &terminal{t: t, stream: stream}, id: id}
	opened.wantPlace()
	return opened
}

func (l *link) join(t *testing.T, id string, after int64, watched bool) *kept {
	t.Helper()
	stream, err := l.hub.Open(t.Context(), nodelink.MethodTerminalJoin, nodelink.TerminalJoin{TerminalID: id, After: after, Watched: watched})
	if err != nil {
		t.Fatal(err)
	}
	joined := &kept{terminal: &terminal{t: t, stream: stream}, id: id}
	joined.wantPlace()
	return joined
}

func (k *kept) wantPlace() {
	k.t.Helper()
	for {
		output := k.receive()
		if output.Kept != nil {
			k.place = *output.Kept
			return
		}
		if len(output.Data) > 0 {
			k.t.Fatalf("%d bytes arrived before the computer said where they belong", len(output.Data))
		}
	}
}

func (k *kept) look(watched bool) {
	k.t.Helper()
	k.send(nodelink.TerminalInput{Watched: &watched})
	if watched {
		k.wantPlace()
	}
}

func (k *kept) wantRunning(program string) {
	k.t.Helper()
	for {
		if output := k.receive(); output.Running != nil && *output.Running == program {
			return
		}
	}
}

func (e *Executor) wantKept(t *testing.T, count int) {
	t.Helper()
	for deadline := time.Now().Add(patience); ; time.Sleep(checkInterval) {
		e.mutex.Lock()
		found := len(e.kept)
		e.mutex.Unlock()
		if found == count {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d terminals are kept, want %d", found, count)
		}
	}
}

func (e *Executor) sync(t *testing.T, hub *fakeHub) nodelink.TerminalSync {
	t.Helper()
	hub.asked = make(chan nodelink.TerminalSync, 16)
	finished := make(chan struct{})
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		defer close(finished)
		_ = e.Run(ctx, hub)
	}()
	t.Cleanup(func() {
		cancel()
		<-finished
	})
	select {
	case asked := <-hub.asked:
		return asked
	case <-time.After(patience):
		t.Fatal("the hub was not asked")
		return nodelink.TerminalSync{}
	}
}

func TestATerminalOutlivesItsLink(t *testing.T) {
	eachWay(t, func(t *testing.T, executor *Executor) {
		first := linkTo(t, executor.Handlers(nil))
		opened := first.keep(t, family+`read line; echo "got $line"; exit 4; exit 4`)
		opened.look(true)
		processes := opened.processes("family", familySize)
		_ = first.node.CloseNow()

		second := linkTo(t, executor.Handlers(nil))
		joined := second.join(t, opened.id, int64(opened.shown.Len()), true)
		if got := joined.place; got.From != int64(opened.shown.Len()) || got.Seen != got.From || got.Modes != "" {
			t.Fatalf("the computer goes on at %+v, want %d", got, opened.shown.Len())
		}
		wantRunning(t, processes)
		joined.enter("on")
		if exitCode, err := joined.finish(); err != nil || exitCode != 4 || !strings.Contains(joined.shown.String(), "got on") {
			t.Fatalf("ended with %d, %v after %q", exitCode, err, joined.shown.String())
		}
		wantGone(t, processes)
	})
}

func TestAProgramRunsToItsEndWhileNobodyLooks(t *testing.T) {
	eachWay(t, func(t *testing.T, executor *Executor) {
		const lines, width = 50_000, 100
		link := linkTo(t, executor.Handlers(nil))
		opened := link.keep(t, fmt.Sprintf(
			`stty -opost; printf '\033[?1049h'; awk 'BEGIN { for (line = 0; line < %d; line++) printf "%%0%dd\n", line }'; exit 6`, lines, width-1))

		exitCode, err := opened.finish()
		if err != nil || exitCode != 6 {
			t.Fatalf("exit code = %d, %v, want 6", exitCode, err)
		}
		joined := link.join(t, opened.id, 0, true)
		if exitCode, err := joined.finish(); err != nil || exitCode != 6 {
			t.Fatalf("exit code = %d, %v, want 6", exitCode, err)
		}
		total := int64(len("\x1b[?1049h") + lines*width)
		want := nodelink.TerminalPlace{From: total - scrollback.Size, Modes: "\x1b[?1049h"}
		if executor.keeper != nil && joined.place != want {
			wantAlmostTheEnd(t, joined.shown.String(), lines-1, width)
			return
		}
		if joined.place != want {
			t.Fatalf("the output goes on at %+v, want %+v", joined.place, want)
		}
		var all strings.Builder
		for line := range lines {
			fmt.Fprintf(&all, "%0*d\n", width-1, line)
		}
		wantSame(t, joined.shown.String(), all.String()[all.Len()-scrollback.Size:])
	})
}

func TestOutputStaysOnTheComputerUntilSomebodyLooks(t *testing.T) {
	eachWay(t, func(t *testing.T, executor *Executor) {
		link := linkTo(t, executor.Handlers(nil))
		opened := link.keep(t, `echo first; read line; echo second; read line`)
		ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
		defer cancel()
		for {
			var early nodelink.TerminalOutput
			if opened.stream.Receive(ctx, &early) != nil {
				break
			}
			if len(early.Data) > 0 {
				t.Fatalf("%q was sent although nobody looks", early.Data)
			}
		}
		opened.look(true)
		opened.waitFor("first")
		opened.look(false)
		opened.enter("")
		opened.look(true)
		if opened.place.From < int64(len("first")) || opened.place.Seen != opened.place.From {
			t.Fatalf("the output goes on at %+v, after what was seen", opened.place)
		}
		opened.waitFor("second")
	})
}

func (o *terminal) fillWindow() {
	o.t.Helper()
	for frames := 0; frames < nodelink.TerminalWindow; {
		output := o.receive()
		o.shown.Write(output.Data)
		if len(output.Data) > 0 {
			frames++
		}
	}
}

func TestAReaderThatStandsStillHoldsAProgramWithoutTmuxBack(t *testing.T) {
	t.Parallel()
	progress := filepath.Join(t.TempDir(), "progress")
	opened := linkTo(t, newExecutor(t).Handlers(nil)).keep(t, fmt.Sprintf(
		`read line; awk 'BEGIN { for (i = 1; ; i++) { print i; if (i %% 5000 == 0) { print i > "%s"; fflush() } } }'`, progress))
	opened.look(true)
	opened.enter("")
	opened.fillWindow()
	printed := func() int64 {
		written, err := os.Stat(progress)
		if errors.Is(err, fs.ErrNotExist) {
			return 0
		}
		if err != nil {
			t.Fatal(err)
		}
		return written.Size()
	}
	stopped := false
	for deadline := time.Now().Add(patience); !stopped && time.Now().Before(deadline); {
		before := printed()
		time.Sleep(time.Second)
		stopped = printed() == before
	}
	if !stopped {
		t.Fatal("the program goes on printing although nobody reads it")
	}
	held := printed()
	opened.send(nodelink.TerminalInput{Acknowledged: nodelink.TerminalWindow})
	for deadline := time.Now().Add(patience); printed() == held; opened.show() {
		if time.Now().After(deadline) {
			t.Fatal("the program does not go on although somebody reads it")
		}
	}
}

func TestASlowReaderGetsTheEndOfAKeptProgram(t *testing.T) {
	eachWay(t, func(t *testing.T, executor *Executor) {
		const last = 300_000
		opened := linkTo(t, executor.Handlers(nil)).keep(t, fmt.Sprintf(
			`stty -opost; read line; awk 'BEGIN { for (i = 1; i <= %d; i++) print i }'; exit 4`, last))
		opened.look(true)
		opened.enter("")
		opened.fillWindow()
		_, inTime, _ := strings.Cut(opened.shown.String(), "1\n")
		opened.send(nodelink.TerminalInput{Acknowledged: nodelink.TerminalWindow})
		if exitCode, err := opened.finish(); err != nil || exitCode != 4 {
			t.Fatalf("exit code = %d, %v, want 4", exitCode, err)
		}
		var want strings.Builder
		for line := range last {
			fmt.Fprintf(&want, "%d\n", line+1)
		}
		_, got, _ := strings.Cut(opened.shown.String(), "1\n")
		wantAll(t, executor, "1\n"+got, want.String(), len(inTime), last)
	})
}

func TestClosingAKeptTerminalEndsEveryProcess(t *testing.T) {
	eachWay(t, func(t *testing.T, executor *Executor) {
		link := linkTo(t, executor.Handlers(nil))
		opened := link.keep(t, family+"wait; sleep 600")
		opened.look(true)
		processes := opened.processes("family", familySize)
		opened.stream.Close()
		joined := link.join(t, opened.id, 0, false)
		wantRunning(t, processes)
		for range 2 {
			if err := link.hub.Call(t.Context(), nodelink.MethodTerminalClose, nodelink.TerminalClose{TerminalID: opened.id}, nil); err != nil {
				t.Fatal(err)
			}
			wantGone(t, processes)
		}
		if _, err := joined.finish(); !nodelink.HasCode(err, nodelink.CodeNotFound) {
			t.Fatalf("the open stream ended with %v, want not found", err)
		}
		executor.wantKept(t, 0)
		request := nodelink.TerminalJoin{TerminalID: opened.id}
		if err := link.hub.Call(t.Context(), nodelink.MethodTerminalJoin, request, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
			t.Fatalf("a closed terminal answered %v, want not found", err)
		}
	})
}

func TestTheNodeEndsKeptTerminalsWhenItMayNoLongerOfferThem(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(*testing.T, *Executor){
		"the hub does not trust it": func(t *testing.T, executor *Executor) {
			executor.sync(t, &fakeHub{err: nodelink.Errorf(nodelink.CodeForbidden, "not used")})
		},
		"the hub is older": func(t *testing.T, executor *Executor) {
			executor.sync(t, &fakeHub{err: nodelink.Errorf(nodelink.CodeUnknownMethod, "what?")})
		},
		"terminals are turned off": func(_ *testing.T, executor *Executor) { executor.TurnOff() },
		"the node stops":           func(_ *testing.T, executor *Executor) { executor.Close() },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			executor := newExecutor(t)
			link := linkTo(t, executor.Handlers(nil))
			opened := link.keep(t, family+"wait; sleep 600")
			opened.look(true)
			processes := opened.processes("family", familySize)
			end(t, executor)
			wantGone(t, processes)
			executor.wantKept(t, 0)
			if _, err := opened.finish(); !nodelink.HasCode(err, nodelink.CodeNotFound) {
				t.Fatalf("the stream ended with %v, want not found", err)
			}
		})
	}
}

func TestOnlyWhatTheHubDoesNotKnowIsClosed(t *testing.T) {
	eachWay(t, func(t *testing.T, executor *Executor) {
		here, elsewhere := &fakeHub{device: "nHUB"}, &fakeHub{device: "nOTHER"}
		link := linkTo(t, executor.Handlers(here))
		wanted, unknown := link.keep(t, "sleep 600"), link.keep(t, "sleep 600")
		foreign := linkTo(t, executor.Handlers(elsewhere)).keep(t, "sleep 600")

		here.answer.Close = []string{unknown.id, foreign.id, "nonsense"}
		asked := executor.sync(t, here).Terminals
		slices.Sort(asked)
		if want := slices.Sorted(slices.Values([]string{wanted.id, unknown.id})); !slices.Equal(asked, want) {
			t.Fatalf("the hub was told of %v, want only its own %v", asked, want)
		}
		executor.wantKept(t, 2)
		link.join(t, wanted.id, 0, false)
		request := nodelink.TerminalJoin{TerminalID: foreign.id}
		if err := link.hub.Call(t.Context(), nodelink.MethodTerminalJoin, request, nil); !nodelink.HasCode(err, nodelink.CodeNotFound) {
			t.Fatalf("a terminal of another hub answered %v, want not found", err)
		}
	})
}

func TestATerminalNobodyLooksAtEnds(t *testing.T) {
	t.Parallel()
	short := limits{alone: time.Hour, atPrompt: 300 * time.Millisecond, look: 20 * time.Millisecond}
	for name, testCase := range map[string]struct {
		script string
		limits limits
	}{
		"at a prompt":               {"read line", short},
		"after its end":             {"exit 3", short},
		"with a program for a day":  {"set -m; sleep 600", limits{alone: 300 * time.Millisecond, atPrompt: time.Hour, look: 20 * time.Millisecond}},
		"at a prompt after a while": {"set -m; sleep 1; read line", short},
	} {
		t.Run(name, func(t *testing.T) {
			eachWay(t, func(t *testing.T, executor *Executor) {
				executor.limits = testCase.limits
				linkTo(t, executor.Handlers(nil)).keep(t, testCase.script)
				executor.wantKept(t, 0)
			})
		})
	}
}

func TestATerminalThatWorksGoesOnAlone(t *testing.T) {
	t.Parallel()
	for name, testCase := range map[string]struct {
		script   string
		atPrompt time.Duration
		works    func(*kept)
	}{
		"with a program":           {"set -m; read line; sleep 600", 2 * time.Second, func(opened *kept) { opened.wantRunning("sleep") }},
		"with one in the back":     {"read line; sleep 600 & echo ready; read line", 2 * time.Second, func(opened *kept) { opened.waitFor("ready") }},
		"that prints now and then": {"read line; while :; do echo .; read -t 1 line; done", 5 * time.Second, func(opened *kept) { opened.waitFor(".") }},
	} {
		t.Run(name, func(t *testing.T) {
			eachWay(t, func(t *testing.T, executor *Executor) {
				executor.limits = limits{alone: time.Hour, atPrompt: testCase.atPrompt, look: 20 * time.Millisecond}
				opened := linkTo(t, executor.Handlers(nil)).keep(t, testCase.script)
				opened.look(true)
				opened.enter("")
				testCase.works(opened)
				opened.look(false)
				time.Sleep(testCase.atPrompt + time.Second)
				executor.wantKept(t, 1)
			})
		})
	}
}

func TestATerminalSomebodyLooksAtStays(t *testing.T) {
	eachWay(t, func(t *testing.T, executor *Executor) {
		executor.limits = limits{alone: 2 * time.Second, atPrompt: 2 * time.Second, look: 20 * time.Millisecond}
		link := linkTo(t, executor.Handlers(nil))
		opened := link.keep(t, "read line")
		opened.look(true)
		time.Sleep(3 * time.Second)
		executor.wantKept(t, 1)
		_ = link.node.CloseNow()
		executor.wantKept(t, 0)
	})
}

func TestTheHubHearsWhatRuns(t *testing.T) {
	eachWay(t, func(t *testing.T, executor *Executor) {
		opened := linkTo(t, executor.Handlers(nil)).keep(t, "set -m; read line; sleep 600; read line")
		opened.enter("")
		opened.wantRunning("sleep")
		opened.send(nodelink.TerminalInput{Data: []byte{3}})
		opened.wantRunning("")
	})
}

func TestAnAbandonedOpenIsNotKept(t *testing.T) {
	t.Parallel()
	executor := newExecutor(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	console, err := startDirect(launch{path: "/bin/sh", arguments: []string{"sh", "-c", "sleep 600"}, directory: "/"}, size{columns: 80, rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	opened := newSession(uuid.NewString(), "", console, &executor.usage, executor.logger)
	go opened.live()
	if err := executor.keep(ctx, opened); err == nil {
		t.Fatal("a terminal nobody waits for is kept")
	}
	opened.end(errClosed)
	<-opened.over
	executor.wantKept(t, 0)
}

func TestALiveViewEndsWhenNobodyLooksEvenWhileItPrints(t *testing.T) {
	t.Parallel()
	ended := make(chan struct{})
	executor := ForPhones(slog.New(slog.DiscardHandler), func(_ context.Context, request nodelink.TerminalOpen) (node.LiveView, error) {
		if request.Serial != "phone" {
			return node.LiveView{}, nodelink.Errorf(nodelink.CodeInvalid, "which phone?")
		}
		return node.LiveView{
			Path:      "/bin/sh",
			Arguments: []string{"adb", "-c", "while :; do echo $TERM; sleep 0.05; done"},
			Program:   "logcat",
			Ended:     func() { close(ended) },
		}, nil
	})
	t.Cleanup(executor.Close)
	if executor.limits.alone != nodelink.LiveViewLifeAlone {
		t.Fatalf("a live view waits for %s", executor.limits.alone)
	}
	executor.limits = limits{alone: time.Second, atPrompt: time.Second, look: 20 * time.Millisecond}
	link := linkTo(t, executor.Handlers(nil))
	stream, err := link.hub.Open(t.Context(), nodelink.MethodADBOpen, nodelink.TerminalOpen{Serial: "phone", Columns: 80, Rows: 24, KeepAs: uuid.NewString()})
	if err != nil {
		t.Fatal(err)
	}
	opened := &kept{terminal: &terminal{t: t, stream: stream}}
	opened.wantPlace()
	opened.look(true)
	opened.waitFor("xterm-256color")
	if executor.Busy() == "" {
		t.Fatal("the computer may sleep during a live view")
	}
	if reason := executor.Holds(); reason != "a phone is shown live" {
		t.Fatalf("a live view holds an update back with %q", reason)
	}
	opened.look(false)
	select {
	case <-ended:
	case <-time.After(patience):
		t.Fatal("the live view goes on without a viewer")
	}
	executor.wantKept(t, 0)
}
