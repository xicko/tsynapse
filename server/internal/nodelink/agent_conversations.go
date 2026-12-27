package nodelink

import "time"

const (
	MethodAgentConversations    = "agent.conversations"
	MethodAgentReadConversation = "agent.readConversation"
)

const (
	ShortestConversationSearch = 2
	LongestConversationSearch  = 200
	MostFoundConversations     = 50
	MostReadMessages           = 100
)

const (
	SaidByPerson = "prompt"
	SaidByAgent  = "message"
)

type AgentConversationSearch struct {
	Query  string   `json:"query"`
	Except []string `json:"except,omitempty"`
}

type AgentKeptConversation struct {
	Provider     string    `json:"provider"`
	Conversation string    `json:"conversation"`
	Title        string    `json:"title"`
	Directory    string    `json:"directory"`
	StartedAt    time.Time `json:"startedAt"`
	ChangedAt    time.Time `json:"changedAt"`
}

type AgentSaid struct {
	Position int64     `json:"position"`
	Kind     string    `json:"kind"`
	Text     string    `json:"text"`
	At       time.Time `json:"at"`
	Steps    int64     `json:"steps,omitempty"`
	Cut      bool      `json:"cut,omitempty"`
}

type AgentFoundConversation struct {
	AgentKeptConversation
	Hit *AgentSaid `json:"hit,omitempty"`
}

type AgentFoundConversations struct {
	Conversations []AgentFoundConversation `json:"conversations"`
	Complete      bool                     `json:"complete"`
	Elsewhere     int64                    `json:"elsewhere,omitempty"`
}

type AgentConversationWanted struct {
	Provider     string `json:"provider"`
	Conversation string `json:"conversation"`
	Before       int64  `json:"before,omitempty"`
	From         *int64 `json:"from,omitempty"`
	Limit        int    `json:"limit"`
}

type AgentConversationPart struct {
	AgentKeptConversation
	Said   []AgentSaid `json:"said"`
	Before *int64      `json:"before,omitempty"`
	From   *int64      `json:"from,omitempty"`
}
