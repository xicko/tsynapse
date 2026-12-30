package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	restingTime      = 8 * time.Second
	stoppedTurn      = "the turn was stopped"
	claudeCutShort   = "aborted_"
	claudeLeftBehind = "cancelled"
)

var (
	errStopping = nodelink.Errorf(nodelink.CodeUnavailable, "the agent is still stopping its turn, try again in a moment")
	errTurnOver = nodelink.Errorf(nodelink.CodeTurnOver, "that turn is over, and the agent works on the next one")
)

func (e *Executor) interrupt(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentInterrupt
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the request to stop a turn is not valid")
	}
	running := e.find(request.SessionID)
	if running == nil || running.run != request.Run {
		return nil, nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
	}
	return nil, running.interrupt(request.SeenThrough)
}

func (s *session) interrupt(seenThrough int64) error {
	s.mutex.Lock()
	if s.ending != "" || s.conversation == nil {
		s.mutex.Unlock()
		return nodelink.Errorf(nodelink.CodeNotFound, "the agent is not running")
	}
	if s.isHalting() {
		s.mutex.Unlock()
		return nil
	}
	if s.state != stateWorking {
		s.withdrawRequests()
		s.mutex.Unlock()
		return nil
	}
	if seenThrough > 0 && s.box.hasRestedSince(seenThrough) {
		s.mutex.Unlock()
		return errTurnOver
	}
	s.stopping = make(chan struct{})
	s.haltTimer = s.after(s.timing.halt, s.closeHalted)
	s.withdrawRequests()
	talk := s.conversation
	s.mutex.Unlock()
	if err := talk.interrupt(); err != nil {
		s.logger.Warn("an agent does not take the request to stop its turn", "session", s.id, "error", err)
	}
	return nil
}

func (s *session) withdrawRequests() {
	s.withdraw()
	s.turn, s.withdraw = context.WithCancel(s.context)
}

func (s *session) isHalting() bool {
	return s.halted != "" || s.stopping != nil
}

func (s *session) currentTurn() (turn context.Context, isStopping bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.turn, s.stopping != nil
}

func (s *session) rest(event *nodelink.AgentEvent) {
	switch {
	case s.halted != "":
		event.Tool, event.Detail = s.halted, unansweredDetail
	case s.stopping != nil:
		event.Interrupted, event.Detail = true, stoppedTurn
		close(s.stopping)
	default:
		return
	}
	s.halted, s.stopping = "", nil
	s.haltTimer.Stop()
}

func (s *session) awaitRest() error {
	s.mutex.Lock()
	stopping := s.stopping
	s.mutex.Unlock()
	if stopping == nil {
		return nil
	}
	enough := time.NewTimer(restingTime * slowness)
	defer enough.Stop()
	select {
	case <-stopping:
		return nil
	case <-s.done:
		return nil
	case <-enough.C:
		return errStopping
	}
}

func leftOut(count int) string {
	if count == 1 {
		return "1 message that still waited for the agent was left out, because the turn was stopped"
	}
	return fmt.Sprintf("%d messages that still waited for the agent were left out, because the turn was stopped", count)
}

type claudeControl struct {
	Type    string         `json:"type"`
	ID      string         `json:"request_id"`
	Request map[string]any `json:"request"`
}

func (c *claudeConversation) interrupt() error {
	return c.write(claudeInterrupt(true))
}

func claudeInterrupt(cancelsQueued bool) claudeControl {
	return claudeControl{Type: "control_request", ID: uuid.NewString(), Request: map[string]any{"subtype": "interrupt", "cancel_queued": cancelsQueued}}
}

func (c *claudeConversation) controlled(line []byte) {
	if c.replied(line) {
		return
	}
	var told struct {
		Response struct {
			Response map[string]json.RawMessage `json:"response"`
		} `json:"response"`
	}
	var cancelled []string
	if json.Unmarshal(line, &told) != nil || json.Unmarshal(told.Response.Response[claudeLeftBehind], &cancelled) != nil {
		return
	}
	c.mutex.Lock()
	count := len(c.unanswered)
	for _, id := range cancelled {
		delete(c.unanswered, id)
	}
	count -= len(c.unanswered)
	nothingLeft := count > 0 && len(c.unanswered) == 0
	c.mutex.Unlock()
	if count > 0 {
		c.report.problem(leftOut(count))
	}
	if nothingLeft {
		c.settleAll()
	}
}

func (r claudeResult) answers(id string) bool {
	return r.Answered == id || slices.Contains(r.AnswerIDs, id)
}

func (r claudeResult) isCutShort() bool {
	return strings.HasPrefix(r.Terminal, claudeCutShort)
}

func (c *codexConversation) interrupt() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if count := len(c.queue); count > 0 && c.threadID != "" {
		c.run.report.problem(leftOut(count))
	}
	c.queue = nil
	c.stops++
	c.stopping = true
	c.stopTurn()
	c.rest()
	return nil
}

func (c *claudeConversation) leave() {
	c.leaveDrafts()
	c.goals.leave()
}

func (c *claudeConversation) leaveDrafts() {
	c.run.keeps(c.drafts.leave())
}

func (c *codexConversation) leave() {
	c.leaveDrafts(true)
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.supersede()
	c.aim.leave()
}

func (c *codexConversation) leaveDrafts(isInterrupted bool) {
	left := c.drafts.leave()
	if isInterrupted {
		c.run.keeps(left)
		return
	}
	for _, unfinished := range left {
		unfinished.drop(c.drafts.live)
	}
}

func (c *codexConversation) stopTurn() {
	if !c.stopping || c.turnID == "" || c.turnID != c.running {
		return
	}
	c.call("turn/interrupt", map[string]any{"threadId": c.threadID, "turnId": c.turnID}, func(json.RawMessage, error) {})
}

func (c *codexConversation) putBack(said prompt, stops int) {
	if stops == c.stops {
		c.queue = slices.Insert(c.queue, 0, said)
	}
}
