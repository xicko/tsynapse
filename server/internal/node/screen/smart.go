package screen

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	statusBytes   = 4
	longestAnswer = 0xffff
	answerTimeout = 10 * time.Second
)

var errServerRefused = errors.New("the adb server refused")

type Server interface {
	Dial(ctx context.Context) (net.Conn, error)
}

type phone struct {
	server Server
	serial string
}

func (p phone) connect(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, answerTimeout)
	defer cancel()
	answer, err := p.ask(ctx, "host:connect:"+p.serial)
	if err != nil {
		return p.unreachable(ctx, err)
	}
	if !strings.HasPrefix(answer, "connected to ") && !strings.HasPrefix(answer, "already connected to ") {
		return nodelink.Errorf(nodelink.CodeUnavailable, "adb could not connect: %s", lastPart(answer))
	}
	waiting, err := p.send(ctx, "host-serial:"+p.serial+":wait-for-any-device")
	if err != nil {
		return p.unreachable(ctx, err)
	}
	defer func() { _ = waiting.Close() }()
	if err := expectOkay(waiting); err != nil {
		return p.unreachable(ctx, err)
	}
	return nil
}

func (p phone) unreachable(ctx context.Context, err error) error {
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return nodelink.Errorf(nodelink.CodeUnavailable, "adb could not connect: the device did not answer")
	}
	return err
}

func (p phone) open(ctx context.Context, service string) (net.Conn, error) {
	connection, err := p.send(ctx, "host:transport:"+p.serial)
	if err != nil {
		return nil, err
	}
	release := closeWith(ctx, connection)
	err = request(connection, service)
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
	defer closeWith(ctx, connection)()
	return readAnswer(connection)
}

func (p phone) send(ctx context.Context, service string) (net.Conn, error) {
	return send(ctx, p.server, service)
}

func send(ctx context.Context, server Server, service string) (net.Conn, error) {
	connection, err := server.Dial(ctx)
	if err != nil {
		return nil, fmt.Errorf("reach the adb server: %w", err)
	}
	release := closeWith(ctx, connection)
	err = request(connection, service)
	if !release() && err == nil {
		err = ctx.Err()
	}
	if err != nil {
		_ = connection.Close()
		return nil, err
	}
	return connection, nil
}

func closeWith(ctx context.Context, connection net.Conn) (release func() bool) {
	return context.AfterFunc(ctx, func() { _ = connection.Close() })
}

func request(connection net.Conn, service string) error {
	if _, err := fmt.Fprintf(connection, "%04x%s", len(service), service); err != nil {
		return err
	}
	return expectOkay(connection)
}

func expectOkay(connection io.Reader) error {
	var status [statusBytes]byte
	if _, err := io.ReadFull(connection, status[:]); err != nil {
		return err
	}
	switch string(status[:]) {
	case "OKAY":
		return nil
	case "FAIL":
		reason, err := readAnswer(connection)
		if err != nil {
			return err
		}
		return fmt.Errorf("%w: %s", errServerRefused, reason)
	default:
		return fmt.Errorf("%w: it does not speak the protocol of adb", errServerRefused)
	}
}

func readAnswer(connection io.Reader) (string, error) {
	var size [statusBytes]byte
	if _, err := io.ReadFull(connection, size[:]); err != nil {
		return "", err
	}
	length, err := strconv.ParseUint(string(size[:]), 16, 32)
	if err != nil || length > longestAnswer {
		return "", fmt.Errorf("%w: its answer has no length", errServerRefused)
	}
	answer := make([]byte, length)
	if _, err := io.ReadFull(connection, answer); err != nil {
		return "", err
	}
	return string(answer), nil
}

func lastPart(answer string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(answer), "\n")
	if index := strings.LastIndex(line, ": "); index >= 0 {
		return strings.TrimSpace(line[index+2:])
	}
	return "the device did not answer"
}
