package explorer

import (
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

type pauses struct{ first, longest, server, computer time.Duration }

var usualPauses = pauses{first: 2 * time.Second, longest: 30 * time.Second, server: 5 * time.Minute, computer: 24 * time.Hour}

type absence struct {
	since  time.Time
	pause  time.Duration
	isTold bool
	isOver bool
}

func (w *worker) awaits(err error) (triesAgain bool) {
	return isCut(err) && w.waits(w.jobs.pauses.server)
}

func (w *worker) waits(longest time.Duration) (triesAgain bool) {
	switch {
	case w.away.isOver || w.ctx.Err() != nil:
		return false
	case w.away.since.IsZero():
		w.away.since, w.away.pause = time.Now(), w.jobs.pauses.first
	case !w.away.isTold:
		w.tellAway(true)
	}
	if clock.AwakeSince(w.away.since) >= longest {
		w.away.isOver = true
		w.tellAway(false)
		return false
	}
	select {
	case <-w.ctx.Done():
		return false
	case <-time.After(w.away.pause):
	}
	w.away.pause = min(2*w.away.pause, w.jobs.pauses.longest)
	return true
}

func (w *worker) isBack() {
	if w.away.since.IsZero() || w.away.isOver {
		return
	}
	if w.away.isTold {
		w.tellAway(false)
	}
	w.away = absence{}
}

func (w *worker) tellAway(isAway bool) {
	w.away.isTold = isAway
	w.change(func(told *job) { told.isAway, told.awaySince = isAway, w.away.since })
	w.jobs.lookAgain()
}
