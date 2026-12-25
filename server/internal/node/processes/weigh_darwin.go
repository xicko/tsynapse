package processes

import (
	"fmt"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	systemLibrary = "/usr/lib/libSystem.B.dylib"
	usageVersion  = 1
)

type usageOfProcess struct {
	id                 [16]byte
	user               uint64
	system             uint64
	idleWakeUps        uint64
	interruptWakeUps   uint64
	pageIns            uint64
	wired              uint64
	resident           uint64
	footprint          uint64
	started            uint64
	exited             uint64
	reapedUser         uint64
	reapedSystem       uint64
	reapedIdleWakeUps  uint64
	reapedInterrupts   uint64
	reapedPageIns      uint64
	reapedElapsedTicks uint64
}

type clockRate struct {
	numerator   uint32
	denominator uint32
}

type usageReader struct {
	read func(process, version int32, usage unsafe.Pointer) int32
	rate clockRate
}

var openUsageReader = sync.OnceValues(func() (*usageReader, error) {
	library, err := purego.Dlopen(systemLibrary, purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		return nil, fmt.Errorf("open the system library: %w", err)
	}
	opened := &usageReader{}
	var readRate func(rate unsafe.Pointer) int32
	for name, function := range map[string]any{"proc_pid_rusage": &opened.read, "mach_timebase_info": &readRate} {
		symbol, err := purego.Dlsym(library, name)
		if err != nil {
			return nil, fmt.Errorf("find %s: %w", name, err)
		}
		purego.RegisterFunc(function, symbol)
	}
	if failed := readRate(unsafe.Pointer(&opened.rate)); failed != 0 || opened.rate.denominator == 0 {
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
	if reader.read(int32(process.id), usageVersion, unsafe.Pointer(&used)) != 0 {
		return process, false
	}
	process.spent = reader.since(used.user + used.system)
	process.reaped = reader.since(used.reapedUser + used.reapedSystem)
	process.memory = int64(used.footprint)
	return process, true
}
