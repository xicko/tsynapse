package notifications

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	mostNamedApps   = 3
	mostNamedTitles = 3
	mostTitlesOfApp = 1000
	appLabelLimit   = 40
	appTitleLimit   = 40
	appLineLimit    = 120
)

type appCount struct {
	appID  string
	label  string
	count  int
	titles []string
}

func (c *appCount) addTitle(title string) {
	if title = shortened(strings.TrimSpace(title), appTitleLimit); title == "" || title == c.label {
		return
	}
	c.titles = slices.DeleteFunc(c.titles, func(known string) bool { return known == title })
	c.titles = slices.Insert(c.titles, 0, title)
	c.titles = c.titles[:min(len(c.titles), mostTitlesOfApp)]
}

func (c *appCount) names() string {
	named := c.titles[:min(len(c.titles), mostNamedTitles)]
	if others := len(c.titles) - len(named); others > 0 {
		return fmt.Sprintf("%s and %d more", strings.Join(named, ", "), others)
	}
	return joinedWords(named)
}

type catchUp struct {
	sender     identity.Caller
	apps       []appCount
	alone      []arrival
	events     []*occurrence
	total      int
	shownAlone int
	late       bool
	rings      bool
	hasRung    bool
	first      time.Time
	last       time.Time
	remaining  int
	isNews     bool
	ids        []uuid.UUID
	askedAt    int
	summary    tallySummary
}

func (c *catchUp) add(item arrival, appID string, sentAt time.Time) {
	c.total++
	c.events = append(c.events, item.event)
	c.ids = append(c.ids, item.id)
	c.ids = c.ids[max(0, len(c.ids)-mostToSumUp):]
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
			c.apps[index].addTitle(item.content.Title)
			return
		}
	}
	added := appCount{appID: appID, label: shortened(appLabel(item.content, appID), appLabelLimit), count: 1}
	added.addTitle(item.content.Title)
	c.apps = append(c.apps, added)
}

func (c *catchUp) fitsAlone() bool {
	return c.shownAlone+c.total <= mostAlone
}

func (c *catchUp) takeAlone() []arrival {
	taken := c.alone
	*c = catchUp{sender: c.sender, shownAlone: c.shownAlone + len(taken), hasRung: c.hasRung}
	return taken
}

func (c *catchUp) takeRing() bool {
	taken := c.rings && !c.hasRung
	c.hasRung = c.hasRung || taken
	c.rings = false
	return taken
}

func (c *catchUp) title(sender string) string {
	kind, noun := "more", "notifications"
	if c.late {
		kind = "earlier"
	}
	if c.total == 1 {
		noun = "notification"
	}
	return fmt.Sprintf("%s: %d %s %s", sender, c.total, kind, noun)
}

func (c *catchUp) text() string {
	if c.summary.text != "" {
		return c.summary.shown(c)
	}
	apps := slices.Clone(c.apps)
	slices.SortStableFunc(apps, func(one, other appCount) int { return cmp.Compare(other.count, one.count) })
	var named []string
	for _, app := range apps[:min(len(apps), mostNamedApps)] {
		named = append(named, fmt.Sprintf("%s %d", app.label, app.count))
	}
	return strings.Join(append([]string{countsOf(named, len(apps)-len(named))}, titlesOf(apps[:len(named)])...), "\n")
}

func countsOf(named []string, others int) string {
	switch others {
	case 0:
		return joinedWords(named)
	case 1:
		return strings.Join(named, ", ") + " and 1 more app"
	default:
		return fmt.Sprintf("%s and %d more apps", strings.Join(named, ", "), others)
	}
}

func titlesOf(apps []appCount) []string {
	var lines []string
	for _, app := range apps {
		if names := app.names(); names != "" {
			lines = append(lines, shortened(app.label+": "+names, appLineLimit))
		}
	}
	return lines
}

func joinedWords(words []string) string {
	last := len(words) - 1
	if last < 1 {
		return strings.Join(words, "")
	}
	return strings.Join(words[:last], ", ") + " and " + words[last]
}
