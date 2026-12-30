package explorer

import (
	"cmp"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"path"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/maruel/natural"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	keptFor      = 2 * time.Minute
	mostKept     = 8
	mostKeptRows = 2 * mostInFolder
	cursorSplit  = "."
)

type list struct {
	spot     nodelink.ExplorerSpot
	entries  []nodelink.ExplorerEntry
	canWrite bool
	mark     string
	archive  string
	notShown *nodelink.ExplorerNotShown
	forget   *time.Timer
}

type lists struct {
	mutex sync.Mutex
	kept  map[string]*list
	order []string
	rows  int
}

func newLists() *lists {
	return &lists{kept: map[string]*list{}}
}

func (l *lists) keep(made *list) string {
	id := rand.Text()
	l.mutex.Lock()
	defer l.mutex.Unlock()
	made.forget = time.AfterFunc(keptFor, func() { l.drop(id) })
	l.kept[id] = made
	l.order = append(l.order, id)
	l.rows += len(made.entries)
	for len(l.order) > 1 && (len(l.order) > mostKept || l.rows > mostKeptRows) {
		l.remove(l.order[0])
	}
	return id
}

func (l *lists) drop(id string) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.remove(id)
}

func (l *lists) remove(id string) {
	known, isKept := l.kept[id]
	if !isKept {
		return
	}
	known.forget.Stop()
	delete(l.kept, id)
	l.order = slices.DeleteFunc(l.order, func(other string) bool { return other == id })
	l.rows -= len(known.entries)
}

func (l *lists) clear() {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	for id := range l.kept {
		l.remove(id)
	}
}

func (l *lists) next(spot nodelink.ExplorerSpot, cursor string) (id string, found *list, from int, isKnown bool) {
	id, offset, _ := strings.Cut(cursor, cursorSplit)
	from, err := strconv.Atoi(offset)
	l.mutex.Lock()
	defer l.mutex.Unlock()
	found, isKept := l.kept[id]
	if err != nil || !isKept || found.spot != spot || from < 1 || from > len(found.entries) {
		return "", nil, 0, false
	}
	found.forget.Reset(keptFor)
	return id, found, from, true
}

func (l *list) page(from, limit int) (page nodelink.ExplorerFolder, next int) {
	next = min(from+limit, len(l.entries))
	return nodelink.ExplorerFolder{Items: l.entries[from:next], Total: len(l.entries), Mark: l.mark, CanWrite: l.canWrite, Archive: l.archive, NotShown: l.notShown}, next
}

func markOf(entries []nodelink.ExplorerEntry) string {
	lines := make([]string, 0, len(entries))
	for _, entry := range entries {
		lines = append(lines, fmt.Sprintf("%q %s %d %d", entry.Name, entry.Kind, sizeOf(entry), changeOf(entry).UnixNano()))
	}
	slices.Sort(lines)
	sum := sha256.New()
	for _, line := range lines {
		_, _ = io.WriteString(sum, line+"\n")
	}
	return base64.RawURLEncoding.EncodeToString(sum.Sum(nil))
}

func isShown(entry nodelink.ExplorerEntry, hidden bool, words []string) bool {
	if entry.IsHidden && !hidden {
		return false
	}
	name := strings.ToLower(entry.Name)
	return !slices.ContainsFunc(words, func(word string) bool { return !strings.Contains(name, word) })
}

type sortable struct {
	entry    nodelink.ExplorerEntry
	name     string
	isFolder bool
}

func sorted(entries []nodelink.ExplorerEntry, by string, descending bool) []nodelink.ExplorerEntry {
	rows := make([]sortable, len(entries))
	for index, entry := range entries {
		rows[index] = sortable{entry: entry, name: strings.ToLower(entry.Name), isFolder: entry.Kind == kindFolder || entry.LeadsTo == kindFolder}
	}
	compare := comparison(by)
	slices.SortFunc(rows, func(one, other sortable) int {
		if one.isFolder != other.isFolder {
			if one.isFolder {
				return -1
			}
			return 1
		}
		order := cmp.Or(compare(one, other), natural.Compare(one.name, other.name), cmp.Compare(one.entry.Name, other.entry.Name))
		if descending {
			return -order
		}
		return order
	})
	for index, row := range rows {
		entries[index] = row.entry
	}
	return entries
}

func comparison(by string) func(one, other sortable) int {
	switch by {
	case "size":
		return func(one, other sortable) int { return cmp.Compare(sizeOf(one.entry), sizeOf(other.entry)) }
	case "changed":
		return func(one, other sortable) int { return changeOf(one.entry).Compare(changeOf(other.entry)) }
	case "kind":
		return func(one, other sortable) int { return cmp.Compare(path.Ext(one.name), path.Ext(other.name)) }
	default:
		return func(sortable, sortable) int { return 0 }
	}
}

func sizeOf(entry nodelink.ExplorerEntry) int64 {
	if entry.SizeBytes == nil {
		return -1
	}
	return *entry.SizeBytes
}

func changeOf(entry nodelink.ExplorerEntry) time.Time {
	if entry.ChangedAt == nil {
		return time.Time{}
	}
	return *entry.ChangedAt
}
