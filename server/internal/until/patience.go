package until

import (
	"fmt"
	"runtime"
	"time"

	"github.com/shirou/gopsutil/v4/load"
)

const (
	enough = time.Minute
	most   = 5 * time.Minute
)

func Patience() time.Duration {
	return patienceAt(busyness())
}

func patienceAt(busyness float64) time.Duration {
	return min(max(enough, time.Duration(busyness*float64(enough))), most)
}

func busyness() float64 {
	if runtime.GOOS == "windows" {
		return 0
	}
	waiting, err := load.Avg()
	if err != nil {
		return 0
	}
	return waiting.Load1 / float64(runtime.NumCPU())
}

func inVain(waited time.Duration, what string, busyness float64) string {
	said := fmt.Sprintf("waited %s in vain%s", waited.Round(time.Second), what)
	if busyness < 2 {
		return said
	}
	return fmt.Sprintf("%s. The computer has %.0f times the work that it can do, so run this test alone", said, busyness)
}
