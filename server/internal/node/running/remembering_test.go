//go:build darwin || linux

package running

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/term"

	"github.com/xicko/tsynapse/server/internal/until"
)

var patience = until.Patience()

func inShell(script string) []string { return []string{"/bin/sh", "-c", script} }

func TestTheLastLineIsReadableAndShort(t *testing.T) {
	t.Parallel()
	for _, step := range []struct{ written, want string }{
		{"one\ntwo\n\n  \n", "two"},
		{"\x1b[32m✓\x1b[0m built in \x1b[1m3.2 s\x1b[0m\r\n", "✓ built in 3.2 s"},
		{"10 %\r55 %\r100 %\r\n", "100 %"},
		{"done\n──────────\n", "done"},
		{"\x1b]0;a title\x07ready\n", "ready"},
		{strings.Repeat("x", 100), strings.Repeat("x", 19) + "…"},
		{strings.Repeat("a long line\n", 10_000) + "the end\n", "the end"},
		{"\n\n", ""},
	} {
		last := &lastLine{}
		for piece := []byte(step.written); len(piece) > 0; piece = piece[min(7, len(piece)):] {
			_, _ = last.Write(piece[:min(7, len(piece))])
		}
		if got := last.shown(20); got != step.want {
			t.Errorf("%.40q gives %q, want %q", step.written, got, step.want)
		}
		if len(last.tail) > 2*rememberedBytes {
			t.Errorf("it keeps %d bytes", len(last.tail))
		}
	}
}

func TestACommandInAPipeKeepsItsStreamsAndItsCode(t *testing.T) {
	t.Parallel()
	for _, step := range []struct {
		script, output, problems, last string
		code                           int
	}{
		{"cat", "typed\n", "", "typed", 0},
		{"echo broken >&2; exit 4", "", "broken\n", "broken", 4},
		{"kill -KILL $$", "", "", "", 137},
	} {
		var output, problems bytes.Buffer
		last, err := Remembering(t.Context(), inShell(step.script), Streams{Input: strings.NewReader("typed\n"), Output: &output, Errors: &problems}, 100)
		if output.String() != step.output || problems.String() != step.problems || last != step.last {
			t.Errorf("%q wrote %q and %q, and the last line is %q", step.script, output.String(), problems.String(), last)
		}
		if ended, _ := errors.AsType[EndedError](err); ended.Code != step.code || (err == nil) != (step.code == 0) {
			t.Errorf("%q gives %v, want %d", step.script, err, step.code)
		}
	}
	if _, err := Remembering(t.Context(), []string{"no such program"}, Streams{Output: io.Discard, Errors: io.Discard}, 100); err == nil {
		t.Error("a command that does not exist ran")
	}
}

func TestACommandInATerminalHasATerminal(t *testing.T) {
	t.Parallel()
	screen, seen := openScreen(t)
	before, err := term.GetState(int(screen.Input.(interface{ Fd() uintptr }).Fd()))
	if err != nil {
		t.Fatal(err)
	}
	last, err := Remembering(t.Context(), inShell(`test -t 0 && test -t 1 && test -t 2 && stty size && printf '\033[32mready\033[0m\n'`), screen, 100)
	if err != nil || last != "ready" {
		t.Fatalf("the last line is %q, %v", last, err)
	}
	seen.waitFor(t, "\x1b[32mready")
	seen.waitFor(t, "31 97")
	after, err := term.GetState(int(screen.Input.(interface{ Fd() uintptr }).Fd()))
	if err != nil || *after != *before {
		t.Errorf("the terminal was left in another state, %v", err)
	}
}

func takesCtrlC(t *testing.T) {
	t.Helper()
	pressed := make(chan os.Signal, 1)
	signal.Notify(pressed, os.Interrupt)
	t.Cleanup(func() { signal.Stop(pressed) })
}

func TestCtrlCEndsTheCommandInATerminal(t *testing.T) {
	t.Parallel()
	takesCtrlC(t)
	screen, seen := openScreen(t)
	type outcome struct {
		last string
		err  error
	}
	ended := make(chan outcome, 1)
	go func() {
		last, err := Remembering(t.Context(), inShell("echo begun; exec sleep 60"), screen, 100)
		ended <- outcome{last, err}
	}()
	seen.waitFor(t, "begun")
	if _, err := seen.keyboard.Write([]byte{3}); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-ended:
		if code, isEnd := errors.AsType[EndedError](got.err); !isEnd || !code.WasInterrupted() {
			t.Fatalf("after Ctrl+C it gives %v", got.err)
		}
	case <-time.After(patience):
		t.Fatal("Ctrl+C did not end it")
	}
}

func openScreen(t *testing.T) (Streams, *watched) {
	t.Helper()
	outer, inner, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = inner.Close(), outer.Close() })
	if err := pty.Setsize(outer, &pty.Winsize{Rows: 31, Cols: 97}); err != nil {
		t.Fatal(err)
	}
	seen := &watched{keyboard: outer, pieces: make(chan string, 1000)}
	go func() {
		buffer := make([]byte, 4096)
		for {
			count, err := outer.Read(buffer)
			if err != nil {
				return
			}
			seen.pieces <- string(buffer[:count])
		}
	}()
	return Streams{Input: inner, Output: inner, Errors: inner}, seen
}

type watched struct {
	keyboard io.Writer
	pieces   chan string
	text     string
}

func (w *watched) waitFor(t *testing.T, part string) {
	t.Helper()
	for deadline := time.After(patience); !strings.Contains(w.text, part); {
		select {
		case piece := <-w.pieces:
			w.text += piece
		case <-deadline:
			t.Fatalf("the screen shows %q, want %q", w.text, part)
		}
	}
}

func TestWhatACommandStartedEndsWithIt(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	reader, writer := io.Pipe()
	ended := make(chan error, 1)
	go func() {
		ended <- Run(ctx, inShell("sleep 600 & echo $!; wait"), nil, Streams{Output: writer, Errors: io.Discard}, nil)
	}()
	line, err := bufio.NewReader(reader).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	started, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(started, syscall.SIGKILL) })
	cancel()
	select {
	case err := <-ended:
		if err == nil {
			t.Error("a command that was ended says that all went well")
		}
	case <-time.After(patience):
		t.Fatal("the command did not end")
	}
	until.True(t, "what the command started has ended", func() bool { return errors.Is(syscall.Kill(started, 0), syscall.ESRCH) })
}
