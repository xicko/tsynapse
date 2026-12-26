package node

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const gigabyte = 1_000_000_000

type diskHub struct {
	heard   []int64
	failure error
}

func (h *diskHub) Call(_ context.Context, _ string, parameters, _ any) error {
	h.heard = append(h.heard, parameters.(nodelink.Disk).FreeBytes/gigabyte)
	return h.failure
}

func (h *diskHub) wants(t *testing.T, want ...int64) {
	t.Helper()
	synctest.Wait()
	if !slices.Equal(h.heard, want) {
		t.Fatalf("the hub heard of %d GB, want %d", h.heard, want)
	}
}

func TestTheHubHearsWhenADiskGetsLow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		free, broken := int64(300), error(nil)
		hub := &diskHub{}
		reports := &diskReports{hub: hub, greeted: make(chan struct{}), logger: slog.New(slog.DiscardHandler), measure: func(context.Context) (diskspace.Space, error) {
			return diskspace.Space{Free: free * gigabyte, Total: 500 * gigabyte}, broken
		}}
		ended := make(chan error, 1)
		go func() { ended <- reports.keep(t.Context()) }()
		pass(measureDiskEvery)
		hub.wants(t)

		reports.begin()
		hub.wants(t, 300)
		free = 200
		pass(measureDiskEvery)
		hub.wants(t, 300)
		free = 10
		pass(measureDiskEvery)
		hub.wants(t, 300, 10)
		free = 9
		pass(repeatDiskAfter - measureDiskEvery)
		hub.wants(t, 300, 10)
		pass(measureDiskEvery)
		hub.wants(t, 300, 10, 9)

		broken = errors.New("the disk is gone")
		free = 1
		pass(measureDiskEvery)
		hub.wants(t, 300, 10, 9)
		broken, hub.failure = nil, errors.New("busy")
		pass(measureDiskEvery)
		hub.wants(t, 300, 10, 9, 1)

		hub.failure = nodelink.Errorf(nodelink.CodeUnknownMethod, "an older hub")
		pass(measureDiskEvery)
		if err := <-ended; err != nil {
			t.Fatalf("an older hub ends the link: %v", err)
		}
	})
}

func TestTheEndOfTheLinkEndsTheReports(t *testing.T) {
	t.Parallel()
	hub := &diskHub{failure: nodelink.ErrDisconnected}
	reports := &diskReports{hub: hub, greeted: make(chan struct{}), logger: slog.New(slog.DiscardHandler), measure: func(context.Context) (diskspace.Space, error) {
		return diskspace.Space{Free: 1, Total: 2}, nil
	}}
	reports.begin()
	if err := reports.keep(t.Context()); !errors.Is(err, nodelink.ErrDisconnected) {
		t.Fatalf("the reports end with %v", err)
	}
}
