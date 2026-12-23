package terminal

import (
	"fmt"

	"golang.org/x/sys/unix"
)

const zombie = 5

func sessionMembers(leader int) ([]int, error) {
	processes, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	var members []int
	for _, process := range processes {
		id := int(process.Proc.P_pid)
		if process.Proc.P_stat != zombie && belongsTo(leader, id) {
			members = append(members, id)
		}
	}
	return members, nil
}

func programName(process int) string {
	details, err := unix.SysctlKinfoProc("kern.proc.pid", process)
	if err != nil {
		return ""
	}
	return unix.ByteSliceToString(details.Proc.P_comm[:])
}
