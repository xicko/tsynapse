package agent

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

const zombie = 5

func listProcesses(marker string) ([]member, error) {
	processes, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	owner := os.Geteuid()
	var found []member
	for _, process := range processes {
		if process.Proc.P_stat == zombie || int(process.Eproc.Ucred.Uid) != owner {
			continue
		}
		id := int(process.Proc.P_pid)
		found = append(found, member{
			id:      id,
			parent:  int(process.Eproc.Ppid),
			group:   int(process.Eproc.Pgid),
			started: process.Proc.P_starttime.Nano(),
			marked:  marker != "" && carries(id, marker),
		})
	}
	return found, nil
}

func carries(process int, marker string) bool {
	details, err := unix.SysctlRaw("kern.procargs2", process)
	if err != nil {
		return false
	}
	return hasVariable(details, marker)
}

func hasVariable(details []byte, marker string) bool {
	if len(details) < 4 {
		return false
	}
	arguments := int(binary.NativeEndian.Uint32(details))
	_, rest, found := bytes.Cut(details[4:], []byte{0})
	if !found {
		return false
	}
	entries := bytes.Split(bytes.TrimLeft(rest, "\x00"), []byte{0})
	if arguments < 0 || arguments > len(entries) {
		return false
	}
	for _, entry := range entries[arguments:] {
		if string(entry) == marker {
			return true
		}
	}
	return false
}
