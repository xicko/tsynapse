package files

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var (
	errInUse    = errors.New("the file is already on its way to this computer")
	errUnusable = errors.New("what is left of the file cannot be continued")
)

type transfer struct {
	key       string
	storedAs  string
	sum       string
	sizeBytes int64
	direct    *nodelink.FileReceived
	place     *placement
	shelf     *shelf
}

func transferKey(senderID, key string) string {
	return senderID + "/" + key
}

type ledger struct {
	folder  *folder
	archive archive
	logger  *slog.Logger

	placing sync.Mutex
	mutex   sync.Mutex
	records map[string]record
	inUse   map[string]bool
}

func openLedger(received *folder, saved archive, logger *slog.Logger) (*ledger, error) {
	opened := &ledger{folder: received, archive: saved, logger: logger, records: map[string]record{}, inUse: map[string]bool{}}
	found, err := saved.load()
	opened.warnUnless(err)
	now := time.Now()
	parts := map[string]bool{}
	for _, entry := range found {
		if !entry.isOver(now) && entry.Folder != received.path {
			continue
		}
		if entry.isOver(now) || !opened.canUse(entry) {
			opened.discard(entry)
			continue
		}
		opened.records[entry.Key] = entry
		parts[entry.Part] = true
	}
	return opened, received.tidy(parts)
}

func (l *ledger) canUse(entry record) bool {
	if entry.isStored() {
		return true
	}
	_, err := l.isUntouched(entry)
	return err == nil
}

func (l *ledger) isUntouched(entry record) (bool, error) {
	found, err := l.folder.find(entry.Part)
	if err != nil {
		return false, err
	}
	if found.Size() < entry.Offset {
		return false, errUnusable
	}
	return entry.describes(found), nil
}

func (l *ledger) discard(entry record) {
	if !entry.isStored() {
		if err := removePart(entry.Folder, entry.Part); err != nil {
			l.logger.Warn("remove an unfinished file", "error", err)
		}
	}
	l.warnUnless(l.archive.remove(entry))
}

func (l *ledger) warnUnless(err error) {
	if err != nil {
		l.logger.Warn("remember how far a file came", "error", err)
	}
}

func (l *ledger) has(key, sum string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	known, found := l.records[key]
	return found && known.isStored() && known.SHA256 == sum
}

func (l *ledger) reached(wanted transfer) int64 {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if known := l.records[wanted.key]; known.belongsTo(wanted) {
		return known.Offset
	}
	return 0
}

func (r record) belongsTo(wanted transfer) bool {
	return !r.isStored() && r.SHA256 == wanted.sum && r.SizeBytes == wanted.sizeBytes
}

func (l *ledger) mustReread(wanted transfer) bool {
	l.mutex.Lock()
	known := l.records[wanted.key]
	l.mutex.Unlock()
	if !known.belongsTo(wanted) {
		return false
	}
	untouched, err := l.isUntouched(known)
	return err == nil && !untouched
}

func (l *ledger) isInUse(key string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return l.inUse[key]
}

func (l *ledger) take(ctx context.Context, wanted transfer) (*part, error) {
	known, err := l.claim(wanted.key)
	if err != nil {
		return nil, err
	}
	taken, err := l.open(ctx, known, wanted)
	if err != nil {
		l.release(wanted.key)
		return nil, err
	}
	return taken, nil
}

func (l *ledger) claim(key string) (record, error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.inUse[key] {
		return record{}, errInUse
	}
	l.inUse[key] = true
	return l.records[key], nil
}

func (l *ledger) release(key string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	delete(l.inUse, key)
}

func (l *ledger) open(ctx context.Context, known record, wanted transfer) (*part, error) {
	if known.belongsTo(wanted) {
		resumed, err := l.resume(ctx, known, wanted)
		if !errors.Is(err, errUnusable) {
			return resumed, err
		}
	}
	if known.Key != "" && !known.isStored() {
		l.forget(known.Key)
		l.discard(known)
	}
	return l.begin(wanted)
}

func (l *ledger) forget(key string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	delete(l.records, key)
}

func (l *ledger) remember(entry record) {
	entry.Folder, entry.SavedAt = l.folder.path, time.Now().UTC()
	l.mutex.Lock()
	l.records[entry.Key] = entry
	l.mutex.Unlock()
	l.warnUnless(l.archive.save(entry))
}

func (l *ledger) forgetSaved(key string) {
	l.warnUnless(l.archive.remove(record{Key: key, Folder: l.folder.path}))
}

func (l *ledger) knowsPart(key, name string) bool {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return l.records[key].Part == name
}

func (l *ledger) finish(done transfer) {
	if done.shelf != nil && done.sizeBytes <= quicklyRead {
		l.forget(done.key)
		l.forgetSaved(done.key)
		return
	}
	stored := record{Key: done.storedAs, SHA256: done.sum, SizeBytes: done.sizeBytes, Untold: done.direct}
	if done.place != nil {
		stored.Group = done.place.key
	}
	if done.shelf != nil {
		stored.Untold = nil
	}
	l.remember(stored)
	if done.storedAs != done.key {
		l.forget(done.key)
		l.forgetSaved(done.key)
	}
}

func (l *ledger) untold() []record {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	untold := slices.DeleteFunc(slices.Collect(maps.Values(l.records)), func(entry record) bool { return entry.Untold == nil })
	slices.SortFunc(untold, func(one, other record) int { return one.SavedAt.Compare(other.SavedAt) })
	return untold
}

func (l *ledger) told(entry record) {
	entry.Untold = nil
	l.mutex.Lock()
	known := l.records[entry.Key]
	current := known.isStored() && known.SavedAt.Equal(entry.SavedAt)
	if current {
		l.records[entry.Key] = entry
	}
	l.mutex.Unlock()
	if current {
		l.warnUnless(l.archive.save(entry))
	}
}

func (l *ledger) sweep(now time.Time) {
	l.discardWhere(func(entry record) bool { return entry.isOver(now) })
}

func (l *ledger) discardExcept(offered map[string]bool, askedAt time.Time) {
	l.discardWhere(func(entry record) bool {
		return !entry.isStored() && !entry.Direct && !offered[entry.Key] && !entry.SavedAt.After(askedAt)
	})
}

func (l *ledger) discardWhere(unwanted func(record) bool) {
	l.discardChosen(func(idle []record) []record {
		return slices.DeleteFunc(idle, func(entry record) bool { return !unwanted(entry) })
	})
}

func (l *ledger) makeRoom(wanted transfer, size int64) error {
	if wanted.sizeBytes > largestFile {
		return errNoRoom
	}
	missing, err := l.folder.lacks(size)
	if err != nil || missing == 0 {
		return err
	}
	l.discardChosen(func(idle []record) []record { return oldestDirect(idle, missing) })
	if missing, err = l.folder.lacks(size); err == nil && missing > 0 {
		return errNoRoom
	}
	return err
}

func oldestDirect(idle []record, missing int64) []record {
	idle = slices.DeleteFunc(idle, func(entry record) bool { return !entry.Direct })
	slices.SortFunc(idle, func(one, other record) int { return one.SavedAt.Compare(other.SavedAt) })
	for count, entry := range idle {
		if missing -= entry.Offset; missing <= 0 {
			return idle[:count+1]
		}
	}
	return nil
}

func (l *ledger) discardChosen(choose func(idle []record) []record) {
	l.mutex.Lock()
	idle := slices.DeleteFunc(slices.Collect(maps.Values(l.records)), func(entry record) bool { return l.inUse[entry.Key] })
	chosen := choose(idle)
	for _, entry := range chosen {
		delete(l.records, entry.Key)
		l.inUse[entry.Key] = true
	}
	l.mutex.Unlock()
	for _, entry := range chosen {
		l.discard(entry)
		l.release(entry.Key)
	}
}

func forgetEverything(path string, logger *slog.Logger) error {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	saved, err := openArchive(path)
	if err != nil {
		return err
	}
	defer saved.close()
	found, err := saved.load()
	left := &ledger{archive: saved, logger: logger}
	for _, entry := range found {
		left.discard(entry)
	}
	return err
}

func ForgetEverything(logger *slog.Logger) error {
	path, err := archiveCalled(arrivals)
	if err != nil {
		return err
	}
	return forgetEverything(path, logger)
}
