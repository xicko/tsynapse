//go:build !linux

package graphics

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func lookAtCards(context.Context) []nodelink.GraphicsVitals { return nil }
