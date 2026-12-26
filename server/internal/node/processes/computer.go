package processes

import (
	"context"
	"errors"
	"fmt"
	"math"
	"runtime"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/mem"
)

const asksEachProcessor = runtime.GOOS == "darwin"

type Computer struct {
	Processors  int
	Busy        time.Duration
	Rested      time.Duration
	Memory      int64
	MemoryInUse int64
}

var countProcessors = sync.OnceValues(func() (int, error) { return cpu.Counts(true) })

func Processors() int {
	count, err := countProcessors()
	if err != nil || count < 1 {
		return runtime.NumCPU()
	}
	return count
}

func ReadComputer(ctx context.Context) (Computer, error) {
	count, err := countProcessors()
	if err != nil {
		return Computer{}, fmt.Errorf("count the processors: %w", err)
	}
	times, err := cpu.TimesWithContext(ctx, asksEachProcessor)
	if err != nil {
		return Computer{}, fmt.Errorf("read the time of the processors: %w", err)
	}
	if len(times) == 0 || count == 0 {
		return Computer{}, errors.New("the system tells nothing about its processors")
	}
	memory, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return Computer{}, fmt.Errorf("read the memory: %w", err)
	}
	busy, rested := 0.0, 0.0
	for _, one := range times {
		busy += one.User + one.System + one.Nice + one.Irq + one.Softirq + one.Steal
		rested += one.Idle + one.Iowait
	}
	return Computer{
		Processors:  count,
		Busy:        inSeconds(busy),
		Rested:      inSeconds(rested),
		Memory:      bounded(memory.Total),
		MemoryInUse: bounded(memory.Total - min(memory.Available, memory.Total)),
	}, nil
}

func inSeconds(count float64) time.Duration {
	return time.Duration(count * float64(time.Second))
}

func bounded(count uint64) int64 {
	if count > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(count)
}
