package news

import (
	"maps"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const mostShown = 500

type mark struct {
	name string
	at   time.Time
}

type withdrawal struct {
	ID          string    `json:"id"`
	Key         string    `json:"key"`
	WithdrawnAt time.Time `json:"withdrawnAt"`
}

func (w withdrawal) covers(one mark) bool {
	return w.Key == one.name && !one.at.After(w.WithdrawnAt)
}

type shownMessage struct {
	name  string
	marks []mark
	lines []chatLine
}

type board struct {
	mutex sync.Mutex
	shown []shownMessage
	gone  map[string]withdrawal
}

func newBoard() *board {
	return &board{gone: map[string]withdrawal{}}
}

func (b *board) put(name string, marks []mark, lines ...chatLine) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	b.shown = slices.DeleteFunc(b.shown, func(one shownMessage) bool { return one.name == name })
	b.shown = append(b.shown, shownMessage{name: name, marks: marks, lines: lines})
	b.shown = slices.Delete(b.shown, 0, max(0, len(b.shown)-mostShown))
}

func (b *board) read(name string) (names []string) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	place := slices.IndexFunc(b.shown, func(one shownMessage) bool { return one.name == name })
	if place < 0 {
		if !strings.HasPrefix(name, bundlePrefix) {
			names = append(names, name)
		}
		return names
	}
	for _, mark := range b.shown[place].marks {
		if !b.isGone(mark) {
			names = append(names, mark.name)
		}
	}
	b.shown = slices.Delete(b.shown, place, place+1)
	return names
}

func (b *board) shows(name string) bool {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return slices.ContainsFunc(b.shown, func(one shownMessage) bool {
		return slices.ContainsFunc(one.marks, func(mark mark) bool { return mark.name == name })
	})
}

func (b *board) withdraw(items []withdrawal) (names, unknown []string) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	maps.DeleteFunc(b.gone, func(_ string, old withdrawal) bool { return clock.Since(old.WithdrawnAt) > aWeek })
	known := map[string]bool{}
	for _, item := range items {
		b.gone[item.Key] = item
		known[item.Key] = false
	}
	b.shown = slices.DeleteFunc(b.shown, func(one shownMessage) bool {
		for _, mark := range one.marks {
			if _, isNamed := known[mark.name]; isNamed {
				known[mark.name] = true
			}
		}
		if slices.ContainsFunc(one.marks, func(left mark) bool { return !b.isGone(left) }) {
			return false
		}
		names = append(names, one.name)
		return true
	})
	for _, item := range items {
		if !known[item.Key] {
			unknown = append(unknown, item.Key)
		}
	}
	return names, unknown
}

func (b *board) stillNew(pieces []piece) []piece {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return slices.DeleteFunc(slices.Clone(pieces), func(one piece) bool { return b.isGone(one.mark) })
}

func (b *board) isGone(one mark) bool {
	found, isKnown := b.gone[one.name]
	return isKnown && found.covers(one)
}
