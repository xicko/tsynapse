package node

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const gigabyte = 1_000_000_000

type diskHub struct {
	mutex   sync.Mutex
	free    int64
	fullIn  time.Duration
	broken  error
	heard   []int64
	failure error
}

func (h *diskHub) change(apply func()) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	apply()
}

func (h *diskHub) look(context.Context) ([]nodelink.Disk, error) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if h.broken != nil {
		return nil, h.broken
	}
	return []nodelink.Disk{{FreeBytes: h.free * gigabyte, TotalBytes: 500 * gigabyte, FullInSeconds: int64(h.fullIn / time.Second)}}, nil
}

func (h *diskHub) Call(_ context.Context, _ string, parameters, _ any) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.heard = append(h.heard, parameters.(nodelink.Disks).Disks[0].FreeBytes/gigabyte)
	return h.failure
}

func (h *diskHub) wants(t *testing.T, want ...int64) {
	t.Helper()
	synctest.Wait()
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if !slices.Equal(h.heard, want) {
		t.Fatalf("the hub heard of %d GB, want %d", h.heard, want)
	}
}

func TestTheHubHearsWhenADiskGetsLow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hub := &diskHub{free: 300}
		reports := &diskReports{hub: hub, greeted: make(chan struct{}), logger: slog.New(slog.DiscardHandler), look: hub.look}
		ended := make(chan error, 1)
		go func() { ended <- reports.keep(t.Context()) }()
		pass(measureDisksEvery)
		hub.wants(t)

		reports.begin()
		hub.wants(t, 300)
		hub.change(func() { hub.free = 296 })
		pass(measureDisksEvery)
		hub.wants(t, 300)
		hub.change(func() { hub.free, hub.fullIn = 190, 20*time.Hour })
		pass(measureDisksEvery)
		hub.wants(t, 300, 190)
		hub.change(func() { hub.free = 185 })
		pass(measureDisksEvery)
		hub.wants(t, 300, 190, 185)
		hub.change(func() { hub.free, hub.fullIn = 250, 0 })
		pass(measureDisksEvery)
		hub.wants(t, 300, 190, 185, 250)
		hub.change(func() { hub.free = 249 })
		pass(repeatDisksAfter - measureDisksEvery)
		hub.wants(t, 300, 190, 185, 250)
		pass(measureDisksEvery)
		hub.wants(t, 300, 190, 185, 250, 249)

		hub.change(func() { hub.broken = errors.New("the disk is gone") })
		pass(measureDisksEvery)
		hub.wants(t, 300, 190, 185, 250, 249)
		hub.change(func() { hub.free, hub.broken, hub.failure = 1, nil, errors.New("busy") })
		pass(measureDisksEvery)
		hub.wants(t, 300, 190, 185, 250, 249, 1)

		hub.change(func() { hub.failure = nodelink.Errorf(nodelink.CodeUnknownMethod, "an older hub") })
		pass(measureDisksEvery)
		if err := <-ended; err != nil {
			t.Fatalf("an older hub ends the link: %v", err)
		}
	})
}

func TestTheEndOfTheLinkEndsTheReports(t *testing.T) {
	t.Parallel()
	hub := &diskHub{failure: nodelink.ErrDisconnected}
	reports := &diskReports{hub: hub, greeted: make(chan struct{}), logger: slog.New(slog.DiscardHandler), look: func(context.Context) ([]nodelink.Disk, error) {
		return []nodelink.Disk{{FreeBytes: 1, TotalBytes: 2}}, nil
	}}
	reports.begin()
	if err := reports.keep(t.Context()); !errors.Is(err, nodelink.ErrDisconnected) {
		t.Fatalf("the reports end with %v", err)
	}
}
