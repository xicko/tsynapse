package agent

import (
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	loopNear  = time.Hour
	loopSlack = 2 * time.Minute
)

func (s *session) loops(told []nodelink.AgentLoop) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.setLoops(told)
}

func (s *session) setLoops(told []nodelink.AgentLoop) {
	if s.ending != "" || slices.Equal(s.rounds, told) {
		return
	}
	s.rounds = told
	s.add(nodelink.AgentEvent{Kind: "state", Loops: &nodelink.AgentLoops{Items: told}}, true)
}

func (s *session) beginsRound(at time.Time) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	due := -1
	for index, loop := range s.rounds {
		if loop.NextAt.Sub(at) <= loopSlack && (due < 0 || loop.NextAt.Before(s.rounds[due].NextAt)) {
			due = index
		}
	}
	if due < 0 {
		return
	}
	left := slices.Clone(s.rounds)
	if left[due].Repeats() {
		left[due] = left[due].After(at.Add(loopSlack))
	} else {
		left = slices.Delete(left, due, due+1)
	}
	s.setLoops(left)
}

func (s *session) comesBackSoon(now time.Time) bool {
	return slices.ContainsFunc(s.rounds, func(loop nodelink.AgentLoop) bool {
		wait := loop.NextAt.Sub(now)
		return wait > -loopSlack && wait <= loopNear
	})
}
