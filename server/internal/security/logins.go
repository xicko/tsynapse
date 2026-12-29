package security

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/security/store"
)

const (
	reportTimeout     = 8 * time.Second
	loginsKnownFor    = 7 * 24 * time.Hour
	mostKnownLogins   = 20_000
	mostKnownFailures = 1_000
	mostFailures      = 1_000_000

	failedMark = "-failed"
	nearbyMark = "nearby"
)

var (
	loginServices   = []string{string(nodelink.LoginSSH), string(nodelink.LoginRemote), string(nodelink.LoginScreen)}
	failureServices = []string{string(nodelink.LoginSSH) + failedMark, string(nodelink.LoginRemote) + failedMark, string(nodelink.LoginScreen) + failedMark}
)

type attempt struct {
	at       time.Time
	address  netip.Addr
	service  string
	failures int64
	since    time.Time
	isFew    bool
	key      string
	firstOf  string
}

func (a attempt) source() string {
	if a.isFew {
		return nearbyMark
	}
	return a.from()
}

func (a attempt) from() string {
	if !a.address.IsValid() {
		return ""
	}
	return a.address.String()
}

func (a attempt) knownAs() string {
	if a.failures > 0 {
		return a.service + failedMark
	}
	return a.service
}

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodLogins: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			var told nodelink.Logins
			if err := json.Unmarshal(body, &told); err != nil {
				return nil, nodelink.Errorf(nodelink.CodeInvalid, "the logins are not readable")
			}
			if len(told.Logins) > nodelink.MostLogins || len(told.Failed) > nodelink.MostLogins {
				return nil, nodelink.Errorf(nodelink.CodeInvalid, "at most %d logins at once", nodelink.MostLogins)
			}
			if _, isBusy := s.reporting.LoadOrStore(nodeID, true); isBusy {
				return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the hub still notes other logins of this computer")
			}
			defer s.reporting.Delete(nodeID)
			s.see(nodeID, told.Sees)
			ctx, cancel := context.WithTimeout(ctx, reportTimeout)
			defer cancel()
			if err := s.keepKeys(ctx, nodeID, told.Keys); err != nil {
				s.dependencies.Logger.Error("note the keys of a computer", "node", nodeID, "error", err)
				return nil, nodelink.Errorf(nodelink.CodeInternal, "the keys were not stored")
			}
			if err := s.noteLogins(ctx, nodeID, told); err != nil {
				s.dependencies.Logger.Error("note the logins of a computer", "node", nodeID, "error", err)
				return nil, nodelink.Errorf(nodelink.CodeInternal, "the logins were not stored")
			}
			return struct{}{}, nil
		},
	}
}

func (s *Service) see(nodeID string, sees nodelink.LoginSight) {
	s.seeing.Lock()
	before, isKnown := s.sights[nodeID]
	s.sights[nodeID] = sees
	s.seeing.Unlock()
	if !isKnown || before != sees {
		s.publish()
	}
}

func (s *Service) noteLogins(ctx context.Context, nodeID string, told nodelink.Logins) error {
	attempts, err := s.unknownAmong(ctx, nodeID, s.recentIn(nodeID, told))
	if err != nil || len(attempts) == 0 {
		return err
	}
	happened := make([]core.SecurityEvent, 0, len(attempts))
	for index := range attempts {
		event, err := s.eventOf(ctx, nodeID, &attempts[index])
		if err != nil {
			return err
		}
		happened = append(happened, event)
	}
	isOwed, err := s.keep(ctx, happened, func(queries *store.Queries) error {
		return s.remember(ctx, queries, nodeID, attempts)
	})
	if err != nil {
		return err
	}
	if isOwed {
		s.tellOwed(ctx)
	}
	return nil
}

func (s *Service) recentIn(nodeID string, told nodelink.Logins) []attempt {
	reported := make([]attempt, 0, len(told.Logins)+len(told.Failed))
	for _, login := range told.Logins {
		reported = append(reported, attempt{at: login.At, address: login.Address, service: string(login.Service), key: login.Key})
	}
	for _, failed := range told.Failed {
		reported = append(reported, attempt{
			at:       failed.LastAt,
			address:  failed.Address,
			service:  string(failed.Service),
			failures: min(max(failed.Count, 1), mostFailures),
			since:    clock.Later(failed.FirstAt, failed.LastAt.Add(-nodelink.LongestFailures)),
			isFew:    failed.Few,
		})
	}
	oldest, tooOld := s.dependencies.Now().Add(-loginsKnownFor), 0
	recent := make([]attempt, 0, len(reported))
	for _, made := range reported {
		if !made.at.After(oldest) {
			tooOld++
			continue
		}
		made.at = made.at.UTC().Truncate(time.Microsecond)
		made.address = made.address.Unmap().WithZone("")
		if !slices.Contains(loginServices, made.service) {
			made.service = string(nodelink.LoginRemote)
		}
		if !slices.ContainsFunc(recent, made.isSame) {
			recent = append(recent, made)
		}
	}
	if tooOld > 0 {
		s.dependencies.Logger.Info("logins that began too long ago are not noted", "node", nodeID, "logins", tooOld)
	}
	return recent
}

func (a attempt) isSame(other attempt) bool {
	return a.at.Equal(other.at) && a.source() == other.source() && a.knownAs() == other.knownAs()
}

func (s *Service) unknownAmong(ctx context.Context, nodeID string, attempts []attempt) ([]attempt, error) {
	if len(attempts) == 0 {
		return nil, nil
	}
	known, err := s.queries.ListKnownLogins(ctx, store.ListKnownLoginsParams{DeviceID: nodeID, Ats: timesOf(attempts)})
	if err != nil {
		return nil, fmt.Errorf("read which logins are noted already: %w", err)
	}
	return slices.DeleteFunc(attempts, func(made attempt) bool {
		return slices.ContainsFunc(known, func(one store.ListKnownLoginsRow) bool {
			return one.At.Equal(made.at) && one.Address == made.source() && one.Service == made.knownAs()
		})
	}), nil
}

func (s *Service) remember(ctx context.Context, queries *store.Queries, nodeID string, attempts []attempt) error {
	kept := store.RememberLoginsParams{DeviceID: nodeID, NotedAt: s.dependencies.Now(), Ats: timesOf(attempts)}
	for _, made := range attempts {
		kept.Addresses = append(kept.Addresses, made.source())
		kept.Services = append(kept.Services, made.knownAs())
	}
	if err := queries.RememberLogins(ctx, kept); err != nil {
		return fmt.Errorf("remember which logins are noted: %w", err)
	}
	for _, made := range attempts {
		if made.firstOf == "" {
			continue
		}
		if err := queries.MarkKeyUsed(ctx, store.MarkKeyUsedParams{DeviceID: made.firstOf, Fingerprint: made.key, UsedAt: made.at}); err != nil {
			return fmt.Errorf("remember that a key was used: %w", err)
		}
	}
	for _, beyond := range []store.ForgetLoginsBeyondParams{
		{DeviceID: nodeID, Services: loginServices, Most: mostKnownLogins},
		{DeviceID: nodeID, Services: failureServices, Most: mostKnownFailures},
	} {
		if err := queries.ForgetLoginsBeyond(ctx, beyond); err != nil {
			return fmt.Errorf("forget the oldest logins: %w", err)
		}
	}
	return nil
}

func timesOf(attempts []attempt) []time.Time {
	times := make([]time.Time, 0, len(attempts))
	for _, made := range attempts {
		times = append(times, made.at)
	}
	return times
}

func (s *Service) eventOf(ctx context.Context, nodeID string, made *attempt) (core.SecurityEvent, error) {
	event := core.SecurityEvent{DeviceID: nodeID, Service: made.service, At: made.at, Count: made.failures, FirstAt: made.since}
	if made.failures > 0 && !made.isFew && !made.address.IsValid() {
		event.Kind = core.FailedLoginsOutside
		return event, nil
	}
	var source string
	if made.address.IsValid() {
		var err error
		source, err = s.dependencies.Places.DeviceAt(ctx, made.address, nodeID, made.at)
		if err != nil && !errors.Is(err, core.ErrNotFound) {
			return event, err
		}
	}
	if source == "" {
		holder, err := s.holderOf(ctx, *made)
		if err != nil {
			return event, err
		}
		if source = holder.deviceID; holder.isFirst {
			made.firstOf = source
		}
	}
	switch {
	case made.isFew:
		event.Kind, event.OtherDeviceID = core.FailedLoginsNearby, source
	case made.failures > 0:
		event.Kind, event.OtherDeviceID = core.FailedLogins, source
	case source == nodeID:
		event.Kind = core.TunnelLogin
		return event, nil
	case made.firstOf != "":
		event.Kind, event.OtherDeviceID = core.UnknownLogin, source
	case source != "":
		event.Kind, event.OtherDeviceID = core.KnownLogin, source
	default:
		event.Kind = core.UnknownLogin
	}
	if source == "" {
		event.Address = made.from()
	}
	return event, nil
}
