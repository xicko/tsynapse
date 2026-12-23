package core

import "time"

type Lasting struct {
	since map[string]time.Time
}

func (l *Lasting) For(subject string, holds bool, now time.Time) time.Duration {
	if !holds {
		delete(l.since, subject)
		return 0
	}
	if l.since == nil {
		l.since = map[string]time.Time{}
	}
	started, isKnown := l.since[subject]
	if !isKnown {
		l.since[subject] = now
		return 0
	}
	return now.Sub(started)
}
