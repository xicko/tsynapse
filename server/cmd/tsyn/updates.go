package main

import (
	"context"
	"io"
	"log/slog"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/install"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/update"
	"github.com/xicko/tsynapse/server/internal/version"
)

const (
	comesWithTheApp  = "this node belongs to the desktop app and changes with it. Install the new version of the app"
	startedByHand    = "this node was started by hand and not installed, so nothing would start it again"
	installedNowhere = "this computer does not say where its programs are"
)

type identityOfProgram struct {
	release string
	builtAt int64
}

var (
	thisProgram = identityOfProgram{release: version.Current(), builtAt: version.BuiltAt()}
	updatePace  = update.UsualPace()
)

type caretaker interface {
	node.Upkeep
	Care(ctx context.Context, computer update.Computer) (leaves bool)
}

type successor interface {
	IsReady() bool
	Try(ctx context.Context) (isReplaced bool)
}

func (s nodeStart) caretaker(settings config.Node, logger *slog.Logger) (caretaker, error) {
	if s.isTrial {
		return update.NewApprentice(s.output, updatePace), nil
	}
	if settings.StopWithInput {
		return update.Never(comesWithTheApp), nil
	}
	computer, err := install.This()
	if err != nil {
		logger.Warn("tsyn cannot be updated here", "error", err)
		return update.Never(installedNowhere), nil
	}
	if s.settingsFile == "" || !computer.RunsInstalled() {
		return update.Never(startedByHand), nil
	}
	hub, err := node.NewHubRequests(settings)
	if err != nil {
		return nil, err
	}
	return update.New(update.Options{
		Release:     thisProgram.release,
		BuiltAt:     thisProgram.builtAt,
		Place:       computer.Place(),
		Arguments:   []string{"node", "--settings", s.settingsFile},
		Record:      computer.UpdateRecord(),
		Key:         settings.ReleaseKey,
		LearnedKeys: computer.LearnedKeys(),
		Off:         !settings.Update,
		Hub:         hub,
		Pace:        updatePace,
		Logger:      logger,
	}), nil
}

func (s nodeStart) helperOutput() io.Writer {
	if s.isTrial {
		return io.Discard
	}
	return s.output
}
