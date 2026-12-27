package push

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/xicko/tsynapse/server/internal/chance"
)

type pace struct {
	attempts      int
	firstDelay    time.Duration
	longestDelay  time.Duration
	mostPatience  time.Duration
	storeDelay    time.Duration
	storePatience time.Duration
	timeout       time.Duration
	lastOrders    time.Duration
	drain         time.Duration
	withdrawals   time.Duration
	nudges        time.Duration
	copies        time.Duration
	answers       time.Duration
	untilAway     time.Duration
	trialPatience time.Duration
}

var defaultPace = pace{
	attempts:      4,
	firstDelay:    10 * time.Second,
	longestDelay:  5 * time.Minute,
	mostPatience:  time.Hour,
	storeDelay:    time.Second,
	storePatience: 5 * time.Second,
	timeout:       15 * time.Second,
	lastOrders:    time.Second,
	drain:         10 * time.Second,
	withdrawals:   2 * time.Second,
	nudges:        15 * time.Second,
	copies:        time.Second,
	answers:       time.Second,
	untilAway:     3 * time.Minute,
	trialPatience: 20 * time.Second,
}

func (p pace) next(failures int, err error, now time.Time) (time.Duration, bool) {
	var failed *failure
	if !errors.As(err, &failed) || !failed.temporary() {
		return 0, false
	}
	delay := p.firstDelay
	for range failures - 1 {
		delay = min(2*delay, p.longestDelay)
	}
	named := max(failed.leastDelay, retryAfter(failed.retryAfter, now))
	delay = max(delay, min(named, p.mostPatience))
	return delay + chance.UpTo(delay/4), true
}

func (p pace) stepsAside(tried message, err error) bool {
	var failed *failure
	return errors.As(err, &failed) && failed.status == http.StatusInternalServerError && tried.attempts%p.attempts == 0
}

func retryAfter(header string, now time.Time) time.Duration {
	if seconds, err := strconv.ParseUint(header, 10, 31); err == nil {
		return time.Duration(seconds) * time.Second
	}
	if at, err := http.ParseTime(header); err == nil {
		return at.Sub(now)
	}
	return 0
}
