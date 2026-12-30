package explorer

import (
	"context"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/slowdisk"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	diskPatience    = 15 * time.Second
	picturePatience = 2 * time.Minute
)

func through[Answer any](ctx context.Context, at nodelink.ExplorerSpot, patience time.Duration, ask func() (Answer, error)) (Answer, error) {
	return throughPlace(ctx, placeOf(at), patience, ask)
}

func throughPlace[Answer any](ctx context.Context, place string, patience time.Duration, ask func() (Answer, error)) (Answer, error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	answer, err := slowdisk.Ask(ctx, string(nodelink.CapabilityExplorer)+" "+place, ask)
	return answer, explained(err)
}

func placeOf(at nodelink.ExplorerSpot) string {
	branch, _, _ := strings.Cut(at.Path, "/")
	return at.PlaceID + " " + branch
}

func throughPictures[Answer any](ctx context.Context, at nodelink.ExplorerSpot, ask func(ctx context.Context) (Answer, error)) (Answer, error) {
	ctx, cancel := context.WithTimeout(ctx, picturePatience)
	defer cancel()
	answer, err := slowdisk.AskInTurn(ctx, placeOfPictures(at), diskPatience, ask)
	return answer, explained(err)
}

func placeOfPictures(at nodelink.ExplorerSpot) string {
	return string(nodelink.CapabilityExplorer) + " pictures " + placeOf(at)
}

func (g *guest) place() string { return "guest " + g.ID }
