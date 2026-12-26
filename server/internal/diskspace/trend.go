package diskspace

import (
	"slices"
	"time"
)

const parts = 3

type view struct {
	window time.Duration
	reach  time.Duration
}

var views = []view{{window: 6 * time.Hour, reach: stillFullSoon}, {window: time.Hour, reach: fullAtOnce}}

type sample struct {
	at   time.Time
	free int64
}

type Trend struct {
	total   int64
	samples []sample
}

func (t *Trend) Note(space Space, at time.Time) Outlook {
	at = at.Round(0)
	if space.Total != t.total {
		t.total, t.samples = space.Total, nil
	}
	longest := views[0].window
	t.samples = slices.DeleteFunc(t.samples, func(old sample) bool {
		return old.at.After(at) || at.Sub(old.at) > longest+tolerance(longest)
	})
	t.samples = append(t.samples, sample{at: at, free: space.Free})
	return Outlook{Space: space, FullIn: t.fullIn(space.Free, at)}
}

func (t *Trend) fullIn(free int64, now time.Time) time.Duration {
	var soonest time.Duration
	for _, view := range views {
		lost, isKnown := t.lostInPart(now, view.window)
		if !isKnown || lost <= 0 {
			continue
		}
		partsLeft := float64(free) / float64(lost)
		if partsLeft > float64(view.reach)*parts/float64(view.window) {
			continue
		}
		left := max(time.Duration(partsLeft*float64(view.window)/parts), time.Minute)
		if soonest == 0 || left < soonest {
			soonest = left
		}
	}
	return soonest
}

func (t *Trend) lostInPart(now time.Time, window time.Duration) (lost int64, isKnown bool) {
	var amounts []int64
	before, isKnown := t.freeAt(now.Add(-window), tolerance(window))
	for part := parts - 1; part >= 0 && isKnown; part-- {
		var after int64
		after, isKnown = t.freeAt(now.Add(-window*time.Duration(part)/parts), tolerance(window))
		amounts = append(amounts, before-after)
		before = after
	}
	if !isKnown {
		return 0, false
	}
	last := amounts[len(amounts)-1]
	slices.Sort(amounts)
	return min(last, amounts[len(amounts)/2]), true
}

func (t *Trend) freeAt(moment time.Time, tolerated time.Duration) (free int64, isKnown bool) {
	nearest := tolerated
	for _, one := range t.samples {
		if off := one.at.Sub(moment).Abs(); off <= nearest {
			nearest, free, isKnown = off, one.free, true
		}
	}
	return free, isKnown
}

func tolerance(window time.Duration) time.Duration {
	return window / 12
}
