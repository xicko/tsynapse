package push

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/core"
)

type follower func(ctx context.Context, reference string, deliveries []core.Delivery)

func nobodyFollows(context.Context, string, []core.Delivery) {}

func (s *Service) TellDeliveries(follow func(ctx context.Context, reference string, deliveries []core.Delivery)) {
	s.follow = follow
}

func (c *courier) begins(ctx context.Context, outgoing message, targets []target) {
	if outgoing.Reference == "" {
		return
	}
	deliveries := make([]core.Delivery, 0, len(targets))
	for _, to := range targets {
		deliveries = append(deliveries, core.Delivery{Provider: to.provider, DeviceID: to.deviceID, State: core.DeliveryWaiting})
	}
	c.follow(ctx, outgoing.Reference, deliveries)
}

func (c *courier) ends(outgoing message, to target, state string) {
	if outgoing.Reference == "" {
		return
	}
	c.follow(context.Background(), outgoing.Reference, []core.Delivery{{Provider: to.provider, DeviceID: to.deviceID, State: state}})
}
