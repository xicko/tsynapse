package security

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/security/store"
)

const (
	off         = "off"
	inList      = "list"
	withMessage = "message"
)

type kind struct {
	id      core.SecurityKind
	label   string
	atFirst string
	leaves  func(store.SecurityEvent) string
	say     func(store.SecurityEvent) (title, detail string)
}

var kinds = []kind{
	{id: core.NewDevice, label: "A new device is in the tailnet", atFirst: withMessage, leaves: itself, say: sayNewDevice},
	{id: core.MovedName, label: "A known name belongs to another device", atFirst: withMessage, leaves: itself, say: sayMovedName},
	{id: core.UnknownLogin, label: "A login from a device that is not yours", atFirst: withMessage, leaves: nobody, say: sayUnknownLogin},
	{id: core.KnownLogin, label: "A login from a device of the tailnet", atFirst: inList, leaves: itsSource, say: sayKnownLogin},
	{id: core.TerminalOpened, label: "A terminal was opened", atFirst: inList, leaves: itsSource, say: sayUse("Terminal on ", "Opened")},
	{id: core.PhoneControlled, label: "A phone was controlled over ADB", atFirst: inList, leaves: itsSource, say: sayUse("Control of ", "By a command, keys or its screen,")},
	{id: core.AgentUsed, label: "An agent was started or told something", atFirst: inList, leaves: itsSource, say: sayUse("Agent on ", "Started, or given a message or an answer,")},
}

func itself(event store.SecurityEvent) string { return event.DeviceID }

func itsSource(event store.SecurityEvent) string { return event.OtherDeviceID }

func nobody(store.SecurityEvent) string { return "" }

func sayNewDevice(event store.SecurityEvent) (title, detail string) {
	return "New device: " + event.DeviceName,
		"It joined the tailnet. If it is not yours, remove it in the admin console of Tailscale."
}

func sayMovedName(event store.SecurityEvent) (title, detail string) {
	before := "Another device had this name before."
	if event.OtherName != "" {
		before = fmt.Sprintf("The device that had this name before is called %s now.", event.OtherName)
	}
	return event.DeviceName + " is another device now",
		before + " Make sure that this one is yours before you log in to it or send it files."
}

func sayUse(title, verb string) func(store.SecurityEvent) (string, string) {
	return func(event store.SecurityEvent) (string, string) {
		return title + event.DeviceName, verb + " from " + sourceOf(event) + "."
	}
}

func sourceOf(event store.SecurityEvent) string {
	if event.OtherDeviceID == event.DeviceID {
		return "the device itself"
	}
	return event.OtherName
}

func sayKnownLogin(event store.SecurityEvent) (title, detail string) {
	return "Login on " + event.DeviceName, wayOf(event) + " from " + sourceOf(event) + "."
}

func sayUnknownLogin(event store.SecurityEvent) (title, detail string) {
	source := "an address that the computer does not name"
	if event.Address != "" {
		source = event.Address + ", which is none of your devices"
	}
	return "Unknown login on " + event.DeviceName,
		wayOf(event) + " from " + source + ". If that was not you, end that session and change the password or the keys of this computer."
}

func wayOf(event store.SecurityEvent) string {
	if event.Service == string(nodelink.LoginSSH) {
		return "Over SSH"
	}
	return "Over the network"
}

func say(event store.SecurityEvent) (title, detail string) {
	if event.Kind == string(core.KindTurnedOff) {
		return sayTurnedOff(event)
	}
	if known, isKnown := find(event.Kind); isKnown {
		return known.say(event)
	}
	return event.DeviceName, ""
}

func find(id string) (kind, bool) {
	index := slices.IndexFunc(kinds, func(known kind) bool { return string(known.id) == id })
	if index < 0 {
		return kind{}, false
	}
	return kinds[index], true
}

func (s *Service) choices(ctx context.Context) (map[core.SecurityKind]string, error) {
	stored, err := s.queries.ListChoices(ctx)
	if err != nil {
		return nil, fmt.Errorf("read which security events are wanted: %w", err)
	}
	choices := make(map[core.SecurityKind]string, len(kinds))
	for _, known := range kinds {
		choices[known.id] = known.atFirst
	}
	for _, one := range stored {
		choices[core.SecurityKind(one.Kind)] = one.Choice
	}
	return choices, nil
}
