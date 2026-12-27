//go:build darwin || linux

package terminal

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (l *link) run(t *testing.T, ctx context.Context, request nodelink.TerminalRun) (nodelink.TerminalRan, error) {
	t.Helper()
	var ran nodelink.TerminalRan
	err := l.hub.Call(ctx, nodelink.MethodTerminalRun, request, &ran)
	return ran, err
}

func shellCommand(line string) []string {
	return []string{"sh", "-c", line}
}

func TestACommandRunsInItsFolderWithoutInputAndSecrets(t *testing.T) {
	t.Setenv(probedSecret, "hidden")
	folder, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "own"), []byte("#!/bin/sh\necho \"own $1\"; exit 3\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	computer := connect(t, config.Node{Shell: "/bin/sh"})
	ran, err := computer.run(t, t.Context(), nodelink.TerminalRun{Folder: folder, Command: shellCommand(`pwd; cat; echo "[$TSYN_PROBE]" "$TERM"; echo wrong >&2`)})
	if err != nil || ran.Output != folder+"\n[] dumb\nwrong\n" || ran.ExitCode != 0 || ran.Folder != folder || ran.LeftOut != 0 || ran.TimedOut {
		t.Fatalf("ran %+v, %v", ran, err)
	}
	if ran, err := computer.run(t, t.Context(), nodelink.TerminalRun{Folder: folder, Command: []string{"./own", "a b; c"}}); err != nil || ran.Output != "own a b; c\n" || ran.ExitCode != 3 {
		t.Fatalf("its own program ran as %+v, %v", ran, err)
	}
}

func TestACommandIsTriedBeforeItRuns(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	computer := connect(t, config.Node{Shell: "/bin/sh"})
	touching := []string{"touch", filepath.Join(folder, "made")}
	if ran, err := computer.run(t, t.Context(), nodelink.TerminalRun{Folder: folder, Command: touching, OnlyTry: true}); err != nil || ran.Folder != folder {
		t.Fatalf("tried %+v, %v", ran, err)
	}
	if _, err := os.Stat(touching[1]); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a command that was only tried did run: %v", err)
	}
	for name, test := range map[string]struct {
		request nodelink.TerminalRun
		code    nodelink.Code
	}{
		"no command":        {nodelink.TerminalRun{}, nodelink.CodeInvalid},
		"an empty name":     {nodelink.TerminalRun{Command: []string{""}}, nodelink.CodeInvalid},
		"a hidden end":      {nodelink.TerminalRun{Command: []string{"echo", "a\x00b"}}, nodelink.CodeInvalid},
		"no such folder":    {nodelink.TerminalRun{Command: touching, Folder: filepath.Join(folder, "none")}, nodelink.CodeInvalid},
		"no such program":   {nodelink.TerminalRun{Command: []string{"no-such-program-here"}}, nodelink.CodeNotFound},
		"neither of them":   {nodelink.TerminalRun{Command: []string{"no-such-program-here"}, Folder: filepath.Join(folder, "none")}, nodelink.CodeNotFound},
		"not in its folder": {nodelink.TerminalRun{Command: []string{"./touch"}, Folder: folder}, nodelink.CodeNotFound},
	} {
		if _, err := computer.run(t, t.Context(), test.request); !nodelink.HasCode(err, test.code) {
			t.Errorf("%s: %v, want %s", name, err, test.code)
		}
	}
}

func TestOnlyTheEndOfALongOutputIsKept(t *testing.T) {
	t.Parallel()
	computer := connect(t, config.Node{Shell: "/bin/sh"})
	ran, err := computer.run(t, t.Context(), nodelink.TerminalRun{Command: shellCommand(`i=0; while [ $i -lt 40000 ]; do echo "line $i"; i=$((i+1)); done; printf 'last \377'`)})
	if err != nil || len(ran.Output) > nodelink.CommandOutputEnd+2 || !strings.HasPrefix(ran.Output, "line ") || !strings.HasSuffix(ran.Output, "line 39999\nlast \uFFFD") {
		t.Fatalf("kept %d bytes, %v", len(ran.Output), err)
	}
	if ran.LeftOut < 300_000 {
		t.Fatalf("%d bytes are left out", ran.LeftOut)
	}
}

func TestACommandEndsWithItsTimeAndWithTheRequest(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	computer := connect(t, config.Node{Shell: "/bin/sh"})
	alive := filepath.Join(folder, "alive")
	stubborn := shellCommand(`trap '' TERM; (trap '' TERM; while :; do echo x >> ` + alive + `; sleep 0.05; done) & echo begun; wait; wait`)
	written := func() int64 {
		t.Helper()
		found, err := os.Stat(alive)
		if err != nil {
			t.Fatal(err)
		}
		return found.Size()
	}
	isStill := func() bool {
		before := written()
		time.Sleep(time.Second)
		return written() == before
	}
	ran, err := computer.run(t, t.Context(), nodelink.TerminalRun{Command: stubborn, Seconds: 1})
	if err != nil || !ran.TimedOut || !strings.HasPrefix(ran.Output, "begun\n") {
		t.Fatalf("after its time: %+v, %v", ran, err)
	}
	if !isStill() {
		t.Fatal("what the command started goes on after its time")
	}
	if err := os.Remove(alive); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	ended := make(chan error, 1)
	go func() {
		_, err := computer.run(t, ctx, nodelink.TerminalRun{Command: stubborn})
		ended <- err
	}()
	until.True(t, "the command begins", func() bool {
		_, err := os.Stat(alive)
		return err == nil
	})
	cancel()
	if err := until.Received(t, ended); !errors.Is(err, context.Canceled) {
		t.Fatalf("a request that was given up ends with %v", err)
	}
	time.Sleep(endPatience)
	until.True(t, "what the command started ends after the request was given up", isStill)
}

func TestAWatchedCommandSendsWhatItPrintsAndNoHalfLetters(t *testing.T) {
	t.Parallel()
	computer := connect(t, config.Node{Shell: "/bin/sh"})
	line := `printf 'first \303'; sleep 1.5; printf '\251 second'; sleep 1.5; echo ' third'`
	stream, err := computer.hub.Open(t.Context(), nodelink.MethodTerminalRun, nodelink.TerminalRun{Command: shellCommand(line), Watched: true, Seconds: 700})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	var parts []string
	for {
		var part nodelink.TerminalPart
		if stream.Receive(t.Context(), &part) != nil {
			break
		}
		parts = append(parts, part.Text)
	}
	var ran nodelink.TerminalRan
	if err := stream.Result(t.Context(), &ran); err != nil || ran.Output != "first é second third\n" {
		t.Fatalf("ran %+v, %v", ran, err)
	}
	if len(parts) < 2 || parts[0] != "first " || !strings.HasPrefix(ran.Output, strings.Join(parts, "")) {
		t.Fatalf("it sent %q", parts)
	}
}
