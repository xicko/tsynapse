package awake

import (
	"os"
	"os/exec"
	"strconv"
)

func take() (Hold, error) {
	return startChild(caffeinate(os.Getpid()), func() {})
}

func caffeinate(node int) *exec.Cmd {
	command := exec.Command("/usr/bin/caffeinate")
	command.Args = append(command.Args, "-i", "-w", strconv.Itoa(node))
	return command
}
