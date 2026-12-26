package node

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const gigabyte = 1_000_000_000

type diskHub struct {
	heard   []int64
	failure error
}

func (h *diskHub) Call(_ context.Context, _ string, parameters, _ any) error {
	h.heard = append(h.heard, parameters.(nodelink.Disks).Disks[0].FreeBytes/gigabyte)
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
		free, fullIn, broken := int64(300), time.Duration(0), error(nil)
		hub := &diskHub{}
		reports := &diskReports{hub: hub, greeted: make(chan struct{}), logger: slog.New(slog.DiscardHandler), look: func(context.Context) ([]nodelink.Disk, error) {
			if broken != nil {
				return nil, broken
			}
			return []nodelink.Disk{{FreeBytes: free * gigabyte, TotalBytes: 500 * gigabyte, FullInSeconds: int64(fullIn / time.Second)}}, nil
		}}
		ended := make(chan error, 1)
		go func() { ended <- reports.keep(t.Context()) }()
		pass(measureDisksEvery)
		hub.wants(t)

		reports.begin()
		hub.wants(t, 300)
		free = 200
		pass(measureDisksEvery)
		hub.wants(t, 300)
		free, fullIn = 190, 20*time.Hour
		pass(measureDisksEvery)
		hub.wants(t, 300, 190)
		free = 185
		pass(measureDisksEvery)
		hub.wants(t, 300, 190, 185)
		free, fullIn = 250, 0
		pass(measureDisksEvery)
		hub.wants(t, 300, 190, 185, 250)
		free = 249
		pass(repeatDisksAfter - measureDisksEvery)
		hub.wants(t, 300, 190, 185, 250)
		pass(measureDisksEvery)
		hub.wants(t, 300, 190, 185, 250, 249)

		broken = errors.New("the disk is gone")
		pass(measureDisksEvery)
		hub.wants(t, 300, 190, 185, 250, 249)
		free, broken, hub.failure = 1, nil, errors.New("busy")
		pass(measureDisksEvery)
		hub.wants(t, 300, 190, 185, 250, 249, 1)

		hub.failure = nodelink.Errorf(nodelink.CodeUnknownMethod, "an older hub")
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
