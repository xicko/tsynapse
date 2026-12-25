package nodelink

import "time"

const (
	MethodAgentAccounts     = "agent.accounts"
	MethodAgentAccountsTold = "agent.accountsTold"
)

const (
	AgentAccountRead       = "read"
	AgentAccountLoggedOut  = "logged_out"
	AgentAccountHasNoLimit = "without_limits"
	AgentAccountUnreadable = "unreadable"
)

type AgentAccounts struct {
	Accounts []AgentAccount `json:"accounts"`
}

type AgentAccount struct {
	Provider     string        `json:"provider"`
	State        string        `json:"state"`
	Name         string        `json:"name,omitempty"`
	Organization string        `json:"organization,omitempty"`
	Plan         string        `json:"plan,omitempty"`
	Limits       []AgentLimit  `json:"limits,omitempty"`
	Credits      *AgentCredits `json:"credits,omitempty"`
	Problem      string        `json:"problem,omitempty"`
	AgeMillis    int64         `json:"ageMillis"`
}

type AgentCredits struct {
	Used      *float64   `json:"used,omitempty"`
	Limit     *float64   `json:"limit,omitempty"`
	Balance   *float64   `json:"balance,omitempty"`
	Unlimited bool       `json:"unlimited,omitempty"`
	Unit      string     `json:"unit,omitempty"`
	ResetsAt  *time.Time `json:"resetsAt,omitempty"`
}
