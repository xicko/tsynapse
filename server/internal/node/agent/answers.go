package agent

import (
	"context"
	"sync"
	"time"
)

type answers struct {
	lifetime func(answer string, failure error) time.Duration

	mutex  sync.Mutex
	checks map[string]*answerCheck
}

type answerCheck struct {
	done    chan struct{}
	started time.Time
	answer  string
	failure error
}

func newAnswers(lifetime func(answer string, failure error) time.Duration) *answers {
	return &answers{lifetime: lifetime, checks: map[string]*answerCheck{}}
}

func (a *answers) get(ctx context.Context, question string, find func(ctx context.Context) (string, error)) (string, error) {
	check := a.check(ctx, question, find)
	select {
	case <-check.done:
		return check.answer, check.failure
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func (a *answers) check(ctx context.Context, question string, find func(ctx context.Context) (string, error)) *answerCheck {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if latest := a.checks[question]; latest != nil && a.isCurrent(latest) {
		return latest
	}
	check := &answerCheck{done: make(chan struct{}), started: time.Now()}
	a.checks[question] = check
	go func() {
		defer close(check.done)
		check.answer, check.failure = find(context.WithoutCancel(ctx))
	}()
	return check
}

func (a *answers) isCurrent(check *answerCheck) bool {
	select {
	case <-check.done:
		return time.Since(check.started) < a.lifetime(check.answer, check.failure)
	default:
		return true
	}
}
