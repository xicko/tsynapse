package nodelink

import "github.com/xicko/tsynapse/server/internal/ownerkey"

const (
	MethodAgentAskOwner   = "agent.askOwner"
	MethodAgentSkipChecks = "agent.skipChecks"
	MethodAgentCheckAgain = "agent.checkAgain"
	MethodAgentAskStep    = "agent.askOwnerForStep"
	MethodAgentSignStep   = "agent.signStep"
	MethodAgentStepGuard  = "agent.stepGuard"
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

type AgentStepAsk struct {
	SessionID  string `json:"sessionId"`
	Run        int64  `json:"run"`
	ApprovalID string `json:"approvalId"`
	PublicKey  []byte `json:"publicKey"`
	Language   string `json:"language,omitempty"`
}

type AgentSignStep struct {
	SessionID  string `json:"sessionId"`
	Run        int64  `json:"run"`
	ApprovalID string `json:"approvalId"`
	Signature  []byte `json:"signature"`
}

type AgentStepGuardAsk struct {
	PublicKey []byte `json:"publicKey,omitempty"`
}

type AgentStepGuard struct {
	IsOn     bool   `json:"isOn"`
	KnowsKey bool   `json:"knowsKey"`
	Program  string `json:"program"`
}
