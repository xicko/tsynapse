package files

import (
	"context"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type reporter struct {
	ledger *ledger
	news   bell
	logger *slog.Logger
}

func (r *reporter) work(ctx context.Context, hub node.Caller) {
	ticker := time.NewTicker(lookInterval)
	defer ticker.Stop()
	for {
		r.report(ctx, hub)
		select {
		case <-ctx.Done():
			return
		case <-r.news:
		case <-ticker.C:
		}
	}
}

func (r *reporter) report(ctx context.Context, hub node.Caller) {
	for _, entry := range r.ledger.untold() {
		err := tellReceived(ctx, hub, entry)
		if err == nil || nodelink.HasCode(err, nodelink.CodeUnknownMethod) || nodelink.HasCode(err, nodelink.CodeInvalid) {
			r.ledger.told(entry)
			continue
		}
		if ctx.Err() == nil && !nodelink.HasCode(err, nodelink.CodeForbidden) {
			r.logger.Warn("tell the hub which file arrived", "error", err)
		}
		return
	}
}

func tellReceived(ctx context.Context, hub node.Caller, entry record) error {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	report := *entry.Untold
	report.SecondsAgo = int64(clock.Since(entry.SavedAt) / time.Second)
	return hub.Call(ctx, nodelink.MethodFilesReceived, report, nil)
}
