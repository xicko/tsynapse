package notifications

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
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
	if title = shorten.To(strings.TrimSpace(title), appTitleLimit); title == "" || title == c.label {
		return
	}
	c.titles = slices.DeleteFunc(c.titles, func(known string) bool { return known == title })
	c.titles = slices.Insert(c.titles, 0, title)
	c.titles = c.titles[:min(len(c.titles), mostTitlesOfApp)]
}

func (c *appCount) names() wording.Text {
	named := make([]wording.Text, 0, mostNamedTitles)
	for _, title := range c.titles[:min(len(c.titles), mostNamedTitles)] {
		named = append(named, wording.AsIs(title))
	}
	if others := len(c.titles) - len(named); others > 0 {
		return wording.Say("%s and %d more", wording.Join(named, ", "), others)
	}
	return wording.Listed(named)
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
	added := appCount{appID: appID, label: shorten.To(appLabel(item.content, appID), appLabelLimit), count: 1}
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

func (c *catchUp) title(sender string) wording.Text {
	if c.late {
		return wording.Counted(c.total, wording.Say("%s: 1 earlier notification", sender), wording.Say("%s: %d earlier notifications", sender, c.total))
	}
	return wording.Counted(c.total, wording.Say("%s: 1 more notification", sender), wording.Say("%s: %d more notifications", sender, c.total))
}

func (c *catchUp) text() wording.Text {
	if c.summary.text != "" {
		return c.summary.shown(c)
	}
	apps := slices.Clone(c.apps)
	slices.SortStableFunc(apps, func(one, other appCount) int { return cmp.Compare(other.count, one.count) })
	var named []wording.Text
	for _, app := range apps[:min(len(apps), mostNamedApps)] {
		named = append(named, countOf(app.label, app.count))
	}
	return wording.Join(append([]wording.Text{countsOf(named, len(apps)-len(named))}, titlesOf(apps[:len(named)])...), "\n")
}

func countOf(label string, count int) wording.Text {
	return wording.AsIs(fmt.Sprintf("%s %d", label, count))
}

func countsOf(named []wording.Text, others int) wording.Text {
	if others == 0 {
		return wording.Listed(named)
	}
	first := wording.Join(named, ", ")
	return wording.Counted(others, wording.Say("%s and 1 more app", first), wording.Say("%s and %d more apps", first, others))
}

func titlesOf(apps []appCount) []wording.Text {
	var lines []wording.Text
	for _, app := range apps {
		if names := app.names(); !names.IsEmpty() {
			lines = append(lines, names.Changed(func(_ wording.Language, names string) string { return shorten.To(app.label+": "+names, appLineLimit) }))
		}
	}
	return lines
}
