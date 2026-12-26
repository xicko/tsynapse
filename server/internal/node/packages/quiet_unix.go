//go:build darwin || linux

package packages

import (
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/unix"
)

const politeness = 10

func apart(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
}

func stepBack(process *os.Process) {
	_ = unix.Setpriority(unix.PRIO_PGRP, process.Pid, politeness)
}
