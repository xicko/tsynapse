package nodelink

const (
	MethodAgentRewind = "agent.rewind"
	AgentOffersRewind = "rewind"

	MostRewoundMessages = 500
)

const (
	RewindObstacleGone      = "gone"
	RewindObstacleShortened = "shortened"
	RewindObstacleElsewhere = "open_elsewhere"
	RewindObstacleProgram   = "older_program"

	ObstacleOnlyPart = "only_part"
	ObstacleMoving   = "moving"
)

type AgentPromptPlace struct {
	ID     string `json:"id"`
	Begins bool   `json:"begins,omitempty"`
}

type AgentRewindAsk struct {
	SessionID    string   `json:"sessionId"`
	Provider     string   `json:"provider"`
	Conversation string   `json:"conversation"`
	Directory    string   `json:"directory"`
	Messages     []string `json:"messages"`
	Do           bool     `json:"do,omitempty"`

	Files *AgentTakeBackAsk `json:"files,omitempty"`
}

type AgentRewound struct {
	Obstacle string         `json:"obstacle,omitempty"`
	Done     bool           `json:"done,omitempty"`
	Removed  int            `json:"removed,omitempty"`
	Files    *AgentTakeBack `json:"files,omitempty"`

	ForgotGoal bool `json:"forgotGoal,omitempty"`
}
