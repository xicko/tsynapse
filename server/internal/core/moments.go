package core

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/wording"
)

type MomentKind string

const (
	MomentDeviceOn  MomentKind = "device-on"
	MomentDeviceOff MomentKind = "device-off"
	MomentHome      MomentKind = "home"
	MomentAway      MomentKind = "away"
	MomentMessage   MomentKind = "message"
	MomentProblem   MomentKind = "problem"
	MomentJobDone   MomentKind = "job-done"
	MomentJobFailed MomentKind = "job-failed"
	MomentAgentDone MomentKind = "agent-done"
	MomentTag       MomentKind = "tag"
)

type Moment struct {
	Kind     MomentKind
	DeviceID string
	AppID    string
	Texts    []string
	Problem  string
	JobID    string
	TagID    string
	IsNoNews bool
	IsLocked bool
}

type TellMoment func(moment Moment)

type Rules interface {
	Note(moment Moment)
	CountStartedBy(ctx context.Context, moment Moment) (int, error)
}

type Tags interface {
	NameOf(ctx context.Context, tagID string) (wording.Text, error)
	Names(ctx context.Context) ([]Named, error)
}

type PhoneFollower interface {
	MayFollow(ctx context.Context, deviceID string) error
}
