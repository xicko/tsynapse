package terminal

import "context"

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
