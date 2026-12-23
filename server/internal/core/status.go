package core

import "time"

type LinkedComputer struct {
	DeviceID string
	Name     string
	Version  string
	IsLinked bool
}

type WayState string

const (
	WayUnknown WayState = "unknown"
	WayWorks   WayState = "works"
	WayFails   WayState = "fails"
	WayRefused WayState = "refused"
)

type PushWay struct {
	Name     string
	State    WayState
	WorkedAt time.Time
}
