package graphics

import (
	"context"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	freshFor    = 15 * time.Second
	patience    = 2 * time.Second
	longestRead = 10 * time.Second
)

type Cards struct {
	look   func(ctx context.Context) []nodelink.GraphicsVitals
	now    func() time.Time
	looks  singleflight.Group
	mutex  sync.Mutex
	latest []nodelink.GraphicsVitals
	readAt time.Time
}

func New() *Cards {
	return &Cards{look: lookAtCards(), now: time.Now}
}

func (c *Cards) Read(ctx context.Context) []nodelink.GraphicsVitals {
	known, isFresh := c.known()
	if isFresh {
		return known
	}
	looked := c.looks.DoChan("", func() (any, error) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), longestRead)
		defer cancel()
		c.keep(c.look(ctx))
		return struct{}{}, nil
	})
	select {
	case <-ctx.Done():
	case <-time.After(patience):
	case <-looked:
		known, _ = c.known()
	}
	return known
}

func (c *Cards) known() (cards []nodelink.GraphicsVitals, isFresh bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	age := c.now().Sub(c.readAt)
	return c.latest, age >= 0 && age < freshFor
}

func (c *Cards) keep(cards []nodelink.GraphicsVitals) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.latest, c.readAt = cards, c.now()
}
