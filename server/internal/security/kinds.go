package security

import (
	"context"
	"fmt"
	"slices"
	"unicode"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/security/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	off         = "off"
	inList      = "list"
	withMessage = "message"

	mostSources  = 3
	mostMessages = 3

	harmlessFailures = 50
)

var (
	ifNotYou         = wording.Say("If that was not you, end that session and change the password or the keys there.")
	findOutWhat      = wording.Say("If that was not you, find out what tries it.")
	lookForTheTunnel = wording.Say("If that was neither your tunnel nor a program there, end that session and the tunnel (ssh -R).")
)

type kind struct {
	id        core.SecurityKind
	label     wording.Text
	atFirst   string
	aDay      int
	moreThan  int64
	countsAll bool
	leaves    func(store.SecurityEvent) string
	say       func(store.SecurityEvent) (title, detail wording.Text)
	sayAll    func([]store.SecurityEvent) (title, detail wording.Text)
}

var kinds = []kind{
	{id: core.NewDevice, label: wording.Say("A new device is in the tailnet"), atFirst: withMessage, leaves: itself, say: sayNewDevice},
	{id: core.MovedName, label: wording.Say("A known name belongs to another device"), atFirst: withMessage, leaves: itself, say: sayMovedName},
	{id: core.UnknownLogin, label: wording.Say("A login from a device that is not yours"), atFirst: withMessage, aDay: mostMessages, leaves: nobody, say: sayUnknownLogin, sayAll: sayUnknownLogins},
	{id: core.TunnelLogin, label: wording.Say("A login through a tunnel"), atFirst: withMessage, aDay: 1, leaves: nobody, say: sayTunnelLogin, sayAll: sayTunnelLogins},
	{id: core.FailedLogins, label: wording.Say("Failed logins from one address nearby"), atFirst: withMessage, aDay: mostMessages, leaves: nobody, say: sayFailedLogins, sayAll: sayAllFailedLogins(deviceOrAddress)},
	{id: core.FailedLoginsNearby, label: wording.Say("More than 50 failed logins a day nearby"), atFirst: withMessage, aDay: 1, moreThan: harmlessFailures, countsAll: true, leaves: nobody, say: sayFailedLoginsNearby, sayAll: sayAllFailedLogins(nearby)},
	{id: core.FailedLoginsOutside, label: wording.Say("Failed logins from the internet"), atFirst: inList, leaves: nobody, say: sayFailedLoginsOutside},
	{id: core.KnownLogin, label: wording.Say("A login from a device of the tailnet"), atFirst: inList, aDay: mostMessages, leaves: itsSource, say: sayKnownLogin, sayAll: sayKnownLogins},
	{id: core.ScreenWatched, label: wording.Say("Somebody watches or controls a screen"), atFirst: withMessage, aDay: mostMessages, leaves: itsSource, say: sayScreenWatched, sayAll: sayScreensWatched},
	{id: core.TerminalOpened, label: wording.Say("A terminal was opened or joined"), atFirst: inList, leaves: itsSource, say: sayTerminalOpened},
	{id: core.PhoneControlled, label: wording.Say("A phone was controlled over ADB"), atFirst: inList, leaves: itsSource, say: sayPhoneControlled},
	{id: core.AgentUsed, label: wording.Say("An agent was started or got a message"), atFirst: inList, leaves: itsSource, say: sayAgentUsed},
}

func itself(event store.SecurityEvent) string { return event.DeviceID }

func itsSource(event store.SecurityEvent) string { return event.OtherDeviceID }

func nobody(store.SecurityEvent) string { return "" }

func sentences(texts ...wording.Text) wording.Text {
	return wording.Join(texts, " ")
}

func sayNewDevice(event store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("New device: %s", event.DeviceName),
		wording.Say("It joined the tailnet. If it is not yours, remove it in the admin console of Tailscale.")
}

func sayMovedName(event store.SecurityEvent) (title, detail wording.Text) {
	before := wording.Say("Another device had this name before.")
	if event.OtherName != "" {
		before = wording.Say("The device that had this name before is called %s now.", event.OtherName)
	}
	return wording.Say("%s is another device now", event.DeviceName),
		sentences(before, wording.Say("Make sure that this one is yours before you log in to it or send it files."))
}

func sayTerminalOpened(event store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("Terminal on %s", event.DeviceName), wording.Say("Opened or joined from %s.", sourceOf(event))
}

func sayPhoneControlled(event store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("Control of %s", event.DeviceName), wording.Say("By a command, keys or its screen, from %s.", sourceOf(event))
}

func sayScreenWatched(event store.SecurityEvent) (title, detail wording.Text) {
	title = wording.Say("Screen of %s", event.DeviceName)
	if event.OtherDeviceID != "" {
		return title, cameFrom(event, sourceOf(event))
	}
	return title, sentences(cameFrom(event, strangerIn(event)), ifNotYou)
}

func sayScreensWatched(events []store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("Screen of %s, %d times", computerOf(events), countOf(events)), cameFromAll(events, deviceOrAddress)
}

func sayAgentUsed(event store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("Agent on %s", event.DeviceName), wording.Say("Started or got a message from %s.", sourceOf(event))
}

func sourceOf(event store.SecurityEvent) wording.Text {
	if event.OtherDeviceID == event.DeviceID {
		return wording.Say("the device itself")
	}
	return wording.AsIs(event.OtherName)
}

func sayKnownLogin(event store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("Login on %s", event.DeviceName), cameFrom(event, sourceOf(event))
}

func cameFrom(event store.SecurityEvent, source wording.Text) wording.Text {
	return wording.Say("%s from %s.", wayOf(event), source)
}

func sayUnknownLogin(event store.SecurityEvent) (title, detail wording.Text) {
	if event.OtherDeviceID != "" {
		return wording.Say("Login with a new key on %s", event.DeviceName),
			sentences(wording.Say("%s from %s, first time with this key.", wayOf(event), sourceOf(event)), ifNotYou)
	}
	return wording.Say("Unknown login on %s", event.DeviceName), sentences(cameFrom(event, strangerIn(event)), ifNotYou)
}

func strangerIn(event store.SecurityEvent) wording.Text {
	switch event.Address {
	case "":
		return addressIn(event)
	case furtherAddresses:
		return wording.Say("more unknown addresses, after %d in a day", mostAddresses)
	default:
		return wording.Say("%s, which is none of your devices", event.Address)
	}
}

func sayFailedLogins(event store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("Failed logins on %s", event.DeviceName),
		sentences(wording.Say("%s from %s, several times in a short while.", wayOf(event), sourceOrStranger(event)), findOutWhat)
}

func sourceOrStranger(event store.SecurityEvent) wording.Text {
	if event.OtherDeviceID != "" {
		return sourceOf(event)
	}
	return strangerIn(event)
}

func deviceOrAddress(event store.SecurityEvent) wording.Text {
	if event.OtherDeviceID != "" {
		return sourceOf(event)
	}
	return addressIn(event)
}

func isFromSeveral(event store.SecurityEvent) bool {
	return event.OtherDeviceID == "" && event.Address == ""
}

func nearby(event store.SecurityEvent) wording.Text {
	if isFromSeveral(event) {
		return wording.Say("the tailnet or the local network")
	}
	return deviceOrAddress(event)
}

func sayFailedLoginsNearby(event store.SecurityEvent) (title, detail wording.Text) {
	where := cameFrom(event, sourceOrStranger(event))
	if isFromSeveral(event) {
		where = cameFrom(event, nearby(event))
	}
	if event.Count > harmlessFailures {
		return wording.Say("Many failed logins from nearby on %s", event.DeviceName),
			sentences(where, wording.Say("More than %d a day can be guessing.", harmlessFailures), findOutWhat)
	}
	return wording.Say("A few failed logins from nearby on %s", event.DeviceName), sentences(where, wording.Say("A mistyped password looks like this."))
}

func sayFailedLoginsOutside(event store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("Failed logins from the internet on %s", event.DeviceName),
		wording.Say("%s. Usual for a computer on the internet, and harmless with keys instead of passwords. It ends when only the tailnet may connect.", wayOf(event))
}

func sayTunnelLogin(event store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("Login through a tunnel on %s", event.DeviceName), sentences(cameFrom(event, theComputerItself(event)), lookForTheTunnel)
}

func addressIn(event store.SecurityEvent) wording.Text {
	if event.Address == "" {
		return wording.Say("an unknown address")
	}
	return wording.AsIs(event.Address)
}

func theComputerItself(store.SecurityEvent) wording.Text { return wording.Say("the computer itself") }

func sayUnknownLogins(events []store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("%d unknown logins on %s", countOf(events), computerOf(events)), sentences(cameFromAll(events, deviceOrAddress), ifNotYou)
}

func sayTunnelLogins(events []store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("%d logins through a tunnel on %s", countOf(events), computerOf(events)), sentences(cameFromAll(events, theComputerItself), lookForTheTunnel)
}

func sayAllFailedLogins(source func(store.SecurityEvent) wording.Text) func([]store.SecurityEvent) (title, detail wording.Text) {
	return func(events []store.SecurityEvent) (title, detail wording.Text) {
		return wording.Say("%d failed logins on %s", countOf(events), computerOf(events)), sentences(cameFromAll(events, source), findOutWhat)
	}
}

func sayKnownLogins(events []store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("%d logins on %s", countOf(events), computerOf(events)), cameFromAll(events, sourceOf)
}

func countOf(events []store.SecurityEvent) int64 {
	var count int64
	for _, event := range events {
		count += event.Count
	}
	return count
}

func computerOf(events []store.SecurityEvent) string {
	return events[len(events)-1].DeviceName
}

func cameFromAll(events []store.SecurityEvent, source func(store.SecurityEvent) wording.Text) wording.Text {
	var sources []wording.Text
	hasUnnamed := false
	for _, event := range events {
		switch from := source(event); {
		case event.Address == furtherAddresses:
			hasUnnamed = true
		case !slices.Contains(sources, from):
			sources = append(sources, from)
		}
	}
	unseen := max(len(sources)-mostSources, 0)
	sources = sources[:len(sources)-unseen]
	switch {
	case hasUnnamed:
		sources = append(sources, wording.Say("at least %d more", unseen+1))
	case unseen > 0:
		sources = append(sources, wording.Say("%d more", unseen))
	}
	return wording.Say("From %s.", wording.Listed(sources))
}

func wayOf(event store.SecurityEvent) wording.Text {
	switch event.Service {
	case string(nodelink.LoginSSH):
		return wording.Say("Over SSH")
	case string(nodelink.LoginScreen), string(nodelink.WayScreenSharing):
		return wording.Say("Over screen sharing")
	case string(nodelink.WayVNC):
		return wording.Say("Over VNC")
	case string(nodelink.WayRemoteDesktop):
		return wording.Say("Over Remote Desktop")
	case string(nodelink.WayScrcpy):
		return wording.Say("With scrcpy")
	default:
		return wording.Say("Over the network")
	}
}

func sayTurnedOff(event store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("Now off: %s", chosenIn(event)),
		wording.Say("Turned off from %s. Turn it on again under Security if you did not want this.", event.DeviceName)
}

func sayMuted(event store.SecurityEvent) (title, detail wording.Text) {
	return wording.Say("Now muted: %s", chosenIn(event)),
		wording.Say("Changed from %s, so it is only listed now. Choose the message again under Security if you did not want this.", event.DeviceName)
}

func chosenIn(event store.SecurityEvent) wording.Text {
	known, isKnown := find(event.TurnedOff)
	if !isKnown {
		return wording.AsIs(event.TurnedOff)
	}
	return known.label.Changed(func(_ wording.Language, label string) string {
		first, size := utf8.DecodeRuneInString(label)
		return string(unicode.ToLower(first)) + label[size:]
	})
}

func say(event store.SecurityEvent) (title, detail wording.Text) {
	switch event.Kind {
	case string(core.KindTurnedOff):
		return sayTurnedOff(event)
	case string(core.KindMuted):
		return sayMuted(event)
	}
	if known, isKnown := find(event.Kind); isKnown {
		return known.say(event)
	}
	return wording.AsIs(event.DeviceName), wording.Text{}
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
