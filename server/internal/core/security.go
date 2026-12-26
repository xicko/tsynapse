package core

import "context"

type SecurityKind string

const (
	NewDevice SecurityKind = "new-device"
	MovedName SecurityKind = "moved-name"
)

type SecurityEvent struct {
	Kind          SecurityKind
	DeviceID      string
	DeviceName    string
	OtherDeviceID string
	OtherName     string
}

type Security interface {
	Note(ctx context.Context, happened ...SecurityEvent) (isStored bool)
}
