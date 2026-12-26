//go:build darwin || linux

package running

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/creack/pty"
	"golang.org/x/term"
)

const (
	quietAfterExit = 500 * time.Millisecond
	itsOutput      = 1
)

func screenOf(streams Streams) (*os.File, bool) {
	screen, isFile := streams.Output.(*os.File)
	return screen, isFile && isTerminal(screen) && isTerminal(streams.Errors)
}

func isTerminal(stream any) bool {
	file, isFile := stream.(*os.File)
	return isFile && term.IsTerminal(int(file.Fd()))
}

func onScreen(command *exec.Cmd, screen *os.File, input io.Reader, last io.Writer) (err error) {
	keyboard, isFile := input.(*os.File)
	isTyped := isFile && isTerminal(keyboard)
	if !isTyped {
		command.Stdin = input
	}
	size, err := pty.GetsizeFull(screen)
	if err != nil {
		return err
	}
	inner, err := pty.StartWithAttrs(command, size, &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: itsOutput})
	if err != nil {
		return err
	}
	defer func() { _ = inner.Close() }()
	defer follow(screen, inner)()
	if isTyped {
		before, err := term.MakeRaw(int(keyboard.Fd()))
		if err != nil {
			return errors.Join(err, command.Process.Kill(), command.Wait())
		}
		defer func() { err = errors.Join(err, term.Restore(int(keyboard.Fd()), before)) }()
		go func() { _, _ = io.Copy(inner, keyboard) }()
	}
	copied := make(chan struct{})
	go func() {
		_, _ = io.Copy(io.MultiWriter(screen, last), inner)
		close(copied)
	}()
	err = command.Wait()
	select {
	case <-copied:
	case <-time.After(quietAfterExit):
	}
	return err
}

func follow(screen, inner *os.File) (stop func()) {
	resized := make(chan os.Signal, 1)
	signal.Notify(resized, syscall.SIGWINCH)
	go func() {
		for range resized {
			_ = pty.InheritSize(screen, inner)
		}
	}()
	return func() {
		signal.Stop(resized)
		close(resized)
	}
}
