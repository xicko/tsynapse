package nodelink

import "time"

const (
	MethodAgentLeftovers   = "agent.leftovers"
	MethodAgentDone        = "agent.doneLeftovers"
	MethodAgentClear       = "agent.clearLeftover"
	MethodAgentBringBack   = "agent.bringBackLeftover"
	MethodAgentClearBuilds = "agent.clearBuilds"
)

const (
	MostAgentLeftovers = 200
	MostAgentBuilds    = 50
)

type AgentLeftovers struct {
	Complete  bool            `json:"complete"`
	Weighing  bool            `json:"weighing,omitempty"`
	Worktrees []AgentLeftover `json:"worktrees"`

	Removed []AgentRemovedLeftover `json:"removed,omitempty"`
	Caches  []BuildCache           `json:"caches,omitempty"`
}

type CacheKind string

const (
	CacheGoBuilds  CacheKind = "go-builds"
	CacheGoModules CacheKind = "go-modules"
	CacheGradle    CacheKind = "gradle"
	CacheCargo     CacheKind = "cargo"
)

var CacheKinds = []CacheKind{CacheGoBuilds, CacheGoModules, CacheGradle, CacheCargo}

type BuildCache struct {
	Kind      CacheKind `json:"kind"`
	Folder    string    `json:"folder"`
	SizeBytes *int64    `json:"sizeBytes,omitempty"`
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

	Builds []AgentBuild `json:"builds,omitempty"`
}

type AgentBuild struct {
	Folder    string `json:"folder"`
	SizeBytes int64  `json:"sizeBytes"`
}

type AgentBuildsToClear struct {
	Folder string   `json:"folder"`
	Builds []string `json:"builds"`
}

type AgentBuildsCleared struct {
	SizeBytes int64 `json:"sizeBytes"`
}

type AgentRemovedLeftover struct {
	Folder     string    `json:"folder"`
	Repository string    `json:"repository"`
	Branch     string    `json:"branch,omitempty"`
	RemovedAt  time.Time `json:"removedAt"`
	SizeBytes  int64     `json:"sizeBytes"`
}

type AgentDoneLeftovers struct {
	Busy      bool                `json:"busy,omitempty"`
	Worktrees []AgentDoneLeftover `json:"worktrees"`
}

type AgentDoneLeftover struct {
	Folder        string   `json:"folder"`
	Commit        string   `json:"commit"`
	Conversations []string `json:"conversations,omitempty"`
}

type AgentLeftoverToClear struct {
	Folder string `json:"folder"`
	Commit string `json:"commit"`
}

type AgentLeftoverCleared struct {
	Removed bool `json:"removed"`
}

type AgentLeftoverWanted struct {
	Folder string `json:"folder"`
}
