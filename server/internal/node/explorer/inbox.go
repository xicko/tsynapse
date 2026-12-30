package explorer

import (
	"context"
	"crypto/rand"
	"errors"
	"path/filepath"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/files"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var errOff = errors.New("the explorer is off")

type Inbox interface {
	Folder() (path string, isOpen bool)
	Wish(senderID string, keys []string, to nodelink.ExplorerSpot)
	Resume()
}

func (e *Executor) TakeFrom(inbox Inbox) {
	e.inbox = inbox
}

func (e *Executor) expectFiles(ctx context.Context, asked nodelink.ExplorerExpected) (any, error) {
	if asked.SenderID == "" || len(asked.Keys) == 0 || len(asked.Keys) > nodelink.MostExplorerExpected {
		return nil, errInvalid
	}
	received, isOpen := "", false
	if e.inbox != nil {
		received, isOpen = e.inbox.Folder()
	}
	if !isOpen {
		return nil, errNoInbox
	}
	if err := e.takes(ctx, asked.To); err != nil {
		return nil, err
	}
	if _, err := through(ctx, nodelink.ExplorerSpot{}, diskPatience, func() (string, error) {
		spot, err := e.computer.spotOf(ctx, received)
		if err != nil {
			return "", err
		}
		at, full, err := e.computer.locate(ctx, spot)
		if err != nil {
			return "", err
		}
		return e.computer.follow(at, full)
	}); errors.Is(err, errGuarded) {
		return nil, guardedInbox(received)
	} else if err != nil {
		return nil, err
	}
	e.inbox.Wish(asked.SenderID, asked.Keys, asked.To)
	return struct{}{}, nil
}

func guardedInbox(folder string) error {
	return nodelink.Errorf(nodelink.CodeExplorerDenied, "files arrive in %s first, and macOS protects that folder. Allow full disk access for tsyn in the settings of that Mac first", filepath.Base(folder))
}

func (e *Executor) takes(ctx context.Context, to nodelink.ExplorerSpot) error {
	if isServer(to.PlaceID) {
		_, err := onServer(ctx, e.book, to, func(far remote) (farSpot, error) { return far.folderAt(to) })
		return err
	}
	_, err := through(ctx, to, diskPatience, func() (string, error) {
		real, err := e.computer.target(ctx, to)
		if err == nil && !mayWrite(real) {
			err = errDenied
		}
		return real, err
	})
	return err
}

func (c computer) spotOf(ctx context.Context, full string) (nodelink.ExplorerSpot, error) {
	for _, one := range c.places(ctx) {
		inside, err := filepath.Rel(one.root, full)
		if err != nil || !filepath.IsLocal(inside) {
			continue
		}
		if inside == "." {
			return nodelink.ExplorerSpot{PlaceID: one.id}, nil
		}
		parts := strings.Split(filepath.ToSlash(inside), "/")
		for index, part := range parts {
			parts[index] = nodelink.ShownExplorerName(part)
		}
		return nodelink.ExplorerSpot{PlaceID: one.id, Path: strings.Join(parts, "/")}, nil
	}
	return nodelink.ExplorerSpot{}, errGone
}

func (e *Executor) Carries() bool {
	return e.isOn.Load()
}

func (e *Executor) Carry(ctx context.Context, came []files.Came, to nodelink.ExplorerSpot) error {
	if !e.Carries() {
		return errOff
	}
	items, err := through(ctx, nodelink.ExplorerSpot{}, diskPatience, func() ([]chosen, error) {
		spots := make([]nodelink.ExplorerSpot, len(came))
		for index, one := range came {
			spot, err := e.computer.spotOf(ctx, one.Path)
			if err != nil {
				return nil, err
			}
			spots[index] = spot
		}
		return e.computer.choose(ctx, spots), nil
	})
	if err != nil {
		return err
	}
	for index, one := range came {
		items[index].As = one.As
	}
	_, err = e.jobs.add(nodelink.ExplorerNewJob{Key: rand.Text(), Kind: jobMove, To: &to, WhenThere: thereBoth}, items, nil)
	return err
}
