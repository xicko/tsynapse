package comeback

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/tmux"
)

const startsWithin = 20 * time.Second

var (
	ErrNotMissing  = errors.New("this is not missing any more")
	ErrCannotStart = errors.New("this cannot be started from here")
)

type starter func(ctx context.Context, one Thing) error

func (k *Keeper) CanStart(one Thing) bool {
	return one.Kind == Tmux || (one.Kind == Service && mayStart(one))
}

func (k *Keeper) StartAgain(ctx context.Context, id string) error {
	missing := k.Missing().Things
	place := slices.IndexFunc(missing, func(one Thing) bool { return one.ID() == id })
	if place < 0 {
		return ErrNotMissing
	}
	one := missing[place]
	if !k.CanStart(one) {
		return ErrCannotStart
	}
	starting, cancel := context.WithTimeout(ctx, startsWithin)
	defer cancel()
	if err := k.starters[one.Kind](starting, one); err != nil {
		return err
	}
	_ = k.look(ctx)
	return nil
}

func startSession(ctx context.Context, one Thing) error {
	return openSession(ctx, tmux.OfTheOwner(), one)
}

func openSession(ctx context.Context, server tmux.Server, one Thing) error {
	places := []tmux.Place{{}}
	if len(one.Windows) > 0 {
		places = places[:0]
		for _, window := range one.Windows {
			places = append(places, tmux.Place{Window: window.Name, Folder: window.Folder})
		}
	}
	return server.Open(ctx, one.Name, places)
}
