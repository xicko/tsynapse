//go:build darwin || linux

package agenttest

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	liftedFile = "lifted"
	limitText  = "You've hit your session limit"

	overloadText = "The model is at capacity"
	triesAgain   = 10
)

type limitable interface {
	limit(resets time.Time, old bool)
}

func Lift(t *testing.T, folder string) {
	t.Helper()
	give(t, folder, liftedFile)
}

func reachLimit(actor actor, rest string) {
	limited, able := actor.(limitable)
	if !able {
		must(errors.New("this agent has no usage limit"))
	}
	seconds, version, _ := strings.Cut(rest, " ")
	resets, err := strconv.ParseInt(seconds, 10, 64)
	must(err)
	limited.limit(time.Now().Add(time.Duration(resets)*time.Second), version == "old")
}

func (c *fakeClaude) limit(resets time.Time, old bool) {
	c.emit(map[string]any{"type": "rate_limit_event", "rate_limit_info": map[string]any{"status": "rejected", "resetsAt": resets.Unix()}})
	longest, err := strconv.ParseInt(os.Getenv("CLAUDE_CODE_RETRY_WATCHDOG_MAX_USAGE_LIMIT_WAIT_MS"), 10, 64)
	isPatient := err == nil && os.Getenv("CLAUDE_CODE_RETRY_WATCHDOG") == "1"
	if !isPatient || (!old && clock.Until(resets).Milliseconds() > longest) {
		c.result(map[string]any{"subtype": "success", "is_error": true, "api_error_status": 429, "result": limitText})
		return
	}
	for attempt := range 2 {
		retry := map[string]any{"type": "system", "subtype": "api_retry", "attempt": attempt + 1, "error": "rate_limit", "error_status": 429}
		if !old {
			retry["usage_limit"] = map[string]any{"resets_at": resets.Unix(), "rate_limit_type": "five_hour"}
		}
		c.emit(retry)
	}
	awaitSignal(liftedFile)
	c.emit(map[string]any{"type": "rate_limit_event", "rate_limit_info": map[string]any{"status": "allowed"}})
}

func (c *fakeCodex) limit(resets time.Time, _ bool) {
	c.mutex.Lock()
	c.resets = resets.Unix()
	c.mutex.Unlock()
	c.fail(limitText)
}

func (c *fakeCodex) rateLimits() map[string]any {
	return map[string]any{
		"ordinaryUsageAllowed": false,
		"rateLimits": map[string]any{
			"primary":   map[string]any{"usedPercent": 100, "windowDurationMins": 300, "resetsAt": c.resets},
			"secondary": map[string]any{"usedPercent": 40, "windowDurationMins": 10080, "resetsAt": c.resets + 86_400},
		},
		"rateLimitsByLimitId": nil,
	}
}

func (c *fakeCodex) reason() any {
	switch c.failure {
	case limitText:
		return "usageLimitExceeded"
	case overloadText:
		return "serverOverloaded"
	default:
		return nil
	}
}

func overload(actor actor) {
	claude, isClaude := actor.(*fakeClaude)
	if !isClaude {
		actor.fail(overloadText)
		return
	}
	if os.Getenv("CLAUDE_CODE_RETRY_WATCHDOG") != "1" {
		claude.result(map[string]any{"subtype": "success", "is_error": true, "api_error_status": 529, "result": overloadText})
		return
	}
	for attempt := range triesAgain {
		claude.emit(map[string]any{"type": "system", "subtype": "api_retry", "attempt": attempt + 1, "error": "overloaded", "error_status": 529})
	}
	for !claude.isInterrupted() && !isThere(liftedFile) {
		time.Sleep(pause)
	}
}
