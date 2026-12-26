package agent

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	listsKept     = 3
	listFreshFor  = 10 * time.Second
	listKeptFor   = 2 * time.Minute
	listingAtMost = 6 * time.Second
)

type fileLists struct {
	list func(ctx context.Context, directory string) folderFiles

	mutex sync.Mutex
	kept  []*fileList
}

type fileList struct {
	directory string
	ready     chan struct{}
	forget    *time.Timer
	files     folderFiles
	listedAt  time.Time
	isListing bool
}

func newFileLists(list func(ctx context.Context, directory string) folderFiles) *fileLists {
	return &fileLists{list: list}
}

func (l *fileLists) of(ctx context.Context, directory string) (folderFiles, error) {
	kept := l.open(ctx, directory)
	select {
	case <-kept.ready:
	case <-ctx.Done():
		return folderFiles{}, ctx.Err()
	}
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return kept.files, nil
}

func (l *fileLists) open(ctx context.Context, directory string) *fileList {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	place := slices.IndexFunc(l.kept, func(kept *fileList) bool { return kept.directory == directory })
	var wanted *fileList
	if place >= 0 {
		wanted = l.kept[place]
		l.kept = slices.Delete(l.kept, place, place+1)
		wanted.forget.Reset(listKeptFor)
	} else {
		wanted = &fileList{directory: directory, ready: make(chan struct{})}
		wanted.forget = time.AfterFunc(listKeptFor, func() { l.drop(wanted) })
	}
	l.kept = append(l.kept, wanted)
	for len(l.kept) > listsKept {
		l.kept[0].forget.Stop()
		l.kept = slices.Delete(l.kept, 0, 1)
	}
	if !wanted.isListing && clock.Since(wanted.listedAt) > listFreshFor {
		wanted.isListing = true
		go l.refresh(context.WithoutCancel(ctx), wanted)
	}
	return wanted
}

func (l *fileLists) refresh(ctx context.Context, wanted *fileList) {
	ctx, cancel := context.WithTimeout(ctx, listingAtMost)
	defer cancel()
	files := l.list(ctx, wanted.directory)
	l.mutex.Lock()
	defer l.mutex.Unlock()
	isFirst := wanted.listedAt.IsZero()
	wanted.files, wanted.listedAt, wanted.isListing = files, time.Now(), false
	if isFirst {
		close(wanted.ready)
	}
}

func (l *fileLists) drop(old *fileList) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.kept = slices.DeleteFunc(l.kept, func(kept *fileList) bool { return kept == old })
}
