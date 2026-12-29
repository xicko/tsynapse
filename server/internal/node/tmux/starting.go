package tmux

import (
	"context"
	"errors"
	"time"
)

const (
	startPatience = 5 * time.Second
	forgetPause   = 2 * time.Second
	mostForgotten = 30
)

var errTooSlow = errors.New("tmux does not answer in time")

type outcome struct {
	opened *KeptShell
	err    error
}

func (k *Keeper) Start(ctx context.Context, wanted Shell) (*KeptShell, error) {
	if k.late.Load() > 0 {
		return nil, errTooSlow
	}
	waiting, cancel := context.WithTimeout(ctx, k.startsWithin)
	defer cancel()
	started := make(chan outcome)
	go func() {
		opened, err := k.start(context.WithoutCancel(ctx), wanted)
		select {
		case started <- outcome{opened, err}:
		case <-waiting.Done():
			k.forgetLate(wanted.Name, opened)
		}
	}()
	select {
	case ended := <-started:
		return ended.opened, ended.err
	case <-waiting.Done():
		k.late.Add(1)
		return nil, errTooSlow
	}
}

func (k *Keeper) forgetLate(name string, opened *KeptShell) {
	defer k.late.Add(-1)
	for range mostForgotten {
		_, err := k.server.run(context.Background(), "kill-session", "-t", exactly(name))
		if err == nil || errors.Is(err, ErrNotRunning) {
			break
		}
		time.Sleep(forgetPause)
	}
	if opened != nil {
		opened.Close()
	}
}
