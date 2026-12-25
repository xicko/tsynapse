package tmux

import (
	"bytes"
	"encoding/binary"

	"golang.org/x/sys/unix"
)

func foreground(shell int) process {
	details, err := unix.SysctlKinfoProc("kern.proc.pid", shell)
	if err != nil || details.Eproc.Tpgid <= 0 {
		return process{}
	}
	launched, err := unix.SysctlRaw("kern.procargs2", int(details.Eproc.Tpgid))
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
