package running

import (
	"io"
	"os"
	"os/exec"

	"golang.org/x/term"
)

func screenOf(streams Streams) (*os.File, bool) {
	screen, isFile := streams.Output.(*os.File)
	return screen, isFile && term.IsTerminal(int(screen.Fd()))
}

func onScreen(command *exec.Cmd, screen *os.File, input io.Reader, _ io.Writer) error {
	command.Stdin, command.Stdout, command.Stderr = input, screen, os.Stderr
	return command.Run()
}
