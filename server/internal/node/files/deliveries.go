package files

import (
	"context"
	"errors"
	"maps"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	shortestSetback = 15 * time.Minute
	longestSetback  = 24 * time.Hour
	hubSource       = "hub"
)

type setback struct {
	delay time.Duration
	until time.Time
}

type deliveries struct {
	puller

	reception *reception
	onward    *onward

	mutex    sync.Mutex
	setbacks map[string]setback
}

func transferOf(file nodelink.WaitingFile) transfer {
	stored := transferKey(hubSource, file.FileID)
	wanted := transfer{
		key:       stored,
		storedAs:  stored,
		sum:       file.SHA256,
		sizeBytes: file.SizeBytes,
		place:     placementOf(file.SenderID, file.Group, file.Folder),
	}
	if file.Key != "" {
		wanted.key = transferKey(file.SenderID, file.Key)
	}
	return wanted
}

func (d *deliveries) forgetExcept(offered []nodelink.WaitingFile, askedAt time.Time) {
	keys, files := map[string]bool{}, map[string]bool{}
	for _, file := range offered {
		keys[transferOf(file).key] = true
		files[file.FileID] = true
	}
	d.ledger.sweep(askedAt)
	d.ledger.discardExcept(keys, askedAt)
	d.mutex.Lock()
	defer d.mutex.Unlock()
	maps.DeleteFunc(d.setbacks, func(fileID string, _ setback) bool { return !files[fileID] })
}

func (d *deliveries) mustWait(fileID string) bool {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return clock.Until(d.setbacks[fileID].until) > 0
}

func (d *deliveries) setBack(fileID string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	delay := min(max(2*d.setbacks[fileID].delay, shortestSetback), longestSetback)
	d.setbacks[fileID] = setback{delay: delay, until: time.Now().Add(delay)}
}

func (d *deliveries) deliver(ctx context.Context, hub node.Caller, file nodelink.WaitingFile) {
	if d.mustWait(file.FileID) {
		return
	}
	err := d.fetch(ctx, file)
	if errors.Is(err, errGone) || ctx.Err() != nil {
		return
	}
	delivered := nodelink.FileDelivered{FileID: file.FileID}
	if err != nil {
		d.logger.Warn("take a file from the hub", "file", file.FileID, "error", err)
		if !isRefused(err) {
			return
		}
		delivered.Problem = describe(err)
	}
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	if err := hub.Call(ctx, nodelink.MethodFilesDelivered, delivered, nil); err != nil {
		d.logger.Warn("tell the hub about a file", "file", file.FileID, "error", err)
	}
}

func (d *deliveries) fetch(ctx context.Context, file nodelink.WaitingFile) error {
	wanted := transferOf(file)
	d.reception.abandon(wanted.key)
	if d.ledger.has(wanted.key, wanted.sum) || d.ledger.has(wanted.storedAs, wanted.sum) {
		return nil
	}
	pulled, err := d.pull(ctx, file.FileID, file.Name, wanted, func(int64) {})
	if pulled.received > 0 && (isRefused(err) || errors.Is(err, errGone)) {
		d.setBack(file.FileID)
	}
	if err == nil {
		d.logger.Info("a file arrived", "way", "hub", "sender", file.SenderID, "bytes", file.SizeBytes)
		d.onward.add(wanted.key, file.Name, wanted.place, arrived{name: pulled.name, senderID: file.SenderID, senderName: file.SenderName})
	}
	return err
}
