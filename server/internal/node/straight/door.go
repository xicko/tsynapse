package straight

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"sync"
	"time"

	"golang.org/x/net/netutil"

	"github.com/xicko/tsynapse/server/internal/httperror"
)

const (
	mostConnections = 64
	mostOfOneDevice = 16
	headerTimeout   = 10 * time.Second
	keepAlive       = time.Minute
	headerLimit     = 16 << 10
	closingTimeout  = 2 * time.Second

	RestTimeout = 5 * time.Second
)

type Door struct {
	Address  netip.AddrPort
	listener net.Listener
	server   *http.Server
	running  sync.WaitGroup
}

func Open(ctx context.Context, address netip.AddrPort, handler http.Handler, logger *slog.Logger) (*Door, error) {
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", address.String())
	if err != nil {
		return nil, err
	}
	opened, err := netip.ParseAddrPort(listener.Addr().String())
	if err != nil {
		return nil, errors.Join(fmt.Errorf("read the address of the listener: %w", err), listener.Close())
	}
	door := &Door{Address: opened, listener: listener, server: &http.Server{
		Handler:           onlyAt(opened.String(), handler),
		ReadHeaderTimeout: headerTimeout,
		IdleTimeout:       keepAlive,
		MaxHeaderBytes:    headerLimit,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelDebug),
	}}
	door.running.Go(func() {
		err := door.server.Serve(netutil.LimitListener(newFairListener(listener, mostOfOneDevice), mostConnections))
		if !errors.Is(err, http.ErrServerClosed) && !errors.Is(err, net.ErrClosed) {
			logger.Error("listen for files", "error", err)
		}
	})
	return door, nil
}

func (d *Door) Close() (wait func()) {
	_ = d.listener.Close()
	d.running.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), closingTimeout)
		defer cancel()
		if d.server.Shutdown(ctx) != nil {
			_ = d.server.Close()
		}
	})
	return d.running.Wait
}

func onlyAt(host string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Host != host {
			Refuse(response, http.StatusMisdirectedRequest, "this address is not the one that was introduced")
			return
		}
		next.ServeHTTP(response, request)
	})
}

func Refuse(response http.ResponseWriter, status int, detail string) {
	_ = http.NewResponseController(response).SetReadDeadline(time.Now().Add(RestTimeout))
	response.Header().Set("Connection", "close")
	httperror.Write(response, status, detail)
}
