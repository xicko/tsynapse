package diskspace

import (
	"slices"
	"time"
)

type view struct {
	part  time.Duration
	parts int
	calm  int
	reach time.Duration
}

var views = []view{
	{part: time.Hour, parts: 6, calm: 2, reach: stillFullSoon},
	{part: 10 * time.Minute, parts: 9, calm: 0, reach: time.Hour},
}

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
	longest := views[0].window()
	t.samples = slices.DeleteFunc(t.samples, func(old sample) bool {
		return old.at.After(at) || at.Sub(old.at) > longest+tolerance(longest)
	})
	t.samples = append(t.samples, sample{at: at, free: space.Free})
	return Outlook{Space: space, FullIn: t.fullIn(space.Free, at)}
}

func (t *Trend) fullIn(free int64, now time.Time) time.Duration {
	var soonest time.Duration
	for _, view := range views {
		lost := t.lostInPart(now, view)
		if lost <= 0 {
			continue
		}
		partsLeft := float64(free) / lost
		if partsLeft > float64(view.reach)/float64(view.part) {
			continue
		}
		left := max(time.Duration(partsLeft*float64(view.part)), time.Minute)
		if soonest == 0 || left < soonest {
			soonest = left
		}
	}
	return soonest
}

func (t *Trend) lostInPart(now time.Time, view view) float64 {
	start := now.Add(-view.window())
	if t.samples[0].at.Sub(start) > tolerance(view.window()) {
		return 0
	}
	first := t.freeAt(start)
	before := first
	var amounts []int64
	for part := range view.parts {
		after := t.freeAt(start.Add(view.part * time.Duration(part+1)))
		amounts = append(amounts, before-after)
		before = after
	}
	last := amounts[len(amounts)-1]
	average := float64(first-before) / float64(view.parts)
	slices.Sort(amounts)
	return min(float64(min(last, amounts[view.calm])), average)
}

func (t *Trend) freeAt(moment time.Time) int64 {
	free := t.samples[0].free
	for _, one := range t.samples {
		if one.at.After(moment) {
			break
		}
		free = one.free
	}
	return free
}

func (v view) window() time.Duration {
	return v.part * time.Duration(v.parts)
}

func tolerance(window time.Duration) time.Duration {
	return window / 12
}
