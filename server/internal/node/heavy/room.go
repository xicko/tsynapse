package heavy

import (
	"context"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const (
	settling    = 30 * time.Second
	watching    = 10 * time.Second
	leastMemory = 12 << 30
	mostBusy    = 0.5
)

type room struct {
	read  func(context.Context) (processes.Computer, error)
	since time.Time
	first processes.Computer
}

func (r *room) isThere(ctx context.Context, now, lastStart time.Time) bool {
	computer, err := r.read(ctx)
	if err != nil || now.Sub(lastStart) < settling || computer.Memory-computer.MemoryInUse < leastMemory {
		r.since = time.Time{}
		return false
	}
	if r.since.IsZero() {
		r.since, r.first = now, computer
		return false
	}
	if now.Sub(r.since) < watching {
		return false
	}
	busy, rested := computer.Busy-r.first.Busy, computer.Rested-r.first.Rested
	r.since, r.first = now, computer
	return busy+rested > 0 && float64(busy) <= mostBusy*float64(busy+rested)
}
