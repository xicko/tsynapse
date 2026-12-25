package nodelink

import "time"

const (
	MethodAgentTokens = "agent.tokens"

	TokenSpan = 15 * time.Minute
)

type AgentTokensWanted struct {
	Conversations []AgentConversation `json:"conversations"`
}

type AgentConversation struct {
	SessionID    string     `json:"sessionId"`
	Provider     string     `json:"provider"`
	Conversation string     `json:"conversation"`
	Helpers      []string   `json:"helpers,omitempty"`
	Since        *time.Time `json:"since,omitempty"`
}

type AgentTokensUsed struct {
	Conversations []AgentConversationTokens `json:"conversations"`
}

type AgentConversationTokens struct {
	SessionID string              `json:"sessionId"`
	Spans     []AgentTokensInSpan `json:"spans"`
}

type AgentTokensInSpan struct {
	At time.Time `json:"at"`
	AgentTokens
}

type AgentTokens struct {
	Input      int64 `json:"input"`
	CacheWrite int64 `json:"cacheWrite"`
	CacheRead  int64 `json:"cacheRead"`
	Output     int64 `json:"output"`
}

func (t AgentTokens) Plus(more AgentTokens) AgentTokens {
	return AgentTokens{
		Input: t.Input + more.Input, CacheWrite: t.CacheWrite + more.CacheWrite, CacheRead: t.CacheRead + more.CacheRead, Output: t.Output + more.Output,
	}
}
