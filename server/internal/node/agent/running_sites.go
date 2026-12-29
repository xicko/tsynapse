package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"

	"github.com/xicko/tsynapse/server/internal/node/agent/sites"
	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var errBadSite = nodelink.Errorf(nodelink.CodeInvalid, "the request for a running page is not valid")

func (s *session) places(ctx context.Context) ([]netip.AddrPort, error) {
	tree := s.tree()
	if tree == nil {
		return nil, nil
	}
	seen, err := processes.Look()
	if err != nil {
		return nil, fmt.Errorf("list the programs of a session: %w", err)
	}
	return processes.Listening(ctx, tree.Members(seen))
}

func (e *Executor) listSites(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentSitesAsk
	if err := json.Unmarshal(body, &asked); err != nil || !isPlainID(asked.SessionID) {
		return nil, errBadSite
	}
	answer := nodelink.AgentSites{Sites: []nodelink.AgentSite{}}
	running := e.find(asked.SessionID)
	if running == nil {
		return answer, nil
	}
	places, err := running.places(ctx)
	if err != nil {
		return nil, e.siteProblem(asked.SessionID, err)
	}
	open := e.sites.OpenPorts(asked.SessionID, asked.DeviceID)
	for _, port := range running.named.PortsOf(places) {
		answer.Sites = append(answer.Sites, nodelink.AgentSite{Port: port, IsOpen: open[port]})
	}
	return answer, nil
}

func (e *Executor) openSite(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentSiteOpen
	if err := json.Unmarshal(body, &asked); err != nil || !isPlainID(asked.SessionID) || asked.Port == 0 || asked.DeviceID == "" {
		return nil, errBadSite
	}
	running := e.find(asked.SessionID)
	if running == nil {
		return nil, errNotRunning
	}
	address, err := e.sites.Open(ctx, sites.Wish{
		SessionID: asked.SessionID, Port: asked.Port, Path: asked.Path, DeviceID: asked.DeviceID, Address: asked.Address, Places: running.places, Ended: running.done,
	})
	if err != nil {
		return nil, e.siteProblem(asked.SessionID, err)
	}
	return nodelink.AgentSiteOpened{Address: address}, nil
}

func (e *Executor) closeSite(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentSiteClose
	err := json.Unmarshal(body, &asked)
	if err == nil && asked.DeviceID != "" {
		e.sites.CloseDevice(asked.DeviceID)
		return struct{}{}, nil
	}
	if err != nil || !isPlainID(asked.SessionID) {
		return nil, errBadSite
	}
	e.sites.Close(asked.SessionID, asked.Port)
	return struct{}{}, nil
}

func (e *Executor) siteProblem(sessionID string, err error) error {
	if _, ok := errors.AsType[*nodelink.Error](err); ok {
		return err
	}
	e.logger.Warn("a running page cannot be shown", "session", sessionID, "error", err)
	return nodelink.Errorf(nodelink.CodeInternal, "this computer cannot tell what the agent runs")
}
