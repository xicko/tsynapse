package nodelink

import "time"

const (
	MethodAgentTakeBack    = "agent.takeBack"
	MethodAgentTakeAllBack = "agent.takeAllBack"
)

const (
	ObstacleNoWorktree = "no_worktree"
	ObstacleMainFolder = "main_folder"
	ObstacleNotAlone   = "not_alone"
	ObstacleAtWork     = "at_work"
	ObstacleNoTurn     = "no_turn"
	ObstacleNothing    = "nothing"
	ObstacleStateGone  = "state_gone"
	ObstacleNotLooked  = "not_looked"
)

const (
	StaysLarge        = "large"
	StaysNested       = "nested"
	StaysChangedLater = "changed_later"
	StaysInTheWay     = "in_the_way"
)

type AgentTakeBackAsk struct {
	SessionID string `json:"sessionId"`
	State     string `json:"state,omitempty"`

	AnyWorktree bool     `json:"anyWorktree,omitempty"`
	Others      []string `json:"others,omitempty"`
}

type AgentTakeBack struct {
	Obstacle      string         `json:"obstacle,omitempty"`
	Done          bool           `json:"done,omitempty"`
	State         string         `json:"state,omitempty"`
	Turn          int64          `json:"turn,omitempty"`
	TakesBack     int64          `json:"takesBack,omitempty"`
	Prompt        string         `json:"prompt,omitempty"`
	Began         time.Time      `json:"began,omitzero"`
	Changes       AgentChanges   `json:"changes"`
	Stays         []AgentStaying `json:"stays,omitempty"`
	StaysUnlisted int64          `json:"staysUnlisted,omitempty"`
	Arrived       int64          `json:"arrived,omitempty"`
	Commits       int64          `json:"commits,omitempty"`
	Pushed        int64          `json:"pushed,omitempty"`
}

type AgentStaying struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}
