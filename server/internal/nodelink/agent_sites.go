package nodelink

import "net/netip"

const (
	MethodAgentSites     = "agent.sites"
	MethodAgentOpenSite  = "agent.openSite"
	MethodAgentCloseSite = "agent.closeSite"
)

type AgentSitesAsk struct {
	SessionID string `json:"sessionId"`
	DeviceID  string `json:"deviceId"`
}

type AgentSites struct {
	Sites []AgentSite `json:"sites"`
}

type AgentSite struct {
	Port   uint16 `json:"port"`
	IsOpen bool   `json:"isOpen,omitempty"`
}

type AgentSiteOpen struct {
	SessionID string     `json:"sessionId"`
	Port      uint16     `json:"port"`
	Path      string     `json:"path,omitempty"`
	DeviceID  string     `json:"deviceId"`
	Address   netip.Addr `json:"address,omitzero"`
}

type AgentSiteOpened struct {
	Address string `json:"address"`
}

type AgentSiteClose struct {
	SessionID string `json:"sessionId"`
	Port      uint16 `json:"port"`
	DeviceID  string `json:"deviceId,omitempty"`
}
