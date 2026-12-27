package idle

import (
	"context"
	"errors"
	"time"
)

const readTimeout = 5 * time.Second

var errSilent = errors.New("the system does not say when the computer was last used")

type State struct {
	Unused time.Duration
	IsAway bool
}

func Look(ctx context.Context) (State, error) {
	ctx, cancel := context.WithTimeout(ctx, readTimeout)
	defer cancel()
	return look(ctx)
}

func Time(ctx context.Context) (time.Duration, error) {
	state, err := Look(ctx)
	if err == nil && state.IsAway && state.Unused == 0 {
		err = errSilent
	}
	return state.Unused, err
}

func Follow(ctx context.Context, changed func()) error {
	return follow(ctx, changed)
}
