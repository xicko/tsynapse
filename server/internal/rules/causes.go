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
	woken map[string]cause
	sent  []sentText
}

func (c *causes) note(rule string, action core.Action, now time.Time) {
	switch action.Kind {
	case core.ActionWake:
		c.woken[action.DeviceID] = cause{rule: rule, until: now.Add(wakingFor)}
	case core.ActionMessage:
		c.sent = append(c.sent, sentText{
			cause:  cause{rule: rule, until: now.Add(sendingFor)},
			phrase: secrecy.Folded(rule + " " + action.Text),
		})
		c.sent = c.sent[max(0, len(c.sent)-mostSent):]
	default:
	}
}

func (c *causes) of(moment core.Moment, now time.Time) (rule string) {
	switch moment.Kind {
	case core.MomentDeviceOn:
		found := c.woken[moment.DeviceID]
		delete(c.woken, moment.DeviceID)
		if now.After(found.until) {
			return ""
		}
		return found.rule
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
