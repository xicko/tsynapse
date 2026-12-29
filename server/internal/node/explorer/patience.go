package explorer

import (
	"context"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/slowdisk"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	diskPatience = 15 * time.Second
	allPlaces    = "places"
)

func through[Answer any](ctx context.Context, placeID string, patience time.Duration, ask func() (Answer, error)) (Answer, error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	answer, err := slowdisk.Ask(ctx, string(nodelink.CapabilityExplorer)+" "+placeID, ask)
	return answer, explained(err)
}
