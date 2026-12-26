package security

import (
	"context"
	"fmt"
	"slices"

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
	say     func(store.SecurityEvent) (title, detail string)
}

var kinds = []kind{
	{id: core.NewDevice, label: "A new device is in the tailnet", atFirst: withMessage, say: sayNewDevice},
	{id: core.MovedName, label: "A known name belongs to another device", atFirst: withMessage, say: sayMovedName},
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

func say(event store.SecurityEvent) (title, detail string) {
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
