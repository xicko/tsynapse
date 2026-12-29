package room

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/occupied"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	countsAsNew   = 7 * 24 * time.Hour
	searchAgain   = 24 * time.Hour
	longestSearch = 2 * time.Minute
	leastGrown    = 5e9
	entriesAtOnce = 500
)

type Grown struct {
	Folder string
	Bytes  int64
	Since  time.Time
}

type growth struct {
	search     func(ctx context.Context, since time.Time) (Grown, error)
	wake       chan struct{}
	isLow      bool
	searchedAt time.Time
	found      Grown
}

func (w *Watcher) Grown() (Grown, bool) {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	return w.growth.found, w.growth.found.Bytes > 0
}

func (w *Watcher) FindWhatGrew(ctx context.Context, isAsked func() bool) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-w.growth.wake:
		}
		if isAsked() {
			w.searchOnce(ctx)
		} else {
			w.forgetGrowth()
		}
	}
}

func (w *Watcher) searchOnce(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, longestSearch)
	defer cancel()
	now := clock.Now()
	found, err := w.growth.search(ctx, now.Add(-countsAsNew))
	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.growth.searchedAt = now
	if err != nil || found.Bytes < leastGrown || !w.growth.isLow {
		found = Grown{}
	}
	w.growth.found = found
}

func (w *Watcher) forgetGrowth() {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	w.growth.found = Grown{}
}

func (g *growth) note(isLow bool) {
	g.isLow = isLow
	switch {
	case !isLow:
		g.found = Grown{}
	case g.searchedAt.IsZero(), clock.Since(g.searchedAt) >= searchAgain:
		poke.Send(g.wake)
	}
}

func searchHome(ctx context.Context, since time.Time) (Grown, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Grown{}, err
	}
	return newestIn(ctx, home, guarded(home), since)
}

type search struct {
	home    string
	device  uint64
	since   time.Time
	guarded []string
	counted map[occupied.Inode]bool
}

func newestIn(ctx context.Context, home string, guarded []string, since time.Time) (Grown, error) {
	details, err := os.Stat(home)
	if err != nil {
		return Grown{}, err
	}
	_, place, _ := occupied.By(details)
	looking := search{home: home, device: place.Device, since: since, guarded: guarded, counted: map[occupied.Inode]bool{}}
	_, found := looking.in(ctx, home)
	return found, ctx.Err()
}

func (s *search) in(ctx context.Context, folder string) (total int64, found Grown) {
	opened, err := os.Open(filepath.Clean(folder))
	if err != nil {
		return 0, Grown{}
	}
	defer func() { _ = opened.Close() }()
	var inFiles, largest int64
	for ctx.Err() == nil {
		entries, err := opened.ReadDir(entriesAtOnce)
		for _, entry := range entries {
			path := filepath.Join(folder, entry.Name())
			details, err := entry.Info()
			switch {
			case err != nil:
			case !details.IsDir():
				inFiles += s.newBytes(path, details)
			case s.mayEnter(path, details):
				bytes, inside := s.in(ctx, path)
				total += bytes
				if bytes > largest {
					largest, found = bytes, inside
				}
			}
		}
		if err != nil {
			break
		}
	}
	total += inFiles
	standsOut := largest*2 >= total
	if folder == s.home {
		standsOut = largest >= inFiles
	}
	if !standsOut || largest == 0 {
		found = Grown{Folder: folder, Bytes: total, Since: s.since}
	}
	return total, found
}

func (s *search) mayEnter(path string, details fs.FileInfo) bool {
	_, place, _ := occupied.By(details)
	return place.Device == s.device && !slices.Contains(s.guarded, path)
}

func (s *search) newBytes(path string, details fs.FileInfo) int64 {
	if !details.Mode().IsRegular() || !bornAfter(s.since, path, details) {
		return 0
	}
	bytes, place, names := occupied.By(details)
	if names > 1 {
		if s.counted[place] {
			return 0
		}
		s.counted[place] = true
	}
	return bytes
}
