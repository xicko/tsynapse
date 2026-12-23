package notifications

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	mostNamedApps = 3
	appLabelLimit = 40
)

type appCount struct {
	appID string
	label string
	count int
}

type catchUp struct {
	sender     identity.Caller
	apps       []appCount
	alone      []arrival
	total      int
	shownAlone int
	late       bool
	first      time.Time
	last       time.Time
}

func (c *catchUp) add(item arrival, appID string, sentAt time.Time) {
	c.total++
	c.late = c.late || sentAt.Sub(item.content.PostedAt) > tooLateToRing
	if c.first.IsZero() || item.content.PostedAt.Before(c.first) {
		c.first = item.content.PostedAt
	}
	if item.content.PostedAt.After(c.last) {
		c.last = item.content.PostedAt
	}
	if c.fitsAlone() {
		c.alone = append(c.alone, item)
	} else {
		c.alone = nil
	}
	for index := range c.apps {
		if c.apps[index].appID == appID {
			c.apps[index].count++
			return
		}
	}
	c.apps = append(c.apps, appCount{appID: appID, label: shortened(appLabel(item.content, appID), appLabelLimit), count: 1})
}

func (c *catchUp) fitsAlone() bool {
	return c.shownAlone+c.total <= mostAlone
}

func (c *catchUp) takeAlone() []arrival {
	taken := c.alone
	*c = catchUp{sender: c.sender, shownAlone: c.shownAlone + len(taken)}
	return taken
}

func (c *catchUp) title() string {
	kind, noun := "more", "notifications"
	if c.late {
		kind = "earlier"
	}
	if c.total == 1 {
		noun = "notification"
	}
	return fmt.Sprintf("%s: %d %s %s", core.ShortName(c.sender.DeviceName), c.total, kind, noun)
}

func (c *catchUp) text() string {
	apps := slices.Clone(c.apps)
	slices.SortStableFunc(apps, func(one, other appCount) int { return cmp.Compare(other.count, one.count) })
	var named []string
	for _, app := range apps[:min(len(apps), mostNamedApps)] {
		named = append(named, fmt.Sprintf("%s %d", app.label, app.count))
	}
	switch others := len(apps) - len(named); others {
	case 0:
		return joinedWords(named)
	case 1:
		return strings.Join(named, ", ") + " and 1 more app"
	default:
		return fmt.Sprintf("%s and %d more apps", strings.Join(named, ", "), others)
	}
}

func joinedWords(words []string) string {
	last := len(words) - 1
	if last < 1 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:last], ", ") + " and " + words[last]
}
