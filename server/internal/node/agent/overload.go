package agent

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	overloadedCode   = 529
	overloadedTries  = 8
	overloadedDetail = "the model is overloaded"

	overloadedInClaude = "overloaded"
	overloadedInCodex  = `"serverOverloaded"`
)

var errNotOverloaded = nodelink.Errorf(nodelink.CodeTurnOver, "the model is no longer overloaded")

func (s *session) overloaded(isNow bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	mayTell := s.ending == "" && !s.isHalting() && s.state == stateWorking && s.isOverloaded != isNow
	if mayTell && (!isNow || len(s.helpers) == 0) {
		s.tellOverload(isNow)
	}
}

func (s *session) tellOverload(isNow bool) {
	s.isOverloaded = isNow
	event := nodelink.AgentEvent{Kind: "state", State: stateWorking, Overloaded: isNow}
	if isNow {
		event.Detail = overloadedDetail
	}
	s.add(event, true)
}

func (s *session) failOverloaded(reason string) {
	s.mutex.Lock()
	s.endsOverloaded = s.ending == ""
	s.mutex.Unlock()
	s.fail(reason)
}

func (s *session) waitsForItsModel() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.ending == "" && s.isOverloaded && !s.isHalting()
}

func (s *session) again(ctx context.Context, text string) error {
	s.taking.Lock()
	defer s.taking.Unlock()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	s.mutex.Lock()
	isOver, isStill := s.ending != "", s.isOverloaded && !s.isHalting()
	if !isOver && isStill {
		s.tellOverload(false)
	}
	s.mutex.Unlock()
	switch {
	case isOver:
		return errNotRunning
	case !isStill:
		return errNotOverloaded
	}
	return s.send(prompt{text: text, again: true})
}

func (c *claudeConversation) countOverload() {
	c.tries++
	if c.goOn && c.tries == overloadedTries {
		c.report.overloaded(true)
	}
}

func (c *claudeConversation) hears() {
	if c.tries >= overloadedTries {
		c.report.overloaded(false)
	}
	c.tries = 0
}

func (c *claudeConversation) breaksOff(result claudeResult) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	next := c.next
	c.next = ""
	if next == "" || !result.isCutShort() {
		return false
	}
	for id := range c.unanswered {
		if id != next && (len(result.AnswerIDs) == 0 || result.answers(id)) {
			delete(c.unanswered, id)
		}
	}
	return true
}
