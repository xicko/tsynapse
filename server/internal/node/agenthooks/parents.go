package agenthooks

import (
	"fmt"
	"math"
	"os"

	"github.com/shirou/gopsutil/v4/process"
)

func watchAgent() (isThere func() bool) {
	parent := os.Getppid()
	above, err := parentOf(parent)
	if err != nil {
		return func() bool { return os.Getppid() == parent }
	}
	return func() bool {
		now, err := parentOf(parent)
		return os.Getppid() == parent && err == nil && now == above && isRunning(above)
	}
}

func isRunning(id int32) bool {
	runs, err := process.PidExists(id)
	return err != nil || runs
}

func parentOf(id int) (int32, error) {
	if id < 1 || id > math.MaxInt32 {
		return 0, fmt.Errorf("%d is no process", id)
	}
	return (&process.Process{Pid: int32(id)}).Ppid()
}
