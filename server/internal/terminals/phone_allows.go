package terminals

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	openConsent = "terminal.open"
	joinConsent = "terminal.join"

	needsPhoneReason = "needs-phone"
)

func (s *Service) registerJoining(api huma.API) {
	huma.Register(api, core.Operation("join-terminal", http.MethodPost, "/terminals/{terminalId}/joins", tag, "Let this device show a terminal that another device opened on another computer. A phone has to allow it", http.StatusNoContent), s.askToJoin)
}

func (p place) isOwnOf(deviceID string) bool {
	return deviceID != "" && (p.nodeID == deviceID || p.deviceID == deviceID)
}

func (s *Service) needPhoneToOpen(ctx context.Context, wanted wish) error {
	if wanted.isOwnOf(deviceOf(ctx)) {
		return nil
	}
	says := wording.Say("Open a terminal on %s", core.NameOf(ctx, s.dependencies.Devices, wanted.shownOn()))
	detail := wanted.request.Directory
	switch {
	case wanted.deviceID != "":
		says = wording.Say("Run commands on %s", core.NameOf(ctx, s.dependencies.Devices, wanted.deviceID))
		detail = nodelink.CommandLine(wanted.request.Command)
	case wanted.typed != "":
		detail = wanted.typed
	}
	return s.dependencies.Consents.Need(ctx, core.Consent{
		Kind: openConsent, Says: says, Detail: detail,
		Subject: []any{wanted.nodeID, wanted.deviceID, wanted.request.Directory, wanted.request.Command, wanted.typed, wanted.tmux},
	})
}

func (p place) shownOn() string {
	if p.deviceID != "" {
		return p.deviceID
	}
	return p.nodeID
}

func (s *Service) askToJoin(ctx context.Context, input *PathInput) (*core.Empty, error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	joined, err := s.find(ctx, owner, input.TerminalID)
	if err != nil {
		return nil, err
	}
	return nil, s.needPhoneToJoin(ctx, joined, false)
}

func (s *Service) needPhoneToJoin(ctx context.Context, joined *session, quiet bool) error {
	device, at := deviceOf(ctx), joined.terminal.place()
	if joined.isOpenTo(device) || at.isOwnOf(device) {
		return nil
	}
	err := s.dependencies.Consents.Need(ctx, core.Consent{
		Kind: joinConsent, Subject: joined.terminal.ID, Quiet: quiet,
		Says: wording.Say("Show and use an open terminal on %s", core.NameOf(ctx, s.dependencies.Devices, at.shownOn())),
	})
	if err != nil {
		return err
	}
	joined.openTo(device)
	return nil
}

func (s *Service) whyNotShown(ctx context.Context, joined *session) (reason string, err error) {
	err = s.needPhoneToJoin(ctx, joined, true)
	var refused huma.StatusError
	if errors.As(err, &refused) && refused.GetStatus() == http.StatusForbidden {
		return needsPhoneReason, nil
	}
	return "", err
}

func (s *session) isOpenTo(deviceID string) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return deviceID == s.openedBy || slices.Contains(s.openedTo, deviceID)
}

func (s *session) openTo(deviceID string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.openedTo = append(s.openedTo, deviceID)
}
