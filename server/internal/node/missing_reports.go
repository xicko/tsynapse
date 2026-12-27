package node

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/comeback"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const tellMissingAgain = time.Minute

type missedThings interface {
	Missing() comeback.Missing
	Changes() <-chan struct{}
}

type missingReports struct {
	hub     Caller
	keeper  missedThings
	logger  *slog.Logger
	greeted chan struct{}
}

func (r *missingReports) begin() {
	if r != nil {
		close(r.greeted)
	}
}

func (r *missingReports) keep(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-r.greeted:
	}
	for {
		var again <-chan time.Time
		err := r.tell(ctx)
		switch {
		case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
			return nil
		case ctx.Err() != nil, errors.Is(err, nodelink.ErrDisconnected):
			return err
		case err != nil:
			r.logger.Warn("tell the hub what did not come back", "retry", tellMissingAgain, "error", err)
			again = time.After(tellMissingAgain)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-r.keeper.Changes():
		case <-again:
		}
	}
}

func (r *missingReports) tell(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, helloTimeout)
	defer cancel()
	missing := r.keeper.Missing()
	told := nodelink.NotBack{Count: len(missing.Things)}
	if told.Count > 0 {
		told.Since = missing.Since.UTC()
	}
	return r.hub.Call(ctx, nodelink.MethodNotBack, told, nil)
}
