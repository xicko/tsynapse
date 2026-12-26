package agent

import (
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const pauseAftermath = 3 * time.Minute

type pausable struct {
	act      func()
	due      time.Time
	left     time.Duration
	timer    *time.Timer
	isPaused bool
}

func (s *session) after(wait time.Duration, act func()) *pausable {
	started := &pausable{act: act, isPaused: s.paused}
	started.Reset(wait)
	return started
}

func (p *pausable) Reset(wait time.Duration) {
	p.Stop()
	if p.isPaused {
		p.left = wait
		return
	}
	p.due = time.Now().Add(wait)
	p.timer = time.AfterFunc(wait, p.act)
}

func (p *pausable) Stop() {
	if p.timer != nil {
		p.timer.Stop()
	}
	p.timer, p.left = nil, 0
}

func (p *pausable) pause() {
	if p == nil || p.isPaused {
		return
	}
	p.isPaused = true
	if p.timer != nil && p.timer.Stop() {
		p.left = max(time.Millisecond, clock.AwakeUntil(p.due))
	}
	p.timer = nil
}

func (p *pausable) resume() {
	if p == nil || !p.isPaused {
		return
	}
	p.isPaused = false
	if p.left > 0 {
		p.Reset(p.left)
	}
}

func (s *session) setPaused(paused bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.paused == paused {
		return
	}
	s.paused = paused
	if paused {
		s.pausedAt = time.Now()
		s.idleTimer.pause()
		s.haltTimer.pause()
		return
	}
	s.resumedAt = time.Now()
	s.idleSince = s.idleSince.Add(s.resumedAt.Sub(s.pausedAt))
	s.idleTimer.resume()
	s.haltTimer.resume()
}

func (s *session) lostWhilePaused() bool {
	return s.state == stateWorking && (s.paused || !s.resumedAt.IsZero() && clock.AwakeSince(s.resumedAt) < pauseAftermath)
}
