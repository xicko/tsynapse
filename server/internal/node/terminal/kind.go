package terminal

import (
	"context"
	"log/slog"
	"os"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type kind struct {
	open    string
	join    string
	close   string
	sync    string
	busy    string
	held    string
	feature string
	counts  func(count int) string
	prepare func(ctx context.Context, request nodelink.TerminalOpen) (launch, error)
	more    func(hub node.Caller) map[string]nodelink.Handler
}

func (e *Executor) shells() kind {
	return kind{
		open:    nodelink.MethodTerminalOpen,
		join:    nodelink.MethodTerminalJoin,
		close:   nodelink.MethodTerminalClose,
		sync:    nodelink.MethodTerminalSync,
		busy:    "a terminal is in use",
		held:    "a terminal is open",
		feature: "terminals",
		counts:  shellsAndCommands,
		prepare: e.prepareShell,
		more:    e.onlyForShells,
	}
}

func ForPhones(logger *slog.Logger, prepare func(ctx context.Context, request nodelink.TerminalOpen) (node.LiveView, error)) *Executor {
	return &Executor{logger: logger, limits: liveLimits, kept: map[string]*session{}, kind: kind{
		open:    nodelink.MethodADBOpen,
		join:    nodelink.MethodADBJoin,
		close:   nodelink.MethodADBClose,
		sync:    nodelink.MethodADBSync,
		busy:    "a phone is shown live",
		held:    "a phone is shown live",
		feature: "ADB",
		prepare: func(ctx context.Context, request nodelink.TerminalOpen) (launch, error) {
			view, err := prepare(ctx, request)
			if err != nil {
				return launch{}, err
			}
			return launch{
				path:        view.Path,
				arguments:   view.Arguments,
				directory:   os.TempDir(),
				environment: forScreens(view.Environment),
				program:     view.Program,
				ended:       view.Ended,
			}, nil
		},
	}}
}
