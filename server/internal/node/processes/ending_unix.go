//go:build darwin || linux

package processes

import (
	"context"
	"os"
	"syscall"
)

func stop(_ context.Context, chosen map[int]running, byForce bool) {
	signal := syscall.SIGTERM
	if byForce {
		signal = syscall.SIGKILL
	}
	for id, process := range chosen {
		tell(id, process.started, signal)
	}
}

func tell(id int, started int64, signal syscall.Signal) {
	process, err := os.FindProcess(id)
	if err != nil {
		return
	}
	defer func() { _ = process.Release() }()
	if now, isRunning := startOf(id); isRunning && now == started {
		_ = process.Signal(signal)
	}
}
