package nodelink

import "time"

const (
	MethodAgentSimulates        = "agent.simulates"
	MethodAgentInstallSimulated = "agent.installSimulated"
	MethodAgentInstallHere      = "agent.installHere"
	MethodAgentLookSimulated    = "agent.lookSimulated"
	MethodAgentDoSimulated      = "agent.doSimulated"
	MethodAgentPickSimulated    = "agent.pickSimulated"
	MethodAgentPermitSimulated  = "agent.permitSimulated"
	MethodAgentLogSimulated     = "agent.logSimulated"
	MethodAgentEndSimulated     = "agent.endSimulated"

	SimulatedPhone = "simulated"

	LongestSimulatedStep = 30 * time.Second
)

type AgentSimulates struct {
	IsOffered bool `json:"isOffered"`
}

type AgentSimulated struct {
	PhoneID string `json:"phoneId"`
}

type AgentSimulatedInstall struct {
	PhoneID   string `json:"phoneId"`
	SessionID string `json:"sessionId"`
}

type AgentSimulatedInstallHere struct {
	PhoneID   string `json:"phoneId"`
	SessionID string `json:"sessionId"`
	Run       int64  `json:"run"`
	File      string `json:"file"`
}

type AgentSimulatedInstalled struct {
	Problem  string `json:"problem,omitempty"`
	HasEnded bool   `json:"hasEnded,omitempty"`
	Computer string `json:"computer,omitempty"`
}

type AgentSimulatedLook struct {
	PhoneID     string `json:"phoneId"`
	LongestSide int    `json:"longestSide"`
}

type AgentSimulatedSteps struct {
	PhoneID  string     `json:"phoneId"`
	Commands [][]string `json:"commands"`
}

type AgentSimulatedPick struct {
	PhoneID   string `json:"phoneId"`
	SessionID string `json:"sessionId"`
	File      string `json:"file,omitempty"`
}

type AgentSimulatedPermit struct {
	PhoneID string `json:"phoneId"`
	Allow   bool   `json:"allow"`
}

type AgentSimulatedDone struct {
	IsRefused bool `json:"isRefused,omitempty"`
}

type AgentSimulatedLogAsk struct {
	PhoneID string `json:"phoneId"`
	Lines   int    `json:"lines"`
}

type AgentSimulatedLog struct {
	Text string `json:"text"`
}
