package nodelink

const MethodAgentLoad = "agent.load"

type AgentLoad struct {
	Processors  int                `json:"processors"`
	OverMillis  int64              `json:"overMillis"`
	Busy        float64            `json:"busy"`
	Memory      int64              `json:"memory"`
	MemoryInUse int64              `json:"memoryInUse"`
	Sessions    []AgentSessionLoad `json:"sessions"`
	Limit       *AgentLimitState   `json:"limit,omitempty"`
	Heavy       []AgentHeavyWork   `json:"heavy,omitempty"`
}

type AgentHeavyWork struct {
	SessionID string `json:"sessionId,omitempty"`
	Command   string `json:"command"`
	Runs      bool   `json:"runs,omitempty"`
	ForMillis int64  `json:"forMillis"`
}

type AgentSessionLoad struct {
	SessionID string  `json:"sessionId"`
	Processor float64 `json:"processor"`
	Memory    int64   `json:"memory"`
	Processes int     `json:"processes"`
}
