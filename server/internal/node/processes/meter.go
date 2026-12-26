package processes

import (
	"context"
	"math"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	shortestLook = 900 * time.Millisecond
	longestLook  = 30 * time.Second
	firstLook    = 500 * time.Millisecond
)

type Share struct {
	Processor float64
	Memory    int64
	Processes int
}

type Reading struct {
	Computer Computer
	Over     time.Duration
	Busy     float64
	Shares   map[string]Share
}

type look struct {
	at       time.Time
	computer Computer
	uses     map[string]Use
}

type Meter struct {
	mutex   sync.Mutex
	last    *look
	reading *Reading
}

func (m *Meter) Read(ctx context.Context, trees map[string]*Tree) (Reading, error) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	if m.last != nil && m.reading != nil && clock.Since(m.last.at) < shortestLook {
		return *m.reading, nil
	}
	if m.last == nil || clock.Since(m.last.at) > longestLook {
		first, err := lookAt(ctx, trees)
		if err != nil {
			return Reading{}, err
		}
		m.last, m.reading = first, nil
	}
	select {
	case <-ctx.Done():
	case <-time.After(firstLook - clock.Since(m.last.at)):
	}
	if err := ctx.Err(); err != nil {
		return Reading{}, err
	}
	next, err := lookAt(ctx, trees)
	if err != nil {
		return Reading{}, err
	}
	reading := next.since(m.last)
	m.last, m.reading = next, &reading
	return reading, nil
}

func lookAt(ctx context.Context, trees map[string]*Tree) (*look, error) {
	computer, err := ReadComputer(ctx)
	if err != nil {
		return nil, err
	}
	taken := &look{at: time.Now(), computer: computer, uses: map[string]Use{}}
	if len(trees) == 0 {
		return taken, nil
	}
	seen, err := Look()
	if err != nil {
		return nil, err
	}
	for name, tree := range trees {
		taken.uses[name] = tree.Measure(seen)
	}
	return taken, nil
}

func (l *look) since(before *look) Reading {
	over := l.at.Sub(before.at)
	busy, rested := l.computer.Busy-before.computer.Busy, l.computer.Rested-before.computer.Rested
	reading := Reading{Computer: l.computer, Over: over, Busy: percent(busy, busy+rested), Shares: map[string]Share{}}
	for name, used := range l.uses {
		reading.Shares[name] = Share{
			Processor: percent(used.Processor-before.uses[name].Processor, over*time.Duration(l.computer.Processors)),
			Memory:    used.Memory,
			Processes: used.Processes,
		}
	}
	return reading
}

func percent(part, whole time.Duration) float64 {
	if part <= 0 || whole <= 0 {
		return 0
	}
	return min(100, math.Round(1000*float64(part)/float64(whole))/10)
}
