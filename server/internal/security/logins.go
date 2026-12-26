package security

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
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
			if err := s.noteLogins(ctx, nodeID, told.Logins); err != nil {
				s.dependencies.Logger.Error("note the logins of a computer", "node", nodeID, "error", err)
				return nil, nodelink.Errorf(nodelink.CodeInternal, "the logins were not stored")
			}
			return struct{}{}, nil
		},
	}
}

func (s *Service) noteLogins(ctx context.Context, nodeID string, logins []nodelink.Login) error {
	slices.SortStableFunc(logins, func(one, other nodelink.Login) int { return one.At.Compare(other.At) })
	happened := make([]core.SecurityEvent, 0, len(logins))
	for _, login := range logins {
		event, err := s.loginOn(ctx, nodeID, login)
		if err != nil {
			return err
		}
		happened = append(happened, event)
	}
	if err := s.note(ctx, happened); err != nil {
		return err
	}
	s.tellOwed(ctx)
	return nil
}

func (s *Service) loginOn(ctx context.Context, nodeID string, login nodelink.Login) (core.SecurityEvent, error) {
	event := core.SecurityEvent{Kind: core.UnknownLogin, DeviceID: nodeID, Service: string(nodelink.LoginRemote), At: login.At}
	if login.Service == nodelink.LoginSSH {
		event.Service = string(nodelink.LoginSSH)
	}
	if !login.Address.IsValid() {
		return event, nil
	}
	source, err := s.dependencies.Places.DeviceAt(ctx, login.Address, nodeID)
	switch {
	case errors.Is(err, core.ErrNotFound):
		event.Address = login.Address.String()
	case err != nil:
		return event, err
	default:
		event.Kind, event.OtherDeviceID = core.KnownLogin, source
	}
	return event, nil
}
