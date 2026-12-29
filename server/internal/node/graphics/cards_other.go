//go:build !linux && !windows

package graphics

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func lookAtCards() func(ctx context.Context) []nodelink.GraphicsVitals {
	return func(context.Context) []nodelink.GraphicsVitals { return nil }
}
