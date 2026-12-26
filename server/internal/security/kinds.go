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

	mostSources  = 3
	mostMessages = 3

	harmlessFailures = 50

	ifNotYou         = " If that was not you, end that session and change the password or the keys of this computer."
	findOutWhat      = " If that was not you, find out what tries to log in there."
	lookForTheTunnel = " So nobody sees where it really came from. A tunnel such as ssh -R looks like this, and so does a program that runs there. If it was neither, end that session and look for what keeps the tunnel open."
)

type kind struct {
	id        core.SecurityKind
	label     string
	atFirst   string
	aDay      int
	moreThan  int64
	countsAll bool
	leaves    func(store.SecurityEvent) string
	say       func(store.SecurityEvent) (title, detail string)
	sayAll    func([]store.SecurityEvent) (title, detail string)
}

var kinds = []kind{
	{id: core.NewDevice, label: "A new device is in the tailnet", atFirst: withMessage, leaves: itself, say: sayNewDevice},
	{id: core.MovedName, label: "A known name belongs to another device", atFirst: withMessage, leaves: itself, say: sayMovedName},
	{id: core.UnknownLogin, label: "A login from a device that is not yours", atFirst: withMessage, aDay: mostMessages, leaves: nobody, say: sayUnknownLogin, sayAll: sayLogins("unknown logins", addressIn, ifNotYou)},
	{id: core.TunnelLogin, label: "A login through a tunnel on the computer itself", atFirst: withMessage, aDay: 1, leaves: nobody, say: sayTunnelLogin, sayAll: sayLogins("logins through a tunnel", theComputerItself, lookForTheTunnel)},
	{id: core.FailedLogins, label: "Many failed logins from one address nearby", atFirst: withMessage, aDay: mostMessages, leaves: nobody, say: sayFailedLogins, sayAll: sayLogins("failed logins", failedFrom, findOutWhat)},
	{id: core.FailedLoginsNearby, label: "More than 50 failed logins a day nearby", atFirst: withMessage, aDay: 1, moreThan: harmlessFailures, countsAll: true, leaves: nobody, say: sayFailedLoginsNearby, sayAll: sayLogins("failed logins", nearby, findOutWhat)},
	{id: core.FailedLoginsOutside, label: "Failed logins from the internet", atFirst: inList, leaves: nobody, say: sayFailedLoginsOutside},
	{id: core.KnownLogin, label: "A login from a device of the tailnet", atFirst: inList, aDay: mostMessages, leaves: itsSource, say: sayKnownLogin, sayAll: sayLogins("logins", sourceOf, "")},
	{id: core.TerminalOpened, label: "A terminal was opened or joined", atFirst: inList, leaves: itsSource, say: sayUse("Terminal on ", "Opened or joined")},
	{id: core.PhoneControlled, label: "A phone was controlled over ADB", atFirst: inList, leaves: itsSource, say: sayUse("Control of ", "By a command, keys or its screen,")},
	{id: core.AgentUsed, label: "An agent was started or told something", atFirst: inList, leaves: itsSource, say: sayUse("Agent on ", "Started, or given a message, an answer or a schedule,")},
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
	return "Unknown login on " + event.DeviceName, wayOf(event) + " from " + strangerIn(event) + "." + ifNotYou
}

func strangerIn(event store.SecurityEvent) string {
	switch event.Address {
	case "":
		return addressIn(event)
	case furtherAddresses:
		return fmt.Sprintf("more addresses that are none of your devices, after %d others within a day", mostAddresses)
	default:
		return event.Address + ", which is none of your devices"
	}
}

func sayFailedLogins(event store.SecurityEvent) (title, detail string) {
	return "Failed logins on " + event.DeviceName, wayOf(event) + " from " + sourceOrStranger(event) + ", several times in a short while." + findOutWhat
}

func sourceOrStranger(event store.SecurityEvent) string {
	if event.OtherDeviceID != "" {
		return sourceOf(event)
	}
	return strangerIn(event)
}

func failedFrom(event store.SecurityEvent) string {
	if event.OtherDeviceID != "" {
		return sourceOf(event)
	}
	return addressIn(event)
}

func isFromSeveral(event store.SecurityEvent) bool {
	return event.OtherDeviceID == "" && event.Address == ""
}

func nearby(event store.SecurityEvent) string {
	if isFromSeveral(event) {
		return "the tailnet or the local network"
	}
	return failedFrom(event)
}

func sayFailedLoginsNearby(event store.SecurityEvent) (title, detail string) {
	where := wayOf(event) + " from " + sourceOrStranger(event) + ", only a few at a time."
	if isFromSeveral(event) {
		where = wayOf(event) + " from " + nearby(event) + ", only a few from each address at a time."
	}
	if event.Count > harmlessFailures {
		return "Many failed logins from nearby on " + event.DeviceName,
			where + fmt.Sprintf(" More than %d within a day look like somebody who guesses slowly.", harmlessFailures) + findOutWhat
	}
	return "A few failed logins from nearby on " + event.DeviceName, where + " A mistyped password looks like this."
}

func sayFailedLoginsOutside(event store.SecurityEvent) (title, detail string) {
	return "Failed logins from the internet on " + event.DeviceName,
		wayOf(event) + ", also from addresses that are not certain. That is usual for a computer that the internet can reach. It is harmless with keys instead of passwords, and it ends when only the tailnet may connect."
}

func sayTunnelLogin(event store.SecurityEvent) (title, detail string) {
	return "Login through a tunnel on " + event.DeviceName, wayOf(event) + " from " + theComputerItself(event) + "." + lookForTheTunnel
}

func addressIn(event store.SecurityEvent) string {
	if event.Address == "" {
		return "an address that the computer does not name"
	}
	return event.Address
}

func theComputerItself(store.SecurityEvent) string { return "the computer itself" }

func sayLogins(what string, source func(store.SecurityEvent) string, advice string) func([]store.SecurityEvent) (string, string) {
	return func(events []store.SecurityEvent) (string, string) {
		var count, unnamed int64
		var sources []string
		hidden := "%d more"
		for _, event := range events {
			count += event.Count
			switch from := source(event); {
			case event.Address == furtherAddresses:
				hidden, unnamed = "at least %d more", 1
			case !slices.Contains(sources, from):
				sources = append(sources, from)
			}
		}
		if unseen := int64(max(len(sources)-mostSources, 0)) + unnamed; unseen > 0 {
			sources = append(sources[:min(len(sources), mostSources)], fmt.Sprintf(hidden, unseen))
		}
		return fmt.Sprintf("%d %s on %s", count, what, events[len(events)-1].DeviceName), "From " + listed(sources) + "." + advice
	}
}

func listed(names []string) string {
	last := len(names) - 1
	if last < 1 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

func wayOf(event store.SecurityEvent) string {
	if event.Service == string(nodelink.LoginSSH) {
		return "Over SSH"
	}
	return "Over the network"
}

func sayTurnedOff(event store.SecurityEvent) (title, detail string) {
	return "Not noted any more: " + chosenIn(event),
		"Turned off from " + event.DeviceName + ". Turn it on again under Security if you did not want this."
}

func sayMuted(event store.SecurityEvent) (title, detail string) {
	return "No message any more: " + chosenIn(event),
		"Changed from " + event.DeviceName + ", so it is only listed now. Choose the message again under Security if you did not want this."
}

func chosenIn(event store.SecurityEvent) string {
	known, isKnown := find(event.TurnedOff)
	if !isKnown {
		return event.TurnedOff
	}
	return strings.ToLower(known.label[:1]) + known.label[1:]
}

func say(event store.SecurityEvent) (title, detail string) {
	switch event.Kind {
	case string(core.KindTurnedOff):
		return sayTurnedOff(event)
	case string(core.KindMuted):
		return sayMuted(event)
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
