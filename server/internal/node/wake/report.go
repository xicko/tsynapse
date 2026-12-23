package wake

import (
	"context"
	"reflect"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	lookInterval  = 5 * time.Minute
	retryInterval = 30 * time.Second
	repeatAfter   = time.Hour
	lookTimeout   = 10 * time.Second
	callTimeout   = 10 * time.Second
)

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	reports := reporter{executor: e, hub: hub}
	for {
		err := reports.report(ctx)
		if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
			return nil
		}
		reports.log(ctx, err)
		pause := lookInterval
		if err != nil {
			pause = retryInterval
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(pause):
		}
	}
}

type reporter struct {
	executor   *Executor
	hub        node.Caller
	reported   nodelink.WakeCards
	reportedAt time.Time
	problem    string
}

func (r *reporter) report(ctx context.Context) error {
	looking, cancel := context.WithTimeout(ctx, lookTimeout)
	defer cancel()
	cards, err := r.executor.cards(looking)
	if err != nil {
		return err
	}
	current := nodelink.WakeCards{Cards: make([]nodelink.WakeCard, 0, len(cards))}
	for _, found := range cards {
		current.Cards = append(current.Cards, found.report())
	}
	if !r.reportedAt.IsZero() && time.Since(r.reportedAt) < repeatAfter && reflect.DeepEqual(current, r.reported) {
		return nil
	}
	calling, cancelCall := context.WithTimeout(ctx, callTimeout)
	defer cancelCall()
	if err := r.hub.Call(calling, nodelink.MethodWakeCards, current, nil); err != nil {
		return err
	}
	r.reported = current
	r.reportedAt = time.Now()
	return nil
}

func (r *reporter) log(ctx context.Context, err error) {
	if ctx.Err() != nil {
		return
	}
	problem := ""
	if err != nil {
		problem = err.Error()
	}
	if problem != "" && problem != r.problem {
		r.executor.logger.Warn("report the network cards", "error", err)
	}
	r.problem = problem
}

func (c card) report() nodelink.WakeCard {
	return nodelink.WakeCard{
		MACAddress: c.address.String(),
		Name:       c.name,
		Medium:     c.medium,
		Address:    c.networks[0].address,
		Router:     c.networks[0].router.String(),
	}
}
