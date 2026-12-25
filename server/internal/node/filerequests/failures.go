package filerequests

import (
	"context"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	callTimeout = 30 * time.Second
	tellAgain   = time.Minute
)

func (r *Requests) TellFailures(ctx context.Context, hub node.Caller) {
	again := time.NewTicker(tellAgain)
	defer again.Stop()
	for {
		r.tell(ctx, hub)
		select {
		case <-ctx.Done():
			return
		case <-r.news:
		case <-again.C:
		}
	}
}

func (r *Requests) tell(ctx context.Context, hub node.Caller) {
	r.mutex.Lock()
	untold := r.untold
	r.untold = nil
	r.mutex.Unlock()
	untold = slices.DeleteFunc(untold, func(failed failure) bool { return failed.hub != node.HubOf(hub) })
	for index, failed := range untold {
		if err := tellOne(ctx, hub, failed.report); err != nil {
			r.logger.Warn("tell the hub that a file is not sent", "error", err)
			r.mutex.Lock()
			r.untold = append(untold[index:], r.untold...)
			r.mutex.Unlock()
			return
		}
	}
}

func tellOne(ctx context.Context, hub node.Caller, report nodelink.FileNotSent) error {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	err := hub.Call(ctx, nodelink.MethodFileNotSent, report, nil)
	for _, final := range []nodelink.Code{nodelink.CodeUnknownMethod, nodelink.CodeInvalid, nodelink.CodeForbidden} {
		if nodelink.HasCode(err, final) {
			return nil
		}
	}
	return err
}
