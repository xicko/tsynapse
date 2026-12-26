package core

import "context"

type MomentKind string

const (
	MomentDeviceOn  MomentKind = "device-on"
	MomentDeviceOff MomentKind = "device-off"
	MomentHome      MomentKind = "home"
	MomentAway      MomentKind = "away"
)

type Moment struct {
	Kind     MomentKind
	DeviceID string
}

type TellMoment func(moment Moment)

type PhoneFollower interface {
	MayFollow(ctx context.Context, deviceID string) error
}
