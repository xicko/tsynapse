package node

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	helloTimeout  = 10 * time.Second
	announceAgain = 10 * time.Second

	largestOldHello = 4 << 10
)

type announcer struct {
	node    *Node
	hub     Caller
	run     func(offer *offer)
	reports *updateReports
	disks   *diskReports
	logins  *loginReports
	views   *viewReports
	away    *awayReports
	missing *missingReports
	started []*offer
}

type standing struct {
	offered nodelink.Offer
	working []*offer
}

func (n *Node) standing() standing {
	now := standing{offered: nodelink.Offer{Capabilities: []nodelink.Capability{}}}
	for _, offer := range n.current() {
		capability := offer.capability()
		works, obstacle := offer.state()
		if works {
			now.offered.Capabilities = append(now.offered.Capabilities, capability)
			now.working = append(now.working, offer)
			continue
		}
		now.offered.Unavailable = append(now.offered.Unavailable, nodelink.Unavailable{Capability: capability, Reason: brief(obstacle)})
	}
	return now
}

func (s standing) says(other standing) bool {
	return slices.Equal(s.offered.Capabilities, other.offered.Capabilities) && slices.Equal(s.offered.Unavailable, other.offered.Unavailable)
}

func (a *announcer) keep(ctx context.Context) error {
	announced, err := a.greet(ctx)
	if err != nil {
		return err
	}
	retry := time.NewTimer(announceAgain)
	defer retry.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-a.node.news:
		case <-retry.C:
		}
		now := a.node.standing()
		if now.says(announced) {
			a.start(now.working)
			continue
		}
		err := a.call(ctx, nodelink.MethodOffer, now.offered, nil)
		switch {
		case err == nil:
			announced = now
			a.start(now.working)
		case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
			a.node.logger.Info("this hub is older and learns what is available here with the next link")
			return nil
		case ctx.Err() != nil, errors.Is(err, nodelink.ErrDisconnected):
			return err
		default:
			a.node.logger.Warn("tell the hub what is available here", "retry", announceAgain, "error", err)
			retry.Reset(announceAgain)
		}
	}
}

func (a *announcer) greet(ctx context.Context) (standing, error) {
	now := a.node.standing()
	about := a.node.about()
	hello := nodelink.Hello{
		Version:      a.node.release,
		OS:           runtime.GOOS,
		Arch:         runtime.GOARCH,
		Capabilities: now.offered.Capabilities,
		Unavailable:  now.offered.Unavailable,
		Machine:      &about,
		Update:       a.reports.first(),
	}
	if encoded, err := json.Marshal(hello); err != nil || len(encoded) > largestOldHello {
		hello.Unavailable, now.offered.Unavailable = nil, nil
		a.node.tell()
	}
	var welcome nodelink.Welcome
	if err := a.call(ctx, nodelink.MethodHello, hello, &welcome); err != nil {
		return standing{}, fmt.Errorf("greet the hub: %w", err)
	}
	ReportLinked(a.node.logger, HubOf(a.hub), hello.Capabilities)
	a.reports.begin(welcome)
	a.disks.begin()
	a.logins.begin()
	a.views.begin()
	a.away.begin()
	a.missing.begin()
	a.start(now.working)
	return now, nil
}

func (a *announcer) call(ctx context.Context, method string, parameters, result any) error {
	ctx, cancel := context.WithTimeout(ctx, helloTimeout)
	defer cancel()
	return a.hub.Call(ctx, method, parameters, result)
}

func (a *announcer) start(working []*offer) {
	for _, offer := range working {
		if !slices.Contains(a.started, offer) {
			a.started = append(a.started, offer)
			a.run(offer)
		}
	}
}
