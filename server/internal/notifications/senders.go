package notifications

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	senderWorks        = "ok"
	senderOff          = "off"
	senderHasNoAccess  = "no-access"
	senderReaderFailed = "reader-failed"

	tellAfter          = 15 * time.Minute
	tellInterval       = time.Minute
	rememberLeftOutFor = 14 * 24 * time.Hour

	mirrorKey = "mirror:"
)

var problemTexts = map[string]wording.Text{
	senderHasNoAccess:  wording.Say("Its notifications no longer reach the hub. Notification access is off."),
	senderReaderFailed: wording.Say("Its notifications no longer reach the hub. The system does not hand them over."),
}

type senderReport struct {
	state        string
	leftOut      int64
	waitingSince *time.Time
	codesHidden  bool
}

func (r senderReport) settledState() string {
	if _, isProblem := problemTexts[r.state]; isProblem {
		return r.state
	}
	return senderWorks
}

func (r *settlement) reportSender(ctx context.Context, queries *store.Queries, leftOutBefore int64) error {
	report := r.batch.report
	sender, err := queries.LockNotificationSender(ctx, r.deviceID)
	isNew := errors.Is(err, pgx.ErrNoRows)
	if err != nil && !isNew {
		return fmt.Errorf("read what a device said about its notifications: %w", err)
	}
	state := report.settledState()
	if isNew && state != senderWorks && len(r.batch.items) == 0 {
		return nil
	}
	hasNewState := isNew || sender.State != state
	r.senderChanged = hasNewState || sender.CodesHidden != report.codesHidden
	if hasNewState {
		sender.State, sender.StateSince = state, r.now
	}
	if state == senderWorks {
		sender.ToldAt = nil
	}
	if added := report.leftOut - leftOutBefore; added > 0 {
		r.senderChanged = true
		if sender.LastLeftOutAt == nil || r.now.Sub(*sender.LastLeftOutAt) > rememberLeftOutFor {
			sender.LeftOut, sender.LeftOutSince = 0, &r.now
		}
		sender.LeftOut += added
		sender.LastLeftOutAt = &r.now
	}
	sender.Waiting, sender.WaitingSince = int64(r.batch.remaining), nil
	if report.waitingSince != nil && r.batch.remaining > 0 {
		since := hubTime(*report.waitingSince, r.batch.sentAt, r.now)
		sender.WaitingSince = &since
	}
	if r.lastShownAt.After(valueOf(sender.LastShownAt)) {
		sender.LastShownAt = &r.lastShownAt
	}
	if err := queries.SaveNotificationSender(ctx, store.SaveNotificationSenderParams{
		DeviceID:      r.deviceID,
		State:         sender.State,
		StateSince:    sender.StateSince,
		ToldAt:        sender.ToldAt,
		Waiting:       sender.Waiting,
		WaitingSince:  sender.WaitingSince,
		LeftOut:       sender.LeftOut,
		LeftOutSince:  sender.LeftOutSince,
		LastLeftOutAt: sender.LastLeftOutAt,
		LastShownAt:   sender.LastShownAt,
		LastHeardAt:   r.now,
		CodesHidden:   report.codesHidden,
	}); err != nil {
		return fmt.Errorf("keep what a device said about its notifications: %w", err)
	}
	return nil
}

func valueOf(at *time.Time) time.Time {
	if at == nil {
		return time.Time{}
	}
	return *at
}

func (s *Service) listSenders(ctx context.Context, _ *struct{}) (*core.Output[NotificationSenderList], error) {
	devices, err := s.devices.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the devices that send notifications: %w", err)
	}
	senders, err := s.queries.ListNotificationSenders(ctx)
	if err != nil {
		return nil, fmt.Errorf("list what devices said about their notifications: %w", err)
	}
	listed := NotificationSenderList{Items: []NotificationSender{}}
	for _, sender := range senders {
		index := slices.IndexFunc(devices, func(device core.Device) bool { return device.ID == sender.DeviceID })
		if index < 0 {
			continue
		}
		if devices[index].Online && s.isSwitchedOff(sender) {
			sender.State = senderOff
		}
		listed.Items = append(listed.Items, s.toSender(sender))
	}
	return &core.Output[NotificationSenderList]{Body: listed}, nil
}

func (s *Service) isSwitchedOff(sender store.NotificationSender) bool {
	return sender.State == senderReaderFailed &&
		!slices.Contains(s.nodes.WithCapability(nodelink.CapabilityNotifications), sender.DeviceID)
}

func (s *Service) toSender(sender store.NotificationSender) NotificationSender {
	listed := NotificationSender{
		DeviceID:     sender.DeviceID,
		State:        sender.State,
		StateSince:   sender.StateSince,
		Waiting:      sender.Waiting,
		WaitingSince: sender.WaitingSince,
		LastShownAt:  sender.LastShownAt,
		LastHeardAt:  sender.LastHeardAt,
		CodesHidden:  sender.CodesHidden && sender.State == senderWorks,
	}
	if sender.LastLeftOutAt != nil && s.now().Sub(*sender.LastLeftOutAt) <= rememberLeftOutFor {
		listed.LeftOut, listed.LeftOutSince = sender.LeftOut, sender.LeftOutSince
	}
	return listed
}

func (s *Service) tellAboutSilentSenders(ctx context.Context) error {
	silent, err := s.queries.ListSilentSenders(ctx, store.ListSilentSendersParams{
		States: []string{senderHasNoAccess, senderReaderFailed}, SilentBefore: s.now().Add(-tellAfter),
	})
	if err != nil {
		return fmt.Errorf("look for devices that stopped sending: %w", err)
	}
	for _, sender := range silent {
		if s.isSwitchedOff(sender) {
			continue
		}
		if err := s.tellAbout(ctx, sender); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) tellAbout(ctx context.Context, sender store.NotificationSender) error {
	device, err := s.devices.Find(ctx, sender.DeviceID)
	if errors.Is(err, core.ErrNotFound) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find a device that stopped sending: %w", err)
	}
	settings, err := s.settings.Current(ctx)
	if err != nil {
		return fmt.Errorf("check whether alerts are on: %w", err)
	}
	if settings.AlertsEnabled && device.AlertsEnabled {
		message := core.Message{
			Title:      wording.AsIs(device.DisplayName()),
			Body:       problemTexts[sender.State],
			Category:   core.CategoryDevices,
			Key:        mirrorKey + device.ID,
			OnlyPushed: true,
			Data:       map[string]string{"deviceId": device.ID},
		}
		if err := s.push.Send(ctx, message); err != nil {
			return fmt.Errorf("tell that a device stopped sending: %w", err)
		}
	}
	if err := s.queries.MarkSenderTold(ctx, store.MarkSenderToldParams{ToldAt: s.now(), DeviceID: device.ID}); err != nil {
		return fmt.Errorf("remember that the owner knows about a silent device: %w", err)
	}
	return nil
}

func (s *Service) publishSender(deviceID string) {
	s.events.Publish(events.DeviceUpdated, events.DeviceData{DeviceID: deviceID})
}
