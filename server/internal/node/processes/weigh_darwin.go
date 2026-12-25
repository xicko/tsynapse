package processes

import (
	"fmt"
	"sync"
	"time"

	"github.com/ebitengine/purego"
)

const (
	systemLibrary = "/usr/lib/libSystem.B.dylib"
	usageVersion  = 1
)

const (
	usedByUser         = 2
	usedBySystem       = 3
	usedFootprint      = 9
	usedByReapedUser   = 12
	usedByReapedSystem = 13
	usageFields        = 18
)

type usageOfProcess [usageFields]uint64

type clockRate struct {
	numerator   uint32
	denominator uint32
}

type usageReader struct {
	read func(process, version int, usage *usageOfProcess) int32
	rate clockRate
}

var openUsageReader = sync.OnceValues(func() (*usageReader, error) {
	library, err := purego.Dlopen(systemLibrary, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		return nil, fmt.Errorf("open the system library: %w", err)
	}
	opened := &usageReader{}
	var readRate func(rate *clockRate) int32
	for name, function := range map[string]any{"proc_pid_rusage": &opened.read, "mach_timebase_info": &readRate} {
		symbol, err := purego.Dlsym(library, name)
		if err != nil {
			return nil, fmt.Errorf("find %s: %w", name, err)
		}
		purego.RegisterFunc(function, symbol)
	}
	if failed := readRate(&opened.rate); failed != 0 || opened.rate.denominator == 0 {
		return nil, fmt.Errorf("read the rate of the clock: error %d", failed)
	}
	return opened, nil
})

func (r *usageReader) since(ticks uint64) time.Duration {
	return time.Duration(float64(ticks) * float64(r.rate.numerator) / float64(r.rate.denominator))
}

func weigh(process member) (member, bool) {
	reader, err := openUsageReader()
	if err != nil {
		return process, false
	}
	var used usageOfProcess
	if reader.read(process.id, usageVersion, &used) != 0 {
		return process, false
	}
	process.spent = reader.since(used[usedByUser] + used[usedBySystem])
	process.reaped = reader.since(used[usedByReapedUser] + used[usedByReapedSystem])
	process.memory = bounded(used[usedFootprint])
	return process, true
}
