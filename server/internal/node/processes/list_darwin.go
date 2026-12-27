package processes

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

const (
	stopped = 4
	zombie  = 5
)

func listProcesses(withMarks bool) ([]member, error) {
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
		listed := member{
			id:      int(process.Proc.P_pid),
			parent:  int(process.Eproc.Ppid),
			group:   int(process.Eproc.Pgid),
			started: process.Proc.P_starttime.Nano(),
		}
		if listed.session, err = unix.Getsid(listed.id); err != nil {
			continue
		}
		if withMarks {
			listed.mark = markOf(listed.id)
		}
		found = append(found, listed)
	}
	return found, nil
}

func isStopped(id int) bool {
	process, err := unix.SysctlKinfoProc("kern.proc.pid", id)
	return err == nil && process.Proc.P_stat == stopped
}

func markOf(process int) string {
	mark, err := readMark(process)
	if err != nil {
		return ""
	}
	return mark
}

func readMark(process int) (string, error) {
	details, err := unix.SysctlRaw("kern.procargs2", process)
	if err != nil {
		return "", fmt.Errorf("read the variables of a process: %w", err)
	}
	return markIn(details), nil
}

func markIn(details []byte) string {
	if len(details) < 4 {
		return ""
	}
	arguments := int(binary.NativeEndian.Uint32(details))
	_, rest, found := bytes.Cut(details[4:], []byte{0})
	if !found {
		return ""
	}
	entries := bytes.Split(bytes.TrimLeft(rest, "\x00"), []byte{0})
	if arguments < 0 || arguments > len(entries) {
		return ""
	}
	prefix := []byte(markVariable + "=")
	for _, entry := range entries[arguments:] {
		if name, isMark := bytes.CutPrefix(entry, prefix); isMark {
			return string(name)
		}
	}
	return ""
}
