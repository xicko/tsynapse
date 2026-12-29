package wake

import (
	"context"
	"reflect"
	"slices"
	"sync"
	"time"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/clock"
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
	cards := reporter{executor: e, hub: hub}
	var reports sync.WaitGroup
	if e.system == macSystem {
		e.tryLocalNetwork(ctx)
		reports.Go(func() { e.followLocalNetwork(ctx, hub) })
	}
	reports.Go(func() { e.keepReporting(ctx, "the network cards", lookInterval, cards.report) })
	reports.Go(func() {
		e.keepReporting(ctx, "whether this computer can be woken", readInterval, func(ctx context.Context) error {
			return e.reportReadiness(ctx, hub)
		})
	})
	reports.Wait()
	return nil
}

func (e *Executor) keepReporting(ctx context.Context, what string, interval time.Duration, report func(ctx context.Context) error) {
	problem := ""
	for {
		err := report(ctx)
		if ctx.Err() != nil || nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
			return
		}
		pause := interval
		current := ""
		if err != nil {
			pause = retryInterval
			current = err.Error()
		}
		if current != "" && current != problem {
			e.logger.Warn("report "+what, "error", err)
		}
		problem = current
		if !tstime.Sleep(ctx, pause) {
			return
		}
	}
}

type reporter struct {
	executor   *Executor
	hub        node.Caller
	reported   nodelink.WakeCards
	reportedAt time.Time
}

func (r *reporter) report(ctx context.Context) error {
	looking, cancel := context.WithTimeout(ctx, lookTimeout)
	defer cancel()
	found, err := r.executor.look(looking)
	if err != nil {
		return err
	}
	current := found.report()
	if !r.reportedAt.IsZero() && clock.Since(r.reportedAt) < repeatAfter && reflect.DeepEqual(current, r.reported) {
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

func (s survey) report() nodelink.WakeCards {
	report := nodelink.WakeCards{Cards: []nodelink.WakeCard{}}
	for _, found := range s.usable() {
		report.Cards = append(report.Cards, found.report())
	}
	for _, leading := range s.outlets() {
		if network := leading.network(); !slices.Contains(report.Networks, network) {
			report.Networks = append(report.Networks, network)
		}
	}
	return report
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
