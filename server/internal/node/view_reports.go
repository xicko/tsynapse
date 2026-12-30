package node

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const tellViewsAgain = time.Minute

type seenViews interface {
	News() <-chan struct{}
	Now() nodelink.ScreenViews
}

type viewReports struct {
	hub     Caller
	views   seenViews
	logger  *slog.Logger
	greeted chan struct{}
}

func (r *viewReports) begin() {
	if r != nil {
		close(r.greeted)
	}
}

func (r *viewReports) keep(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-r.greeted:
	}
	for {
		var again <-chan time.Time
		err := r.tell(ctx)
		switch {
		case err == nil:
		case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
			return nil
		case ctx.Err() != nil, errors.Is(err, nodelink.ErrDisconnected):
			return err
		default:
			r.logger.Warn("tell the hub who looks at a screen", "retry", tellViewsAgain, "error", err)
			again = time.After(tellViewsAgain)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-r.views.News():
		case <-again:
		}
	}
}

func (r *viewReports) tell(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, helloTimeout)
	defer cancel()
	return r.hub.Call(ctx, nodelink.MethodScreenViews, r.views.Now(), nil)
}
