package nodelink

import "github.com/xicko/tsynapse/server/internal/ownerkey"

const (
	MethodAgentAskOwner   = "agent.askOwner"
	MethodAgentSkipChecks = "agent.skipChecks"
	MethodAgentCheckAgain = "agent.checkAgain"
)

type AgentOwnerAsk struct {
	SessionID string `json:"sessionId"`
	Run       int64  `json:"run"`
	PublicKey []byte `json:"publicKey"`
	Language  string `json:"language,omitempty"`
}

type AgentOwnerAsked struct {
	Statement *ownerkey.Statement `json:"statement,omitempty"`
	Program   string              `json:"program,omitempty"`
}

type AgentSkipChecks struct {
	SessionID string `json:"sessionId"`
	Run       int64  `json:"run"`
	Signature []byte `json:"signature"`
}

type AgentCheckAgain struct {
	SessionID string `json:"sessionId"`
	Run       int64  `json:"run"`
}

type AgentChecksChanged struct {
	Event int64 `json:"event"`
}
