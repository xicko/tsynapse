package explorer

import (
	"context"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/slowdisk"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	diskPatience = 15 * time.Second
)

func through[Answer any](ctx context.Context, at nodelink.ExplorerSpot, patience time.Duration, ask func() (Answer, error)) (Answer, error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	branch, _, _ := strings.Cut(at.Path, "/")
	answer, err := slowdisk.Ask(ctx, strings.Join([]string{string(nodelink.CapabilityExplorer), at.PlaceID, branch}, " "), ask)
	return answer, explained(err)
}
