package node

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	measureDisksEvery = 5 * time.Minute
	repeatDisksAfter  = time.Hour
	noticedShare      = 100
)

type diskReports struct {
	hub     Caller
	look    func(ctx context.Context) ([]nodelink.Disk, error)
	logger  *slog.Logger
	greeted chan struct{}
	last    []nodelink.Disk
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
		case <-time.After(measureDisksEvery):
		}
	}
}

func (r *diskReports) report(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, helloTimeout)
	defer cancel()
	disks, problem := r.look(ctx)
	if len(disks) == 0 || r.isKnown(disks) {
		return problem
	}
	if err := r.hub.Call(ctx, nodelink.MethodDisks, nodelink.Disks{Disks: disks}, nil); err != nil {
		return err
	}
	r.last, r.lastAt = disks, time.Now()
	return problem
}

func (r *diskReports) isKnown(disks []nodelink.Disk) bool {
	return !r.lastAt.IsZero() && clock.Since(r.lastAt) < repeatDisksAfter && slices.EqualFunc(disks, r.last, isNoNews)
}

func isNoNews(one, other nodelink.Disk) bool {
	moved := max(one.FreeBytes, other.FreeBytes) - min(one.FreeBytes, other.FreeBytes)
	return one.Name == other.Name && isFine(one) && isFine(other) && moved < one.TotalBytes/noticedShare
}

func isFine(disk nodelink.Disk) bool {
	outlook := diskspace.Outlook{Space: diskspace.Space{Free: disk.FreeBytes, Total: disk.TotalBytes}, FullIn: time.Duration(disk.FullInSeconds) * time.Second}
	_, keeps := outlook.Levels()
	return keeps == 0
}

func (r *diskReports) note(err error) {
	problem := ""
	if err != nil {
		problem = err.Error()
	}
	if problem != "" && problem != r.problem {
		r.logger.Warn("tell the hub how much room the disks have", "error", err)
	}
	r.problem = problem
}
