package camera

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var errStalled = errors.New("the camera gives no more pictures")

type watched struct {
	id      string
	life    context.Context
	end     context.CancelCauseFunc
	ready   chan struct{}
	closed  chan struct{}
	failure error

	isLeaving bool
	viewers   []*viewer
	given     wish
	reopen    context.CancelFunc
	leaving   *time.Timer
}

func (c *Cameras) hold(v *viewer) (*watched, error) {
	for {
		held, mayWatch := c.join(v)
		if held == nil {
			return nil, context.Cause(v.life)
		}
		if mayWatch {
			select {
			case <-held.ready:
				return held, held.failure
			case <-v.life.Done():
				return held, context.Cause(v.life)
			}
		}
		select {
		case <-held.closed:
		case <-v.life.Done():
			return nil, context.Cause(v.life)
		}
	}
}

func (c *Cameras) join(v *viewer) (held *watched, mayWatch bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if v.life.Err() != nil {
		return nil, false
	}
	held = c.open[v.cameraID]
	if held != nil && held.isLeaving {
		return held, false
	}
	if held == nil {
		life, end := context.WithCancelCause(context.Background())
		held = &watched{id: v.cameraID, life: life, end: end, ready: make(chan struct{}), closed: make(chan struct{})}
		c.open[v.cameraID] = held
		go c.keep(held)
	}
	if held.leaving != nil {
		held.leaving.Stop()
	}
	held.viewers = append(held.viewers, v)
	held.fit()
	return held, true
}

func (c *Cameras) letGo(held *watched, v *viewer) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	held.viewers = slices.DeleteFunc(held.viewers, func(other *viewer) bool { return other == v })
	if len(held.viewers) > 0 || held.isLeaving {
		return
	}
	held.leaving = time.AfterFunc(c.pace.closes, func() {
		c.mutex.Lock()
		defer c.mutex.Unlock()
		if len(held.viewers) == 0 {
			held.leave(nil)
		}
	})
}

func (w *watched) leave(reason error) {
	w.isLeaving = true
	w.end(reason)
}

func (w *watched) wanted() wish {
	most := wish{side: nodelink.CameraShortestSide, frames: 1}
	for _, one := range w.viewers {
		most = most.or(one.wish())
	}
	return most
}

func (w wish) or(other wish) wish {
	return wish{side: max(w.side, other.side), frames: max(w.frames, other.frames)}
}

func (w *watched) fit() {
	if w.reopen != nil && w.given.or(w.wanted()) != w.given {
		w.reopen()
	}
}

func (c *Cameras) keep(held *watched) {
	err := c.show(held)
	held.end(err)
	c.mutex.Lock()
	held.isLeaving = true
	viewers := slices.Clone(held.viewers)
	delete(c.open, held.id)
	select {
	case <-held.ready:
	default:
		held.failure = err
		close(held.ready)
	}
	close(held.closed)
	c.mutex.Unlock()
	for _, one := range viewers {
		one.end(err)
	}
	_ = c.announce()
}

func (c *Cameras) show(held *watched) error {
	for {
		c.mutex.Lock()
		if held.life.Err() != nil {
			c.mutex.Unlock()
			return context.Cause(held.life)
		}
		wanted := held.wanted()
		c.mutex.Unlock()
		opened, err := c.eye.Open(held.life, held.id, wanted)
		if err != nil {
			return err
		}
		again, err := c.showFrom(held, opened, wanted)
		opened.Close()
		if !again {
			return err
		}
	}
}

func (c *Cameras) showFrom(held *watched, opened lens, wanted wish) (again bool, err error) {
	ctx, reopen := context.WithCancel(held.life)
	defer reopen()
	c.mutex.Lock()
	held.given, held.reopen = wanted.or(opened.Gives()), reopen
	select {
	case <-held.ready:
	default:
		close(held.ready)
	}
	held.fit()
	c.mutex.Unlock()
	defer func() {
		c.mutex.Lock()
		defer c.mutex.Unlock()
		held.reopen = nil
	}()
	stalled := time.AfterFunc(c.pace.stalled, func() { held.end(endedAs(nodelink.CameraOther, errStalled)) })
	defer stalled.Stop()
	err = opened.Watch(ctx, func(taken frame) {
		stalled.Reset(c.pace.stalled)
		c.pass(held, taken)
	})
	switch {
	case held.life.Err() != nil:
		return false, context.Cause(held.life)
	case ctx.Err() != nil:
		return true, nil
	case err == nil:
		return false, endedAs(nodelink.CameraOther, errStalled)
	default:
		return false, err
	}
}

func (c *Cameras) pass(held *watched, taken frame) {
	c.mutex.Lock()
	viewers := slices.Clone(held.viewers)
	c.mutex.Unlock()
	now := time.Now()
	for _, one := range viewers {
		if !one.wants(now) {
			continue
		}
		if !taken.isKept {
			taken.data, taken.isKept = bytes.Clone(taken.data), true
		}
		one.take(taken)
	}
}
