package agent

import (
	"context"
	"encoding/json"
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
	neverTold := s.rounds == nil && told != nil
	if s.ending != "" || !neverTold && slices.Equal(s.rounds, told) {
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
		if !loop.Runs && loop.NextAt.Sub(at) <= loopSlack && (due < 0 || loop.NextAt.Before(s.rounds[due].NextAt)) {
			due = index
		}
	}
	if due < 0 {
		return
	}
	left := slices.Clone(s.rounds)
	switch {
	case left[due].Repeats():
		left[due] = left[due].After(at.Add(loopSlack))
	case left[due].Stopped:
		left = slices.Delete(left, due, due+1)
	default:
		left[due].Runs = true
	}
	s.setLoops(left)
}

func (s *session) comesBackSoon(now time.Time) bool {
	return slices.ContainsFunc(s.rounds, func(loop nodelink.AgentLoop) bool {
		wait := loop.NextAt.Sub(now)
		return !loop.Runs && !loop.Stopped && wait > -loopSlack && wait <= loopNear
	})
}

func (s *session) dropRounds() {
	s.setLoops(slices.DeleteFunc(slices.Clone(s.rounds), func(loop nodelink.AgentLoop) bool { return loop.Runs }))
}

func (e *Executor) stopLoops(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentStopLoops
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the request to stop a loop is not valid")
	}
	running := e.find(request.SessionID)
	if running == nil || running.run != request.Run {
		return nil, errNotRunning
	}
	running.stopLoops(request.Items)
	return nil, nil
}

func (s *session) stopLoops(stopped []nodelink.AgentLoop) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	talk, isClaude := s.conversation.(*claudeConversation)
	if !isClaude {
		return
	}
	talk.run.loops.stop(stopped, s.state == stateWorking)
	left := slices.Clone(s.rounds)
	for index, loop := range left {
		left[index].Stopped = loop.Stopped || slices.ContainsFunc(stopped, func(other nodelink.AgentLoop) bool { return other.ID == loop.ID })
	}
	s.setLoops(left)
}
