package agent

import (
	"context"
	"encoding/json"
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
)

var errBadSimulated = nodelink.Errorf(nodelink.CodeInvalid, "the request for a simulated phone is not valid")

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
