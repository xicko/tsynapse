package hub

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
)

const (
	namesInterval = 5 * time.Second
	namesPatience = 20 * time.Second
)

func watchNames(ctx context.Context, names []string, ask func(context.Context) ([]string, error), interval, patience time.Duration) error {
	turns := time.NewTicker(interval)
	defer turns.Stop()
	answered := time.Now()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-turns.C:
		}
		present, err := askWithin(ctx, interval, ask)
		switch {
		case ctx.Err() != nil:
			return nil
		case err == nil && slices.Equal(present, names):
			answered = time.Now()
		case err == nil:
			return fmt.Errorf("the hub has to start again: this computer was %v on the tailnet and is now %v", names, present)
		case clock.AwakeSince(answered) > patience:
			return fmt.Errorf("the hub has to start again: %w", err)
		}
	}
}

func askWithin(ctx context.Context, limit time.Duration, ask func(context.Context) ([]string, error)) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	return ask(ctx)
}
