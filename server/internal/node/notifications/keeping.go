package notifications

import (
	"context"
	"time"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	saveAfter     = 5 * time.Second
	doubtTheClock = time.Hour
	mostSpent     = 4 << 20
)

type disk struct {
	spool        *spool
	unsaved      chan struct{}
	spent        int
	stale        bool
	closed       bool
	refuses      bool
	doubtedUntil time.Time
}

func newDisk() disk {
	return disk{unsaved: make(chan struct{}, 1)}
}

func (d *disk) doubtsTheClock() bool {
	return clock.AwakeUntil(d.doubtedUntil) > 0
}

func (o *outbox) keepIn(folder string) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.disk.spool = &spool{folder: folder}
	entries, complete, err := o.disk.spool.load()
	o.disk.stale = !complete
	o.reportDisk(err)
	now := o.now()
	for _, entry := range entries {
		if entry.storedAt.After(now) {
			o.disk.doubtedUntil = time.Now().Add(doubtTheClock)
		}
		o.hold(entry)
	}
	o.makeRoom()
	poke.Send(o.added)
}

func (o *outbox) keepSaving(ctx context.Context) {
	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
		case <-o.disk.unsaved:
			tstime.Sleep(ctx, saveAfter)
			o.saveOld()
		}
	}
}

func (o *outbox) saveOld() {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.save(saveAfter)
	for _, entry := range o.entries {
		if !entry.saved && o.now().Sub(entry.storedAt) < saveAfter {
			poke.Send(o.disk.unsaved)
			return
		}
	}
}

func (o *outbox) saveSoon() {
	if o.disk.closed {
		o.save(0)
		return
	}
	poke.Send(o.disk.unsaved)
}

func (o *outbox) saveNow() {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.save(0)
}

func (o *outbox) close() {
	o.mutex.Lock()
	o.disk.closed = true
	o.mutex.Unlock()
	o.saveNow()
}

func (o *outbox) save(age time.Duration) {
	if o.disk.spool == nil {
		return
	}
	rewrite := o.disk.stale || o.disk.spent >= mostSpent
	now := o.now()
	var chosen []*waiting
	for _, entry := range o.entries {
		if (entry.saved && rewrite) || (!entry.saved && now.Sub(entry.storedAt).Abs() >= age) {
			chosen = append(chosen, entry)
		}
	}
	if len(chosen) == 0 && !rewrite {
		return
	}
	if err := o.disk.spool.write(chosen, rewrite); err != nil {
		o.disk.stale = true
		o.reportDisk(err)
		return
	}
	for _, entry := range chosen {
		entry.saved = true
	}
	if rewrite {
		o.disk.stale, o.disk.spent = false, 0
	}
	o.reportDisk(nil)
}

func (o *outbox) tidy() {
	for _, entry := range o.entries {
		if entry.saved {
			if o.disk.stale || o.disk.spent >= mostSpent {
				o.save(saveAfter)
			}
			return
		}
	}
	if o.disk.spool == nil || (o.disk.spent == 0 && !o.disk.stale) {
		return
	}
	if err := o.disk.spool.remove(); err != nil {
		o.disk.stale = true
		o.reportDisk(err)
		return
	}
	o.disk.stale, o.disk.spent = false, 0
	o.reportDisk(nil)
}

func (o *outbox) reportDisk(err error) {
	if err != nil && !o.disk.refuses {
		o.logger.Warn("notifications that wait for the hub are only in memory", "error", err)
	}
	o.disk.refuses = err != nil
}
