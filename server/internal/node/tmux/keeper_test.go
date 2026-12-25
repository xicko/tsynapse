//go:build darwin || linux

package tmux

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node/executabletest"
	"github.com/xicko/tsynapse/server/internal/node/tmux/tmuxtest"
)

const waiting = 20 * time.Second

func newKeeper(t *testing.T, guard time.Duration) *Keeper {
	t.Helper()
	itself, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return NewKeeper(tmuxtest.StateFolder(t), []string{itself, LauncherCommand}, guard)
}

func (k *Keeper) script(t *testing.T, script string) (*KeptShell, Shell) {
	t.Helper()
	wanted := Shell{
		Name:        uuid.NewString(),
		Path:        "/bin/sh",
		Arguments:   []string{"-sh", "-c", script},
		Directory:   "/",
		Environment: []string{"PATH=" + os.Getenv("PATH"), "TERM=xterm-256color", "LANG=en_US.UTF-8"},
		Columns:     80,
		Rows:        24,
		Foreground:  "#102030",
		Background:  "#f0e0d0",
	}
	opened, err := k.Start(t.Context(), wanted)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(opened.Close)
	return opened, wanted
}

type reading struct {
	t     *testing.T
	pane  *KeptShell
	news  chan []byte
	shown bytes.Buffer
}

func read(t *testing.T, pane *KeptShell) *reading {
	t.Helper()
	started := &reading{t: t, pane: pane, news: make(chan []byte, 1024)}
	go func() {
		defer close(started.news)
		for {
			buffer := make([]byte, 4096)
			count, err := pane.Read(buffer)
			if err != nil {
				return
			}
			started.news <- buffer[:count]
		}
	}()
	return started
}

func (r *reading) waitFor(text string) {
	r.t.Helper()
	overdue := time.After(waiting)
	for !strings.Contains(r.shown.String(), text) {
		select {
		case output, goesOn := <-r.news:
			if !goesOn {
				r.t.Fatalf("the output ended without %q: %q", text, r.shown.String())
			}
			r.shown.Write(output)
		case <-overdue:
			r.t.Fatalf("%q never came: %q", text, r.shown.String())
		}
	}
}

func TestASilentTmuxIsNotTheEndOfAShell(t *testing.T) {
	keeper := newKeeper(t, time.Hour)
	_, wanted := keeper.script(t, "sleep 600")
	silent := &Keeper{server: keeper.server}
	silent.server.find = answeringWith(t, "exec yes").find
	if now, _ := silent.lookAt(wanted.Name); now != isAlive {
		t.Fatalf("while tmux does not answer the shell counts as %d", now)
	}
	keeper.Forget(t.Context(), wanted.Name)
	if now, _ := keeper.lookAt(wanted.Name); now != isGone {
		t.Fatalf("after it was ended the shell counts as %d", now)
	}
}

const asking = `stty raw -echo; ask() { printf "$1"; dd bs=1 count="$2" 2>/dev/null | od -An -c | tr -d ' \n'; printf '|\r\n'; }; `

func TestAProgramGetsOneAnswerToAQuestion(t *testing.T) {
	t.Parallel()
	keeper := newKeeper(t, time.Hour)
	running, err := keeper.runs(t.Context())
	if err != nil {
		t.Skipf("NOT TESTED: %v", err)
	}
	opened, _ := keeper.script(t, asking+`printf 'four'; ask '\033[6n' 6; ask '\033[5n' 4; printf 'ready'; sleep 600`)
	output := read(t, opened)
	output.waitFor("ready")
	text := output.shown.String()
	if strings.Contains(text, "\x1b[6n") || strings.Contains(text, "\x1b[5n") {
		t.Fatalf("the app answers a second time: %q", text)
	}
	if !strings.Contains(text, `033[1;5R|`) || !strings.Contains(text, `033[0n|`) {
		t.Fatalf("the program was not answered: %q", text)
	}
	if !running.isAtLeast(3, 4) {
		return
	}
	opened, _ = keeper.script(t, asking+`ask '\033]11;?\033\\' 25; ask '\033]10;?\033\\' 25; printf 'ready'; sleep 600`)
	output = read(t, opened)
	output.waitFor("ready")
	text = output.shown.String()
	if strings.Contains(text, "?") || !strings.Contains(text, "11;rgb:f0f0/e0e0/d0d0") || !strings.Contains(text, "10;rgb:1010/2020/3030") {
		t.Fatalf("the program hears of other colours: %q", text)
	}
}

func TestWhatIsTypedArrivesByteForByte(t *testing.T) {
	t.Parallel()
	opened, _ := newKeeper(t, time.Hour).script(t, `stty raw -echo; printf ready; dd bs=1 count=3072 2>/dev/null | od -An -v -tx1 | tr -d ' \n'; printf over; sleep 600`)
	output := read(t, opened)
	output.waitFor("ready")
	typed := make([]byte, 0, 3072)
	for place := range 3072 {
		typed = append(typed, byte(place))
	}
	opened.Type(typed)
	output.waitFor("over")
	if want := fmt.Sprintf("%x", typed); !strings.Contains(output.shown.String(), want) {
		t.Fatalf("%.300q arrived", output.shown.String())
	}
}

func TestTheScreenIsDrawnAgainAsItWas(t *testing.T) {
	t.Parallel()
	computer := tmuxtest.New(t)
	for name, script := range map[string]string{
		"a prompt after a lot of text":  `i=0; while [ $i -lt 90 ]; do i=$((i+1)); printf '\033[3%dmline %d\033[0m é✳\n' $((i%8)) $i; done; printf '\033]2;a title\a\033[1;4;44mprompt \033[?2004h'`,
		"plain text after many colours": `i=0; while [ $i -lt 90 ]; do i=$((i+1)); printf '\033[3%dmline %d\033[0m plain\nplain\n' $((i%8)) $i; done`,
		"a full screen program":         `seq 1 40; printf 'under\033[31m it\033[?1049h\033[2J\033[5;7H\033[7mover\033[0m it\033[3;20r\033[?25l\033[?1h\033=\033[?1002h\033[?1006h\033[11;9H'`,
		"colour over several lines":     `printf '\033[42;1mone\ntwo\nthree\033[0m\nfour\033(0lqk\033(B\n\n'`,
		"long lines":                    `printf '%0200d\n%0100d' 7 8`,
		"an empty screen":               `printf '\033[H'`,
	} {
		t.Run(name, func(t *testing.T) {
			keeper := newKeeper(t, time.Hour)
			written := filepath.Join(t.TempDir(), "written")
			opened, shell := keeper.script(t, script+"; : > '"+written+"'; sleep 600")
			go func() { _, _ = io.Copy(io.Discard, opened) }()
			waitForFile(t, written)
			target := exactly(shell.Name)
			look := func(run func(...string) string, target string) string {
				format := "#{cursor_x} #{cursor_y} #{cursor_flag} #{alternate_on} #{keypad_flag} #{keypad_cursor_flag} #{mouse_button_flag} #{mouse_sgr_flag} #{scroll_region_upper} #{scroll_region_lower} #{wrap_flag}"
				return run("display-message", "-p", "-t", target, format) + "\n" + run("capture-pane", "-p", "-e", "-S", "-", "-t", target)
			}
			ours := func(arguments ...string) string {
				printed, err := keeper.server.run(t.Context(), arguments...)
				if err != nil {
					t.Fatal(err)
				}
				return strings.TrimSuffix(printed, "\n")
			}
			before := settled(look, ours, target)
			opened.Close()

			_, shown, err := keeper.TakeUp(t.Context(), shell.Name)
			if err != nil {
				t.Fatal(err)
			}
			if after := look(ours, target); after != before {
				t.Fatalf("taking it up changed the screen from\n%s\nto\n%s", before, after)
			}
			file := filepath.Join(t.TempDir(), "shown")
			if err := os.WriteFile(file, shown, 0o600); err != nil {
				t.Fatal(err)
			}
			copied := computer.Run("new-session", "-d", "-x", "80", "-y", "24", "-P", "-F", "#{session_id}", "stty raw; cat '"+file+"'; : > '"+file+".drawn'; sleep 600")
			waitForFile(t, file+".drawn")
			again := settled(look, computer.Run, copied)
			if again != before {
				t.Fatalf("drawn again it is\n%q\nand it was\n%q", again, before)
			}
		})
	}
}

func waitForFile(t *testing.T, name string) {
	t.Helper()
	for began := time.Now(); time.Since(began) < 30*time.Second; time.Sleep(10 * time.Millisecond) {
		if _, err := os.Stat(name); err == nil {
			return
		}
	}
	t.Fatalf("%s did not come", filepath.Base(name))
}

func settled(look func(func(...string) string, string) string, run func(...string) string, target string) string {
	last, since := "", time.Now()
	for time.Since(since) < 500*time.Millisecond {
		if now := look(run, target); now != last {
			last, since = now, time.Now()
		}
		time.Sleep(50 * time.Millisecond)
	}
	return last
}

func TestAClientThatIsLostComesBack(t *testing.T) {
	t.Parallel()
	keeper := newKeeper(t, time.Hour)
	opened, _ := keeper.script(t, `echo first; while read line; do echo "got $line"; done`)
	output := read(t, opened)
	output.waitFor("first")
	_ = opened.current().client.Process.Kill()
	output.waitFor(startOver)
	output.shown.Reset()
	opened.Type([]byte("on\n"))
	output.waitFor("got on")
	if now, _ := opened.keeper.lookAt(opened.name); now != isAlive {
		t.Fatal("the shell is over")
	}
}

func TestAServerEndsAfterTheLastNode(t *testing.T) {
	t.Parallel()
	keeper := newKeeper(t, 3*time.Second)
	opened, shell := keeper.script(t, "sleep 600")
	time.Sleep(4 * time.Second)
	if now, _ := keeper.lookAt(shell.Name); now != isAlive {
		t.Fatal("the shell ended although its node is here")
	}
	opened.Close()
	for deadline := time.Now().Add(waiting); ; time.Sleep(100 * time.Millisecond) {
		if held, err := keeper.Held(t.Context()); err == nil && len(held) == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("the shell goes on without a node")
		}
	}
}

func TestOnlyATmuxThatIsKnownToWorkKeepsShells(t *testing.T) {
	t.Parallel()
	for printed, works := range map[string]bool{"tmux 3.2a": false, "tmux 3.3": true, "tmux next-3.9": true, "tmux master": false} {
		program := filepath.Join(t.TempDir(), "tmux")
		script := fmt.Sprintf("#!/bin/sh\n[ \"$1\" = -V ] && echo '%s' && exit 0\nexit 1\n", printed)
		if err := executabletest.WriteFile(program, []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		keeper := NewKeeper("/tmp/tsyn-none", nil, time.Hour)
		keeper.server.find = func(context.Context) (string, error) { return program, nil }
		if _, err := keeper.runs(t.Context()); (err == nil) != works || err != nil && !errors.Is(err, ErrNoKeeper) {
			t.Errorf("%s: %v", printed, err)
		}
	}
	missing := NewKeeper("/tmp/tsyn-none", nil, time.Hour)
	missing.server.find = func(context.Context) (string, error) { return "", exec.ErrNotFound }
	if _, err := missing.Start(t.Context(), Shell{}); !errors.Is(err, ErrNoKeeper) {
		t.Errorf("without tmux: %v", err)
	}
}

func TestCommandsReachTmuxAsTheyAre(t *testing.T) {
	t.Parallel()
	for _, last := range []string{";", `\;`, `a\\;`, "#{pid} $(id) `id` 'x' \"y\"", ""} {
		keeper := newKeeper(t, time.Hour)
		wanted := Shell{Name: uuid.NewString(), Path: "/bin/sh", Arguments: []string{"sh", "-c", `printf '<%s>' "$@"; sleep 600`, "sh", last, "next"}, Directory: "/", Environment: []string{"PATH=/usr/bin:/bin"}, Columns: 80, Rows: 24}
		started, err := keeper.Start(t.Context(), wanted)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(started.Close)
		read(t, started).waitFor("<" + last + "><next>")
	}
}
