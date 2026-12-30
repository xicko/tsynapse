package core

import (
	"context"
	"time"

	"github.com/xicko/tsynapse/server/internal/identity"
)

type SecurityKind string

const (
	NewDevice SecurityKind = "new-device"
	MovedName SecurityKind = "moved-name"

	TerminalOpened  SecurityKind = "terminal-opened"
	PhoneControlled SecurityKind = "phone-controlled"
	AgentUsed       SecurityKind = "agent-used"
	ScreenWatched   SecurityKind = "screen-watched"

	KnownLogin   SecurityKind = "known-login"
	UnknownLogin SecurityKind = "unknown-login"
	TunnelLogin  SecurityKind = "tunnel-login"

	FailedLogins        SecurityKind = "failed-logins"
	FailedLoginsNearby  SecurityKind = "failed-logins-nearby"
	FailedLoginsOutside SecurityKind = "failed-logins-outside"

	KindTurnedOff SecurityKind = "kind-turned-off"
	KindMuted     SecurityKind = "kind-muted"
)

type SecurityEvent struct {
	Kind          SecurityKind
	DeviceID      string
	DeviceName    string
	OtherDeviceID string
	OtherName     string
	Service       string
	Address       string
	Count         int64
	FirstAt       time.Time
	At            time.Time
	TurnedOff     SecurityKind
	Quiet         bool
}

func UseOf(ctx context.Context, kind SecurityKind, deviceID string) SecurityEvent {
	caller, _ := identity.FromContext(ctx)
	return SecurityEvent{Kind: kind, DeviceID: deviceID, OtherDeviceID: caller.DeviceID}
}

type Security interface {
	Note(ctx context.Context, happened ...SecurityEvent) (isStored bool)
	NoteOnce(ctx context.Context, happened SecurityEvent) (isStored bool)
	NoteUse(ctx context.Context, kind SecurityKind, deviceID string)
}
