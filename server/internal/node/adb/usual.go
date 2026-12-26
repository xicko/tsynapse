package adb

import (
	"context"
	"errors"
	"io/fs"
	"net/netip"
	"os"
	"path/filepath"

	"tailscale.com/net/tsaddr"
)

const (
	leftUsualServer = "phones-left-the-usual-adb-server"

	folderMode = 0o700
	markMode   = 0o600
)

func (e *Executor) leaveUsualServer(ctx context.Context) error {
	if e.isSimulated || e.settings.StateDir == "" || e.Available(ctx) != nil {
		return nil
	}
	mark := filepath.Join(e.settings.StateDir, leftUsualServer)
	if _, err := os.Stat(mark); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	devices, err := e.list(ctx, false)
	if err != nil {
		return err
	}
	for _, device := range devices {
		if at, err := netip.ParseAddrPort(device.Serial); err != nil || !tsaddr.IsTailscaleIP(at.Addr()) {
			continue
		}
		if _, err := e.controlWith(ctx, false, listTimeout, "", "disconnect", device.Serial); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(e.settings.StateDir, folderMode); err != nil {
		return err
	}
	return os.WriteFile(mark, nil, markMode)
}
