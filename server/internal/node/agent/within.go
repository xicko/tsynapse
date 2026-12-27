package agent

import (
	"context"
	"time"
)

var slowness time.Duration = 1

func within(ctx context.Context, limit time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, limit*slowness)
}
