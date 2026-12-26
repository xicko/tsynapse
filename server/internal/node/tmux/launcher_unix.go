//go:build darwin || linux

package tmux

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/sys/unix"
)

const signalBase = 128

var errNoEnvironment = errors.New("the environment of the shell did not arrive")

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

func unpacked(read func(name string) string) ([]string, error) {
	count, err := strconv.Atoi(read(countVariable))
	if err != nil || count < 0 || count > mostParts {
		return nil, errNoEnvironment
	}
	var whole strings.Builder
	for place := range count {
		whole.WriteString(read(partVariable + strconv.Itoa(place)))
	}
	environment, err := base64.StdEncoding.DecodeString(whole.String())
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errNoEnvironment, err)
	}
	return strings.Split(string(environment), "\x00"), nil
}

func signalNumber(name string) int {
	if number, err := strconv.Atoi(name); err == nil {
		return number
	}
	return int(unix.SignalNum("SIG" + strings.ToUpper(name)))
}
