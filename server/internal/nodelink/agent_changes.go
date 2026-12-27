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
	ObstacleAbove        = "above"
	ObstacleNoCommit     = "no_commit"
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
	LeftOut  int64              `json:"leftOut,omitempty"`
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

const (
	MethodAgentBranches       = "agent.branches"
	MethodAgentStartWorktree  = "agent.startWorktree"
	MethodAgentRemoveWorktree = "agent.removeWorktree"
)

type AgentBranchesAsk struct {
	Directory string `json:"directory"`
}

type AgentBranches struct {
	Obstacle string        `json:"obstacle,omitempty"`
	Branches []AgentBranch `json:"branches,omitempty"`
}

type AgentBranch struct {
	Name      string    `json:"name"`
	Current   bool      `json:"current,omitempty"`
	ChangedAt time.Time `json:"changedAt"`
}

type AgentWorktreeWish struct {
	Name string `json:"name"`
	From string `json:"from"`
	Of   string `json:"of,omitempty"`
}

type AgentWorktree struct {
	Directory string `json:"directory"`
	Branch    string `json:"branch"`
}

type AgentWorktreeRemoval struct {
	SessionID string `json:"sessionId"`
	Look      bool   `json:"look,omitempty"`
	Force     bool   `json:"force,omitempty"`
}

type AgentWorktreeLeft struct {
	Removed bool  `json:"removed"`
	Files   int64 `json:"files,omitempty"`
	Commits int64 `json:"commits,omitempty"`

	Ignored      []string `json:"ignored,omitempty"`
	IgnoredCount int64    `json:"ignoredCount,omitempty"`
}
