package onlookers

import (
	"context"
	"log/slog"

	"github.com/xicko/tsynapse/server/internal/node/wts"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type windowsSession struct{}

func thisScreen(*slog.Logger) source { return windowsSession{} }

func (windowsSession) look(context.Context) ([]nodelink.ScreenView, error) {
	guest, isRemote, err := wts.GuestOf(wts.OwnSession)
	if err != nil || !isRemote {
		return nil, err
	}
	return []nodelink.ScreenView{{Way: nodelink.WayRemoteDesktop, From: plain(guest.Address), Since: guest.Since}}, nil
}
