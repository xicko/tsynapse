package processes

import (
	"bytes"
	"fmt"

	"golang.org/x/sys/unix"
)

func listRunning() (map[int]running, error) {
	listed, err := listProcesses(false)
	if err != nil {
		return nil, err
	}
	found := make(map[int]running, len(listed))
	for _, process := range listed {
		weighed, isKnown := weigh(process)
		if !isKnown {
			continue
		}
		found[process.id] = running{
			name: nameOf(process.id), parent: process.parent, isOwn: true,
			started: process.started, spent: weighed.spent, memory: weighed.memory,
		}
	}
	return found, nil
}

func startOf(id int) (int64, bool) {
	process, err := unix.SysctlKinfoProc("kern.proc.pid", id)
	if err != nil || process.Proc.P_stat == zombie {
		return 0, false
	}
	return process.Proc.P_starttime.Nano(), true
}

func nameOf(id int) string {
	const count = 4
	details, err := unix.SysctlRaw("kern.procargs2", id)
	if err == nil && len(details) > count {
		path, _, _ := bytes.Cut(details[count:], []byte{0})
		if name := programAt(string(path)); name != "" {
			return name
		}
	}
	process, err := unix.SysctlKinfoProc("kern.proc.pid", id)
	if err != nil {
		return fmt.Sprintf("Process %d", id)
	}
	return unix.ByteSliceToString(process.Proc.P_comm[:])
}
