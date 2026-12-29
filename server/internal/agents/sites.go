package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"net/url"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	openSiteAction = "agent.site"
	siteTimeout    = 10 * time.Second
	mostSites      = 20
	sameComputer   = "localhost"
)

var (
	errCannotShowSites = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "show what an agent runs"))
	errNoSiteAddress   = huma.Error503ServiceUnavailable("this computer has no address on the tailnet now")
	errOddSiteAddress  = errors.New("the computer named an address that is not its own")
)

func (s *Service) runningSites(ctx context.Context, sessionID uuid.UUID, deviceID string) ([]AgentSite, error) {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	found := []AgentSite{}
	if !isActive(session.State) || !s.isLinked(session.NodeID) {
		return found, nil
	}
	var listed nodelink.AgentSites
	err = s.call(ctx, siteTimeout, session.NodeID, nodelink.MethodAgentSites, nodelink.AgentSitesAsk{SessionID: sessionID.String(), DeviceID: deviceID}, &listed)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) || isAway(err) {
		return found, nil
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	for _, site := range listed.Sites[:min(len(listed.Sites), mostSites)] {
		found = append(found, AgentSite{Port: site.Port, IsOpen: site.IsOpen})
	}
	return found, nil
}

func (s *Service) viewOfSite(ctx context.Context, sessionID uuid.UUID, deviceID string, port uint16, path string) (string, error) {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return "", err
	}
	wanted := nodelink.AgentSiteOpen{SessionID: sessionID.String(), Port: port, Path: storable(path), DeviceID: deviceID}
	if deviceID != session.NodeID {
		computer, err := s.devices.Find(ctx, session.NodeID)
		if err != nil && !errors.Is(err, core.ErrNotFound) {
			return "", fmt.Errorf("find the computer of a session: %w", err)
		}
		if !computer.Address.IsValid() {
			return "", errNoSiteAddress
		}
		wanted.Address = computer.Address
	}
	var opened nodelink.AgentSiteOpened
	err = s.call(ctx, siteTimeout, session.NodeID, nodelink.MethodAgentOpenSite, wanted, &opened)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return "", errCannotShowSites
	}
	if err != nil {
		return "", core.NodeError(err)
	}
	if !isAt(opened.Address, wanted.Address) {
		return "", errOddSiteAddress
	}
	return opened.Address, nil
}

func isAt(written string, computer netip.Addr) bool {
	address, err := url.Parse(written)
	if err != nil || address.Scheme != "http" || address.User != nil || address.Port() == "" {
		return false
	}
	if !computer.IsValid() {
		return address.Hostname() == sameComputer
	}
	named, err := netip.ParseAddr(address.Hostname())
	return err == nil && named == computer
}

func (s *Service) CloseSitesOf(ctx context.Context, deviceID string) {
	ctx = context.WithoutCancel(ctx)
	for _, nodeID := range s.nodes.WithCapability(nodelink.CapabilityAgent) {
		go func() {
			err := s.call(ctx, siteTimeout, nodeID, nodelink.MethodAgentCloseSite, nodelink.AgentSiteClose{DeviceID: deviceID}, nil)
			if err != nil {
				s.logger.Warn("a computer did not close the pages that a device without access has open", "node", nodeID, "device", deviceID, "error", err)
			}
		}()
	}
}

func (s *Service) closeViews(ctx context.Context, sessionID uuid.UUID, port uint16) error {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return err
	}
	err = s.call(ctx, siteTimeout, session.NodeID, nodelink.MethodAgentCloseSite, nodelink.AgentSiteClose{SessionID: sessionID.String(), Port: port}, nil)
	if err != nil && !nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return core.NodeError(err)
	}
	return nil
}
