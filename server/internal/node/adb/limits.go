package adb

import (
	"context"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	commandLimit = 16
	controlLimit = 8
)

type slots chan struct{}

func (s slots) acquire(ctx context.Context) error {
	select {
	case s <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s slots) tryAcquire() bool {
	select {
	case s <- struct{}{}:
		return true
	default:
		return false
	}
}

func (s slots) release() {
	<-s
}

func (e *Executor) command(ctx context.Context, timeout time.Duration, input string, arguments ...string) (nodelink.ADBResult, error) {
	if !e.commands.tryAcquire() {
		return nodelink.ADBResult{}, nodelink.Errorf(nodelink.CodeUnavailable, "the node already runs %d adb commands, try again when one ends", commandLimit)
	}
	defer e.commands.release()
	return e.execute(ctx, isForAddress(arguments), timeout, input, arguments...)
}

func (e *Executor) control(ctx context.Context, timeout time.Duration, arguments ...string) (nodelink.ADBResult, error) {
	return e.controlWith(ctx, isForAddress(arguments), timeout, "", arguments...)
}

func (e *Executor) controlWith(ctx context.Context, overNetwork bool, timeout time.Duration, input string, arguments ...string) (nodelink.ADBResult, error) {
	if err := e.controls.acquire(ctx); err != nil {
		return nodelink.ADBResult{}, err
	}
	defer e.controls.release()
	result, err := e.execute(ctx, overNetwork, timeout, input, arguments...)
	if err == nil && result.TimedOut {
		return nodelink.ADBResult{}, nodelink.Errorf(nodelink.CodeUnavailable, "adb did not finish within %s", timeout)
	}
	return result, err
}
