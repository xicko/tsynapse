//go:build darwin || linux

package tmux

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

const signalBase = 128

func BecomeShell(arguments []string) error {
	if len(arguments) < 2 {
		return errors.New("no shell was named")
	}
	environment, err := unpacked(os.Getenv)
	if err != nil {
		return err
	}
	if err := unix.Exec(arguments[0], arguments[1:], environment); err != nil {
		return fmt.Errorf("start the shell: %w", err)
	}
	return nil
}

func signalNumber(name string) int {
	if number, err := strconv.Atoi(name); err == nil {
		return number
	}
	return int(unix.SignalNum("SIG" + strings.ToUpper(name)))
}
