package files

import (
	"cmp"
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/files/store"
	"github.com/xicko/tsynapse/server/internal/gathering"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	undeliveredLifetime  = 30 * 24 * time.Hour
	fetchingLifetime     = 7 * 24 * time.Hour
	noticePeriod         = 24 * time.Hour
	settleUndelivered    = 2 * time.Minute
	undeliveredUsefulFor = 7 * 24 * time.Hour
	expiringKeyPrefix    = "expiring:"
	expiredKeyPrefix     = "undelivered:"
	unknownDevice        = "the device"
)

var undeliveredPace = gathering.Pace{Longest: 10 * time.Minute, Keep: time.Hour}

type undeliveredFiles struct {
	recipient string
	count     int
	names     []string
	first     string
	problem   string
	latest    time.Time
	told      bool
}

func isUndelivered(file store.File) bool {
	return file.RecipientID != nil && file.CompletedAt != nil && file.DeliveredAt == nil
}

func isWaitingForCaller(ctx context.Context, file store.File) bool {
	caller, found := identity.FromContext(ctx)
	return found && isUndelivered(file) && *file.RecipientID == caller.DeviceID
}

func (s *Service) keepWhileFetched(ctx context.Context, file store.File) error {
	if !isWaitingForCaller(ctx, file) {
		return nil
	}
	_, err := s.queries.ExtendWaiting(ctx, store.ExtendWaitingParams{
		ID:          file.ID,
		RecipientID: *file.RecipientID,
		Soonest:     s.dependencies.Now().Add(fetchingLifetime),
	})
	if err != nil {
		return fmt.Errorf("keep a file while its device takes it: %w", err)
	}
	return nil
}

func (s *Service) warnUndelivered(ctx context.Context, now time.Time) error {
	warned, err := s.queries.WarnUndelivered(ctx, store.WarnUndeliveredParams{Now: now, Soonest: now.Add(noticePeriod)})
	if err != nil {
		return fmt.Errorf("find files that were not delivered: %w", err)
	}
	s.tellUndelivered(ctx, s.expiring, warned)
	return nil
}

func (s *Service) tellUndelivered(ctx context.Context, told *gathering.Gatherer[undeliveredFiles], files []store.File) {
	waited := map[string][]store.File{}
	for _, file := range files {
		if isUndelivered(file) {
			waited[*file.RecipientID] = append(waited[*file.RecipientID], file)
		}
	}
	for recipientID, group := range waited {
		recipient := s.nameOf(ctx, recipientID)
		told.Add(recipientID, func(tally *undeliveredFiles) time.Duration {
			tally.recipient = recipient
			for _, file := range group {
				tally.add(file)
			}
			if tally.told {
				return settleUndelivered
			}
			return 0
		})
	}
}

func (s *Service) nameOf(ctx context.Context, deviceID string) string {
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	if err != nil {
		return unknownDevice
	}
	return cmp.Or(device.DisplayName(), unknownDevice)
}

func (u *undeliveredFiles) add(file store.File) {
	u.count++
	if len(u.names) < namedInPush {
		u.names = append(u.names, file.Name)
	}
	if u.count == 1 {
		u.first = file.ID.String()
		if file.DeliveryProblem != nil {
			u.problem = *file.DeliveryProblem
		}
	}
	if file.ExpiresAt != nil && file.ExpiresAt.After(u.latest) {
		u.latest = *file.ExpiresAt
	}
}

func (s *Service) sendExpiring(recipientID string, tally *undeliveredFiles) {
	message := tally.expiring()
	message.Key = expiringKeyPrefix + recipientID
	message.EndsAt = tally.latest
	s.sendUndelivered(recipientID, tally, message)
}

func (s *Service) sendExpired(recipientID string, tally *undeliveredFiles) {
	message := tally.expired()
	message.Key = expiredKeyPrefix + recipientID
	message.ExpiresAt = s.dependencies.Now().Add(undeliveredUsefulFor)
	s.sendUndelivered(recipientID, tally, message)
}

func (s *Service) sendUndelivered(recipientID string, tally *undeliveredFiles, message core.Message) {
	ctx, cancel := context.WithTimeout(context.Background(), tellTimeout)
	defer cancel()
	message.Category = core.CategoryFiles
	message.OnlyPushed = true
	message.Quiet = tally.told
	tally.told = true
	if err := s.dependencies.Push.Send(ctx, message); err != nil {
		s.dependencies.Logger.Error("tell about files that were not delivered", "device", recipientID, "files", tally.count, "error", err)
	}
}

func (u *undeliveredFiles) expiring() core.Message {
	if u.count == 1 {
		return core.Message{
			Title: wording.Say("A file still waits for %s", u.recipient),
			Body:  u.because(wording.Say("%s is deleted from the hub in a day, unless %s takes it before.", u.names[0], u.recipient)),
			Data:  map[string]string{"fileId": u.first},
		}
	}
	return core.Message{
		Title: wording.Say("%d files still wait for %s", u.count, u.recipient),
		Body:  wording.Say("%s are deleted from the hub in a day, unless %s takes them before.", listed(u.names, u.count), u.recipient),
	}
}

func (u *undeliveredFiles) expired() core.Message {
	if u.count == 1 {
		return core.Message{
			Title: wording.Say("A file never reached %s", u.recipient),
			Body:  u.because(wording.Say("%s was deleted from the hub, because its time was over.", u.names[0])),
		}
	}
	return core.Message{
		Title: wording.Say("%d files never reached %s", u.count, u.recipient),
		Body:  wording.Say("%s were deleted from the hub, because their time was over.", listed(u.names, u.count)),
	}
}

func (u *undeliveredFiles) because(told wording.Text) wording.Text {
	if u.problem == "" {
		return told
	}
	return wording.Say("%s %s could not take it: %s.", told, u.recipient, u.problem)
}
