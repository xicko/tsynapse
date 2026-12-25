package actions

import (
	"context"
	"fmt"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
)

type Service struct {
	devices core.Devices
	waker   core.Waker
	jobs    core.JobStarter
}

func New(devices core.Devices, waker core.Waker, jobs core.JobStarter) *Service {
	return &Service{devices: devices, waker: waker, jobs: jobs}
}

func (s *Service) Target(ctx context.Context, action core.Action) (core.ActionTarget, error) {
	switch action.Kind {
	case core.ActionWake:
		if action.DeviceID == "" || action.JobID != "" {
			return core.ActionTarget{}, huma.Error422UnprocessableEntity("waking needs a deviceId and nothing else")
		}
		device, err := s.devices.Find(ctx, action.DeviceID)
		if err != nil {
			return core.ActionTarget{}, err
		}
		return core.ActionTarget{Name: device.DisplayName()}, nil
	case core.ActionRunJob:
		jobID, err := uuid.Parse(action.JobID)
		if err != nil || action.DeviceID != "" {
			return core.ActionTarget{}, huma.Error422UnprocessableEntity("running a job needs a jobId and nothing else")
		}
		return s.jobs.Startable(ctx, jobID)
	default:
		return core.ActionTarget{}, huma.Error422UnprocessableEntity(fmt.Sprintf("this hub does not know the action %q", action.Kind))
	}
}

func (s *Service) Run(ctx context.Context, action core.Action) (string, error) {
	target, err := s.Target(ctx, action)
	if err != nil {
		return "", err
	}
	if action.Kind == core.ActionWake {
		return "Waking " + target.Name, s.waker.Wake(ctx, action.DeviceID)
	}
	jobID, err := uuid.Parse(action.JobID)
	if err != nil {
		return "", fmt.Errorf("read the id of a job: %w", err)
	}
	return "Started " + target.Name, s.jobs.Start(ctx, jobID)
}
