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
	read      func(context.Context) (processes.Computer, error)
	isWatched bool
	first     processes.Computer
}

func processorTime(computer processes.Computer) time.Duration {
	return computer.Busy + computer.Rested
}

func awakeSince(began time.Duration, computer processes.Computer) time.Duration {
	return (processorTime(computer) - began) / time.Duration(max(1, computer.Processors))
}

func (r *room) isThere(ctx context.Context, lastStart time.Duration) bool {
	computer, err := r.read(ctx)
	if err != nil || awakeSince(lastStart, computer) < settling || computer.Memory-computer.MemoryInUse < leastMemory {
		r.isWatched = false
		return false
	}
	if !r.isWatched {
		r.isWatched, r.first = true, computer
		return false
	}
	began := processorTime(r.first)
	if awakeSince(began, computer) < watching {
		return false
	}
	busy, watched := computer.Busy-r.first.Busy, processorTime(computer)-began
	r.first = computer
	return float64(busy) <= mostBusy*float64(watched)
}
