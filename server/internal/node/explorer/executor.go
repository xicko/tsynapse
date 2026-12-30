package explorer

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const changesFiles = "files of this computer are being changed"

type Executor struct {
	settings config.Node
	logger   *slog.Logger
	computer computer
	lists    *lists
	shown    *shownArchives
	sender   *sender
	jobs     *jobs
	book     *book
	inbox    Inbox
	guests   *guests
	doorway  *doorway
	reach    func(address, deviceID string) (post, error)
	hub      atomic.Pointer[node.Caller]
	isOn     atomic.Bool
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	return &Executor{settings: settings, logger: logger.With("capability", nodelink.CapabilityExplorer), lists: newLists(), shown: newShownArchives()}
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityExplorer
}

func (e *Executor) Available(context.Context) error {
	here, err := thisComputer(e.settings.StateDir)
	if err != nil {
		return fmt.Errorf("find the home folder: %w", err)
	}
	hub, err := node.NewHubRequests(e.settings)
	if err != nil {
		return err
	}
	work, err := openJobs(e.settings.StateDir, e.logger)
	if err != nil {
		return err
	}
	known, err := openBook(e.settings.StateDir, servers.NewPool(servers.Connect))
	if err != nil {
		return err
	}
	visiting, err := openGuests(e.settings.StateDir, e.logger)
	if err != nil {
		return err
	}
	e.jobs, e.book, e.guests = work, known, visiting
	e.computer, e.sender, e.reach = here, newSender(hub.Do, e.logger), e.reachComputer
	e.doorway = e.newDoorway(node.NewTailnet(e.settings))
	return nil
}

func (e *Executor) archivist() archivist {
	return archivist{computer: e.computer, book: e.book, shown: e.shown}
}

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	e.hub.Store(&hub)
	defer e.hub.CompareAndSwap(&hub, nil)
	return e.jobs.tell(ctx, hub)
}

func (e *Executor) Watch(ctx context.Context) {
	e.isOn.Store(true)
	if e.inbox != nil {
		e.inbox.Resume()
	}
	e.jobs.tidy = e.tidy
	var tidying sync.WaitGroup
	defer tidying.Wait()
	tidying.Go(func() { e.keepGuests(ctx) })
	e.jobs.run(ctx, e.work)
}

func (e *Executor) TurnOff() {
	e.isOn.Store(false)
	e.shown.clear()
	e.book.pool.DropAll()
	e.jobs.stopAll()
	e.doorway.close()
	e.sendGuestsAway()
}

func (e *Executor) Close() {
	e.lists.clear()
	e.shown.clear()
	if e.sender != nil {
		e.sender.close()
	}
	if e.doorway != nil {
		e.doorway.close()
		e.doorway.running.Wait()
	}
	if e.guests != nil {
		e.guests.close()
	}
	if e.jobs != nil {
		e.jobs.store.close()
	}
	if e.book != nil {
		e.book.close()
	}
}

func (e *Executor) Busy() string {
	return e.Holds()
}

func (e *Executor) Work(node.Asker) []node.Work {
	if e.jobs != nil && e.jobs.isBusy() || e.takesFiles() {
		return []node.Work{{What: changesFiles + ". It continues afterwards"}}
	}
	return nil
}

func (e *Executor) takesFiles() bool { return e.guests != nil && e.guests.isBusy() }

func (e *Executor) Holds() string {
	if e.jobs != nil && e.jobs.isBusy() || e.takesFiles() {
		return changesFiles
	}
	if e.sender != nil && e.sender.isBusy() {
		return "files of this computer are being opened"
	}
	return ""
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodExplorerPlaces: func(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
			return through(ctx, nodelink.ExplorerSpot{}, diskPatience, func() (nodelink.ExplorerPlaces, error) {
				return nodelink.ExplorerPlaces{Items: append(e.computer.describe(ctx), e.book.places()...)}, nil
			})
		},
		nodelink.MethodExplorerList: answering(e.list),
		nodelink.MethodExplorerOpen: answering(func(ctx context.Context, spot nodelink.ExplorerSpot) (any, error) {
			if at, isIn, err := e.archivist().enter(ctx, spot, false, listPatience); err != nil || isIn {
				return insideOr(err, func() (nodelink.ExplorerOpened, error) { return at.describeFile(ctx) })
			}
			if isServer(spot.PlaceID) {
				return onServer(ctx, e.book, spot, func(far remote) (nodelink.ExplorerOpened, error) { return far.describeFile(spot) })
			}
			return through(ctx, spot, diskPatience, func() (nodelink.ExplorerOpened, error) { return e.computer.describeFile(ctx, spot) })
		}),
		nodelink.MethodExplorerRead: answering(e.read),
		nodelink.MethodExplorerThumbnail: answering(func(ctx context.Context, spot nodelink.ExplorerSpot) (any, error) {
			if at, isIn, err := e.archivist().enter(ctx, spot, false, listPatience); err != nil || isIn {
				return insideOr(err, func() (nodelink.ExplorerThumbnail, error) { return at.draw(ctx) })
			}
			if isServer(spot.PlaceID) {
				return nil, errNoDrawing
			}
			return throughPlace(ctx, placeOfPictures(spot), diskPatience, func() (nodelink.ExplorerThumbnail, error) { return e.computer.draw(ctx, spot) })
		}),
		nodelink.MethodExplorerMakeFolder: answering(func(ctx context.Context, asked nodelink.ExplorerNamed) (any, error) {
			if isServer(asked.PlaceID) {
				return onServer(ctx, e.book, asked.ExplorerSpot, func(far remote) (nodelink.ExplorerEntry, error) { return far.makeFolder(asked) })
			}
			return through(ctx, asked.ExplorerSpot, diskPatience, func() (nodelink.ExplorerEntry, error) { return e.computer.makeFolder(ctx, asked) })
		}),
		nodelink.MethodExplorerRename: answering(func(ctx context.Context, asked nodelink.ExplorerNamed) (any, error) {
			if isServer(asked.PlaceID) {
				return onServer(ctx, e.book, asked.ExplorerSpot, func(far remote) (nodelink.ExplorerEntry, error) { return far.rename(asked, e.computer.kept) })
			}
			return through(ctx, asked.ExplorerSpot, diskPatience, func() (nodelink.ExplorerEntry, error) { return e.computer.rename(ctx, asked) })
		}),
		nodelink.MethodExplorerStart: answering(func(ctx context.Context, asked nodelink.ExplorerNewJob) (any, error) { return e.start(ctx, asked, nil) }),
		nodelink.MethodExplorerSend:  answering(e.sendAcross),
		nodelink.MethodExplorerAdmit: answering(e.admit),
		nodelink.MethodExplorerVisit: answering(e.visitFromHub),
		nodelink.MethodExplorerDoor:  answering(e.openDoor),
		nodelink.MethodExplorerJobs: func(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
			return e.jobs.list(), nil
		},
		nodelink.MethodExplorerAnswer: answering(func(_ context.Context, asked nodelink.ExplorerAnswer) (any, error) {
			return e.jobs.answer(asked)
		}),
		nodelink.MethodExplorerUndo: answering(func(_ context.Context, asked nodelink.ExplorerJobID) (any, error) {
			return e.jobs.undo(asked.ID)
		}),
		nodelink.MethodExplorerRetry: answering(func(_ context.Context, asked nodelink.ExplorerJobID) (any, error) {
			return e.jobs.retry(asked.ID)
		}),
		nodelink.MethodExplorerStop: answering(func(_ context.Context, asked nodelink.ExplorerJobID) (any, error) {
			return struct{}{}, e.jobs.stop(asked.ID)
		}),
		nodelink.MethodExplorerLook: answering(func(ctx context.Context, spot nodelink.ExplorerSpot) (any, error) {
			if at, isIn, err := e.archivist().enter(ctx, spot, false, listPatience); err != nil || isIn {
				return insideOr(err, func() (nodelink.ExplorerDetails, error) { return at.look(), nil })
			}
			if isServer(spot.PlaceID) {
				return onServer(ctx, e.book, spot, func(far remote) (nodelink.ExplorerDetails, error) { return far.look(spot) })
			}
			return through(ctx, spot, diskPatience, func() (nodelink.ExplorerDetails, error) { return e.computer.look(ctx, spot) })
		}),
		nodelink.MethodExplorerExpect:      answering(e.expectFiles),
		nodelink.MethodExplorerCheckServer: answering(func(ctx context.Context, asked nodelink.ExplorerServer) (any, error) { return e.book.check(ctx, asked) }),
		nodelink.MethodExplorerKeepServer:  answering(func(ctx context.Context, asked nodelink.ExplorerServer) (any, error) { return e.book.keep(ctx, asked) }),
		nodelink.MethodExplorerForgetServer: answering(func(_ context.Context, asked nodelink.ExplorerPlaceID) (any, error) {
			return struct{}{}, e.book.forget(asked.PlaceID)
		}),
	}
}

func answering[Asked any](answer func(ctx context.Context, asked Asked) (any, error)) nodelink.Handler {
	return func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		var asked Asked
		if json.Unmarshal(body, &asked) != nil {
			return nil, errInvalid
		}
		return answer(ctx, asked)
	}
}

func insideOr[Answer any](err error, ask func() (Answer, error)) (any, error) {
	if err != nil {
		return nil, err
	}
	return ask()
}

func (e *Executor) list(ctx context.Context, asked nodelink.ExplorerList) (any, error) {
	if asked.Limit < 1 || asked.Limit > nodelink.MostExplorerEntries {
		return nil, errInvalid
	}
	if asked.Cursor != "" {
		id, known, from, isKnown := e.lists.next(asked.ExplorerSpot, asked.Cursor)
		if !isKnown {
			return nil, errStale
		}
		page, next := known.page(from, asked.Limit)
		page.NextCursor = cursorAt(id, next, page.Total)
		return page, nil
	}
	made, err := e.readFolder(ctx, asked)
	if err != nil {
		return nil, err
	}
	page, next := made.page(0, asked.Limit)
	if next < page.Total {
		page.NextCursor = cursorAt(e.lists.keep(made), next, page.Total)
	}
	return page, nil
}

func (e *Executor) readFolder(ctx context.Context, asked nodelink.ExplorerList) (*list, error) {
	if at, isIn, err := e.archivist().enter(ctx, asked.ExplorerSpot, true, listPatience); err != nil {
		return nil, err
	} else if isIn {
		return at.list(asked)
	}
	if isServer(asked.PlaceID) {
		return onServer(ctx, e.book, asked.ExplorerSpot, func(far remote) (*list, error) { return far.list(ctx, asked) })
	}
	return through(ctx, asked.ExplorerSpot, diskPatience, func() (*list, error) { return e.computer.list(ctx, asked) })
}

func cursorAt(id string, next, total int) string {
	if next >= total {
		return ""
	}
	return fmt.Sprint(id, cursorSplit, next)
}
