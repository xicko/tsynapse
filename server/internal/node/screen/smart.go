package screen

import (
	"context"
	"errors"
	"net"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/adb/ownserver"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const answerTimeout = 10 * time.Second

type phone struct {
	server  ownserver.Dialer
	address string
	cable   string
}

func (p phone) connect(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, answerTimeout)
	defer cancel()
	if p.cable == "" {
		answer, err := p.ask(ctx, "host:connect:"+p.address)
		if err != nil {
			return p.unreachable(ctx, err)
		}
		if !strings.HasPrefix(answer, "connected to ") && !strings.HasPrefix(answer, "already connected to ") {
			return nodelink.Errorf(nodelink.CodeUnavailable, "adb could not connect: %s", lastPart(answer))
		}
	}
	waiting, err := p.send(ctx, p.waiting())
	if err != nil {
		return p.unreachable(ctx, err)
	}
	defer func() { _ = waiting.Close() }()
	if err := ownserver.ExpectOkay(waiting); err != nil {
		return p.unreachable(ctx, err)
	}
	return nil
}

func (p phone) waiting() string {
	if p.cable != "" {
		return "host-transport-id:" + p.cable + ":wait-for-any-device"
	}
	return "host-serial:" + p.address + ":wait-for-any-device"
}

func (p phone) transport() string {
	if p.cable != "" {
		return "host:transport-id:" + p.cable
	}
	return "host:transport:" + p.address
}

func (p phone) unreachable(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nodelink.Errorf(nodelink.CodeUnavailable, "adb could not connect: the device did not answer")
	}
	return err
}

func (p phone) open(ctx context.Context, service string) (net.Conn, error) {
	connection, err := p.send(ctx, p.transport())
	if err != nil {
		return nil, err
	}
	release := ownserver.CloseWith(ctx, connection)
	err = ownserver.Request(connection, service)
	if !release() && err == nil {
		err = ctx.Err()
	}
	if err != nil {
		_ = connection.Close()
		return nil, err
	}
	return connection, nil
}

func (p phone) ask(ctx context.Context, service string) (string, error) {
	connection, err := p.send(ctx, service)
	if err != nil {
		return "", err
	}
	defer func() { _ = connection.Close() }()
	defer ownserver.CloseWith(ctx, connection)()
	return ownserver.ReadAnswer(connection)
}

func (p phone) send(ctx context.Context, service string) (net.Conn, error) {
	return ownserver.Send(ctx, p.server, service)
}

func lastPart(answer string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(answer), "\n")
	if index := strings.LastIndex(line, ": "); index >= 0 {
		return strings.TrimSpace(line[index+2:])
	}
	return "the device did not answer"
}
