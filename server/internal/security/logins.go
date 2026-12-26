package security

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/security/store"
)

const (
	reportTimeout   = 8 * time.Second
	loginsKnownFor  = 7 * 24 * time.Hour
	mostKnownLogins = 20_000
)

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodLogins: func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			var told nodelink.Logins
			if err := json.Unmarshal(body, &told); err != nil {
				return nil, nodelink.Errorf(nodelink.CodeInvalid, "the logins are not readable")
			}
			if len(told.Logins) > nodelink.MostLogins {
				return nil, nodelink.Errorf(nodelink.CodeInvalid, "at most %d logins at once", nodelink.MostLogins)
			}
			if _, isBusy := s.reporting.LoadOrStore(nodeID, true); isBusy {
				return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the hub still notes other logins of this computer")
			}
			defer s.reporting.Delete(nodeID)
			ctx, cancel := context.WithTimeout(ctx, reportTimeout)
			defer cancel()
			if err := s.noteLogins(ctx, nodeID, told.Logins); err != nil {
				s.dependencies.Logger.Error("note the logins of a computer", "node", nodeID, "error", err)
				return nil, nodelink.Errorf(nodelink.CodeInternal, "the logins were not stored")
			}
			return struct{}{}, nil
		},
	}
}

func (s *Service) noteLogins(ctx context.Context, nodeID string, reported []nodelink.Login) error {
	logins, err := s.unknownAmong(ctx, nodeID, s.recentAmong(nodeID, reported))
	if err != nil || len(logins) == 0 {
		return err
	}
	happened := make([]core.SecurityEvent, 0, len(logins))
	for _, login := range logins {
		event, err := s.loginOn(ctx, nodeID, login)
		if err != nil {
			return err
		}
		happened = append(happened, event)
	}
	isOwed, err := s.keep(ctx, happened, func(queries *store.Queries) error {
		return s.rememberLogins(ctx, queries, nodeID, logins)
	})
	if err != nil {
		return err
	}
	if isOwed {
		s.tellOwed(ctx)
	}
	return nil
}

func (s *Service) recentAmong(nodeID string, reported []nodelink.Login) []nodelink.Login {
	oldest, tooOld := s.dependencies.Now().Add(-loginsKnownFor), 0
	recent := make([]nodelink.Login, 0, len(reported))
	for _, login := range reported {
		if !login.At.After(oldest) {
			tooOld++
			continue
		}
		login.At = login.At.UTC().Truncate(time.Microsecond)
		login.Address = login.Address.Unmap().WithZone("")
		if login.Service != nodelink.LoginSSH {
			login.Service = nodelink.LoginRemote
		}
		if !slices.Contains(recent, login) {
			recent = append(recent, login)
		}
	}
	if tooOld > 0 {
		s.dependencies.Logger.Info("logins that began too long ago are not noted", "node", nodeID, "logins", tooOld)
	}
	return recent
}

func (s *Service) unknownAmong(ctx context.Context, nodeID string, logins []nodelink.Login) ([]nodelink.Login, error) {
	if len(logins) == 0 {
		return nil, nil
	}
	known, err := s.queries.ListKnownLogins(ctx, store.ListKnownLoginsParams{DeviceID: nodeID, Ats: timesOf(logins)})
	if err != nil {
		return nil, fmt.Errorf("read which logins are noted already: %w", err)
	}
	return slices.DeleteFunc(logins, func(login nodelink.Login) bool {
		return slices.ContainsFunc(known, func(one store.ListKnownLoginsRow) bool {
			return one.At.Equal(login.At) && one.Address == addressOf(login) && one.Service == string(login.Service)
		})
	}), nil
}

func (s *Service) rememberLogins(ctx context.Context, queries *store.Queries, nodeID string, logins []nodelink.Login) error {
	kept := store.RememberLoginsParams{DeviceID: nodeID, NotedAt: s.dependencies.Now(), Ats: timesOf(logins)}
	for _, login := range logins {
		kept.Addresses = append(kept.Addresses, addressOf(login))
		kept.Services = append(kept.Services, string(login.Service))
	}
	if err := queries.RememberLogins(ctx, kept); err != nil {
		return fmt.Errorf("remember which logins are noted: %w", err)
	}
	if err := queries.ForgetLoginsBeyond(ctx, store.ForgetLoginsBeyondParams{DeviceID: nodeID, Most: mostKnownLogins}); err != nil {
		return fmt.Errorf("forget the oldest logins: %w", err)
	}
	return nil
}

func timesOf(logins []nodelink.Login) []time.Time {
	times := make([]time.Time, 0, len(logins))
	for _, login := range logins {
		times = append(times, login.At)
	}
	return times
}

func addressOf(login nodelink.Login) string {
	if !login.Address.IsValid() {
		return ""
	}
	return login.Address.String()
}

func (s *Service) loginOn(ctx context.Context, nodeID string, login nodelink.Login) (core.SecurityEvent, error) {
	event := core.SecurityEvent{Kind: core.UnknownLogin, DeviceID: nodeID, Service: string(login.Service), At: login.At}
	if !login.Address.IsValid() {
		return event, nil
	}
	source, err := s.dependencies.Places.DeviceAt(ctx, login.Address, nodeID, login.At)
	switch {
	case errors.Is(err, core.ErrNotFound):
		event.Address = addressOf(login)
	case err != nil:
		return event, err
	case source == nodeID:
		event.Kind = core.TunnelLogin
	default:
		event.Kind, event.OtherDeviceID = core.KnownLogin, source
	}
	return event, nil
}
