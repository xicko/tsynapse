package terminal

import (
	"cmp"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type limits struct {
	alone    time.Duration
	atPrompt time.Duration
	look     time.Duration
	tmux     time.Duration
}

var defaultLimits = limits{
	alone:    nodelink.TerminalLifeAlone,
	atPrompt: nodelink.TerminalLifeAtAPrompt,
	look:     2 * time.Second,
	tmux:     15 * time.Second,
}

var liveLimits = limits{
	alone:    nodelink.LiveViewLifeAlone,
	atPrompt: nodelink.LiveViewLifeAlone,
	look:     2 * time.Second,
}

func (l limits) isOver(now, left, active time.Time, hasProgram bool) bool {
	if now.Sub(left) >= l.alone {
		return true
	}
	return !hasProgram && now.Sub(left) >= l.atPrompt && now.Sub(active) >= l.atPrompt
}

func (s *session) look(now time.Time, limits limits) (isOver bool) {
	running := ""
	if s.alive.Err() == nil {
		running = cmp.Or(s.program, s.console.running())
	}
	s.mutex.Lock()
	if s.exit == nil && s.running != running {
		s.running = running
		s.tell()
	}
	if s.running != "" {
		s.active = now
	}
	if s.shows != nil {
		s.active = s.left
	}
	watched, left, active := s.watched, s.left, s.active
	s.mutex.Unlock()
	s.remember(left)
	if watched || !limits.isOver(now, left, active, running != "") {
		return false
	}
	if now.Sub(left) < limits.alone && s.alive.Err() == nil && s.console.hasOthers() {
		s.touch(now)
		return false
	}
	return true
}

func (s *session) remember(left time.Time) {
	kept, goesOn := s.console.(enduring)
	if goesOn && !s.remembered.Equal(left) {
		s.remembered = left
		kept.rememberLeft(left)
	}
}

func (s *session) touch(now time.Time) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.active = now
}
