//go:build linux || windows

package throttle

import (
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const (
	capPace   = 500 * time.Millisecond
	nearlyAll = 0.85
	noCap     = 0
)

type projectShare interface {
	spent() (time.Duration, error)
	limit(processors float64) error
}

type capped struct {
	projectShare
	members int
	total   time.Duration
	at      time.Time
	cap     float64
}

type caps struct {
	logger *slog.Logger

	mutex    sync.Mutex
	percent  int
	projects map[string]*capped
	running  bool
}

func newCaps(logger *slog.Logger) *caps {
	return &caps{logger: logger, percent: Unlimited, projects: map[string]*capped{}}
}

func (c *caps) set(percent int) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.percent = percent
	c.begin()
}

func (c *caps) join(name string, open func() (projectShare, error)) (projectShare, error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	joined := c.projects[name]
	if joined == nil {
		opened, err := open()
		if err != nil {
			return nil, err
		}
		joined = &capped{projectShare: opened, cap: noCap}
		c.projects[name] = joined
	}
	joined.members++
	c.begin()
	return joined.projectShare, nil
}

func (c *caps) leave(name string) (last projectShare) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	joined := c.projects[name]
	if joined == nil {
		return nil
	}
	joined.members--
	if joined.members > 0 {
		return nil
	}
	delete(c.projects, name)
	return joined.projectShare
}

func (c *caps) begin() {
	if !c.running && c.isNeeded() {
		c.running = true
		go c.run()
	}
}

func (c *caps) isNeeded() bool {
	return c.percent < Unlimited && len(c.projects) > 1
}

func (c *caps) run() {
	for c.divide(time.Now()) {
		time.Sleep(capPace)
	}
}

func (c *caps) divide(now time.Time) (goesOn bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if !c.isNeeded() {
		c.running = false
		for _, one := range c.projects {
			c.change(one, noCap)
			one.at = time.Time{}
		}
		return false
	}
	capacity := float64(processes.Processors()*c.percent) / Unlimited
	names := make([]string, 0, len(c.projects))
	for name := range c.projects {
		names = append(names, name)
	}
	slices.Sort(names)
	needs := make([]float64, len(names))
	for index, name := range names {
		needs[index] = c.projects[name].need(now, capacity)
	}
	for index, share := range divide(capacity, needs) {
		c.change(c.projects[names[index]], share)
	}
	return true
}

func (c *capped) need(now time.Time, capacity float64) float64 {
	total, err := c.spent()
	before, elapsed := c.total, now.Sub(c.at)
	isFirst := c.at.IsZero()
	c.total, c.at = total, now
	if err != nil || isFirst || elapsed <= 0 {
		return capacity
	}
	used := (total - before).Seconds() / elapsed.Seconds()
	if c.cap == noCap || used >= nearlyAll*c.cap {
		return capacity
	}
	return headroom*used + smallNeed
}

func (c *caps) change(one *capped, share float64) {
	if share == one.cap {
		return
	}
	if err := one.limit(share); err != nil {
		c.logger.Debug("the part of a project is not limited", "error", err)
		return
	}
	one.cap = share
}
