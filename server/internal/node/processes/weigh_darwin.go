package processes

import (
	"fmt"
	"math"
	"sync"
	"time"

	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/node/systemlibrary"
)

const usageVersion = 1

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

var rateOfAppleSilicon = clockRate{numerator: 125, denominator: 3}

type usageReader struct {
	read func(process, version int, usage *usageOfProcess) int32
	rate clockRate
}

var openUsageReader = sync.OnceValues(func() (*usageReader, error) {
	opened := &usageReader{}
	var readRate func(rate *clockRate) int32
	if err := systemlibrary.Open(systemlibrary.System, map[string]any{"proc_pid_rusage": &opened.read, "mach_timebase_info": &readRate}); err != nil {
		return nil, err
	}
	if failed := readRate(&opened.rate); failed != 0 || opened.rate.denominator == 0 {
		return nil, fmt.Errorf("read the rate of the clock: error %d", failed)
	}
	if isTranslated, err := unix.SysctlUint32("sysctl.proc_translated"); err == nil && isTranslated == 1 {
		opened.rate = rateOfAppleSilicon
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
	process.memory = int64(min(used[usedFootprint], math.MaxInt64))
	return process, true
}
