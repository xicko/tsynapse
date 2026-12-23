package files

import "context"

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
