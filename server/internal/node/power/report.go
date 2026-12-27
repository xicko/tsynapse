package power

import (
	"context"
	"reflect"
	"time"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	lookInterval  = time.Minute
	retryInterval = 10 * time.Second
	lookTimeout   = 10 * time.Second
)

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	var told *nodelink.PowerOffer
	for {
		pause := lookInterval
		if current := e.look(ctx); told == nil || !reflect.DeepEqual(current, *told) {
			err := e.tell(ctx, hub, current)
			switch {
			case err == nil:
				told = &current
			case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
				return nil
			case ctx.Err() == nil:
				e.logger.Warn("tell the hub what can be done with the power", "error", err)
				pause = retryInterval
			}
		}
		if !tstime.Sleep(ctx, pause) {
			return nil
		}
	}
}

func (e *Executor) look(ctx context.Context) nodelink.PowerOffer {
	ctx, cancel := context.WithTimeout(ctx, lookTimeout)
	defer cancel()
	return e.computer.Look(ctx)
}

func (e *Executor) tell(ctx context.Context, hub node.Caller, offer nodelink.PowerOffer) error {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	return hub.Call(ctx, nodelink.MethodPowerOffer, offer, nil)
}
