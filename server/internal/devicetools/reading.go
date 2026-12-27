package devicetools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	readAction    = "agent.device.read_notifications"
	usuallyRead   = 10
	usuallyBackTo = 24 * time.Hour

	noneFits       = "No notification fits."
	takenOut       = "[number] and [link] stand for long numbers and links that were taken out."
	whyLeftOut     = "because they may hold a code or a secret, or come from a bank or from an app that agents may not read. The owner finds them in tsynapse."
	errBadTime     = core.AgentRefusalError("Write a time with its zone, such as 2026-01-31T18:30:00+01:00.")
	errTimeless    = core.AgentRefusalError("since has to be earlier than before.")
	errOtherPerson = core.AgentRefusalError("This device belongs to another person, so you cannot read its notifications.")
)

type shownNotification struct {
	Device string `json:"device"`
	App    string `json:"app"`
	From   string `json:"from,omitempty"`
	Chat   string `json:"chat,omitempty"`
	Text   string `json:"text,omitempty"`
	At     string `json:"at"`
}

func (s *Service) read(ctx context.Context, asked core.DeviceAsk, wanted nodelink.DeviceNotificationsAsk) (core.DeviceAnswer, error) {
	search, err := s.searchOf(wanted)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	readable, err := s.readable(ctx, asked.NodeID)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	from := "all devices"
	if strings.TrimSpace(wanted.Device) != "" {
		device, err := s.named(ctx, wanted.Device)
		if err != nil {
			return core.DeviceAnswer{}, err
		}
		if readable = slices.DeleteFunc(readable, func(other core.Device) bool { return other.ID != device.ID }); len(readable) == 0 {
			return core.DeviceAnswer{}, errOtherPerson
		}
		from = device.ID
	}
	names := map[string]string{}
	for _, device := range readable {
		names[device.ID] = core.ShortName(device.Name)
		search.DeviceIDs = append(search.DeviceIDs, device.ID)
	}
	settings, err := s.settings.Current(ctx)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	zone, err := time.LoadLocation(settings.TimeZone)
	if err != nil {
		zone = time.UTC
	}
	found, err := s.reader.ReadForAgent(ctx, search)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	shown, err := linesOf(found.Items, names, zone)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	target := fmt.Sprintf("%d texts of %s to %s", len(found.Items), from, asked.NodeID)
	if err := s.audit.Record(ctx, readAction, target, core.Succeeded); err != nil {
		return core.DeviceAnswer{}, fmt.Errorf("record that an agent reads notifications: %w", err)
	}
	return core.DeviceAnswer{Text: aboutRead(found, zone), Shown: shown}, nil
}

func (s *Service) readable(ctx context.Context, nodeID string) ([]core.Device, error) {
	computer, err := s.devices.Find(ctx, nodeID)
	if err != nil && !errors.Is(err, core.ErrNotFound) {
		return nil, fmt.Errorf("find the computer of an agent: %w", err)
	}
	known, err := s.known(ctx)
	if err != nil {
		return nil, err
	}
	owner := computer.OwnerLogin
	if owner == "" {
		owner = onlyOwner(known)
	}
	return slices.DeleteFunc(known, func(device core.Device) bool {
		return device.OwnerLogin != "" && !strings.EqualFold(device.OwnerLogin, owner)
	}), nil
}

func onlyOwner(devices []core.Device) string {
	owner := ""
	for _, device := range devices {
		switch {
		case device.OwnerLogin == "" || strings.EqualFold(device.OwnerLogin, owner):
			continue
		case owner != "":
			return ""
		}
		owner = device.OwnerLogin
	}
	return owner
}

func (s *Service) searchOf(wanted nodelink.DeviceNotificationsAsk) (core.NotificationSearch, error) {
	if wanted.Most < 0 {
		return core.NotificationSearch{}, errBadArguments
	}
	search := core.NotificationSearch{App: wanted.App, Words: wanted.Words, Most: min(wanted.Most, nodelink.MostNotificationsRead)}
	if search.Most == 0 {
		search.Most = usuallyRead
	}
	var err error
	until := s.now()
	if wanted.Before != "" {
		if search.Before, err = time.Parse(time.RFC3339, wanted.Before); err != nil {
			return core.NotificationSearch{}, errBadTime
		}
		until = search.Before
	}
	search.Since = until.Add(-usuallyBackTo)
	if wanted.Since != "" {
		if search.Since, err = time.Parse(time.RFC3339, wanted.Since); err != nil {
			return core.NotificationSearch{}, errBadTime
		}
	}
	if !search.Since.Before(until) {
		return core.NotificationSearch{}, errTimeless
	}
	return search, nil
}

func linesOf(items []core.NotificationRead, names map[string]string, zone *time.Location) (string, error) {
	var written strings.Builder
	encoder := json.NewEncoder(&written)
	encoder.SetEscapeHTML(false)
	for _, item := range items {
		if err := encoder.Encode(shownNotification{
			Device: names[item.DeviceID], App: item.App, From: item.From, Chat: item.Chat, Text: item.Text, At: item.PostedAt.In(zone).Format(time.RFC3339),
		}); err != nil {
			return "", fmt.Errorf("write a notification for an agent: %w", err)
		}
	}
	return written.String(), nil
}

func aboutRead(found core.NotificationsRead, zone *time.Location) string {
	var parts []string
	switch count := len(found.Items); count {
	case 0:
		parts = append(parts, noneFits)
	case 1:
		parts = append(parts, "1 notification. "+takenOut)
	default:
		parts = append(parts, fmt.Sprintf("%d notifications, the newest first. %s", count, takenOut))
	}
	if found.LeftOut > 0 {
		parts = append(parts, fmt.Sprintf("Left out of this time: %d, %s", found.LeftOut, whyLeftOut))
	}
	if !found.GoesOnFrom.IsZero() {
		parts = append(parts, "There are older ones. To go on, ask again with before "+found.GoesOnFrom.In(zone).Format(time.RFC3339Nano)+".")
	}
	return strings.Join(parts, " ")
}
