package agent

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	longestHold  = 6 * time.Hour
	longestWait  = 8 * 24 * time.Hour
	recheckLimit = 10 * time.Minute
	sameReset    = time.Minute

	limitDetail = "the usage limit is reached"
	tooManyCode = 429
)

var claudeWaits = []string{
	"CLAUDE_CODE_RETRY_WATCHDOG=1",
	"CLAUDE_CODE_RETRY_WATCHDOG_MAX_USAGE_LIMIT_WAIT_MS=" + strconv.FormatInt(longestHold.Milliseconds(), 10),
	"CLAUDE_CODE_RETRY_WATCHDOG_USAGE_LIMIT_RECHECK_MS=" + strconv.FormatInt(recheckLimit.Milliseconds(), 10),
}

func resetAt(seconds int64) (time.Time, bool) {
	reset, now := time.Unix(seconds, 0).UTC(), time.Now()
	if seconds <= 0 || reset.Before(now.Add(-longestHold)) || reset.After(now.Add(longestWait)) {
		return time.Time{}, false
	}
	return reset, true
}

func (s *session) holds(until time.Time) {
	s.mutex.Lock()
	if s.ending != "" || s.isHalting() || s.state != stateWorking || until.Sub(s.limited).Abs() < sameReset {
		s.mutex.Unlock()
		return
	}
	s.limited, s.isOverloaded = until, false
	s.stopSkippingAtLimit()
	isLong := clock.Until(until) > longestHold
	if isLong {
		s.enter(stateIdle)
		s.ending, s.reason = stateIdle, limitDetail
	} else {
		s.add(nodelink.AgentEvent{Kind: "state", State: stateWorking, Detail: limitDetail, WaitsUntil: &until}, true)
	}
	s.mutex.Unlock()
	if isLong {
		go s.end(stateIdle, "")
	}
}

func (s *session) rests(until time.Time) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.limited = until
	s.enter(stateIdle)
}

func (p prompt) leavesWork() bool {
	wish, isGoal := p.goal()
	return p.isCompaction() || isGoal && wish == ""
}

func (s *session) awaitsAfter(said prompt) {
	_, isCodex := s.conversation.(*codexConversation)
	leavesWork := said.leavesWork() || isCodex && said.asksForNoLoop()
	if !leavesWork || !s.awaited.After(time.Now()) {
		s.awaited = time.Time{}
	}
}

func (s *session) staysLimited() {
	switch {
	case s.isHalting():
		s.limited = time.Time{}
	case s.limited.IsZero():
		s.limited = s.awaited
	}
	s.awaited = s.limited
}

func (s *session) goesOn() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.ending == "" && s.state == stateWorking && (!s.limited.IsZero() || s.isOverloaded) {
		s.limited = time.Time{}
		s.tellOverload(false)
	}
}

type claudeLimit struct {
	Info struct {
		Status    string `json:"status"`
		ResetsAt  int64  `json:"resetsAt"`
		ErrorCode string `json:"errorCode"`

		Type string   `json:"rateLimitType"`
		Used *float64 `json:"utilization"`
	} `json:"rate_limit_info"`
}

type claudeRetry struct {
	Error string `json:"error"`
	Limit *struct {
		ResetsAt int64 `json:"resets_at"`
	} `json:"usage_limit"`
}

func (c *claudeConversation) limited(line []byte) {
	var told claudeLimit
	if json.Unmarshal(line, &told) != nil {
		return
	}
	if limit, isKnown := told.window(); isKnown && c.run.limits != nil {
		c.run.limits.tell(claudeName, []nodelink.AgentLimit{limit})
	}
	c.resets = 0
	if told.Info.Status == "rejected" && told.Info.ErrorCode == "" {
		c.resets = told.Info.ResetsAt
	}
}

func (c *claudeConversation) retries(line []byte) {
	var retry claudeRetry
	if json.Unmarshal(line, &retry) != nil {
		return
	}
	if retry.Error == overloadedInClaude {
		c.countOverload()
		return
	}
	if !c.goOn {
		return
	}
	resets := c.resets
	if retry.Limit != nil {
		resets = retry.Limit.ResetsAt
	} else if retry.Error != "rate_limit" {
		return
	}
	if until, known := resetAt(resets); known {
		c.report.holds(until)
	}
}

func (c *claudeConversation) restsAfter(result claudeResult) bool {
	isLimit := c.goOn && (result.Status == nil || *result.Status == tooManyCode)
	until, known := resetAt(c.resets)
	if !isLimit || !known {
		return false
	}
	c.resets = 0
	c.report.rests(until)
	return true
}

type codexWindow struct {
	Used     float64 `json:"usedPercent"`
	ResetsAt int64   `json:"resetsAt"`
	Minutes  int64   `json:"windowDurationMins"`
}

type codexLimit struct {
	Name      string       `json:"limitName"`
	Primary   *codexWindow `json:"primary"`
	Secondary *codexWindow `json:"secondary"`
}

func (l codexLimit) reset() (until time.Time, known bool) {
	for _, window := range []*codexWindow{l.Primary, l.Secondary} {
		if window == nil || window.Used < 100 {
			continue
		}
		if reset, valid := resetAt(window.ResetsAt); valid && reset.After(until) {
			until, known = reset, true
		}
	}
	return until, known
}

func (c *codexConversation) isLimited(turn codexTurn) bool {
	return c.run.goOn && turn.Error != nil && string(turn.Error.Info) == `"usageLimitExceeded"`
}

func (c *codexConversation) restUntilReset(reason string) {
	c.busy = true
	c.call("account/rateLimits/read", nil, func(result json.RawMessage, failure error) {
		c.busy = false
		var answer struct {
			Limit  codexLimit            `json:"rateLimits"`
			Limits map[string]codexLimit `json:"rateLimitsByLimitId"`
		}
		if failure == nil {
			failure = json.Unmarshal(result, &answer)
		}
		if failure == nil && c.run.limits != nil {
			c.run.limits.tell(codexName, answer.Limit.windows())
		}
		until, known := answer.Limit.reset()
		for _, limit := range answer.Limits {
			if reset, valid := limit.reset(); valid && reset.After(until) {
				until, known = reset, true
			}
		}
		if failure != nil || !known {
			c.run.report.fail(reason)
			return
		}
		c.run.report.rests(until)
		c.advance()
	})
}
