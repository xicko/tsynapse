package notifications

import (
	"context"
	"errors"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	callTimeout = 15 * time.Second

	mostAtOnce   = 30
	betweenTurns = 2 * time.Second
)

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	delay := firstDelay
	problem := ""
	for {
		entry := e.waitForNext(ctx)
		if entry == nil {
			return nil
		}
		err := e.deliver(ctx, hub, entry)
		if err == nil {
			delay, problem = firstDelay, ""
			continue
		}
		if ctx.Err() == nil && err.Error() != problem {
			problem = err.Error()
			e.logger.Warn("a notification waits for the hub", "error", err)
		}
		pause(ctx, delay)
		delay = min(delay*2, longestDelay)
	}
}

func (e *Executor) waitForNext(ctx context.Context) *waiting {
	for ctx.Err() == nil {
		if e.outbox.next() == nil {
			select {
			case <-ctx.Done():
			case <-e.outbox.added:
			}
			continue
		}
		if err := e.turns.Wait(ctx); err != nil {
			return nil
		}
		if entry := e.outbox.next(); entry != nil {
			return entry
		}
	}
	return nil
}

func (e *Executor) deliver(ctx context.Context, hub node.Caller, entry *waiting) error {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	err := hub.Call(ctx, nodelink.MethodNotificationsMirror, entry.content, nil)
	var refused *nodelink.Error
	switch {
	case err == nil:
		e.outbox.remove(entry)
		return nil
	case nodelink.HasCode(err, nodelink.CodeInvalid):
		e.outbox.remove(entry)
		e.logger.Warn("the hub refused a notification", "error", err)
		return nil
	case errors.As(err, &refused) && refused.Code == nodelink.CodeInternal:
		e.outbox.moveBack(entry)
	}
	return err
}
