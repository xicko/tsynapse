package terminal

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/xicko/tsynapse/server/internal/node/comeback"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (e *Executor) FollowRestarts(before *comeback.Keeper) { e.before.Store(before) }

func (e *Executor) notBack() (nodelink.NotBackList, error) {
	before := e.before.Load()
	if before == nil {
		return nodelink.NotBackList{}, nodelink.Errorf(nodelink.CodeUnavailable, "this computer does not note what runs on it")
	}
	missing := before.Missing()
	told := nodelink.NotBackList{Since: missing.Since.UTC(), Items: make([]nodelink.NotBackThing, 0, len(missing.Things))}
	for _, one := range missing.Things {
		thing := nodelink.NotBackThing{ID: one.ID(), Kind: string(one.Kind), Name: one.Name, Port: one.Port, CanStart: before.CanStart(one)}
		for _, window := range one.Windows {
			thing.Windows = append(thing.Windows, window.Name)
		}
		told.Items = append(told.Items, thing)
	}
	return told, nil
}

func (e *Executor) chooseNotBack(ctx context.Context, body json.RawMessage, choose func(ctx context.Context, before *comeback.Keeper, id string) error) error {
	var choice nodelink.NotBackChoice
	if err := json.Unmarshal(body, &choice); err != nil || choice.ID == "" {
		return nodelink.Errorf(nodelink.CodeInvalid, "the choice is not valid")
	}
	before := e.before.Load()
	if before == nil {
		return nodelink.Errorf(nodelink.CodeUnavailable, "this computer does not note what runs on it")
	}
	err := choose(ctx, before, choice.ID)
	switch {
	case errors.Is(err, comeback.ErrNotMissing):
		return nodelink.Errorf(nodelink.CodeNotFound, "this runs again, or nobody misses it any more")
	case errors.Is(err, comeback.ErrCannotStart):
		return nodelink.Errorf(nodelink.CodeForbidden, "this cannot be started from here")
	case err != nil:
		e.logger.Error("start what did not come back", "error", err)
		return nodelink.Errorf(nodelink.CodeUnavailable, "it did not start. Look at it on the computer")
	}
	return nil
}
