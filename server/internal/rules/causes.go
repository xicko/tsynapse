package rules

import (
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/secrecy"
)

const (
	wakingFor  = core.WakePatience + time.Minute
	workingFor = 24 * time.Hour
	sendingFor = 12 * time.Hour
	mostSent   = 100
)

type cause struct {
	rule  string
	until time.Time
}

type sentText struct {
	cause
	phrase string
}

type causes struct {
	awaited map[string]cause
	sent    []sentText
}

func (c *causes) note(rule string, action core.Action, wakes string, now time.Time) {
	if wakes != "" {
		c.awaited[wakes] = cause{rule: rule, until: now.Add(wakingFor)}
	}
	switch action.Kind {
	case core.ActionRunJob:
		c.awaited[strings.ToLower(action.JobID)] = cause{rule: rule, until: now.Add(workingFor)}
	case core.ActionMessage, core.ActionSendPage:
		c.sent = append(c.sent, sentText{
			cause:  cause{rule: rule, until: now.Add(sendingFor)},
			phrase: secrecy.Folded(rule + " " + action.Text + action.URL),
		})
		c.sent = c.sent[max(0, len(c.sent)-mostSent):]
	default:
	}
}

func (c *causes) of(moment core.Moment, now time.Time) (rule string) {
	switch moment.Kind {
	case core.MomentDeviceOn:
		return c.take(moment.DeviceID, now)
	case core.MomentJobDone, core.MomentJobFailed:
		return c.take(moment.JobID, now)
	case core.MomentMessage:
		c.sent = slices.DeleteFunc(c.sent, func(one sentText) bool { return now.After(one.until) })
		whole := secrecy.Folded(strings.Join(moment.Texts, " "))
		found := slices.IndexFunc(c.sent, func(one sentText) bool { return strings.Contains(whole, one.phrase) })
		if found >= 0 {
			return c.sent[found].rule
		}
	default:
	}
	return ""
}

func (c *causes) take(awaited string, now time.Time) (rule string) {
	found := c.awaited[awaited]
	delete(c.awaited, awaited)
	if now.After(found.until) {
		return ""
	}
	return found.rule
}
