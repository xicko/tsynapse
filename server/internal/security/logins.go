package security

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"slices"
	"time"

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
	loginServices   = []string{string(nodelink.LoginSSH), string(nodelink.LoginRemote)}
	failureServices = []string{string(nodelink.LoginSSH) + failedMark, string(nodelink.LoginRemote) + failedMark}
)

type attempt struct {
	at       time.Time
	address  netip.Addr
	service  string
	failures int64
	since    time.Time
	isFew    bool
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
			s.see(nodeID, told.Sees)
			if err := s.noteLogins(ctx, nodeID, told); err != nil {
				s.dependencies.Logger.Error("note the logins of a computer", "node", nodeID, "error", err)
				return nil, nodelink.Errorf(nodelink.CodeInternal, "the logins were not stored")
			}
			return struct{}{}, nil
		},
	}
}

func (s *Service) noteLogins(ctx context.Context, nodeID string, told nodelink.Logins) error {
	happened := make([]core.SecurityEvent, 0, len(told.Logins)+len(told.Failed))
	for _, login := range told.Logins {
		event, err := s.loginOn(ctx, nodeID, login)
		if err != nil {
			return err
		}
		happened = append(happened, event)
	}
	for _, failed := range told.Failed {
		event, err := s.failedOn(ctx, nodeID, failed)
		if err != nil {
			return err
		}
		happened = append(happened, event)
	}
	if len(happened) == 0 {
		return nil
	}
	slices.SortStableFunc(happened, func(one, other core.SecurityEvent) int { return one.At.Compare(other.At) })
	if err := s.note(ctx, happened); err != nil {
		return err
	}
	if isOwed {
		s.tellOwed(ctx)
	}
	return nil
}

func (s *Service) loginOn(ctx context.Context, nodeID string, login nodelink.Login) (core.SecurityEvent, error) {
	event := core.SecurityEvent{Kind: core.UnknownLogin, DeviceID: nodeID, Service: serviceOf(login.Service), At: login.At}
	if !login.Address.IsValid() {
		return event, nil
	}
	if err := s.addSource(ctx, &event, login.Address); err != nil {
		return event, err
	}
	if event.OtherDeviceID != "" {
		event.Kind = core.KnownLogin
	}
	return event, nil
}

func (s *Service) failedOn(ctx context.Context, nodeID string, failed nodelink.FailedLogins) (core.SecurityEvent, error) {
	event := core.SecurityEvent{
		Kind:     core.FailedLoginsOutside,
		DeviceID: nodeID,
		Service:  serviceOf(failed.Service),
		Count:    min(max(failed.Count, 1), mostFailures),
		FirstAt:  failed.FirstAt,
		At:       failed.LastAt,
	}
	if !failed.Address.IsValid() {
		return event, nil
	}
	event.Kind = core.FailedLogins
	return event, s.addSource(ctx, &event, failed.Address)
}

func (s *Service) addSource(ctx context.Context, event *core.SecurityEvent, address netip.Addr) error {
	source, err := s.dependencies.Places.DeviceAt(ctx, address, event.DeviceID)
	if errors.Is(err, core.ErrNotFound) {
		event.Address = address.String()
		return nil
	}
	event.OtherDeviceID = source
	return err
}

func serviceOf(service nodelink.LoginService) string {
	if service == nodelink.LoginSSH {
		return string(nodelink.LoginSSH)
	}
	return string(nodelink.LoginRemote)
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
	for _, made := range attempts {
		event, err := s.eventOf(ctx, nodeID, made)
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
		reported = append(reported, attempt{at: login.At, address: login.Address, service: string(login.Service)})
	}
	for _, failed := range told.Failed {
		reported = append(reported, attempt{
			at:       failed.LastAt,
			address:  failed.Address,
			service:  string(failed.Service),
			failures: min(max(failed.Count, 1), mostFailures),
			since:    later(failed.FirstAt, failed.LastAt.Add(-nodelink.LongestFailures)),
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

func later(one, other time.Time) time.Time {
	if one.After(other) {
		return one
	}
	return other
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

func (s *Service) eventOf(ctx context.Context, nodeID string, made attempt) (core.SecurityEvent, error) {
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
	switch {
	case made.isFew:
		event.Kind, event.OtherDeviceID = core.FailedLoginsNearby, source
	case made.failures > 0:
		event.Kind, event.OtherDeviceID = core.FailedLogins, source
	case source == nodeID:
		event.Kind = core.TunnelLogin
		return event, nil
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
