package security

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/core"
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
	isUse   bool
	say     func(store.SecurityEvent) (title, detail string)
}

var kinds = []kind{
	{id: core.NewDevice, label: "A new device is in the tailnet", atFirst: withMessage, say: sayNewDevice},
	{id: core.MovedName, label: "A known name belongs to another device", atFirst: withMessage, say: sayMovedName},
	{id: core.TerminalOpened, label: "A terminal was opened or joined", atFirst: inList, isUse: true, say: sayUse("Terminal on ", "Opened or joined")},
	{id: core.PhoneControlled, label: "A phone was controlled over ADB", atFirst: inList, isUse: true, say: sayUse("Control of ", "By a command, keys or its screen,")},
	{id: core.AgentUsed, label: "An agent was started or told something", atFirst: inList, isUse: true, say: sayUse("Agent on ", "Started, or given a message, an answer or a schedule,")},
}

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
		source := event.OtherName
		if event.OtherDeviceID == event.DeviceID {
			source = "the device itself"
		}
		return title + event.DeviceName, verb + " from " + source + "."
	}
}

func sayTurnedOff(event store.SecurityEvent) (title, detail string) {
	about := event.TurnedOff
	if known, isKnown := find(event.TurnedOff); isKnown {
		about = strings.ToLower(known.label[:1]) + known.label[1:]
	}
	return "Not noted any more: " + about,
		"Turned off from " + event.DeviceName + ". Turn it on again under Security if you did not want this."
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
