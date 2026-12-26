package packages

import (
	"os"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

func apart(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.BELOW_NORMAL_PRIORITY_CLASS | windows.CREATE_NO_WINDOW}
}

func stepBack(*os.Process) {}
