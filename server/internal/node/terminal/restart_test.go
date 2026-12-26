//go:build darwin || linux

package terminal

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/node/tmux/tmuxtest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	nodeSwitch = "TERMINAL_TEST_NODE"
	nodeFolder = "TERMINAL_TEST_FOLDER"

	talkative = `echo shell=$$; echo shell=done; i=0; while [ $i -lt 100 ]; do i=$((i+1)); echo "line $i"; done
while read line; do echo "got $line in $$"; done`
)

func runTestNode(hub, folder string) {
	ctx := context.Background()
	executor := New(config.Node{StateDir: folder}, slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err := executor.Available(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	connection, response, err := websocket.Dial(ctx, hub, nil)
	if err != nil {
		fmt.Fprintln(os.Stderr, err, response)
		os.Exit(1)
	}
	_ = nodelink.NewPeer(connection, "n", executor.Handlers(nil), executor.logger).Run(ctx)
	os.Exit(0)
}

type testNode struct {
	*link
	process *exec.Cmd
}

func startNode(t *testing.T, folder string) *testNode {
	t.Helper()
	itself, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	address, hubs := startHub(t)
	process := exec.CommandContext(t.Context(), itself)
	process.Env = append(os.Environ(), nodeSwitch+"="+address, nodeFolder+"="+folder)
	process.Stderr = os.Stderr
	if err := process.Start(); err != nil {
		t.Fatal(err)
	}
	node := &testNode{process: process}
	t.Cleanup(node.kill)
	select {
	case hub := <-hubs:
		node.link = &link{hub: hub}
	case <-time.After(patience):
		t.Fatal("the node did not come")
	}
	return node
}

func (n *testNode) kill() {
	_ = n.process.Process.Kill()
	_ = n.process.Wait()
}

func (e *Executor) restarted(t *testing.T) *Executor {
	t.Helper()
	return e.restartedWith(t, e.limits)
}

func (e *Executor) restartedWith(t *testing.T, limits limits) *Executor {
	t.Helper()
	next := executorIn(t, e.settings.StateDir)
	next.limits = limits
	if err := next.Available(t.Context()); err != nil {
		t.Fatal(err)
	}
	return next
}

func (l *link) close(t *testing.T, id string) {
	t.Helper()
	if err := l.hub.Call(t.Context(), nodelink.MethodTerminalClose, nodelink.TerminalClose{TerminalID: id}, nil); err != nil {
		t.Fatal(err)
	}
}

func TestAShellSurvivesANodeThatIsKilled(t *testing.T) {
	t.Parallel()
	folder := tmuxtest.StateFolder(t)
	first := startNode(t, folder)
	opened := first.keep(t, talkative)
	opened.look(true)
	shell := opened.processes("shell", 1)
	opened.waitFor("line 100")
	seen := int64(opened.shown.Len())

	for range 2 {
		first.kill()
		wantRunning(t, shell)
		first = startNode(t, folder)
		joined := first.join(t, opened.id, seen, true)
		if joined.place.From >= seen || joined.place.Seen <= joined.place.From {
			t.Fatalf("the output goes on at %+v, after %d", joined.place, seen)
		}
		joined.enter("a word")
		joined.waitFor(fmt.Sprintf("got a word in %d", shell[0]))
		text := joined.shown.String()
		for _, line := range []string{"shell=" + strconv.Itoa(shell[0]), "line 1", "line 57", "line 100"} {
			if !strings.Contains(text, line+"\r\n") {
				t.Fatalf("%q is missing in %q", line, text)
			}
		}
		seen = joined.place.From + int64(len(text))
	}
	first.close(t, opened.id)
	wantGone(t, shell)
}

func TestAStoppingNodeLetsItsShellsGoOn(t *testing.T) {
	t.Parallel()
	executor := executorIn(t, tmuxtest.StateFolder(t))
	opened := linkTo(t, executor.Handlers(nil)).keep(t, family+"wait; sleep 600")
	opened.look(true)
	processes := opened.processes("family", familySize)
	if reason := executor.Holds(); reason != "" {
		t.Fatalf("the terminal holds an update back: %s", reason)
	}
	executor.Close()
	if _, err := opened.finish(); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
		t.Fatalf("the stream ended with %v, so the hub gives the terminal up", err)
	}
	wantRunning(t, processes)

	next := executor.restarted(t)
	if asked := next.sync(t, &fakeHub{}).Terminals; !slices.Equal(asked, []string{opened.id}) {
		t.Fatalf("the hub was told of %v, want %s", asked, opened.id)
	}
	wantRunning(t, processes)
	next.TurnOff()
	wantGone(t, processes)
	next.wantKept(t, 0)
}

func TestWhatIsLeftBehindEndsWithoutTerminals(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(executor *Executor){
		"the node starts without them": func(executor *Executor) { executor.SwitchedOff() },
		"tsynapse is uninstalled": func(executor *Executor) {
			EndEverything(context.Background(), executor.settings.StateDir, executor.logger)
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			executor := executorIn(t, tmuxtest.StateFolder(t))
			opened := linkTo(t, executor.Handlers(nil)).keep(t, family+"wait; sleep 600")
			opened.look(true)
			processes := opened.processes("family", familySize)
			executor.Close()
			wantRunning(t, processes)
			end(executorIn(t, executor.settings.StateDir))
			wantGone(t, processes)
		})
	}
}

func TestAShellThatEndedWithoutTheNodeTellsHow(t *testing.T) {
	t.Parallel()
	executor := executorIn(t, tmuxtest.StateFolder(t))
	folder := t.TempDir()
	left := filepath.Join(folder, "left")
	opened := linkTo(t, executor.Handlers(nil)).keep(t, fmt.Sprintf(
		`(trap '' HUP; exec sleep 600) & echo left=$!; echo left=done; while [ ! -e '%s' ]; do sleep 0.05; done; echo goodbye; exit 5`, left))
	opened.look(true)
	background := opened.processes("left", 1)
	executor.Close()
	if err := os.WriteFile(left, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	wantRunning(t, background)
	time.Sleep(time.Second)

	next := executor.restarted(t)
	wantGone(t, background)
	joined := linkTo(t, next.Handlers(nil)).join(t, opened.id, int64(opened.shown.Len()), true)
	if code, err := joined.finish(); err != nil || code != 5 || !strings.Contains(joined.shown.String(), "goodbye") {
		t.Fatalf("ended with %d, %v after %q", code, err, joined.shown.String())
	}
}

func TestOnlyAHubThatAnswersEndsWhatWasTakenUp(t *testing.T) {
	t.Parallel()
	executor := executorIn(t, tmuxtest.StateFolder(t))
	here, elsewhere := &fakeHub{device: "nHUB"}, &fakeHub{device: "nOTHER"}
	ours := linkTo(t, executor.Handlers(here)).keep(t, "sleep 600")
	theirs := linkTo(t, executor.Handlers(elsewhere)).keep(t, "sleep 600")
	executor.Close()

	next := executor.restarted(t)
	away := &fakeHub{device: "nHUB", err: errors.New("the hub is away")}
	next.sync(t, away)
	time.Sleep(200 * time.Millisecond)
	next.wantKept(t, 2)

	next.sync(t, here)
	next.wantKept(t, 1)
	linkTo(t, next.Handlers(here)).join(t, ours.id, 0, false)
	if next.find(elsewhere, theirs.id) != nil {
		t.Fatal("a terminal of another hub is still open")
	}
	next.sync(t, &fakeHub{device: "nHUB", answer: nodelink.TerminalSyncResult{Close: []string{ours.id}}})
	next.wantKept(t, 0)
}

func TestTheTimeAloneGoesOnThroughARestart(t *testing.T) {
	t.Parallel()
	executor := executorIn(t, tmuxtest.StateFolder(t))
	linkTo(t, executor.Handlers(nil)).keep(t, "set -m; sleep 600")
	time.Sleep(1500 * time.Millisecond)
	executor.Close()
	shorter := executor.limits
	shorter.alone = 1500 * time.Millisecond
	executor.restartedWith(t, shorter).wantKept(t, 0)
}

func TestTheSizeSurvivesARestart(t *testing.T) {
	t.Parallel()
	executor := executorIn(t, tmuxtest.StateFolder(t))
	opened := linkTo(t, executor.Handlers(nil)).keep(t, "while sleep 0.1; do stty size; done")
	opened.look(true)
	opened.send(nodelink.TerminalInput{Columns: 101, Rows: 33})
	opened.waitFor("33 101")
	executor.Close()
	joined := linkTo(t, executor.restarted(t).Handlers(nil)).join(t, opened.id, 0, true)
	joined.waitFor("33 101")
	joined.shown.Reset()
	joined.waitFor("33 101\r\n33 101")
	joined.send(nodelink.TerminalInput{Columns: 47, Rows: 36})
	joined.waitFor("36 47")
}

func TestAShellInTmuxHasTheSameEnvironment(t *testing.T) {
	large := "TSYNAPSE_TEST_LARGE=" + strings.Repeat("0123456789", 5000)
	name, value, _ := strings.Cut(large, "=")
	t.Setenv(name, value)
	t.Setenv("TMUX", "/tmp/tmux-0/default,1,0")
	environmentIn := func(executor *Executor) []string {
		folder := t.TempDir()
		file := filepath.Join(folder, "environment")
		opened := linkTo(t, executor.Handlers(nil)).keep(t, fmt.Sprintf(`env > '%s'; pwd; test -t 0 && test -t 1 && echo whole`, file))
		if code, err := opened.finish(); err != nil || code != 0 {
			t.Fatalf("ended with %d, %v", code, err)
		}
		written, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		return slices.Sorted(strings.Lines(string(written)))
	}
	directly, inTmux := environmentIn(newExecutor(t)), environmentIn(executorIn(t, tmuxtest.StateFolder(t)))
	if !slices.Contains(directly, large+"\n") {
		t.Fatal("the shell does not get a large variable")
	}
	mark := endsWithNode + "=yes\n"
	if !slices.Contains(directly, mark) || slices.Contains(inTmux, mark) {
		t.Fatal("a shell does not know whether it ends with the node")
	}
	directly = slices.DeleteFunc(directly, func(line string) bool { return line == mark })
	if !slices.Equal(directly, inTmux) {
		t.Fatalf("the environments differ:\n%.2000q\n%.2000q", directly, inTmux)
	}
}

func TestAProgramIsInterruptedWhileItsOutputWaits(t *testing.T) {
	eachWay(t, func(t *testing.T, executor *Executor) {
		opened := linkTo(t, executor.Handlers(nil)).keep(t, `trap 'echo; echo interrupted=$?; exit 9' INT; while :; do echo again and again; done`)
		opened.look(true)
		for frames := 0; frames < nodelink.TerminalWindow; {
			if len(opened.receive().Data) > 0 {
				frames++
			}
		}
		time.Sleep(time.Second)
		opened.send(nodelink.TerminalInput{Data: []byte{3}})
		opened.send(nodelink.TerminalInput{Acknowledged: nodelink.TerminalWindow})
		if code, err := opened.finish(); err != nil || code != 9 {
			t.Fatalf("ended with %d, %v", code, err)
		}
	})
}

func TestAComputerWithoutAUsableTmuxOpensANormalTerminal(t *testing.T) {
	t.Parallel()
	long := filepath.Join(tmuxtest.StateFolder(t), strings.Repeat("long", 25))
	executor := executorIn(t, long)
	opened := linkTo(t, executor.Handlers(nil)).keep(t, "read line; exit 3")
	if executor.Holds() == "" {
		t.Fatal("the terminal does not end with the node")
	}
	for by, own := range map[node.Asker]bool{{}: false, {InTerminal: true}: true} {
		if work := executor.Work(by); len(work) != 1 || work[0].Own != own {
			t.Fatalf("an installation from %+v would end %+v", by, work)
		}
	}
	opened.enter("")
	if code, err := opened.finish(); err != nil || code != 3 {
		t.Fatalf("ended with %d, %v", code, err)
	}
}

func TestATmuxThatHangsDoesNotCostATerminal(t *testing.T) {
	executor := executorIn(t, tmuxtest.StateFolder(t))
	folder := t.TempDir()
	asked, answers := filepath.Join(folder, "asked"), filepath.Join(folder, "answers")
	script := "#!/bin/sh\necho \"$*\" >> '" + asked + "'\nwhile [ ! -e '" + answers + "' ]; do sleep 0.1; done\nexit 1\n"
	if err := executabletest.WriteFile(filepath.Join(folder, "tmux"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", folder+string(os.PathListSeparator)+os.Getenv("PATH"))
	link := linkTo(t, executor.Handlers(nil))
	for _, limit := range []time.Duration{tmux.StartsWithin + 2*time.Second, 2 * time.Second} {
		began := time.Now()
		opened := link.keep(t, "read line; exit 3")
		if took := time.Since(began); took > limit || executor.Holds() == "" {
			t.Fatalf("a normal terminal came after %v, want one within %v", took, limit)
		}
		opened.enter("")
		if code, err := opened.finish(); err != nil || code != 3 {
			t.Fatalf("ended with %d, %v", code, err)
		}
	}
	if err := os.WriteFile(answers, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(patience); ; time.Sleep(50 * time.Millisecond) {
		if questions, _ := os.ReadFile(asked); strings.Contains(string(questions), "kill-session") {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("nobody ends the shell that may still come")
		}
	}
}

func TestATerminalStaysOutOfTmuxWhenAsked(t *testing.T) {
	t.Parallel()
	folder := tmuxtest.StateFolder(t)
	executor := executorIn(t, folder)
	link := linkTo(t, executor.Handlers(nil))
	link.open(t, nodelink.TerminalOpen{Command: []string{"/bin/sh", "-c", "sleep 600"}})
	if entries, err := os.ReadDir(folder); err != nil || len(entries) > 0 {
		t.Fatalf("a terminal that is not kept left %v, %v", entries, err)
	}
	request := nodelink.TerminalOpen{Command: []string{"/bin/sh", "-c", "sleep 600"}, Columns: 80, Rows: 24, WithoutTmux: true}
	request.KeepAs = "01900000-0000-7000-8000-000000000001"
	stream, err := link.hub.Open(t.Context(), nodelink.MethodTerminalOpen, request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stream.Close)
	(&terminal{t: t, stream: stream}).receive()
	if entries, err := os.ReadDir(folder); err != nil || len(entries) > 0 {
		t.Fatalf("a terminal without tmux left %v, %v", entries, err)
	}
}
