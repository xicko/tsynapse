package node

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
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
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "this node does not update itself")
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

var errResting = nodelink.Errorf(nodelink.CodeUnavailable, "this computer changes to a new version of tsyn, try again in a minute")

type door struct {
	mutex  sync.Mutex
	inside int
	closed bool
}

func (d *door) enter() bool {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if d.closed {
		return false
	}
	d.inside++
	return true
}

func (d *door) leave() {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.inside--
}

func (d *door) close(holds func() string) string {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if reason := holds(); reason != "" {
		return reason
	}
	if d.inside > 0 {
		return "the hub uses this computer"
	}
	d.closed = true
	return ""
}

func (n *Node) Rest() (obstacle string) {
	return n.door.close(n.holds)
}

func (n *Node) holds() string {
	for _, offer := range n.current() {
		if working, canHold := offer.executor.(holding); canHold && offer.isPrepared() {
			if reason := working.Holds(); reason != "" {
				return reason
			}
		}
	}
	return ""
}
