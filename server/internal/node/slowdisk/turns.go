package slowdisk

import (
	"context"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"
)

const MostInTurn = 4

type line struct {
	turns   *semaphore.Weighted
	people  int
	hanging int
	moves   context.Context
	stops   context.CancelFunc
}

var lines = struct {
	sync.Mutex

	at map[string]*line
}{at: map[string]*line{}}

func join(place string) *line {
	lines.Lock()
	defer lines.Unlock()
	joined := lines.at[place]
	if joined == nil {
		joined = &line{turns: semaphore.NewWeighted(MostInTurn)}
		joined.moves, joined.stops = context.WithCancel(context.Background())
		lines.at[place] = joined
	}
	joined.people++
	return joined
}

func (l *line) leave(place string) {
	lines.Lock()
	defer lines.Unlock()
	if l.people--; l.people == 0 {
		l.stops()
		delete(lines.at, place)
	}
}

func (l *line) waits(ctx context.Context) bool {
	lines.Lock()
	moves := l.moves
	lines.Unlock()
	if moves.Err() != nil {
		return false
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(moves, cancel)()
	return l.turns.Acquire(ctx, 1) == nil
}

func (l *line) begins(patience time.Duration) (ends func()) {
	isOver, hangs := false, false
	late := time.AfterFunc(patience, func() {
		lines.Lock()
		defer lines.Unlock()
		if isOver {
			return
		}
		hangs = true
		if l.hanging++; l.hanging == MostInTurn {
			l.stops()
		}
	})
	return func() {
		late.Stop()
		lines.Lock()
		defer lines.Unlock()
		isOver = true
		if hangs {
			if l.hanging == MostInTurn {
				l.moves, l.stops = context.WithCancel(context.Background())
			}
			l.hanging--
		}
		l.turns.Release(1)
	}
}

func AskInTurn[Answer any](ctx context.Context, place string, patience time.Duration, ask func(ctx context.Context) (Answer, error)) (Answer, error) {
	var none Answer
	joined := join(place)
	if !joined.waits(ctx) {
		joined.leave(place)
		return none, errSlow
	}
	ends := joined.begins(patience)
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	return answered(ctx, func() {
		ends()
		joined.leave(place)
	}, func() (Answer, error) { return ask(ctx) })
}
