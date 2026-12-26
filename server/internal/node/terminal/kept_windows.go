package terminal

import (
	"context"
	"log/slog"

	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func keeperFor(string) *tmux.Keeper {
	return nil
}

func (e *Executor) startKept(context.Context, string, nodelink.TerminalOpen, launch) (console, error) {
	return nil, tmux.ErrNoKeeper
}

func (e *Executor) goOnWith(context.Context, tmux.Held) {}

func (e *Executor) endLeftBehind(context.Context) {}

func CountKept(context.Context, string) (int, error) { return 0, nil }

func EndEverything(context.Context, string, *slog.Logger) {}
