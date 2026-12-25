package gathering

import (
	"sync"
	"time"
)

type Pace struct {
	Longest time.Duration
	Keep    time.Duration
}

type Gatherer[Tally any] struct {
	pace  Pace
	send  func(key string, tally *Tally)
	mutex sync.Mutex
	open  map[string]*gathered[Tally]
	ended bool
}

type gathered[Tally any] struct {
	tally  Tally
	unsent bool
	since  time.Time
	timer  *time.Timer
	turn   int
}

func New[Tally any](pace Pace, send func(key string, tally *Tally)) *Gatherer[Tally] {
	return &Gatherer[Tally]{pace: pace, send: send, open: map[string]*gathered[Tally]{}}
}

func (g *Gatherer[Tally]) Add(key string, change func(tally *Tally) (settle time.Duration)) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	kept := g.open[key]
	if kept == nil {
		kept = &gathered[Tally]{}
		g.open[key] = kept
	}
	settle := change(&kept.tally)
	if g.ended {
		delete(g.open, key)
		g.send(key, &kept.tally)
		return
	}
	now := time.Now()
	if !kept.unsent {
		kept.unsent, kept.since = true, now
	}
	latest := kept.since.Add(g.pace.Longest)
	left := min(settle, latest.Sub(now))
	if left <= 0 {
		g.finish(key, kept)
		return
	}
	g.after(left, kept, func() { g.finish(key, kept) })
}

func (g *Gatherer[Tally]) Amend(key string, change func(tally *Tally)) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	kept := g.open[key]
	if kept == nil {
		return
	}
	change(&kept.tally)
	if !kept.unsent {
		g.finish(key, kept)
	}
}

func (g *Gatherer[Tally]) End() {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.ended = true
	for key, kept := range g.open {
		kept.timer.Stop()
		if kept.unsent {
			g.send(key, &kept.tally)
		}
	}
	clear(g.open)
}

func (g *Gatherer[Tally]) finish(key string, kept *gathered[Tally]) {
	kept.unsent = false
	g.send(key, &kept.tally)
	g.after(g.pace.Keep, kept, func() { delete(g.open, key) })
}

func (g *Gatherer[Tally]) after(delay time.Duration, kept *gathered[Tally], act func()) {
	if kept.timer != nil {
		kept.timer.Stop()
	}
	kept.turn++
	turn := kept.turn
	kept.timer = time.AfterFunc(delay, func() {
		g.mutex.Lock()
		defer g.mutex.Unlock()
		if kept.turn == turn && !g.ended {
			act()
		}
	})
}
