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

func (e *Executor) takeUp(context.Context) error {
	return nil
}

func (e *Executor) endLeftBehind(context.Context) {}

func EndEverything(context.Context, string, *slog.Logger) {}
