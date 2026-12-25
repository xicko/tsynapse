package tmux

import "errors"

const signalBase = 128

func BecomeShell([]string) error {
	return errors.New("tmux does not run on Windows")
}

func signalNumber(string) int {
	return 0
}
