package node

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const tellLoginsAgain = time.Minute

type seenLogins interface {
	News() <-chan struct{}
	Waiting() []nodelink.Login
	Told(told []nodelink.Login)
}

type loginReports struct {
	hub     Caller
	logins  seenLogins
	logger  *slog.Logger
	greeted chan struct{}
}

func (r *loginReports) begin() {
	if r != nil {
		close(r.greeted)
	}
}

func (r *loginReports) keep(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-r.greeted:
	}
	for {
		var again <-chan time.Time
		if waiting := r.logins.Waiting(); len(waiting) > 0 {
			err := r.tell(ctx, waiting)
			switch {
			case err == nil:
				r.logins.Told(waiting)
				continue
			case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
				return nil
			case ctx.Err() != nil, errors.Is(err, nodelink.ErrDisconnected):
				return err
			}
			r.logger.Warn("tell the hub about logins", "retry", tellLoginsAgain, "error", err)
			again = time.After(tellLoginsAgain)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-r.logins.News():
		case <-again:
		}
	}
}

func (r *loginReports) tell(ctx context.Context, waiting []nodelink.Login) error {
	ctx, cancel := context.WithTimeout(ctx, helloTimeout)
	defer cancel()
	return r.hub.Call(ctx, nodelink.MethodLogins, nodelink.Logins{Logins: waiting}, nil)
}
