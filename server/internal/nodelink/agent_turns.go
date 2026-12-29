package nodelink

import "time"

const (
	MethodAgentTurns       = "agent.turns"
	MethodAgentTurnChanges = "agent.turnChanges"
	MethodAgentTurnDiff    = "agent.turnDiff"
)

type AgentTurnsAsk struct {
	SessionID string `json:"sessionId"`
}

type AgentTurns struct {
	Obstacle string      `json:"obstacle,omitempty"`
	Since    time.Time   `json:"since,omitzero"`
	Turns    []AgentTurn `json:"turns,omitempty"`
	Apart    bool        `json:"apart,omitempty"`
}

type AgentTurn struct {
	Number        int64     `json:"number"`
	Last          int64     `json:"last,omitempty"`
	TakesBackLast int64     `json:"takesBackLast,omitempty"`
	TakesBack     int64     `json:"takesBack,omitempty"`
	Prompt        string    `json:"prompt,omitempty"`
	Began         time.Time `json:"began"`
	Ended         time.Time `json:"ended,omitzero"`
	Files         int64     `json:"files,omitempty"`
	Added         int64     `json:"added,omitempty"`
	Removed       int64     `json:"removed,omitempty"`
}

type AgentSpan struct {
	Turn  int64 `json:"turn,omitempty"`
	After int64 `json:"after,omitempty"`
}

type AgentTurnChangesAsk struct {
	SessionID string `json:"sessionId"`
	AgentSpan
}

type AgentTurnDiff struct {
	AgentDiff
	AgentSpan
}
