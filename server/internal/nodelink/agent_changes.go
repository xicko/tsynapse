package nodelink

import "time"

const (
	MethodAgentChanges = "agent.changes"
	MethodAgentDiff    = "agent.diff"
	MethodAgentGone    = "agent.gone"
)

const (
	ObstacleNoGit        = "no_git"
	ObstacleNoRepository = "no_repository"
	ObstacleIgnored      = "ignored"
	ObstacleSlow         = "slow"
	ObstacleNotBegun     = "not_begun"
	ObstacleNoFolder     = "no_folder"
	ObstacleUnreadable   = "unreadable"
)

type AgentChangesAsk struct {
	SessionID string `json:"sessionId"`
}

type AgentChanges struct {
	Obstacle string             `json:"obstacle,omitempty"`
	Since    time.Time          `json:"since,omitzero"`
	Files    []AgentChangedFile `json:"files,omitempty"`
	Unlisted int64              `json:"unlisted,omitempty"`
	Added    int64              `json:"added,omitempty"`
	Removed  int64              `json:"removed,omitempty"`
	Nested   []string           `json:"nested,omitempty"`
}

type AgentChangedFile struct {
	Kind    string `json:"kind"`
	Path    string `json:"path"`
	From    string `json:"from,omitempty"`
	Added   int64  `json:"added,omitempty"`
	Removed int64  `json:"removed,omitempty"`
	Hidden  string `json:"hidden,omitempty"`
	Version string `json:"version,omitempty"`
}

const (
	HiddenBinary = "binary"
	HiddenLarge  = "large"
)

type AgentDiff struct {
	SessionID string `json:"sessionId"`
	Path      string `json:"path"`
	From      string `json:"from,omitempty"`
}

type AgentGone struct {
	SessionID string `json:"sessionId"`
}
