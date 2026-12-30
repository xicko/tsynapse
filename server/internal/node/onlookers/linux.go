package onlookers

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	portOfRDP     = 3389
	lastPortOfVNC = 5999
)

type linux struct {
	list func(ctx context.Context) ([]connection, error)
}

func (l linux) look(ctx context.Context, _ programs) ([]nodelink.ScreenView, error) {
	open, err := l.list(ctx)
	if err != nil {
		return nil, err
	}
	var views []nodelink.ScreenView
	for _, one := range open {
		if one.from.IsLoopback() || !one.showsPictures() {
			continue
		}
		switch {
		case one.port == portOfRDP:
			views = append(views, nodelink.ScreenView{Way: nodelink.WayRemoteDesktop, From: one.from})
		case one.port >= portOfVNC && one.port <= lastPortOfVNC:
			views = append(views, nodelink.ScreenView{Way: nodelink.WayVNC, From: one.from})
		}
	}
	return views, nil
}
