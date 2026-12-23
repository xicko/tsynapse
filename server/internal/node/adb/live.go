package adb

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const unknownProgram = "a program"

var programName = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)

type LiveViews interface {
	Handlers(hub node.Caller) map[string]nodelink.Handler
	Run(ctx context.Context, hub node.Caller) error
	Busy() string
	Holds() string
	TurnOff()
	Close()
}

func (e *Executor) ShowLiveIn(views LiveViews) {
	e.live = views
}

func (e *Executor) Busy() string {
	if e.live == nil {
		return ""
	}
	return e.live.Busy()
}

func (e *Executor) Holds() string {
	if e.live == nil {
		return ""
	}
	return e.live.Holds()
}

func (e *Executor) TurnOff() {
	if e.live != nil {
		e.live.TurnOff()
	}
}

func (e *Executor) Close() {
	if e.live != nil {
		e.live.Close()
	}
}

func (e *Executor) LiveView(ctx context.Context, request nodelink.TerminalOpen) (node.LiveView, error) {
	if len(request.Command) == 0 {
		request.Command = []string{"shell"}
	}
	if err := checkCommand(request.Serial, request.Command); err != nil {
		return node.LiveView{}, err
	}
	device, found, err := e.find(ctx, request.Serial)
	if err != nil {
		return node.LiveView{}, err
	}
	if !found || device.State != stateReady {
		return node.LiveView{}, nodelink.Errorf(nodelink.CodeUnavailable, "the device is not connected to this computer")
	}
	path, err := e.program(ctx)
	if err != nil {
		return node.LiveView{}, err
	}
	return node.LiveView{
		Path:      path,
		Arguments: slices.Concat([]string{path, "-s", request.Serial}, onScreen(request.Command)),
		Program:   programOf(request.Command),
		Ended:     e.connections.hold(request.Serial),
	}, nil
}

func onScreen(command []string) []string {
	if command[0] != "shell" || len(command) == 1 || strings.HasPrefix(command[1], "-") {
		return command
	}
	return slices.Insert(slices.Clone(command), 1, "-t")
}

func programOf(command []string) string {
	if command[0] != "shell" {
		return command[0]
	}
	words := strings.Fields(strings.Join(command[1:], " "))
	first := slices.IndexFunc(words, func(word string) bool { return !strings.HasPrefix(word, "-") })
	switch {
	case first < 0:
		return ""
	case programName.MatchString(words[first]):
		return words[first]
	default:
		return unknownProgram
	}
}
