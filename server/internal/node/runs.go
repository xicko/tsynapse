package node

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type runs struct {
	ctx    context.Context
	group  *errgroup.Group
	hub    Caller
	logger *slog.Logger

	mutex    sync.Mutex
	restarts map[nodelink.Capability]context.CancelFunc
}

func (r *runs) start(offer *offer) {
	r.group.Go(func() error {
		var err error
		ran := make(chan struct{})
		if !offer.do(func() {
			defer close(ran)
			err = r.repeat(offer)
		}) {
			return nil
		}
		<-ran
		return err
	})
}

func (r *runs) repeat(offer *offer) error {
	for offer.life.Err() == nil {
		ctx, restart := context.WithCancel(r.ctx)
		r.remember(offer.capability(), restart)
		spare := context.AfterFunc(offer.life, restart)
		err := offer.executor.Run(ctx, r.hub)
		wantsRestart := ctx.Err() != nil && r.ctx.Err() == nil
		spare()
		restart()
		if !wantsRestart {
			return err
		}
	}
	return nil
}

func (r *runs) remember(capability nodelink.Capability, restart context.CancelFunc) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.restarts[capability] = restart
}

func (r *runs) trustChanged(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var changed nodelink.TrustChanged
	if err := json.Unmarshal(body, &changed); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the change is not valid")
	}
	r.logger.Info("the hub changed what it uses here", "capabilities", changed.Capabilities)
	r.mutex.Lock()
	defer r.mutex.Unlock()
	for _, capability := range changed.Capabilities {
		if restart, runs := r.restarts[capability]; runs {
			restart()
		}
	}
	return struct{}{}, nil
}
