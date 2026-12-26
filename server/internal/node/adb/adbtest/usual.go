package adbtest

import (
	"context"
	"fmt"
	"io"
	"net"
	"sync"

	"github.com/xicko/tsynapse/server/internal/node/adb/ownserver"
)

func (p *Phone) StartUsualServer(version string) (address string, stop func()) {
	p.t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		p.t.Fatal(err)
	}
	return listener.Addr().String(), p.answerOn(listener, version)
}

func (p *Phone) answerOn(listener net.Listener, version string) (stop func()) {
	ctx, end := context.WithCancel(context.Background())
	var answering sync.WaitGroup
	answering.Go(func() {
		for {
			connection, err := listener.Accept()
			if err != nil {
				return
			}
			answering.Go(func() { p.answer(ctx, connection, version) })
		}
	})
	stop = sync.OnceFunc(func() {
		end()
		_ = listener.Close()
		answering.Wait()
	})
	p.t.Cleanup(stop)
	return stop
}

func (p *Phone) answer(ctx context.Context, connection net.Conn, version string) {
	defer func() { _ = connection.Close() }()
	defer ownserver.CloseWith(ctx, connection)()
	service, err := ownserver.ReadAnswer(connection)
	if err != nil {
		return
	}
	switch service {
	case "host:track-devices":
		_, _ = io.WriteString(connection, "OKAY")
		_, _ = io.Copy(io.Discard, connection)
	case "host:version":
		_, _ = fmt.Fprintf(connection, "OKAY%04x%s", len(version), version)
	case "host:devices-l":
		listed := p.Read("cables")
		_, _ = fmt.Fprintf(connection, "OKAY%04x%s", len(listed), listed)
	}
}
