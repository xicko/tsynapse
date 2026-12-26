package node

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	measureDiskEvery = 5 * time.Minute
	repeatDiskAfter  = time.Hour
)

type diskReports struct {
	hub     Caller
	measure func(ctx context.Context) (diskspace.Space, error)
	logger  *slog.Logger
	greeted chan struct{}
	last    diskspace.Space
	lastAt  time.Time
	problem string
}

func (r *diskReports) begin() {
	if r != nil {
		close(r.greeted)
	}
}

func (r *diskReports) keep(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-r.greeted:
	}
	for {
		err := r.report(ctx)
		switch {
		case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
			return nil
		case ctx.Err() != nil, errors.Is(err, nodelink.ErrDisconnected):
			return err
		}
		r.note(err)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(measureDiskEvery):
		}
	}
}

func (r *diskReports) report(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, helloTimeout)
	defer cancel()
	space, err := r.measure(ctx)
	if err != nil {
		return err
	}
	if !r.lastAt.IsZero() && time.Since(r.lastAt) < repeatDiskAfter && isAsLow(space, r.last) {
		return nil
	}
	if err := r.hub.Call(ctx, nodelink.MethodDisk, nodelink.Disk{FreeBytes: space.Free, TotalBytes: space.Total}, nil); err != nil {
		return err
	}
	r.last, r.lastAt = space, time.Now()
	return nil
}

func isAsLow(one, other diskspace.Space) bool {
	level, keeps := one.Levels()
	otherLevel, otherKeeps := other.Levels()
	return level == otherLevel && keeps == otherKeeps
}

func (r *diskReports) note(err error) {
	problem := ""
	if err != nil {
		problem = err.Error()
	}
	if problem != "" && problem != r.problem {
		r.logger.Warn("tell the hub how much room the disk has", "error", err)
	}
	r.problem = problem
}
