package adb

import (
	"context"
	"iter"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const attemptTimeout = 10 * time.Second

type attempt struct {
	nodeID string
	device nodelink.ADBDevice
	err    error
}

func (s *Service) attempts(ctx context.Context, nodeIDs []string, phone target) iter.Seq[attempt] {
	return func(yield func(attempt) bool) {
		for index, nodeID := range nodeIDs {
			device, err := s.connectInShare(ctx, len(nodeIDs)-index, nodeID, phone.serial)
			switch {
			case err == nil:
				s.learn(ctx, phone.deviceID, nodeID, device.State)
			case phone.pairs && obstacleTo(phone, err).weight == phoneUnpaired:
				s.learn(ctx, phone.deviceID, nodeID, stateUnauthorized)
			}
			if !yield(attempt{nodeID: nodeID, device: device, err: err}) {
				return
			}
		}
	}
}

func (s *Service) connectInShare(ctx context.Context, waiting int, nodeID, serial string) (nodelink.ADBDevice, error) {
	if deadline, limited := ctx.Deadline(); limited {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, min(attemptTimeout, clock.AwakeUntil(deadline)/time.Duration(waiting)))
		defer cancel()
	}
	return s.connectOn(ctx, nodeID, serial)
}

func (s *Service) connectOn(ctx context.Context, nodeID, serial string) (nodelink.ADBDevice, error) {
	release, err := s.connecting.acquire(ctx, nodeID+" "+serial)
	if err != nil {
		return nodelink.ADBDevice{}, err
	}
	defer release()
	var device nodelink.ADBDevice
	err = s.call(ctx, nodeID, nodelink.MethodADBConnect, nodelink.ADBConnect{Serial: serial}, &device)
	return device, err
}
