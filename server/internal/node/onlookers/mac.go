package onlookers

import (
	"context"
	"log/slog"
	"net/netip"
	"sync"
	"time"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	portOfVNC = 5900

	firstPause   = 10 * time.Second
	longestPause = time.Hour
)

type mac struct {
	sharingSince func() (since time.Time, isSharing bool, err error)
	list         func(ctx context.Context) ([]connection, error)
	log          followLog
	logger       *slog.Logger

	mutex sync.Mutex
	came  map[netip.Addr]bool
}

func newMac(sharingSince func() (time.Time, bool, error), list func(ctx context.Context) ([]connection, error), log followLog, logger *slog.Logger) *mac {
	return &mac{sharingSince: sharingSince, list: list, log: log, logger: logger, came: map[netip.Addr]bool{}}
}

func (m *mac) look(ctx context.Context) ([]nodelink.ScreenView, error) {
	since, isSharing, err := m.sharingSince()
	if err != nil {
		return nil, err
	}
	var open []connection
	if isSharing {
		if open, err = m.list(ctx); err != nil {
			return nil, err
		}
	}
	m.mutex.Lock()
	defer m.mutex.Unlock()
	stayed := map[netip.Addr]bool{}
	var views []nodelink.ScreenView
	for _, one := range open {
		if one.port != portOfVNC || !m.came[one.from] && !one.showsPictures() {
			continue
		}
		stayed[one.from] = true
		views = append(views, nodelink.ScreenView{Way: nodelink.WayScreenSharing, From: one.from, Since: since})
	}
	m.came = stayed
	return views, nil
}

func (m *mac) follow(ctx context.Context, soon func()) {
	for wait := firstPause; ctx.Err() == nil; {
		began := time.Now()
		err := m.log.viewers(ctx, func(address netip.Addr) {
			m.mutex.Lock()
			m.came[address] = true
			m.mutex.Unlock()
			soon()
		})
		if clock.AwakeSince(began) >= longestPause/2 {
			wait = firstPause
		}
		if err != nil && ctx.Err() == nil {
			m.logger.Info("the system log is not read, so a viewer is seen a little later", "retry", wait, "error", err)
		}
		tstime.Sleep(ctx, wait)
		wait = min(wait*2, longestPause)
	}
}
