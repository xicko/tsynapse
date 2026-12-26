package agent

import (
	"context"
	"maps"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

type answers[T any] struct {
	lifetime func(answer T, failure error) time.Duration

	mutex  sync.Mutex
	checks map[string]*answerCheck[T]
}

type answerCheck[T any] struct {
	done    chan struct{}
	started time.Time
	answer  T
	failure error
}

func newAnswers[T any](lifetime func(answer T, failure error) time.Duration) *answers[T] {
	return &answers[T]{lifetime: lifetime, checks: map[string]*answerCheck[T]{}}
}

func (a *answers[T]) get(ctx context.Context, question string, find func(ctx context.Context) (T, error)) (T, error) {
	check := a.check(ctx, question, find)
	select {
	case <-check.done:
		return check.answer, check.failure
	case <-ctx.Done():
		var none T
		return none, ctx.Err()
	}
}

func (a *answers[T]) check(ctx context.Context, question string, find func(ctx context.Context) (T, error)) *answerCheck[T] {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if latest := a.checks[question]; latest != nil && a.isCurrent(latest) {
		return latest
	}
	check := &answerCheck[T]{done: make(chan struct{}), started: time.Now()}
	a.checks[question] = check
	go func() {
		defer close(check.done)
		check.answer, check.failure = find(context.WithoutCancel(ctx))
	}()
	return check
}

func (a *answers[T]) isCurrent(check *answerCheck[T]) bool {
	select {
	case <-check.done:
		return clock.Since(check.started) < a.lifetime(check.answer, check.failure)
	default:
		return true
	}
}

func (a *answers[T]) forget() {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	maps.DeleteFunc(a.checks, func(_ string, check *answerCheck[T]) bool {
		select {
		case <-check.done:
			return true
		default:
			return false
		}
	})
}
