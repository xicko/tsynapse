package notifications

import (
	"context"
	"errors"
	"slices"

	"github.com/xicko/tsynapse/server/internal/wording"
)

type tallySummary struct {
	summed
	total  int
	counts map[string]int
}

func (c *catchUp) deservesSummary() bool {
	return c.late && c.remaining == 0 && c.summary.text == "" && c.total-c.askedAt >= fewestToSumUp
}

func (a *announcer) sumUp(deviceID string, tally *catchUp) {
	if a.summing.Err() != nil {
		return
	}
	tally.askedAt = tally.total
	ids := slices.Clone(tally.ids)
	made := tallySummary{total: tally.total, counts: map[string]int{}}
	for _, app := range tally.apps {
		made.counts[app.appID] = app.count
	}
	a.asked.Go(func() {
		ctx, cancel := context.WithTimeout(a.summing, summaryPatience)
		defer cancel()
		answer, err := a.summaries.sumUp(ctx, ids)
		if err != nil {
			if !errors.Is(err, errNoSummaryWanted) && a.summing.Err() == nil {
				a.logger.Warn("late notifications stay without a summary", "count", len(ids), "error", err)
			}
			return
		}
		made.summed = answer
		a.missed.Amend(deviceID, func(tally *catchUp) { tally.summary = made })
	})
}

func (s tallySummary) shown(tally *catchUp) wording.Text {
	lines := []wording.Text{wording.AsIs(s.text), wording.Say("%s read %d of %d.", s.agent, s.texts, s.total)}
	var newer []wording.Text
	for _, app := range tally.apps {
		if count := app.count - s.counts[app.appID]; count > 0 {
			newer = append(newer, countOf(app.label, count))
		}
	}
	if len(newer) > 0 {
		named := newer[:min(len(newer), mostNamedApps)]
		lines = append(lines, wording.Say("Since then: %s", countsOf(named, len(newer)-len(named))))
	}
	return wording.Join(lines, "\n")
}
