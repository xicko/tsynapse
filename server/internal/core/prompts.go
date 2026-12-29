package core

import (
	"context"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/identity"
)

type ScheduledPrompt struct {
	RunID uuid.UUID
	Maker identity.Caller
	Text  string
	Title string

	SessionID string
	Begun     bool

	NodeID         string
	Provider       string
	Directory      string
	Model          string
	Effort         string
	ApprovalPolicy string
	WorktreeFrom   string
	PlanFirst      bool

	BegunBy string
}

type CheckedPrompt struct {
	About          string
	ApprovalPolicy string
}

type PromptState string

const (
	PromptWaits    PromptState = "waits"
	PromptWorks    PromptState = "works"
	PromptFinished PromptState = "finished"
	PromptFailed   PromptState = "failed"
	PromptDropped  PromptState = "dropped"
)

type PromptProgress struct {
	State     PromptState
	SessionID string
	Reason    string
	Sent      bool
	Away      bool
	NodeID    string
	Gone      bool
}

type RefusedPromptError struct {
	Field  string
	Reason string
}

func (r *RefusedPromptError) Error() string {
	return r.Field + ": " + r.Reason
}

type AgentPrompts interface {
	CheckPrompt(ctx context.Context, wanted ScheduledPrompt) (CheckedPrompt, error)
	NeedPhoneToSchedule(ctx context.Context, wanted ScheduledPrompt) error
	DeliverPrompt(ctx context.Context, wanted ScheduledPrompt) (PromptProgress, error)
	CallOffPrompt(ctx context.Context, runID uuid.UUID, reason string) (calledOff bool, err error)
	PromptsMoved() <-chan struct{}
	NotePlanned(ctx context.Context, wanted ScheduledPrompt)
	ComputerOf(ctx context.Context, wanted ScheduledPrompt) (nodeID string, err error)
}

type JobWaker interface {
	WakeForPrompt(ctx context.Context, deviceID string) error
	WakeForCommand(ctx context.Context, deviceID string) error
}
