//go:build darwin || linux

package tmux

import "golang.org/x/sys/unix"

func tellSize(client int) {
	if client > 0 {
		_ = unix.Kill(client, unix.SIGWINCH)
	}
}
