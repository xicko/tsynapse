package adb

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/adb/ownserver"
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

func (e *Executor) ShowLiveIn(views ...LiveViews) {
	e.live = append(e.live, views...)
}

func (e *Executor) Busy() string {
	return firstReason(e.live, LiveViews.Busy)
}

func (e *Executor) Holds() string {
	return firstReason(e.live, LiveViews.Holds)
}

func (e *Executor) Work(node.Asker) []node.Work {
	if what := e.Holds(); what != "" {
		return []node.Work{{What: what}}
	}
	return nil
}

func firstReason(live []LiveViews, reasonOf func(LiveViews) string) string {
	for _, views := range live {
		if reason := reasonOf(views); reason != "" {
			return reason
		}
	}
	return ""
}

func (e *Executor) TurnOff() {
	for _, views := range e.live {
		views.TurnOff()
	}
}

func (e *Executor) Close() {
	for _, views := range e.live {
		views.Close()
	}
	e.phones.End()
	e.cables.End()
}

func (e *Executor) HoldCable(server string) (holder ownserver.Dialer, release func(), err error) {
	return e.cables.Hold(server)
}

func (e *Executor) LiveView(ctx context.Context, request nodelink.TerminalOpen) (node.LiveView, error) {
	if len(request.Command) == 0 {
		request.Command = []string{"shell"}
	}
	if err := checkCommand(request.Serial, request.Command); err != nil {
		return node.LiveView{}, err
	}
	rest := e.connections.hold(request.Serial)
	view, err := e.heldLiveView(ctx, request, rest)
	if err != nil {
		rest()
	}
	return view, err
}

func (e *Executor) heldLiveView(ctx context.Context, request nodelink.TerminalOpen, rest func()) (node.LiveView, error) {
	device, found, err := e.find(ctx, request.Serial)
	if err != nil {
		return node.LiveView{}, err
	}
	if !found || device.State != stateReady {
		return node.LiveView{}, nodelink.Errorf(nodelink.CodeUnavailable, "the device is not connected to this computer")
	}
	path, err := e.Program(ctx)
	if err != nil {
		return node.LiveView{}, err
	}
	environment, release, err := e.environmentFor(ctx, request.Serial)
	if err != nil {
		return node.LiveView{}, err
	}
	return node.LiveView{
		Path:        path,
		Arguments:   append([]string{path}, toPhone(request.Serial, onScreen(request.Command))...),
		Environment: environment,
		Program:     programOf(request.Command),
		Ended: func() {
			rest()
			release()
		},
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
