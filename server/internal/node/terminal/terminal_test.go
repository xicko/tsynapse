//go:build darwin || linux

package terminal

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const family = `
sleep 600 & echo family=$!
nohup sleep 600 >/dev/null 2>&1 & echo family=$!
(trap "" HUP TERM INT; sleep 600; sleep 600) & echo family=$!
set -m
sleep 600 & echo family=$!
sh -c 'kill -STOP $$; sleep 600' & echo family=$!
echo family=$$
echo family=done
`

const familySize = 6

func TestLoginShellStartsInTheHomeDirectory(t *testing.T) {
	shell, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	account, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(shellSwitch, "1")
	t.Setenv(probedSecret, "hidden")
	opened := connect(t, config.Node{Shell: shell}).open(t, nodelink.TerminalOpen{})
	exitCode, err := opened.finish()
	if err != nil || exitCode != shellAnswer {
		t.Fatalf("exit code = %d, %v, want %d", exitCode, err, shellAnswer)
	}
	for _, want := range []string{
		"name=-" + filepath.Base(shell),
		"directory=" + account.HomeDir,
		"term=xterm-256color",
		"shell=" + shell,
		`probe=""`,
	} {
		if !strings.Contains(opened.shown.String(), want+"\r\n") {
			t.Errorf("the shell did not report %q, it reported %q", want, opened.shown.String())
		}
	}
}

func TestInputIsEchoedAndRun(t *testing.T) {
	t.Parallel()
	opened := connect(t, config.Node{}).open(t, nodelink.TerminalOpen{Command: []string{"/bin/sh"}})
	opened.enter("echo answer-$((40 + 2))")
	opened.waitFor("answer-42")
	if !strings.Contains(opened.shown.String(), "echo answer-$((40 + 2))") {
		t.Fatalf("the typed line was not echoed in %q", opened.shown.String())
	}
	opened.enter("exit 3")
	if exitCode, err := opened.finish(); err != nil || exitCode != 3 {
		t.Fatalf("exit code = %d, %v, want 3", exitCode, err)
	}
}

func TestExitCodeOfAKilledShell(t *testing.T) {
	t.Parallel()
	if exitCode, err := connect(t, config.Node{}).script(t, "kill -KILL $$").finish(); err != nil || exitCode != 137 {
		t.Fatalf("exit code = %d, %v, want 137", exitCode, err)
	}
}

func TestSignalsTheNodeIgnoresStillReachTheShell(t *testing.T) {
	t.Parallel()
	if os.Getenv(ignoringSwitch) == "" {
		again := exec.CommandContext(t.Context(), "/bin/sh", "-c", `trap "" HUP INT; exec "$0" "$@"`,
			os.Args[0], "-test.run=^"+t.Name()+"$")
		again.Env = append(os.Environ(), ignoringSwitch+"=1")
		if output, err := again.CombinedOutput(); err != nil {
			t.Fatalf("in a node that ignores the signals: %v\n%s", err, output)
		}
		return
	}
	link := connect(t, config.Node{})
	for name, want := range map[string]int{"HUP": 129, "INT": 130} {
		if exitCode, err := link.script(t, "kill -"+name+" $$; exit 0").finish(); err != nil || exitCode != want {
			t.Errorf("after %s the exit code = %d, %v, want %d", name, exitCode, err, want)
		}
	}
}

func TestResizeReachesTheProgram(t *testing.T) {
	t.Parallel()
	opened := connect(t, config.Node{}).open(t, nodelink.TerminalOpen{
		Command: []string{"/bin/sh", "-c", `trap 'stty size; exit 0' WINCH; stty size; while :; do sleep 0.05; done`},
		Columns: 91,
		Rows:    33,
	})
	opened.waitFor("33 91")
	opened.send(nodelink.TerminalInput{Columns: 120, Rows: 40})
	if exitCode, err := opened.finish(); err != nil || exitCode != 0 {
		t.Fatalf("exit code = %d, %v, want 0", exitCode, err)
	}
	if !strings.Contains(opened.shown.String(), "40 120") {
		t.Fatalf("the program did not see the new size in %q", opened.shown.String())
	}
}

func TestDirectory(t *testing.T) {
	t.Parallel()
	link := connect(t, config.Node{})
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	opened := link.open(t, nodelink.TerminalOpen{Command: []string{"/bin/sh", "-c", "sleep 0.1; pwd"}, Directory: folder})
	if _, err := opened.finish(); err != nil || !strings.Contains(opened.shown.String(), folder) {
		t.Fatalf("started in %q, %v, want %s", opened.shown.String(), err, folder)
	}

	file := filepath.Join(folder, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, directory := range []string{file, filepath.Join(folder, "missing"), "~nobody", "bad\x00name"} {
		err := link.hub.Call(t.Context(), nodelink.MethodTerminalOpen,
			nodelink.TerminalOpen{Command: []string{"/bin/pwd"}, Directory: directory, Columns: 80, Rows: 24}, nil)
		if !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("directory %q: error = %v, want invalid", directory, err)
		}
	}
}

func TestFindDirectoryUnderstandsHome(t *testing.T) {
	t.Parallel()
	home := t.TempDir()
	work := filepath.Join(home, "work")
	if err := os.Mkdir(work, 0o700); err != nil {
		t.Fatal(err)
	}
	for requested, want := range map[string]string{"": home, "~": home, "~/work": work, "work": work, work: work} {
		if got, err := findDirectory(home, requested); err != nil || got != want {
			t.Errorf("findDirectory(%q) = %q, %v, want %q", requested, got, err, want)
		}
	}
	missing := filepath.Join(home, "missing")
	if got, err := findDirectory(missing, ""); err != nil || got != "/" {
		t.Errorf("without a home directory the shell starts in %q, %v, want /", got, err)
	}
	if got, err := findDirectory(missing, "~"); err == nil {
		t.Errorf("a missing directory was accepted as %q", got)
	}
}

func TestBadRequestsAreRefused(t *testing.T) {
	t.Parallel()
	link := connect(t, config.Node{})
	cases := map[string]struct {
		request any
		code    nodelink.Code
	}{
		"no size":         {nodelink.TerminalOpen{}, nodelink.CodeInvalid},
		"not an object":   {"terminal", nodelink.CodeInvalid},
		"unknown command": {nodelink.TerminalOpen{Command: []string{"/no/such/program"}, Columns: 80, Rows: 24}, nodelink.CodeNotFound},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			if err := link.hub.Call(t.Context(), nodelink.MethodTerminalOpen, testCase.request, nil); !nodelink.HasCode(err, testCase.code) {
				t.Fatalf("error = %v, want %s", err, testCase.code)
			}
		})
	}
}

func TestClosingEndsEveryProcess(t *testing.T) {
	t.Parallel()
	link := connect(t, config.Node{})
	opened := link.script(t, family+"wait; sleep 600")
	processes := opened.processes("family", familySize)
	wantRunning(t, processes)
	opened.stream.Close()
	wantGone(t, processes)
}

func TestALostLinkEndsEveryProcess(t *testing.T) {
	t.Parallel()
	link := connect(t, config.Node{})
	processes := link.script(t, family+"wait; sleep 600").processes("family", familySize)
	wantRunning(t, processes)
	_ = link.node.CloseNow()
	wantGone(t, processes)
}

func TestLeavingTheShellEndsWhatItLeftBehind(t *testing.T) {
	t.Parallel()
	opened := connect(t, config.Node{}).script(t, family+"exit 5; exit 5")
	exitCode, err := opened.finish()
	if err != nil || exitCode != 5 {
		t.Fatalf("exit code = %d, %v, want 5", exitCode, err)
	}
	wantGone(t, opened.processes("family", familySize))
}

func TestAProcessThatLeftTheSessionDoesNotHoldTheTerminalOpen(t *testing.T) {
	t.Parallel()
	opened := connect(t, config.Node{}).script(t, `perl -e 'use POSIX; $| = 1; pipe(LEFT, LEAVES);
		if (fork == 0) { setsid(); $SIG{HUP} = "IGNORE"; print "other=$$\nother=done\n"; close LEAVES; sleep 3600; exit }
		close LEAVES; <LEFT>'; exit 6`)
	others := opened.processes("other", 1)
	t.Cleanup(func() { _ = unix.Kill(others[0], unix.SIGKILL) })
	if exitCode, err := opened.finish(); err != nil || exitCode != 6 {
		t.Fatalf("exit code = %d, %v, want 6", exitCode, err)
	}
	wantRunning(t, others)
}

func TestOutputWaitsForAcknowledgements(t *testing.T) {
	t.Parallel()
	const last = 300_000
	opened := connect(t, config.Node{}).script(t, fmt.Sprintf(`stty -opost; awk 'BEGIN { for (i = 1; i <= %d; i++) print i }'; exit 4`, last))

	for range nodelink.TerminalOutputAhead {
		opened.shown.Write(opened.receive().Data)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	var early nodelink.TerminalOutput
	if err := opened.stream.Receive(ctx, &early); err == nil {
		t.Fatalf("frame %d arrived before any was acknowledged", nodelink.TerminalOutputAhead+1)
	}
	opened.send(nodelink.TerminalInput{Acknowledged: nodelink.TerminalOutputAhead})

	if exitCode, err := opened.finish(); err != nil || exitCode != 4 {
		t.Fatalf("exit code = %d, %v, want 4", exitCode, err)
	}
	var want strings.Builder
	for line := range last {
		fmt.Fprintf(&want, "%d\n", line+1)
	}
	wantSame(t, opened.shown.String(), want.String())
}

func TestClosingANoisyTerminalKeepsTheLink(t *testing.T) {
	t.Parallel()
	link := connect(t, config.Node{})
	other := link.open(t, nodelink.TerminalOpen{Command: []string{"/bin/sh"}})
	for shown := range 30 {
		noisy := link.script(t, `echo noisy=$$; echo noisy=done; exec yes`)
		processes := noisy.processes("noisy", 1)
		wantRunning(t, processes)
		for range 10 * shown {
			noisy.show()
		}
		noisy.stream.Close()
		wantGone(t, processes)
	}
	other.enter("echo still-$((1 + 1))")
	other.waitFor("still-2")
}

func TestALargePasteArrivesWhole(t *testing.T) {
	t.Parallel()
	pasted := []byte(strings.Repeat("0123456789abcdef", 32<<10))
	opened := connect(t, config.Node{}).script(t, fmt.Sprintf(
		`stty raw -echo; echo ready; head -c %d | shasum -a 256`, len(pasted)))
	opened.waitFor("ready")

	window := nodelink.NewWindow(nodelink.TerminalWindow)
	failed := make(chan error, 1)
	go func() {
		for start := 0; start < len(pasted); start += 4 << 10 {
			if err := window.Acquire(t.Context()); err != nil {
				failed <- err
				return
			}
			if err := opened.stream.Send(t.Context(), nodelink.TerminalInput{Data: pasted[start : start+4<<10]}); err != nil {
				failed <- err
				return
			}
		}
		failed <- nil
	}()
	want := fmt.Sprintf("%x", sha256.Sum256(pasted))
	for !strings.Contains(opened.shown.String(), want) {
		output := opened.receive()
		if !window.Release(output.Acknowledged) {
			t.Fatal("the node acknowledged more input than was sent")
		}
		opened.shown.Write(output.Data)
	}
	if err := until.Received(t, failed); err != nil {
		t.Fatal(err)
	}
}

func TestBreakingTheWindowEndsTheTerminal(t *testing.T) {
	t.Parallel()
	link := connect(t, config.Node{})
	t.Run("too much input", func(t *testing.T) {
		opened := link.script(t, "stty raw -echo; echo busy=$$; echo busy=done; exec sleep 600")
		processes := opened.processes("busy", 1)
		for range 2*nodelink.TerminalWindow + 2 {
			_ = opened.stream.Send(t.Context(), nodelink.TerminalInput{Data: make([]byte, 2<<10)})
		}
		if _, err := opened.finish(); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Fatalf("error = %v, want invalid", err)
		}
		wantGone(t, processes)
	})
	t.Run("too many acknowledgements", func(t *testing.T) {
		opened := link.script(t, "exec sleep 600")
		opened.send(nodelink.TerminalInput{Acknowledged: 1})
		if _, err := opened.finish(); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Fatalf("error = %v, want invalid", err)
		}
	})
}

func TestSessionMembersIncludeThisProcess(t *testing.T) {
	t.Parallel()
	leader, err := unix.Getsid(0)
	if err != nil {
		t.Fatal(err)
	}
	if members, err := sessionMembers(leader); err != nil || !slices.Contains(members, os.Getpid()) {
		t.Fatalf("sessionMembers(%d) = %v, %v, want process %d among them", leader, members, err, os.Getpid())
	}
}

func TestTerminalsAreOffUntilTheNodeListsThem(t *testing.T) {
	t.Setenv("TSYN_HUB_URL", "http://127.0.0.1:1")
	settings, err := config.LoadNode()
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(settings.Capabilities, string(New(settings, nil).Capability())) {
		t.Fatalf("a node offers terminals by default: %v", settings.Capabilities)
	}
}

func TestAvailableNeedsAShell(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.DiscardHandler)
	if err := New(config.Node{}, logger).Available(t.Context()); err != nil {
		t.Fatalf("Available() = %v", err)
	}
	if err := New(config.Node{Shell: "/no/such/shell"}, logger).Available(t.Context()); err == nil {
		t.Fatal("a missing shell was accepted")
	}
}

func TestWhatIsTypedAndShownIsNotInTheLogOfTheNode(t *testing.T) {
	t.Parallel()
	log := &strings.Builder{}
	executor := New(config.Node{}, slog.New(slog.NewTextHandler(log, &slog.HandlerOptions{Level: slog.LevelDebug})))
	opened := linkTo(t, executor.Handlers(nil)).open(t, nodelink.TerminalOpen{Command: []string{"/bin/sh"}})
	opened.enter("echo shown-$((40 + 2)); exit 3")
	if exitCode, err := opened.finish(); err != nil || exitCode != 3 {
		t.Fatalf("exit code = %d, %v", exitCode, err)
	}
	executor.Close()
	if !strings.Contains(opened.shown.String(), "shown-42") || strings.Contains(log.String(), "shown-") {
		t.Fatalf("the terminal shows %q, and the log says %s", opened.shown.String(), log)
	}
}
