package rules

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/rules/store"
	"github.com/xicko/tsynapse/server/internal/secrecy"
)

const (
	longestChain = 5
	mostAwaited  = 500
	somebodys    = "a rule of somebody else"
)

type link struct {
	id    uuid.UUID
	name  string
	login string
}

func (l link) nameFor(login string) string {
	if l.login != login {
		return somebodys
	}
	return "“" + l.name + "”"
}

type chain struct {
	links    []link
	isLocked bool
	isEcho   bool
}

func (c chain) with(row store.Rule) chain {
	return chain{links: append(slices.Clone(c.links), link{id: row.ID, name: row.Name, login: row.Login}), isLocked: c.isLocked}
}

func (c chain) inOrderFor(login string) string {
	names := make([]string, 0, len(c.links))
	for _, one := range c.links {
		names = append(names, one.nameFor(login))
	}
	return strings.Join(names, ", then ")
}

func (c chain) refusal(row store.Rule) (reason, title string) {
	order := c.with(row).inOrderFor(row.Login)
	switch {
	case slices.ContainsFunc(c.links, func(one link) bool { return one.id == row.ID }):
		return "It ends here, or it would go in a circle: " + order, "Rules go in a circle"
	case len(c.links) >= longestChain:
		return fmt.Sprintf("It ends here, because %d rules started one another: %s", len(c.links), order), "Many rules started one another"
	default:
		return "", ""
	}
}

type awaited struct {
	core.Effect

	by     chain
	phrase string
	until  time.Time
}

func shownIn(moment core.Moment) string {
	return secrecy.Folded(strings.Join(moment.Texts, " "))
}

func (a awaited) isSeenIn(moment core.Moment, shown string) bool {
	wanted := a.Moment
	return wanted.Kind == moment.Kind && (wanted.DeviceID == "" || wanted.DeviceID == moment.DeviceID) &&
		strings.EqualFold(wanted.JobID, moment.JobID) && strings.Contains(shown, a.phrase)
}

type chains struct {
	awaited []awaited
}

func (c *chains) await(by chain, effects []core.Effect, now time.Time) {
	for _, effect := range effects {
		c.awaited = append(c.awaited, awaited{Effect: effect, by: by, phrase: shownIn(effect.Moment), until: now.Add(effect.For)})
	}
	c.awaited = c.awaited[max(0, len(c.awaited)-mostAwaited):]
}

func (c *chains) of(moment core.Moment, now time.Time) chain {
	c.awaited = slices.DeleteFunc(c.awaited, func(one awaited) bool { return now.After(one.until) })
	var found chain
	shown := shownIn(moment)
	for _, one := range slices.Backward(c.awaited) {
		if one.isSeenIn(moment, shown) {
			found = one.by
			found.isEcho = one.IsEcho
			break
		}
	}
	found.isLocked = found.isLocked || moment.IsLocked
	if moment.JobID != "" {
		c.jobEnded(moment.JobID, now)
	}
	return found
}

func (c *chains) jobEnded(jobID string, now time.Time) {
	c.awaited = slices.DeleteFunc(c.awaited, func(one awaited) bool {
		return one.Afterwards == 0 && strings.EqualFold(one.JobID, jobID)
	})
	for index, one := range c.awaited {
		if strings.EqualFold(one.JobID, jobID) {
			c.awaited[index].JobID, c.awaited[index].until = "", now.Add(one.Afterwards)
		}
	}
}
