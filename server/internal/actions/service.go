package actions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	messageCategory  = "rules"
	messageUsefulFor = 12 * time.Hour
)

type Service struct {
	devices core.Devices
	push    core.Push
	waker   core.Waker
	jobs    core.JobStarter
	ringer  core.Ringer
	now     func() time.Time
}

func New(dependencies core.Dependencies, waker core.Waker, jobs core.JobStarter, ringer core.Ringer) *Service {
	return &Service{devices: dependencies.Devices, push: dependencies.Push, waker: waker, jobs: jobs, ringer: ringer, now: dependencies.Now}
}

func (s *Service) Target(ctx context.Context, action core.Action) (core.ActionTarget, error) {
	if problem := misfit(action); problem != "" {
		return core.ActionTarget{}, huma.Error422UnprocessableEntity(problem)
	}
	switch action.Kind {
	case core.ActionWake, core.ActionRing:
		device, err := s.devices.Find(ctx, action.DeviceID)
		if err != nil {
			return core.ActionTarget{}, err
		}
		return core.ActionTarget{Name: device.DisplayName()}, nil
	case core.ActionRunJob:
		jobID, err := uuid.Parse(action.JobID)
		if err != nil {
			return core.ActionTarget{}, fmt.Errorf("read the id of a job: %w", err)
		}
		return s.jobs.Startable(ctx, jobID)
	default:
		return core.ActionTarget{Name: action.Text}, nil
	}
}

func misfit(action core.Action) string {
	switch action.Kind {
	case core.ActionWake:
		if action.DeviceID == "" || action != (core.Action{Kind: action.Kind, DeviceID: action.DeviceID}) {
			return "waking needs a deviceId and nothing else"
		}
	case core.ActionRunJob:
		if uuid.Validate(action.JobID) != nil || action != (core.Action{Kind: action.Kind, JobID: action.JobID}) {
			return "running a job needs a jobId and nothing else"
		}
	case core.ActionRing:
		if action.DeviceID == "" || action != (core.Action{Kind: action.Kind, DeviceID: action.DeviceID}) {
			return "ringing needs a deviceId and nothing else"
		}
	case core.ActionMessage:
		if strings.TrimSpace(action.Text) == "" || strings.ContainsRune(action.Text, 0) || action != (core.Action{Kind: action.Kind, Text: action.Text}) {
			return "a message needs a text that is not blank and nothing else"
		}
	default:
		return fmt.Sprintf("this hub does not know the action %q", action.Kind)
	}
	return ""
}

func (s *Service) Preview(ctx context.Context, action core.Action) (string, error) {
	target, err := s.Target(ctx, action)
	if err != nil {
		return "", err
	}
	switch action.Kind {
	case core.ActionWake:
		return "Wakes " + target.Name, s.waker.Wakeable(ctx, action.DeviceID)
	case core.ActionRunJob:
		return "Runs " + target.Name, nil
	case core.ActionRing:
		return "Rings " + target.Name, s.ringer.Ringable(ctx, action.DeviceID)
	default:
		return "Sends “" + target.Name + "”", nil
	}
}

func (s *Service) Run(ctx context.Context, source core.ActionSource, action core.Action) (string, error) {
	target, err := s.Target(ctx, action)
	if err != nil {
		return "", err
	}
	switch action.Kind {
	case core.ActionWake:
		return "Waking " + target.Name, s.waker.Wake(ctx, action.DeviceID)
	case core.ActionRunJob:
		return "Started " + target.Name, s.jobs.Start(ctx, uuid.MustParse(action.JobID))
	case core.ActionRing:
		return "Rang " + target.Name, s.ringer.Ring(ctx, action.DeviceID, source.Name)
	default:
		return "Sent a message", s.push.Send(ctx, core.Message{
			Title:     source.Name,
			Body:      action.Text,
			Category:  messageCategory,
			Key:       source.Key,
			Urgent:    true,
			ExpiresAt: s.now().Add(messageUsefulFor),
		})
	}
}
