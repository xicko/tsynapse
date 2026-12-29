package nodelink

const (
	GoalActive  = "active"
	GoalPaused  = "paused"
	GoalBlocked = "blocked"
	GoalLimited = "limited"
	GoalHalted  = "halted"
	GoalReached = "reached"
	GoalFailed  = "failed"
	GoalRemoved = "removed"
)

type AgentGoal struct {
	Text   string `json:"text,omitempty"`
	State  string `json:"state"`
	Reason string `json:"reason,omitempty"`
}
