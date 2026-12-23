package files

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"time"

	"golang.org/x/net/netutil"
)

const (
	mostConnections = 64
	mostOfOneDevice = 16
	headerTimeout   = 10 * time.Second
	keepAlive       = time.Minute
	headerLimit     = 16 << 10
	closingTimeout  = 2 * time.Second
)

type door struct {
	address  netip.AddrPort
	listener net.Listener
	server   *http.Server
}

func (r *reception) openDoor(ctx context.Context, address netip.Addr) (uint16, error) {
	if r.door != nil && r.door.address.Addr() == address {
		return r.door.address.Port(), nil
	}
	r.closeDoor()
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", netip.AddrPortFrom(address, r.port).String())
	if err != nil {
		return 0, err
	}
	opened, err := netip.ParseAddrPort(listener.Addr().String())
	if err != nil {
		return 0, errors.Join(fmt.Errorf("read the address of the listener: %w", err), listener.Close())
	}
	server := &http.Server{
		Handler:           receiver{reception: r, host: opened.String()}.routes(),
		ReadHeaderTimeout: headerTimeout,
		IdleTimeout:       keepAlive,
		MaxHeaderBytes:    headerLimit,
		ErrorLog:          slog.NewLogLogger(r.logger.Handler(), slog.LevelDebug),
	}
	r.door = &door{address: opened, listener: listener, server: server}
	r.group.Go(func() {
		err := server.Serve(netutil.LimitListener(newFairListener(listener, mostOfOneDevice), mostConnections))
		if !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
			r.logger.Error("listen for files", "error", err)
		}
	})
	return opened.Port(), nil
}

func (r *reception) closeDoor() {
	if r.door == nil {
		return
	}
	server := r.door.server
	_ = r.door.listener.Close()
	r.door = nil
	r.group.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), closingTimeout)
		defer cancel()
		if server.Shutdown(ctx) != nil {
			_ = server.Close()
		}
	})
}
