package testphones

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/testphones/store"
)

const (
	endedByAgent   = "agent"
	endedByUnused  = "unused"
	endedBySession = "session"
	endedByOwner   = "owner"

	longestWait = nodelink.LongestCrewWait
	titleLimit  = 80

	aboutSimulated = "It is an Android that your computer simulates for you alone. It runs one app that you install, built for the processor of your computer. " +
		"It has no internet, no Play Services and so no push, no root and no lock screen. Web views stay blank, and the notification listener, work in the background, battery, sleep and speed prove nothing there. Use a real phone for those."
)

const (
	errNoPhone      = core.AgentRefusalError("You hold no phone. Take one with take_phone first.")
	errUnused       = core.AgentRefusalError("You did not use the phone for 10 minutes, so it is free for others now. Take it again with take_phone.")
	errTakenBack    = core.AgentRefusalError("The owner took the phone back. Do not go on with it, and say in your answer what is open. You can take a phone again after the owner wrote to you.")
	errNoneMarked   = core.AgentRefusalError("The owner has given no phone to agents for tests.")
	errUnknownPhone = core.AgentRefusalError("There is no phone for tests with this name. Look at list_phones.")
)

type candidate struct {
	deviceID   string
	name       string
	isOnline   bool
	restsUntil *time.Time
	use        *store.TestPhoneUse
}

func (s *Service) tidy(ctx context.Context) error {
	uses, err := s.queries.ListOpenUses(ctx)
	if err != nil {
		return fmt.Errorf("list who uses a phone for tests: %w", err)
	}
	now := s.dependencies.Now()
	for _, use := range uses {
		user, err := s.users.PhoneUser(ctx, use.SessionID)
		if err != nil && !errors.Is(err, core.ErrNotFound) {
			return err
		}
		switch {
		case err != nil || !user.IsActive:
			err = s.end(ctx, use, endedBySession)
		case now.Sub(use.UsedAt) >= longestUnused:
			err = s.endUnused(ctx, use, now)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) end(ctx context.Context, use store.TestPhoneUse, by string) error {
	ended, err := s.queries.EndUse(ctx, store.EndUseParams{ID: use.ID, Now: s.dependencies.Now(), EndedBy: by})
	return s.hasEnded(use, ended, err)
}

func (s *Service) endUnused(ctx context.Context, use store.TestPhoneUse, now time.Time) error {
	ended, err := s.queries.EndUnused(ctx, store.EndUnusedParams{ID: use.ID, Now: now, UnusedSince: now.Add(-longestUnused)})
	return s.hasEnded(use, ended, err)
}

func (s *Service) hasEnded(use store.TestPhoneUse, ended int64, err error) error {
	if err != nil {
		return fmt.Errorf("end the use of a phone: %w", err)
	}
	if ended > 0 {
		s.grips.loosen(use.ID)
		s.changed()
		s.tellEnded(use)
		if use.IsSimulated {
			go s.users.EndSimulated(context.Background(), use.ID, use.DeviceID)
		}
	}
	return nil
}

func (s *Service) tellEnded(use store.TestPhoneUse) {
	if s.ended != nil && !use.IsSimulated {
		go s.ended(context.Background(), use.SessionID, use.DeviceID)
	}
}

func (s *Service) useOf(ctx context.Context, sessionID uuid.UUID) (store.TestPhoneUse, error) {
	use, err := s.queries.FindUseOfSession(ctx, sessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return use, s.whyNone(ctx, sessionID)
	}
	if err != nil {
		return use, fmt.Errorf("find the phone of a session: %w", err)
	}
	return use, nil
}

func (s *Service) whyNone(ctx context.Context, sessionID uuid.UUID) error {
	last, err := s.queries.FindLastUse(ctx, sessionID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return errNoPhone
	case err != nil:
		return fmt.Errorf("find the last phone of a session: %w", err)
	case last.EndedBy == endedByUnused:
		return errUnused
	case last.EndedBy == endedByOwner:
		return errTakenBack
	default:
		return errNoPhone
	}
}

func (s *Service) mayTake(ctx context.Context, user core.PhoneUser) error {
	last, err := s.queries.FindLastUse(ctx, user.SessionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find the last phone of a session: %w", err)
	}
	if last.EndedBy == endedByOwner && !user.SpokenAt.After(*last.EndedAt) {
		return errTakenBack
	}
	return nil
}

func (s *Service) waitForPhone(ctx context.Context, user core.PhoneUser, asked nodelink.PhoneTakeAsk) (store.TestPhoneUse, error) {
	patience := min(max(time.Duration(asked.WaitSeconds)*time.Second, 0), longestWait)
	waiting, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	for {
		rung := s.bell.next()
		use, err := s.takeFree(ctx, user, asked.Phone)
		var busy busyPhonesError
		if !errors.As(err, &busy) {
			return use, err
		}
		select {
		case <-rung:
		case <-time.After(s.pace.lookAgain):
		case <-waiting.Done():
			if ctx.Err() != nil {
				return use, ctx.Err()
			}
			return use, core.AgentRefusalError(busy.Error())
		}
	}
}

type busyPhonesError string

func (b busyPhonesError) Error() string {
	return string(b)
}

func (s *Service) takeFree(ctx context.Context, user core.PhoneUser, wanted string) (store.TestPhoneUse, error) {
	if err := s.tidy(ctx); err != nil {
		return store.TestPhoneUse{}, err
	}
	candidates, err := s.candidates(ctx)
	if err != nil {
		return store.TestPhoneUse{}, err
	}
	if user.Simulates && (isSimulated(wanted) || wanted == "" && len(candidates) == 0) {
		return s.simulate(ctx, user)
	}
	if len(candidates) == 0 {
		return store.TestPhoneUse{}, errNoneMarked
	}
	if wanted != "" {
		candidates = slices.DeleteFunc(candidates, func(phone candidate) bool {
			return !strings.EqualFold(phone.name, strings.TrimSpace(wanted)) && phone.deviceID != wanted
		})
		if len(candidates) == 0 {
			return store.TestPhoneUse{}, errUnknownPhone
		}
	}
	for _, phone := range candidates {
		if !phone.isOnline || phone.use != nil {
			continue
		}
		use, isTaken, err := s.begin(ctx, user, phone)
		if err != nil || isTaken {
			return use, err
		}
	}
	return store.TestPhoneUse{}, busyPhonesError("No phone is free for you now.\n" + s.describeAll(ctx, candidates) + "\nCall take_phone with wait_seconds to wait for it." + orSimulated(user))
}

func (s *Service) simulate(ctx context.Context, user core.PhoneUser) (store.TestPhoneUse, error) {
	use, isBegun, err := s.beginWith(ctx, user, func(id uuid.UUID, now time.Time) (int64, error) {
		return s.queries.BeginSimulatedUse(ctx, store.BeginSimulatedUseParams{ID: id, NodeID: user.NodeID, SessionID: user.SessionID, Now: now})
	})
	if err == nil && !isBegun {
		err = errNoPhone
	}
	return use, err
}

func isSimulated(wanted string) bool {
	return strings.EqualFold(strings.TrimSpace(wanted), nodelink.SimulatedPhone)
}

func orSimulated(user core.PhoneUser) string {
	if !user.Simulates {
		return ""
	}
	return "\nOr take the phone \"" + nodelink.SimulatedPhone + "\", which is free at once. " + aboutSimulated
}

func (s *Service) begin(ctx context.Context, user core.PhoneUser, phone candidate) (store.TestPhoneUse, bool, error) {
	return s.beginWith(ctx, user, func(id uuid.UUID, now time.Time) (int64, error) {
		return s.queries.BeginUse(ctx, store.BeginUseParams{ID: id, DeviceID: phone.deviceID, SessionID: user.SessionID, Now: now})
	})
}

func (s *Service) beginWith(ctx context.Context, user core.PhoneUser, insert func(id uuid.UUID, now time.Time) (int64, error)) (store.TestPhoneUse, bool, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return store.TestPhoneUse{}, false, fmt.Errorf("name the use of a phone: %w", err)
	}
	begun, err := insert(id, s.dependencies.Now())
	if err != nil {
		return store.TestPhoneUse{}, false, fmt.Errorf("begin the use of a phone: %w", err)
	}
	if begun == 0 {
		use, err := s.queries.FindUseOfSession(ctx, user.SessionID)
		if errors.Is(err, pgx.ErrNoRows) {
			return use, false, nil
		}
		return use, err == nil, err
	}
	s.changed()
	use, err := s.useOf(ctx, user.SessionID)
	return use, err == nil, err
}

func (s *Service) candidates(ctx context.Context) ([]candidate, error) {
	rows, err := s.queries.ListTestPhones(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the phones for tests: %w", err)
	}
	uses, _, err := s.openUses(ctx)
	if err != nil {
		return nil, err
	}
	found := make([]candidate, 0, len(rows))
	for _, row := range rows {
		device, err := s.dependencies.Devices.Find(ctx, row.DeviceID)
		if errors.Is(err, core.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("find a phone for tests: %w", err)
		}
		phone := candidate{deviceID: row.DeviceID, name: device.DisplayName(), isOnline: device.Online}
		if row.RestsUntil != nil && row.RestsUntil.After(s.dependencies.Now()) {
			phone.restsUntil = row.RestsUntil
		}
		if use, isUsed := uses[row.DeviceID]; isUsed {
			phone.use = &use
		}
		found = append(found, phone)
	}
	return found, nil
}

func (s *Service) describeAll(ctx context.Context, phones []candidate) string {
	lines := make([]string, 0, len(phones))
	for _, phone := range phones {
		lines = append(lines, "- "+phone.name+": "+s.describe(ctx, phone))
	}
	return strings.Join(lines, "\n")
}

func (s *Service) describe(ctx context.Context, phone candidate) string {
	now := s.dependencies.Now()
	switch {
	case phone.use != nil:
		who := "a session"
		if user, err := s.users.PhoneUser(ctx, phone.use.SessionID); err == nil {
			who = fmt.Sprintf("the session %q on %s", shorten.To(user.Title, titleLimit), s.nameOf(ctx, user.NodeID))
		}
		return fmt.Sprintf("%s has it for %s and used it %s ago", who, spanOf(now.Sub(phone.use.BeganAt)), spanOf(now.Sub(phone.use.UsedAt)))
	case !phone.isOnline:
		return "offline"
	case phone.restsUntil != nil:
		return "the owner uses it, agents can have it in " + spanOf(phone.restsUntil.Sub(now))
	default:
		return "free"
	}
}

func (s *Service) nameOfUse(ctx context.Context, use store.TestPhoneUse) string {
	if use.IsSimulated {
		return "the simulated phone"
	}
	return s.nameOf(ctx, use.DeviceID)
}

func (s *Service) isPhoneOf(ctx context.Context, use store.TestPhoneUse, wanted string) bool {
	if use.IsSimulated {
		return isSimulated(wanted)
	}
	return wanted == use.DeviceID || strings.EqualFold(strings.TrimSpace(wanted), s.nameOf(ctx, use.DeviceID))
}

func (s *Service) nameOf(ctx context.Context, deviceID string) string {
	device, err := s.dependencies.Devices.Find(ctx, deviceID)
	if err != nil {
		return "a computer"
	}
	return device.DisplayName()
}

func spanOf(span time.Duration) string {
	switch minutes := int(span.Round(time.Minute) / time.Minute); {
	case minutes < 1:
		return "less than a minute"
	case minutes == 1:
		return "1 minute"
	default:
		return fmt.Sprintf("%d minutes", minutes)
	}
}
