package node

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Upkeep interface {
	Update() nodelink.Update
	Changes() <-chan struct{}
	Linked(release nodelink.HubRelease)
	Told(release nodelink.HubRelease)
	Unlinked()
}

func (n *Node) Accompany(upkeep Upkeep) {
	n.upkeep = upkeep
}

func (n *Node) releaseChanged(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	if n.upkeep == nil {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "tsynapse on this computer does not update itself")
	}
	var release nodelink.HubRelease
	if err := json.Unmarshal(body, &release); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the release is not valid")
	}
	n.upkeep.Told(release)
	return struct{}{}, nil
}

type updateReports struct {
	upkeep  Upkeep
	hub     Caller
	logger  *slog.Logger
	greeted chan struct{}
	last    nodelink.Update
}

func (r *updateReports) first() *nodelink.Update {
	if r == nil || r.upkeep == nil {
		return nil
	}
	first := r.upkeep.Update()
	r.last = first
	return &first
}

func (r *updateReports) begin(welcome nodelink.Welcome) {
	if r == nil || r.upkeep == nil {
		return
	}
	var release nodelink.HubRelease
	if welcome.Release != nil {
		release = *welcome.Release
	}
	r.upkeep.Linked(release)
	close(r.greeted)
}

func (r *updateReports) end() {
	if r.upkeep != nil {
		r.upkeep.Unlinked()
	}
}

func (r *updateReports) keep(ctx context.Context) error {
	if r.upkeep == nil {
		return nil
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-r.greeted:
	}
	for {
		var again <-chan time.Time
		if now := r.upkeep.Update(); now != r.last {
			err := r.tell(ctx, now)
			switch {
			case err == nil:
				r.last = now
			case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
				return nil
			case ctx.Err() != nil, errors.Is(err, nodelink.ErrDisconnected):
				return err
			default:
				r.logger.Warn("tell the hub about the update", "retry", announceAgain, "error", err)
				again = time.After(announceAgain)
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-r.upkeep.Changes():
		case <-again:
		}
	}
}

func (r *updateReports) tell(ctx context.Context, now nodelink.Update) error {
	ctx, cancel := context.WithTimeout(ctx, helloTimeout)
	defer cancel()
	return r.hub.Call(ctx, nodelink.MethodUpdate, now, nil)
}

var errResting = nodelink.Errorf(nodelink.CodeUnavailable, "this computer changes to a new version of tsynapse, try again in a minute")

func (n *Node) Rest() (obstacle string) {
	obstacle, _ = n.door.shut(n.Holds)
	return obstacle
}

func (n *Node) CouldRest() (obstacle string) {
	return n.door.couldShut(n.Holds)
}

func (n *Node) Holds() (obstacle string) {
	for _, offer := range n.current() {
		if working, canHold := offer.executor.(holding); canHold && offer.isPrepared() {
			if reason := working.Holds(); reason != "" {
				return reason
			}
		}
	}
	return ""
}
