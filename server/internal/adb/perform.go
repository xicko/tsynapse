package adb

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	adbFailed    = 1
	daemonNotice = "* daemon"
)

var neverArrived = regexp.MustCompile(`^(?:adb(?:\.exe)?|error): device (?:'[^']*' )?(?:offline|not found)$`)

type order struct {
	arguments []string
	input     string
	finishes  bool
	isUse     bool
}

func (s *Service) perform(ctx context.Context, device target, wanted order) (string, nodelink.ADBResult, error) {
	nodeID, result, err := s.performOnce(ctx, device, wanted)
	if err == nil && isLostBefore(result) && !s.isReadyOn(ctx, nodeID, device) {
		wanted.isUse = false
		nodeID, result, err = s.performOnce(ctx, device, wanted)
	}
	saidNothing := err == nil && result.TimedOut && result.Output == ""
	if (saidNothing || core.HasProblem(err, olderNode)) && s.hasLeft(ctx, device) {
		return nodeID, result, errOffline()
	}
	return nodeID, result, err
}

func (s *Service) performOnce(ctx context.Context, device target, wanted order) (string, nodelink.ADBResult, error) {
	nodeID, err := s.ready(ctx, device)
	if err != nil {
		return "", nodelink.ADBResult{}, err
	}
	if wanted.finishes {
		ctx = context.WithoutCancel(ctx)
	}
	if wanted.isUse {
		s.dependencies.Security.NoteUse(ctx, core.PhoneControlled, device.deviceID)
		defer s.dependencies.Devices.Control(device.deviceID)()
	}
	result, err := s.execute(ctx, nodeID, device.serial, wanted.input, wanted.arguments)
	return nodeID, result, err
}

func isLostBefore(result nodelink.ADBResult) bool {
	if result.ExitCode != adbFailed {
		return false
	}
	words := result.Output
	for strings.HasPrefix(words, daemonNotice) {
		_, words, _ = strings.Cut(words, "\n")
	}
	return neverArrived.MatchString(strings.TrimSpace(words))
}

func (s *Service) isReadyOn(ctx context.Context, nodeID string, device target) bool {
	found := s.ask(ctx, nodeID, nodelink.ADBList{})
	if device.isOnCable() {
		return slices.Contains(plugsIn(found), device.plugged)
	}
	listed, isListed := found.find(device.serial)
	return isListed && listed.State == stateReady
}

func (s *Service) hasLeft(ctx context.Context, device target) bool {
	current, err := s.dependencies.Devices.Find(ctx, device.deviceID)
	return err == nil && !current.Online && !device.isOnCable()
}

func problemIn(result nodelink.ADBResult, known map[int]error, otherwise string) error {
	problem, isKnown := known[result.ExitCode]
	switch {
	case result.TimedOut:
		return core.Problem(http.StatusGatewayTimeout, unfinished, "The phone did not finish in time, so nobody knows how much of it arrived.")
	case result.ExitCode == 0:
		return nil
	case isLostBefore(result):
		return errNotReady()
	case isKnown:
		return problem
	default:
		return huma.NewError(http.StatusBadGateway, otherwise)
	}
}
