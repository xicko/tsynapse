package files

import (
	"cmp"
	"context"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const smallFile = 64 << 20

type bell chan struct{}

func newBell() bell {
	return make(bell, 1)
}

func (b bell) ring() {
	poke.Send(b)
}

type lane struct {
	takes func(sizeBytes int64) bool
	look  bell
}

func newLanes(smallest int64) []*lane {
	return []*lane{
		{takes: func(sizeBytes int64) bool { return sizeBytes <= smallest }, look: newBell()},
		{takes: func(sizeBytes int64) bool { return sizeBytes > smallest }, look: newBell()},
	}
}

func (l *lane) wasNudged() bool {
	select {
	case <-l.look:
		return true
	default:
		return false
	}
}

func (d *deliveries) work(ctx context.Context, hub node.Caller, own *lane) {
	ticker := time.NewTicker(lookInterval)
	defer ticker.Stop()
	for {
		d.collect(ctx, hub, own)
		select {
		case <-ctx.Done():
			return
		case <-own.look:
		case <-ticker.C:
		}
	}
}

func (d *deliveries) collect(ctx context.Context, hub node.Caller, own *lane) {
	tried := map[string]bool{}
	waiting, _ := d.waitingIn(ctx, hub, own)
	for len(waiting) > 0 && ctx.Err() == nil {
		next := waiting[0]
		waiting = waiting[1:]
		tried[next.FileID] = true
		d.deliver(ctx, hub, next)
		if !own.wasNudged() {
			continue
		}
		if latest, complete := d.waitingIn(ctx, hub, own); complete {
			waiting = slices.DeleteFunc(latest, func(file nodelink.WaitingFile) bool { return tried[file.FileID] })
		}
	}
}

func (d *deliveries) waitingIn(ctx context.Context, hub node.Caller, own *lane) (waiting []nodelink.WaitingFile, complete bool) {
	offered, err := d.offered(ctx, hub)
	if err != nil {
		if ctx.Err() == nil && !nodelink.HasCode(err, nodelink.CodeForbidden) {
			d.logger.Warn("ask the hub for files", "error", err)
		}
		return nil, false
	}
	for _, file := range offered {
		if own.takes(file.SizeBytes) {
			waiting = append(waiting, file)
		}
	}
	slices.SortStableFunc(waiting, func(one, other nodelink.WaitingFile) int {
		return cmp.Compare(d.missing(one), d.missing(other))
	})
	return waiting, true
}

func (d *deliveries) missing(file nodelink.WaitingFile) int64 {
	return file.SizeBytes - d.ledger.reached(transferOf(file))
}

func (d *deliveries) offered(ctx context.Context, hub node.Caller) ([]nodelink.WaitingFile, error) {
	askedAt := time.Now()
	var offered []nodelink.WaitingFile
	for more := true; more; {
		last := ""
		if len(offered) > 0 {
			last = offered[len(offered)-1].FileID
		}
		page, err := listWaiting(ctx, hub, last)
		if err != nil {
			return nil, err
		}
		offered = append(offered, page.Items...)
		more = page.More && len(page.Items) > 0
	}
	d.forgetExcept(offered, askedAt)
	return offered, nil
}

func listWaiting(ctx context.Context, hub node.Caller, last string) (nodelink.WaitingFiles, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	var waiting nodelink.WaitingFiles
	err := hub.Call(ctx, nodelink.MethodFilesWaiting, nodelink.FilesAfter{FileID: last}, &waiting)
	return waiting, err
}
