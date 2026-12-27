package ownserver

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
)

const (
	statusBytes   = 4
	longestAnswer = 0xffff
)

var ErrRefused = errors.New("the adb server refused")

type Dialer interface {
	Dial(ctx context.Context) (net.Conn, error)
}

func Send(ctx context.Context, server Dialer, service string) (net.Conn, error) {
	connection, err := server.Dial(ctx)
	if err != nil {
		return nil, fmt.Errorf("reach the adb server: %w", err)
	}
	release := CloseWith(ctx, connection)
	err = Request(connection, service)
	if !release() && err == nil {
		err = ctx.Err()
	}
	if err != nil {
		_ = connection.Close()
		return nil, err
	}
	return connection, nil
}

func Ask(ctx context.Context, server Dialer, service string) (string, error) {
	connection, err := Send(ctx, server, service)
	if err != nil {
		return "", err
	}
	defer func() { _ = connection.Close() }()
	defer CloseWith(ctx, connection)()
	return ReadAnswer(connection)
}

func CloseWith(ctx context.Context, connection net.Conn) (release func() bool) {
	return context.AfterFunc(ctx, func() { _ = connection.Close() })
}

func Request(connection net.Conn, service string) error {
	if _, err := fmt.Fprintf(connection, "%04x%s", len(service), service); err != nil {
		return err
	}
	return ExpectOkay(connection)
}

func ExpectOkay(connection io.Reader) error {
	var status [statusBytes]byte
	if _, err := io.ReadFull(connection, status[:]); err != nil {
		return err
	}
	switch string(status[:]) {
	case "OKAY":
		return nil
	case "FAIL":
		reason, err := ReadAnswer(connection)
		if err != nil {
			return err
		}
		return fmt.Errorf("%w: %s", ErrRefused, reason)
	default:
		return fmt.Errorf("%w: it does not speak the protocol of adb", ErrRefused)
	}
}

func ReadAnswer(connection io.Reader) (string, error) {
	var size [statusBytes]byte
	if _, err := io.ReadFull(connection, size[:]); err != nil {
		return "", err
	}
	length, err := strconv.ParseUint(string(size[:]), 16, 32)
	if err != nil || length > longestAnswer {
		return "", fmt.Errorf("%w: its answer has no length", ErrRefused)
	}
	answer := make([]byte, length)
	if _, err := io.ReadFull(connection, answer); err != nil {
		return "", err
	}
	return string(answer), nil
}

func Reason(answer string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(answer), "\n")
	if index := strings.LastIndex(line, ": "); index >= 0 {
		return strings.TrimSpace(line[index+2:])
	}
	return "the device did not answer"
}
