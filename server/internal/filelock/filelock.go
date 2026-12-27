package filelock

import (
	"context"
	"errors"
	"os"
	"time"

	"tailscale.com/tstime"
)

const lookAgain = 100 * time.Millisecond

var ErrHeld = errors.New("another program holds this lock")

func Wait(ctx context.Context, file *os.File) error {
	for {
		err := Try(file)
		if !errors.Is(err, ErrHeld) {
			return err
		}
		if !tstime.Sleep(ctx, lookAgain) {
			return context.Cause(ctx)
		}
	}
}
