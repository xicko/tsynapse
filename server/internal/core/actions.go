package core

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const WakePatience = 3 * time.Minute

type ActionKind string

const (
	ActionWake   ActionKind = "wake"
	ActionRunJob ActionKind = "run-job"
)

type Action struct {
	Kind     ActionKind `json:"kind" enum:"wake,run-job"`
	DeviceID string     `json:"deviceId,omitempty" maxLength:"200" doc:"Only for wake: the computer that is woken"`
	JobID    string     `json:"jobId,omitempty" format:"uuid" doc:"Only for run-job: the job that runs now"`
}

type ActionTarget struct {
	Name        string
	StartsAgent bool
}

type Actions interface {
	Target(ctx context.Context, action Action) (ActionTarget, error)
	Run(ctx context.Context, action Action) (done string, err error)
}

type Waker interface {
	Wake(ctx context.Context, deviceID string) error
}

type JobStarter interface {
	Startable(ctx context.Context, jobID uuid.UUID) (ActionTarget, error)
	Start(ctx context.Context, jobID uuid.UUID) error
}
