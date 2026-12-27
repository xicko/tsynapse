package vitals

import (
	"context"
	"net/http"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	startAgainAction  = "device.start-again"
	startAgainTimeout = 30 * time.Second
)

func (s *Service) listNotBack(ctx context.Context, input *vitalsInput) (*core.Output[NotBackList], error) {
	if err := s.requireOwner(ctx, input.DeviceID, onlyOwner); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	var told nodelink.NotBackList
	err := s.nodes.Call(ctx, input.DeviceID, nodelink.MethodNotBackList, struct{}{}, &told)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, core.Problem(http.StatusConflict, problemTooOld, "tsynapse on this computer is too old to note what runs there")
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	list := NotBackList{Items: make([]NotBackThing, 0, len(told.Items))}
	if !told.Since.IsZero() {
		list.RestartedAt = &told.Since
	}
	for _, one := range told.Items[:min(len(told.Items), nodelink.MostNotBack)] {
		name := shortName(one.Name)
		if name == "" || len(one.ID) > nodelink.LongestNotBack {
			continue
		}
		thing := NotBackThing{ID: one.ID, Kind: one.Kind, Name: name, CanStart: one.CanStart, Windows: make([]string, 0, len(one.Windows))}
		if one.Port > 0 {
			port := int(one.Port)
			thing.Port = &port
		}
		for _, window := range one.Windows {
			thing.Windows = append(thing.Windows, shortName(window))
		}
		list.Items = append(list.Items, thing)
	}
	return &core.Output[NotBackList]{Body: list}, nil
}

func (s *Service) startAgain(ctx context.Context, input *notBackInput) (*core.Empty, error) {
	if err := s.requireOwner(ctx, input.DeviceID, onlyOwner); err != nil {
		return nil, err
	}
	ctx = context.WithoutCancel(ctx)
	err := s.chooseNotBack(ctx, nodelink.MethodStartAgain, input)
	outcome := core.Succeeded
	if err != nil {
		outcome = core.Failed
	}
	if auditErr := s.audit.Record(ctx, startAgainAction, input.DeviceID, outcome); auditErr != nil {
		s.logger.Error("record what was started again", "device", input.DeviceID, "error", auditErr)
	}
	return &core.Empty{}, err
}

func (s *Service) leaveOff(ctx context.Context, input *notBackInput) (*core.Empty, error) {
	if err := s.requireOwner(ctx, input.DeviceID, onlyOwner); err != nil {
		return nil, err
	}
	return &core.Empty{}, s.chooseNotBack(ctx, nodelink.MethodLeaveOff, input)
}

func (s *Service) chooseNotBack(ctx context.Context, method string, input *notBackInput) error {
	ctx, cancel := context.WithTimeout(ctx, startAgainTimeout)
	defer cancel()
	return core.NodeError(s.nodes.Call(ctx, input.DeviceID, method, nodelink.NotBackChoice{ID: input.Body.ID}, nil))
}
