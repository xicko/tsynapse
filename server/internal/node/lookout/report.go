package lookout

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	reportWithin = 10 * time.Second
	reportAgain  = time.Minute
)

type Hub interface {
	Call(ctx context.Context, method string, parameters, result any) error
}

func (k *Keeper) Report(ctx context.Context, hub Hub) error {
	for {
		var again <-chan time.Time
		if told := k.waitingToTell(); len(told.DeviceIDs) > 0 {
			err := report(ctx, hub, told)
			switch {
			case err == nil:
				k.wasReported(told)
			case nodelink.HasCode(err, nodelink.CodeUnknownMethod), nodelink.HasCode(err, nodelink.CodeForbidden):
				k.wasReported(told)
				return nil
			case ctx.Err() != nil, errors.Is(err, nodelink.ErrDisconnected):
				return err
			default:
				k.logger.Warn("tell the hub which phones know that it was away", "retry", reportAgain, "error", err)
				again = time.After(reportAgain)
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-k.newly:
		case <-again:
		}
	}
}

func report(ctx context.Context, hub Hub, told nodelink.LookoutTold) error {
	ctx, cancel := context.WithTimeout(ctx, reportWithin)
	defer cancel()
	return hub.Call(ctx, nodelink.MethodLookoutTold, told, nil)
}

func (k *Keeper) waitingToTell() nodelink.LookoutTold {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	return nodelink.LookoutTold{AwaySeconds: int64(max(0, k.backAt.Sub(k.lostAt)) / time.Second), DeviceIDs: slices.Clone(k.told)}
}

func (k *Keeper) wasReported(told nodelink.LookoutTold) {
	k.mutex.Lock()
	defer k.mutex.Unlock()
	k.told = slices.DeleteFunc(k.told, func(deviceID string) bool { return slices.Contains(told.DeviceIDs, deviceID) })
}
