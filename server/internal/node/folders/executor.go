package folders

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/release"
)

const (
	baseName       = "folders"
	lookInterval   = time.Hour
	askAgain       = time.Minute
	hubCallTimeout = 20 * time.Second
)

type Executor struct {
	settings config.Node
	logger   *slog.Logger
	look     chan struct{}
	keeper   *keeper
}

func New(settings config.Node, logger *slog.Logger) *Executor {
	return &Executor{settings: settings, logger: logger.With("capability", nodelink.CapabilityFolders), look: make(chan struct{}, 1)}
}

func (e *Executor) Capability() nodelink.Capability {
	return nodelink.CapabilityFolders
}

func (e *Executor) Available(context.Context) error {
	system, err := release.ThisSystem()
	if err != nil {
		return err
	}
	pin, err := pinFor(system)
	if err != nil {
		return node.Final(err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("find the home folder: %w", err)
	}
	made := &keeper{
		base:      filepath.Join(e.settings.StateDir, baseName),
		rules:     rules{home: home, system: system.OS},
		pin:       pin,
		source:    github(),
		network:   tailnet(),
		addresses: node.NewTailnet(e.settings).Addresses,
		logger:    e.logger,

		firstRetry:  firstRetry,
		hubPatience: hubPatience,
		lookAgain:   lookAgain,
		hasMark:     isMarked,
	}
	if err := made.open(); err != nil {
		return err
	}
	if made.state.Lost {
		e.logger.Warn("the list of the synced folders is damaged, so each of them begins anew")
	}
	e.keeper = made
	return nil
}

func (k *keeper) open() error {
	if err := os.MkdirAll(k.base, privateFolder); err != nil {
		return fmt.Errorf("make the folder for Syncthing: %w", err)
	}
	root, err := os.OpenRoot(k.base)
	if err != nil {
		return err
	}
	known, err := readState(root)
	if err != nil {
		return errors.Join(err, root.Close())
	}
	k.root, k.state = root, known
	k.news, k.told = make(chan struct{}, 1), make(chan struct{}, 1)
	return nil
}

func (e *Executor) SwitchedOff() {
	base := filepath.Join(e.settings.StateDir, baseName)
	if _, err := os.Stat(filepath.Join(base, stateName)); err != nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), stopPatience)
	defer cancel()
	ended := endLeftover(ctx, base)
	off := &keeper{base: base, logger: e.logger}
	err := errors.Join(ended, off.open())
	if off.root != nil {
		err = errors.Join(err, off.rest(), off.root.Close())
	}
	if err != nil {
		e.logger.Warn("remember that folders are turned off", "reason", reasonOf(err))
	}
}

func EndEverything(ctx context.Context, stateFolder string, logger *slog.Logger) {
	left := &keeper{base: filepath.Join(stateFolder, baseName), logger: logger}
	if _, err := os.Stat(filepath.Join(left.base, stateName)); err != nil {
		return
	}
	home, err := os.UserHomeDir()
	if err == nil {
		left.rules.home = home
		err = left.letGo(ctx)
	}
	if err != nil {
		logger.Warn("let go of the synced folders", "reason", reasonOf(err))
	}
}

func (k *keeper) close() {
	if k.root != nil {
		_ = k.root.Close()
	}
}

func (e *Executor) Watch(ctx context.Context) {
	e.keeper.keep(ctx)
}

func (e *Executor) Close() {
	e.keeper.close()
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodFoldersCheck: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			var asked nodelink.FolderCheck
			if err := json.Unmarshal(body, &asked); err != nil {
				return nil, nodelink.Errorf(nodelink.CodeInvalid, "the question for a folder is not valid")
			}
			return e.keeper.check(ctx, asked), nil
		},
		nodelink.MethodFoldersState: func(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
			states, err := e.keeper.states(ctx)
			if err != nil {
				e.logger.Warn("ask Syncthing how the folders are", "reason", reasonOf(err))
				return nil, nodelink.Errorf(nodelink.CodeUnavailable, "Syncthing does not tell how the folders are")
			}
			return states, nil
		},
		nodelink.MethodFoldersLook: func(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
			poke.Send(e.look)
			return struct{}{}, nil
		},
	}
}

func (k *keeper) check(ctx context.Context, asked nodelink.FolderCheck) nodelink.FolderPlace {
	at, err := k.rules.find(asked.Name, asked.Path)
	if err != nil {
		return nodelink.FolderPlace{FolderID: asked.FolderID, Path: asked.Path, Refusal: reasonOf(err)}
	}
	if k.overlaps(asked.FolderID, at.full) {
		return nodelink.FolderPlace{FolderID: asked.FolderID, Path: at.shown, Refusal: errOverlaps.Error()}
	}
	place, err := survey(ctx, at, k.markOf(asked.FolderID, at.full))
	place.FolderID = asked.FolderID
	if err != nil {
		place.Refusal = reasonOf(err)
	}
	return place
}

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	next := time.NewTimer(0)
	defer next.Stop()
	for {
		var wait time.Duration
		select {
		case <-ctx.Done():
			return nil
		case <-e.keeper.told:
			if e.report(ctx, hub) {
				continue
			}
			wait = askAgain
		case <-e.look:
			wait = e.ask(ctx, hub)
		case <-next.C:
			wait = e.ask(ctx, hub)
			if !e.report(ctx, hub) {
				wait = askAgain
			}
		}
		next.Reset(wait)
	}
}

func (e *Executor) ask(ctx context.Context, hub node.Caller) (wait time.Duration) {
	var wanted nodelink.FoldersWanted
	err := e.call(ctx, hub, nodelink.MethodFoldersWanted, struct{}{}, &wanted)
	switch {
	case err == nil:
		err = e.keeper.want(wanted.Folders)
	case nodelink.HasCode(err, nodelink.CodeForbidden):
		err = e.keeper.rest()
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return lookInterval
	}
	if err != nil {
		if ctx.Err() == nil {
			e.logger.Warn("ask the hub for the folders of this computer", "reason", reasonOf(err))
		}
		return askAgain
	}
	return lookInterval
}

func (e *Executor) report(ctx context.Context, hub node.Caller) bool {
	report, isKnown := e.keeper.reported()
	if !isKnown {
		return true
	}
	err := e.call(ctx, hub, nodelink.MethodFoldersReport, report, nil)
	return err == nil || nodelink.HasCode(err, nodelink.CodeForbidden) || nodelink.HasCode(err, nodelink.CodeUnknownMethod)
}

func (e *Executor) call(ctx context.Context, hub node.Caller, method string, asked, answer any) error {
	ctx, cancel := context.WithTimeout(ctx, hubCallTimeout)
	defer cancel()
	return hub.Call(ctx, method, asked, answer)
}
