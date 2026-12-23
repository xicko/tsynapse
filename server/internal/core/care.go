package core

import (
	"context"
	"errors"
)

var ErrTooEarly = errors.New("it is too early to say")

type Finding struct {
	Subject  string
	DeviceID string
	Level    int32
	Keeps    int32
	Sure     bool
	Urgent   bool
	Title    string
	Detail   string
	Action   string
	Over     string
}

type Check struct {
	Kind  string
	Label string
	Once  bool
	Look  func(ctx context.Context) ([]Finding, error)
}
