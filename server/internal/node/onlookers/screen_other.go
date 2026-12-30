//go:build !darwin && !linux && !windows

package onlookers

import (
	"context"
	"errors"
	"log/slog"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var errUnknownSystem = errors.New("this system tells nothing about it")

type nobody struct{}

func thisScreen(*slog.Logger) source { return nobody{} }

func (nobody) look(context.Context, programs) ([]nodelink.ScreenView, error) {
	return nil, errUnknownSystem
}

func listPrograms(context.Context) ([]program, error) { return nil, errUnknownSystem }
