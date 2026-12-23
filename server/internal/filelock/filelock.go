package filelock

import (
	"context"
	"errors"
	"os"
	"time"
)

const lookAgain = 100 * time.Millisecond

var ErrHeld = errors.New("another program holds this lock")

func Wait(ctx context.Context, file *os.File) error {
	for {
		err := Try(file)
		if !errors.Is(err, ErrHeld) {
			return err
		}
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-time.After(lookAgain):
		}
	}
}
