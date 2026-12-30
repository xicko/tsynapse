package tmux

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
)

const (
	OwnFolder = "terminals"

	longestSocket = 100
	linesKept     = 5000
	waitsAtMost   = "pause-after=2"
	startAttempts = 2
	hubNote       = "@hub"
	leftNote      = "@left"
	leaderNote    = "@leader"
	readsToTheEnd = "exec cat >/dev/null"
)

var (
	ErrNoKeeper = errors.New("no tmux from 3.3 on is here")

	colour     = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	heldFields = []string{"session_name", hubNote, leftNote, leaderNote, "pane_pid", "pane_dead"}
	endFields  = []string{"pane_dead", "pane_dead_status", "pane_dead_signal"}
)

type condition int

const (
	isGone condition = iota
	isAlive
	hasExited
)

type Keeper struct {
	server       Server
	socket       string
	launcher     []string
	guard        time.Duration
	startsWithin time.Duration
	late         atomic.Int32
}

type Shell struct {
	Name        string
	Hub         string
	Path        string
	Arguments   []string
	Directory   string
	Environment []string
	Columns     uint16
	Rows        uint16
	Foreground  string
	Background  string
}

type Held struct {
	Name   string
	Hub    string
	Left   time.Time
	Leader int
	IsDead bool
}

func NewKeeper(stateFolder string, launcher []string, guard time.Duration) *Keeper {
	socket := filepath.Join(stateFolder, OwnFolder, "tmux")
	return &Keeper{
		server:       Server{find: findProgram, where: func() []string { return []string{"-f", os.DevNull, "-S", socket} }},
		socket:       socket,
		launcher:     launcher,
		guard:        guard,
		startsWithin: startPatience,
	}
}

func (k *Keeper) runs(ctx context.Context) (version, error) {
	if len(k.socket) > longestSocket {
		return version{}, fmt.Errorf("%w: the settings folder has a long name", ErrNoKeeper)
	}
	printed, err := k.server.run(ctx, "display-message", "-p", "#{version}")
	if err != nil {
		printed, err = k.installed(ctx)
	}
	if err != nil {
		return version{}, fmt.Errorf("%w: %w", ErrNoKeeper, err)
	}
	running, isKnown := versionOf(printed)
	if !isKnown || !running.isAtLeast(3, 3) {
		return version{}, ErrNoKeeper
	}
	return running, nil
}

func (k *Keeper) installed(ctx context.Context) (string, error) {
	program, err := k.server.find(ctx)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	return ask(ctx, program, []string{"tmux", "-V"})
}

func (k *Keeper) start(ctx context.Context, wanted Shell) (*KeptShell, error) {
	running, err := k.runs(ctx)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(k.socket), 0o700); err != nil {
		return nil, fmt.Errorf("make the folder of the terminals: %w", err)
	}
	names, values, err := packed(wanted.Environment)
	if err != nil {
		return nil, err
	}
	mark := newMarks().record
	program, arguments, err := k.server.command(ctx, slices.Concat([]string{"-C"}, k.beginning(wanted, names, mark))...)
	if err != nil {
		return nil, err
	}
	for range startAttempts {
		var client *control
		client, err = startControl(program, arguments, wanted.Directory, append(Environment(os.Environ()), values...))
		if err != nil {
			return nil, err
		}
		var leader int
		leader, err = client.leaderAfter(mark)
		if err != nil {
			client.giveUp()
			k.Forget(context.WithoutCancel(ctx), wanted.Name)
			continue
		}
		opened := newKeptShell(k, wanted.Name, leader, running, client)
		go opened.pump()
		return opened, nil
	}
	return nil, err
}

func (k *Keeper) beginning(wanted Shell, names []string, mark string) []string {
	target := exactly(wanted.Name)
	commands := [][]string{
		{"set-option", "-g", "default-terminal", "xterm-256color"},
		{"set-option", "-g", "history-limit", strconv.Itoa(linesKept)},
		{"set-option", "-g", "status", "off"},
		{"set-option", "-g", "automatic-rename", "off"},
		{"set-option", "-g", "remain-on-exit", "on"},
		{"set-option", "-g", "remain-on-exit-format", ""},
		{"set-option", "-g", "update-environment", strings.Join(names, " ")},
		{"set-hook", "-g", "pane-died", `run-shell -b -C "detach-client -s '#{session_name}'"`},
		slices.Concat([]string{
			"new-session", "-f", waitsAtMost, "-P", "-F", mark + "#{pane_pid}", "-s", wanted.Name,
			"-x", strconv.Itoa(int(wanted.Columns)), "-y", strconv.Itoa(int(wanted.Rows)),
		}, k.launcher, []string{wanted.Path}, wanted.Arguments),
		{"pipe-pane", "-t", target, readsToTheEnd},
		{"set-option", "-t", target, hubNote, wanted.Hub},
		{"set-option", "-F", "-t", target, leaderNote, "#{pane_pid}"},
	}
	if colour.MatchString(wanted.Foreground) && colour.MatchString(wanted.Background) {
		style := "fg=" + wanted.Foreground + ",bg=" + wanted.Background
		commands = append(commands, []string{"set-option", "-w", "-t", target, "window-style", style})
	}
	var all []string
	for place, command := range commands {
		if place > 0 {
			all = append(all, ";")
		}
		all = append(all, literal(command)...)
	}
	return all
}

func literal(arguments []string) []string {
	safe := slices.Clone(arguments)
	for place, argument := range safe {
		if text, ends := strings.CutSuffix(argument, ";"); ends {
			safe[place] = text + `\;`
		}
	}
	return safe
}

func (k *Keeper) Held(ctx context.Context) ([]Held, error) {
	marks := newMarks()
	printed, err := k.server.run(ctx, "list-panes", "-a", "-F", marks.format("held", heldFields))
	if errors.Is(err, ErrNotRunning) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var held []Held
	for _, pane := range marks.records(printed, "held", heldFields) {
		if uuid.Validate(pane["session_name"]) != nil {
			continue
		}
		held = append(held, Held{
			Name:   pane["session_name"],
			Hub:    pane[hubNote],
			Left:   pane.time(leftNote),
			Leader: pane.leader(),
			IsDead: pane.is("pane_dead"),
		})
	}
	return held, nil
}

func (r record) leader() int {
	if noted := r.number(leaderNote); noted > 0 {
		return noted
	}
	return r.number("pane_pid")
}

func (k *Keeper) TakeUp(ctx context.Context, name string) (found *KeptShell, shown []byte, err error) {
	client, screen, err := k.attach(ctx, name)
	if err != nil {
		return nil, nil, err
	}
	running, _ := versionOf(screen.state["version"])
	found = newKeptShell(k, name, screen.state.leader(), running, client)
	if screen.state.is("pane_dead") {
		client.leave()
	}
	shown = found.redraw(screen)
	go found.pump()
	return found, shown, nil
}

func (k *Keeper) attach(ctx context.Context, name string) (*control, paneScreen, error) {
	program, arguments, err := k.server.command(ctx, "-C", "attach-session", "-f", waitsAtMost, "-t", exactly(name))
	if err != nil {
		return nil, paneScreen{}, err
	}
	client, err := startControl(program, arguments, os.TempDir(), Environment(os.Environ()))
	if err != nil {
		return nil, paneScreen{}, err
	}
	shown, err := client.look(name)
	if err != nil {
		client.giveUp()
		return nil, paneScreen{}, err
	}
	return client, shown, nil
}

func (k *Keeper) lookAt(name string) (now condition, exit int) {
	marks := newMarks()
	printed, err := k.server.run(context.Background(), "list-panes", "-t", exactly(name), "-F", marks.format("ended", endFields))
	if errors.Is(err, ErrNotRunning) {
		return isGone, unknownExit
	}
	if err != nil {
		return isAlive, unknownExit
	}
	panes := marks.records(printed, "ended", endFields)
	switch {
	case len(panes) == 0:
		return isGone, unknownExit
	case !panes[0].is("pane_dead"):
		return isAlive, unknownExit
	}
	if signal := signalNumber(panes[0]["pane_dead_signal"]); signal > 0 {
		return hasExited, signalBase + signal
	}
	if status, err := strconv.Atoi(panes[0]["pane_dead_status"]); err == nil {
		return hasExited, status
	}
	return hasExited, unknownExit
}

func (k *Keeper) Forget(ctx context.Context, name string) {
	_, _ = k.server.run(ctx, "kill-session", "-t", exactly(name))
}

func exactly(name string) string {
	return "=" + name + ":"
}
