package send

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/chance"
)

const (
	firstDelay     = time.Second
	longestDelay   = 30 * time.Second
	shortPatience  = 5 * time.Second
	insufficient   = http.StatusInsufficientStorage
	serverProblems = http.StatusInternalServerError
)

var passing = []int{http.StatusRequestTimeout, http.StatusConflict, http.StatusTooManyRequests, http.StatusBadRequest}

type patience struct {
	limit    time.Duration
	pause    func(ctx context.Context, delay time.Duration) error
	wait     func(cause error)
	failures int
	waited   time.Duration
	since    time.Time
}

func (s *Sender) newPatience() *patience {
	return &patience{limit: s.options.Patience, pause: s.pause, wait: s.options.Wait}
}

func (s *Sender) newShortPatience() *patience {
	return &patience{limit: min(shortPatience, s.options.Patience), pause: s.pause, wait: func(error) {}}
}

func (p *patience) progressed() {
	p.failures, p.waited = 0, 0
}

func (p *patience) waitAfter(ctx context.Context, cause error) error {
	if p.failures == 0 {
		p.since = time.Now()
		p.wait(cause)
	}
	if waited := max(p.waited, time.Since(p.since)); waited >= p.limit {
		return fmt.Errorf("gave up after waiting for %s: %w", waited.Round(time.Second), cause)
	}
	delay := min(longestDelay, firstDelay<<min(p.failures, 5))
	delay = delay/2 + chance.UpTo(delay/2)
	p.failures++
	p.waited += delay
	return p.pause(ctx, delay)
}

func (s *Sender) untilAnswered(ctx context.Context, ask func() error) error {
	patience := s.newPatience()
	for {
		err := ask()
		if err == nil || ctx.Err() != nil || !isWorthRepeating(err) || isRefusal(err, http.StatusConflict) || isRefusal(err, http.StatusBadRequest) {
			return errors.Join(ctx.Err(), err)
		}
		if err := patience.waitAfter(ctx, err); err != nil {
			return err
		}
	}
}

func isWorthRepeating(err error) bool {
	if errors.Is(err, errImpostor) {
		return false
	}
	refused, found := errors.AsType[refusal](err)
	if !found {
		return true
	}
	return slices.Contains(passing, refused.status) || refused.status >= serverProblems && refused.status != insufficient
}

func sleep(ctx context.Context, delay time.Duration) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(delay):
		return nil
	}
}

func jittered(delay time.Duration) time.Duration {
	part, err := rand.Int(rand.Reader, big.NewInt(int64(delay/2)))
	if err != nil {
		return delay
	}
	return delay/2 + time.Duration(part.Int64())
}
