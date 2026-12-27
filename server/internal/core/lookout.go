package core

import (
	"context"
	"errors"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var (
	ErrNoPushKey      = errors.New("the hub has no key for push messages")
	ErrNoSealedPhones = errors.New("no phone checks who sends it a message")
)

type AccessLender interface {
	LendAccess(ctx context.Context) (nodelink.Lookout, error)
}

type SteadyComputers interface {
	IsAlwaysOn(ctx context.Context, deviceID string) (bool, error)
}
