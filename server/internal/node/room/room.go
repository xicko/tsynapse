package room

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/xicko/tsynapse/server/internal/diskspace"
)

func Measure(ctx context.Context) (diskspace.Space, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return diskspace.Space{}, fmt.Errorf("find the home folder: %w", err)
	}
	return measured(ctx, home, diskspace.Measure, freeable)
}

func measured(ctx context.Context, folder string, measure func(folder string) (diskspace.Space, error), freeable func(ctx context.Context, folder string) (int64, bool)) (diskspace.Space, error) {
	space, err := measure(folder)
	if err != nil {
		return space, err
	}
	if _, keeps := space.Levels(); keeps == 0 {
		return space, nil
	}
	if free, isKnown := freeable(ctx, folder); isKnown {
		space.Free = min(max(space.Free, free), space.Total)
	}
	return space, nil
}

func bytesOf(answer string) (int64, bool) {
	amount, err := strconv.ParseInt(strings.TrimSpace(answer), 10, 64)
	return amount, err == nil && amount > 0
}
