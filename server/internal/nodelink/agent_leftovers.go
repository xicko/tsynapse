package nodelink

import "time"

const MethodAgentLeftovers = "agent.leftovers"

const MostAgentLeftovers = 200

type AgentLeftovers struct {
	Complete  bool            `json:"complete"`
	Weighing  bool            `json:"weighing,omitempty"`
	Worktrees []AgentLeftover `json:"worktrees"`
}

type AgentLeftover struct {
	Folder       string    `json:"folder"`
	Repository   string    `json:"repository"`
	Branch       string    `json:"branch,omitempty"`
	ChangedAt    time.Time `json:"changedAt"`
	SizeBytes    *int64    `json:"sizeBytes,omitempty"`
	Files        int64     `json:"files,omitempty"`
	Commits      *int64    `json:"commits,omitempty"`
	Ignored      []string  `json:"ignored,omitempty"`
	IgnoredCount int64     `json:"ignoredCount,omitempty"`
	Locked       bool      `json:"locked,omitempty"`
	Unread       bool      `json:"unread,omitempty"`
}
