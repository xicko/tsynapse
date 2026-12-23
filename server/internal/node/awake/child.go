//go:build !windows

package awake

import (
	"fmt"
	"os/exec"
)

type child struct {
	command *exec.Cmd
	ended   chan struct{}
	letGo   func()
}

func startChild(command *exec.Cmd, letGo func()) (Hold, error) {
	if err := command.Start(); err != nil {
		letGo()
		return nil, fmt.Errorf("keep this computer awake: %w", err)
	}
	started := &child{command: command, ended: make(chan struct{}), letGo: letGo}
	go func() {
		defer close(started.ended)
		_ = command.Wait()
	}()
	return started, nil
}

func (c *child) Ended() bool {
	select {
	case <-c.ended:
		return true
	default:
		return false
	}
}

func (c *child) Release() {
	c.letGo()
	_ = c.command.Process.Kill()
	<-c.ended
}
