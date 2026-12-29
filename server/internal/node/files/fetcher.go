package files

import (
	"context"
	"errors"
	"log/slog"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	Fetched   End = "fetched"
	Forgotten End = "forgotten"
	Gone      End = "gone"
	Damaged   End = "damaged"
	Full      End = "full"
	Shut      End = "shut"
	Away      End = "away"

	ownSource = "download"
)

type End string

type Order struct {
	Request   string
	FileID    string
	Name      string
	SizeBytes int64
	SHA256    string
	Folder    string
	Group     *nodelink.FileGroup
}

type Fetcher struct {
	puller
}

func OpenFetcher(settings config.Node, logger *slog.Logger) (*Fetcher, error) {
	requests, err := node.NewHubRequests(settings)
	if err != nil {
		return nil, err
	}
	received, err := openFolder(settings.ReceiveDir, downloadSuffix)
	if err != nil {
		return nil, err
	}
	path, err := archiveCalled(downloads)
	if err != nil {
		return nil, err
	}
	return openFetcher(received, path, requests, logger)
}

func openFetcher(received *folder, archivePath string, content contentSource, logger *slog.Logger) (*Fetcher, error) {
	saved, err := openArchive(archivePath)
	if err != nil {
		return nil, err
	}
	kept, err := openLedger(received, saved, logger)
	if err != nil {
		saved.close()
		return nil, err
	}
	return &Fetcher{puller{ledger: kept, content: content, silent: usualPatience.silent, logger: logger}}, nil
}

func (f *Fetcher) Fetch(ctx context.Context, order Order, tell func(received int64)) End {
	key := transferKey(ownSource, order.Request)
	if order.SizeBytes < 0 || !sha256Hex.MatchString(order.SHA256) {
		return Damaged
	}
	if f.ledger.has(key, order.SHA256) {
		return Fetched
	}
	_, err := f.pull(ctx, order.FileID, order.Name, transfer{
		key:       key,
		storedAs:  key,
		sum:       order.SHA256,
		sizeBytes: order.SizeBytes,
		place:     placementOf(ownSource, order.Group, order.Folder),
	}, tell)
	if err != nil && ctx.Err() == nil {
		f.logger.Warn("download a file", "file", order.FileID, "error", err)
	}
	return endOf(err)
}

func (f *Fetcher) Forget(request string) End {
	key := transferKey(ownSource, request)
	f.ledger.discardWhere(func(entry record) bool { return entry.Key == key })
	return Forgotten
}

func (f *Fetcher) Close() {
	f.ledger.archive.close()
}

func endOf(err error) End {
	switch {
	case err == nil:
		return Fetched
	case errors.Is(err, errGone):
		return Gone
	case errors.Is(err, errDamaged):
		return Damaged
	case errors.Is(err, errNoRoom):
		return Full
	case errors.Is(err, errAway), errors.Is(err, errStorage):
		return Shut
	default:
		return Away
	}
}
