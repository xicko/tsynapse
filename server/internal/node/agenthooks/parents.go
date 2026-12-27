package agenthooks

import (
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
		return os.Getppid() == parent && err == nil && now == above
	}
}

func parentOf(id int) (int32, error) {
	return (&process.Process{Pid: int32(id)}).Ppid()
}
