package files

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	maxWaiting  = 8
	quietLimit  = 3 * time.Second
	settleGrace = 2 * time.Second
	lookEvery   = 100 * time.Millisecond
)

type leases struct {
	mutex sync.Mutex
	held  map[uuid.UUID]*lease
	quiet time.Duration
	grace time.Duration
}

type lease struct {
	holder  *claim
	waiting []*claim
}

type claim struct {
	turn     chan struct{}
	ear      *ear
	cancel   context.CancelCauseFunc
	givesWay bool
}

func newLeases() *leases {
	return &leases{held: map[uuid.UUID]*lease{}, quiet: quietLimit, grace: settleGrace}
}

func (l *leases) acquire(ctx context.Context, id uuid.UUID, ear *ear, patience time.Duration) (context.Context, func(), error) {
	ctx, cancel := context.WithCancelCause(ctx)
	mine := &claim{turn: make(chan struct{}), ear: ear, cancel: cancel}
	release := func() {
		cancel(nil)
		l.leave(id, mine)
	}
	l.join(id, mine)
	limit := time.NewTimer(patience)
	defer limit.Stop()
	look := time.NewTicker(lookEvery)
	defer look.Stop()
	for {
		select {
		case <-mine.turn:
			if ctx.Err() == nil {
				return ctx, release, nil
			}
			release()
			return nil, nil, context.Cause(ctx)
		case <-look.C:
			l.endSilent(id)
		case <-limit.C:
			release()
			return nil, nil, errBusy
		case <-ctx.Done():
			release()
			return nil, nil, context.Cause(ctx)
		}
	}
}

func (l *leases) settle(ctx context.Context, id uuid.UUID) {
	ctx, cancel := context.WithTimeout(ctx, l.quiet+l.grace)
	defer cancel()
	look := time.NewTicker(lookEvery)
	defer look.Stop()
	holder, heard, _ := l.holderOf(id)
	for holder != nil {
		select {
		case <-ctx.Done():
			return
		case <-look.C:
		}
		if current, news, givesWay := l.holderOf(id); current != holder || news != heard && !givesWay {
			return
		}
		l.endSilent(id)
	}
}

func (l *leases) holderOf(id uuid.UUID) (holder *claim, heard int64, givesWay bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	current, found := l.held[id]
	if !found {
		return nil, 0, false
	}
	return current.holder, current.holder.ear.heard.Load(), current.holder.givesWay
}

func (l *leases) endSilent(id uuid.UUID) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if current, found := l.held[id]; found && current.holder.ear.silence() >= l.quiet {
		current.holder.givesWay = true
		current.holder.cancel(errOvertaken)
	}
}

func (l *leases) join(id uuid.UUID, mine *claim) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	current, found := l.held[id]
	if !found {
		l.held[id] = &lease{holder: mine}
		close(mine.turn)
		return
	}
	if len(current.waiting) == maxWaiting {
		current.waiting[0].cancel(errBusy)
		current.waiting = slices.Delete(current.waiting, 0, 1)
	}
	current.waiting = append(current.waiting, mine)
}

func (l *leases) leave(id uuid.UUID, mine *claim) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	current, found := l.held[id]
	if !found {
		return
	}
	if current.holder != mine {
		current.waiting = slices.DeleteFunc(current.waiting, func(other *claim) bool { return other == mine })
		return
	}
	newest := len(current.waiting) - 1
	if newest < 0 {
		delete(l.held, id)
		return
	}
	current.holder = current.waiting[newest]
	current.waiting = slices.Delete(current.waiting, newest, newest+1)
	close(current.holder.turn)
}

func (l *leases) taken() []uuid.UUID {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return slices.AppendSeq(make([]uuid.UUID, 0, len(l.held)), maps.Keys(l.held))
}

func (l *leases) interrupt(id uuid.UUID, cause error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	current, found := l.held[id]
	if !found {
		return
	}
	current.holder.cancel(cause)
	for _, waiting := range current.waiting {
		waiting.cancel(cause)
	}
}
