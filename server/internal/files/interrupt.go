package files

import (
	"context"
	"time"
)

var past = time.Unix(1, 0)

func whenDone(ctx context.Context, act func()) func() bool {
	finished := make(chan struct{})
	release := context.AfterFunc(ctx, func() {
		defer close(finished)
		act()
	})
	return func() bool {
		if release() {
			return true
		}
		<-finished
		return false
	}
}

func (s *Service) untilStopped(ctx context.Context) (context.Context, func()) {
	ctx, cancel := context.WithCancelCause(ctx)
	if s.stopping.Err() != nil {
		cancel(errStopping)
	}
	unlink := context.AfterFunc(s.stopping, func() { cancel(errStopping) })
	return ctx, func() {
		unlink()
		cancel(nil)
	}
}
