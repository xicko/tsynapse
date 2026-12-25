//go:build darwin || linux

package terminal

import (
	"context"
	"log/slog"
	"sync"

	"github.com/xicko/tsynapse/server/internal/node/tmux"
)

const mostRefusals = 3

func (e *Executor) takeUp(ctx context.Context) error {
	e.taking.Lock()
	defer e.taking.Unlock()
	if e.keeper == nil || e.hasTakenUp {
		return nil
	}
	held, err := e.keeper.Held(ctx)
	if err != nil {
		e.refusals++
		if e.refusals < mostRefusals {
			return err
		}
		e.logger.Error("the terminals from before the restart are not found", "error", err)
	}
	e.hasTakenUp = true
	for _, left := range held {
		e.goOnWith(ctx, left)
	}
	if len(held) > 0 {
		e.logger.Info("terminals go on after a restart of the node", "count", len(held))
	}
	return nil
}

func (e *Executor) goOnWith(ctx context.Context, left tmux.Held) {
	var shell *tmux.KeptShell
	var shown []byte
	var err error
	for range mostRefusals {
		if shell, shown, err = e.keeper.TakeUp(ctx, left.Name); err == nil {
			break
		}
	}
	if err != nil {
		e.logger.Warn("a terminal ends, because it could not be taken up again", "terminal", left.Name, "error", err)
		e.endHeld(ctx, left)
		return
	}
	found := newSession(left.Name, left.Hub, keptConsole{shell: shell}, &e.usage, e.logger)
	found.isTakenUp = true
	found.output.Append(shown)
	found.restored = int64(len(shown))
	if !left.Left.IsZero() {
		found.left, found.remembered = left.Left, left.Left
	}
	go found.live()
	if err := e.keep(ctx, found); err != nil {
		e.logger.Warn("a terminal waits for the next node", "terminal", left.Name, "error", err)
		found.end(errGoesOn)
	}
}

func (e *Executor) endHeld(ctx context.Context, left tmux.Held) {
	if !endLeft(left.Leader, left.IsDead) {
		e.logger.Warn("some processes outlived their terminal", "terminal", left.Name)
	}
	e.keeper.Forget(ctx, left.Name)
}

func (e *Executor) endLeftBehind(ctx context.Context) {
	if e.keeper == nil {
		return
	}
	held, err := e.keeper.Held(ctx)
	if err != nil {
		e.logger.Error("the terminals that are left behind are not found", "error", err)
		return
	}
	var ending sync.WaitGroup
	for _, left := range held {
		ending.Go(func() { e.endHeld(ctx, left) })
	}
	ending.Wait()
	if len(held) > 0 {
		e.logger.Info("terminals that were left behind ended", "count", len(held))
	}
}

func (e *Executor) SwitchedOff() {
	e.endLeftBehind(context.Background())
}

func EndEverything(ctx context.Context, stateFolder string, logger *slog.Logger) {
	(&Executor{keeper: keeperFor(stateFolder), logger: logger}).endLeftBehind(ctx)
}
