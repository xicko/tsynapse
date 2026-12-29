package wake

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Obstacle struct {
	Check  nodelink.WakeCheckName
	Repair []string
}

func Obstacles(ctx context.Context) []Obstacle {
	ctx, cancel := context.WithTimeout(ctx, lookTimeout)
	defer cancel()
	found, err := look(ctx)
	if err != nil {
		return nil
	}
	wired := bestCard(found.usable(), nodelink.MediumWired)
	if wired == nil {
		return nil
	}
	return obstaclesHere(*wired)
}
