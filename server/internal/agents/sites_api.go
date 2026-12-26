package agents

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
)

type AgentSite struct {
	Port   uint16 `json:"port" minimum:"1" maximum:"65535" doc:"The port on the computer"`
	Title  string `json:"title,omitempty" doc:"The title of its start page, as the page says it"`
	IsOpen bool   `json:"isOpen,omitempty" doc:"True while the device that asks can reach it"`
}

type AgentSiteList struct {
	Items []AgentSite `json:"items" nullable:"false"`
}

type AgentSiteView struct {
	Address string `json:"address" format:"uri" doc:"Opens the page in a browser of the device that asked, and on no other device"`
}

type SitePathInput struct {
	PathInput
	Port uint16 `path:"port" minimum:"1" maximum:"65535"`
}

type OpenAgentSiteInput struct {
	SitePathInput
	Body struct {
		Path string `json:"path,omitempty" maxLength:"2000" doc:"What to open there, from the first slash on. Without it the start page"`
	}
}

func (s *Service) registerSites(api huma.API) {
	list := core.Operation("list-agent-sites", http.MethodGet, "/agent-sessions/{sessionId}/sites", tag, "List the web pages that programs of an agent serve now", http.StatusOK)
	list.Description = "The computer of the session looks for ports on which programs of this session listen, and leaves out what is no page. The list is empty when the agent does not run, or when its computer is away or too old to know."
	huma.Register(api, list, s.listSites)
	open := core.Operation("open-agent-site", http.MethodPost, "/agent-sessions/{sessionId}/sites/{port}/views", tag, "Let this device open a web page that an agent serves", http.StatusCreated)
	open.Description = "The computer opens a port on its Tailscale address and answers there only to the device that asks here. It closes after 30 minutes without a request, and with the session."
	huma.Register(api, open, s.openSite)
	shut := core.Operation("close-agent-site", http.MethodDelete, "/agent-sessions/{sessionId}/sites/{port}/views", tag, "Close a web page of an agent for every device", http.StatusNoContent)
	huma.Register(api, shut, s.closeSite)
}

func (s *Service) listSites(ctx context.Context, input *PathInput) (*PrivateOutput[AgentSiteList], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	found, err := s.runningSites(ctx, sessionID, caller.DeviceID)
	if err != nil {
		return nil, problem(err)
	}
	return &PrivateOutput[AgentSiteList]{CacheControl: privateAnswer, Body: AgentSiteList{Items: found}}, nil
}

func (s *Service) openSite(ctx context.Context, input *OpenAgentSiteInput) (*PrivateOutput[AgentSiteView], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	address, err := s.viewOfSite(ctx, sessionID, caller.DeviceID, input.Port, input.Body.Path)
	s.recordOutcome(ctx, openSiteAction, sessionID, err)
	if err != nil {
		return nil, problem(err)
	}
	return &PrivateOutput[AgentSiteView]{CacheControl: privateAnswer, Body: AgentSiteView{Address: address}}, nil
}

func (s *Service) closeSite(ctx context.Context, input *SitePathInput) (*struct{}, error) {
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	if err := s.closeViews(ctx, sessionID, input.Port); err != nil {
		return nil, problem(err)
	}
	return nil, nil
}
