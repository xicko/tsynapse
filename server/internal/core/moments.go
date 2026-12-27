package core

import "context"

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
)

type Moment struct {
	Kind     MomentKind
	DeviceID string
	AppID    string
	Texts    []string
	Problem  string
	JobID    string
	IsNoNews bool
}

type TellMoment func(moment Moment)

type PhoneFollower interface {
	MayFollow(ctx context.Context, deviceID string) error
}
