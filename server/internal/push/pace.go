package push

import (
	"crypto/rand"
	"errors"
	"math/big"
	"net/http"
	"strconv"
	"time"
)

type pace struct {
	attempts     int
	firstDelay   time.Duration
	longestDelay time.Duration
	timeout      time.Duration
	drain        time.Duration
}

var defaultPace = pace{
	attempts:     4,
	firstDelay:   10 * time.Second,
	longestDelay: 10 * time.Minute,
	timeout:      15 * time.Second,
	drain:        10 * time.Second,
}

func (p pace) next(attempt int, err error, now time.Time) (time.Duration, bool) {
	var failed *failure
	if attempt >= p.attempts || !errors.As(err, &failed) || !failed.temporary() {
		return 0, false
	}
	delay := max(p.firstDelay<<(attempt-1), failed.leastDelay, retryAfter(failed.retryAfter, now))
	if delay > p.longestDelay {
		return 0, false
	}
	return jittered(delay), true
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

func jittered(delay time.Duration) time.Duration {
	extra, err := rand.Int(rand.Reader, big.NewInt(int64(delay/4)+1))
	if err != nil {
		return delay
	}
	return delay + time.Duration(extra.Int64())
}
