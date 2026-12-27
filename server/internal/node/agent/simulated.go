package agent

import (
	"context"
	"encoding/json"
	"io"
	"path/filepath"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	simulatorInterval = 5 * time.Minute
	mostLogLines      = 500
	smallestPicture   = 200
	largestPicture    = 2400
	largestChosen     = 100 << 20
)

var (
	errBadSimulated = nodelink.Errorf(nodelink.CodeInvalid, "the request for a simulated phone is not valid")
	errChosenTooBig = nodelink.Errorf(nodelink.CodeInvalid, "this file is larger than %d MB, too much for a simulated phone", largestChosen>>20)
)

func (e *Executor) tellSimulates(ctx context.Context, hub node.Caller) {
	ticker := time.NewTicker(simulatorInterval)
	defer ticker.Stop()
	for told, isTold := false, false; ; {
		if offered := e.simulated.AreOffered(ctx); !isTold || offered != told {
			err := hub.Call(ctx, nodelink.MethodAgentSimulates, nodelink.AgentSimulates{IsOffered: offered}, nil)
			if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
				return
			}
			told, isTold = offered, err == nil
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (e *Executor) installSimulated(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	var request nodelink.AgentSimulatedInstall
	if err := json.Unmarshal(body, &request); err != nil || uuid.Validate(request.PhoneID) != nil {
		return nil, errBadSimulated
	}
	if e.find(request.SessionID) == nil {
		return nil, errNotRunning
	}
	build, err := nodelink.ReceiveBuild(ctx, stream)
	if err != nil {
		return nil, err
	}
	return e.simulated.Install(ctx, request.PhoneID, build)
}

func (e *Executor) installHere(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentSimulatedInstallHere
	if err := json.Unmarshal(body, &request); err != nil || uuid.Validate(request.PhoneID) != nil {
		return nil, errBadSimulated
	}
	build, _, err := e.buildOf(request.SessionID, request.Run, request.File)
	if err != nil {
		return nil, err
	}
	defer func() { _ = build.Close() }()
	return e.simulated.Install(ctx, request.PhoneID, build)
}

func (e *Executor) lookSimulated(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentSimulatedLook
	if err := json.Unmarshal(body, &request); err != nil || request.LongestSide < smallestPicture || request.LongestSide > largestPicture {
		return nil, errBadSimulated
	}
	return e.simulated.Look(ctx, request.PhoneID, request.LongestSide)
}

func (e *Executor) doSimulated(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentSimulatedSteps
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, errBadSimulated
	}
	return e.simulated.Do(ctx, request.PhoneID, request.Commands)
}

func (e *Executor) pickSimulated(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentSimulatedPick
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, errBadSimulated
	}
	if request.File == "" {
		return e.simulated.PickNothing(ctx, request.PhoneID)
	}
	running := e.find(request.SessionID)
	if running == nil {
		return nil, errNotRunning
	}
	chosen, err := openAllowed(slices.Concat(e.allowed(), []string{running.directory}), running.directory, request.File)
	if err != nil {
		return nil, err
	}
	defer func() { _ = chosen.Close() }()
	details, err := chosen.Stat()
	switch {
	case err != nil:
		return nil, errNoFile
	case details.Size() > largestChosen:
		return nil, errChosenTooBig
	}
	return e.simulated.Pick(ctx, request.PhoneID, filepath.Base(request.File), io.LimitReader(chosen, largestChosen))
}

func (e *Executor) permitSimulated(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentSimulatedPermit
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, errBadSimulated
	}
	return e.simulated.Permit(ctx, request.PhoneID, request.Allow)
}

func (e *Executor) logSimulated(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentSimulatedLogAsk
	if err := json.Unmarshal(body, &request); err != nil || request.Lines < 1 || request.Lines > mostLogLines {
		return nil, errBadSimulated
	}
	text, err := e.simulated.Log(ctx, request.PhoneID, request.Lines)
	return nodelink.AgentSimulatedLog{Text: text}, err
}

func (e *Executor) endSimulated(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentSimulated
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, errBadSimulated
	}
	go e.simulated.End(request.PhoneID)
	return nil, nil
}
