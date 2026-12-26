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
	reportTimeout   = 8 * time.Second
	loginsKnownFor  = 7 * 24 * time.Hour
	mostKnownLogins = 20_000
)

const mostFailures = 1_000_000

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
