package tmux

import (
	"bytes"
	"encoding/binary"
	"errors"

	"golang.org/x/sys/unix"
)

const isZombie = 5

func hasEnded(process int) bool {
	details, err := unix.SysctlKinfoProc("kern.proc.pid", process)
	if err != nil {
		return errors.Is(unix.Kill(process, 0), unix.ESRCH)
	}
	return details.Proc.P_stat == isZombie
}

func ForegroundGroup(shell int) int {
	details, err := unix.SysctlKinfoProc("kern.proc.pid", shell)
	if err != nil {
		return 0
	}
	return int(details.Eproc.Tpgid)
}

func foreground(shell int) process {
	group := ForegroundGroup(shell)
	if group <= 0 {
		return process{}
	}
	launched, err := unix.SysctlRaw("kern.procargs2", group)
	if err != nil {
		return process{}
	}
	return processOf(launched)
}

func processOf(launched []byte) process {
	if len(launched) < 4 {
		return process{}
	}
	count := int(binary.NativeEndian.Uint32(launched))
	path, rest, found := bytes.Cut(launched[4:], []byte{0})
	if !found {
		return process{}
	}
	entries := bytes.Split(bytes.TrimLeft(rest, "\x00"), []byte{0})
	read := process{path: string(path)}
	for _, entry := range entries[:min(max(count, 0), len(entries))] {
		read.arguments = append(read.arguments, string(entry))
	}
	return read
}
