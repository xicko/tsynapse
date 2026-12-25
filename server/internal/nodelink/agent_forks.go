package nodelink

const (
	MethodAgentCheckFork   = "agent.checkFork"
	MethodAgentStartForked = "agent.startForked"
)

const (
	AgentOffersFork        = "fork"
	AgentOffersForkEarlier = "fork_earlier"
)

const (
	ForkObstacleGone    = "gone"
	ForkObstacleNewest  = "newest_only"
	ForkObstacleProgram = "older_program"
	ForkObstacleRemoved = "worktree_removed"
)

type AgentAnswerPlace struct {
	Conversation string `json:"conversation"`
	At           string `json:"at"`
}

type AgentFork struct {
	SessionID    string `json:"sessionId"`
	Conversation string `json:"conversation"`
	At           string `json:"at,omitempty"`
	Newest       bool   `json:"newest,omitempty"`
}

type AgentForkCheck struct {
	Provider string    `json:"provider"`
	Fork     AgentFork `json:"fork"`
	Worktree bool      `json:"worktree,omitempty"`
}

type AgentForkChecked struct {
	Obstacle string `json:"obstacle,omitempty"`
}
