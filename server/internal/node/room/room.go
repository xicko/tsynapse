package room

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/diskspace"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type place struct {
	folder string
	name   string
	role   nodelink.DiskRole
}

type Watcher struct {
	places   func(ctx context.Context, home string) []place
	measure  func(folder string) (diskspace.Space, error)
	freeable func(ctx context.Context, folder string) (int64, bool)

	mutex  sync.Mutex
	trends map[string]*diskspace.Trend
	growth growth
}

func New() *Watcher {
	return &Watcher{
		places: places, measure: diskspace.Measure, freeable: freeable, trends: map[string]*diskspace.Trend{},
		growth: growth{search: searchHome, wake: make(chan struct{}, 1)},
	}
}

func (w *Watcher) Look(ctx context.Context) ([]nodelink.Disk, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find the home folder: %w", err)
	}
	w.mutex.Lock()
	defer w.mutex.Unlock()
	var disks []nodelink.Disk
	var problems []error
	for _, place := range w.places(ctx, home) {
		space, err := w.spaceAt(ctx, place.folder)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		if space.Total <= 0 {
			continue
		}
		trend, isKnown := w.trends[place.name]
		if !isKnown {
			trend = &diskspace.Trend{}
			w.trends[place.name] = trend
		}
		outlook := trend.Note(space, time.Now())
		hasGrown := false
		if place.role == nodelink.DiskHome {
			_, keeps := outlook.Levels()
			w.growth.note(keeps > 0)
			hasGrown = w.growth.found.Bytes > 0
		}
		disks = append(disks, nodelink.Disk{
			Name: place.name, Role: place.role,
			FreeBytes: space.Free, TotalBytes: space.Total, FullInSeconds: int64(outlook.FullIn / time.Second), HasGrown: hasGrown,
		})
	}
	return disks, errors.Join(problems...)
}

func (w *Watcher) spaceAt(ctx context.Context, folder string) (diskspace.Space, error) {
	space, err := w.measure(folder)
	if err != nil {
		return space, err
	}
	if _, keeps := (diskspace.Outlook{Space: space}).Levels(); keeps == 0 {
		return space, nil
	}
	if free, isKnown := w.freeable(ctx, folder); isKnown {
		space.Free = min(max(space.Free, free), space.Total)
	}
	return space, nil
}

func bytesOf(answer string) (int64, bool) {
	amount, err := strconv.ParseInt(strings.TrimSpace(answer), 10, 64)
	return amount, err == nil && amount > 0
}
