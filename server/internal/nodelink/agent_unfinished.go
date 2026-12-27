package nodelink

import "time"

const MethodAgentUnfinished = "agent.unfinished"

type AgentUnfinished struct {
	Obstacle     string                `json:"obstacle,omitempty"`
	Work         []AgentUnfinishedWork `json:"work"`
	MoreBranches int64                 `json:"moreBranches,omitempty"`
	Unread       []string              `json:"unread,omitempty"`
	Complete     bool                  `json:"complete"`
}

type AgentUnfinishedWork struct {
	Repository string    `json:"repository"`
	Folder     string    `json:"folder,omitempty"`
	Branch     string    `json:"branch,omitempty"`
	HasRemote  bool      `json:"hasRemote,omitempty"`
	WasPushed  bool      `json:"wasPushed,omitempty"`
	Files      *int64    `json:"files,omitempty"`
	Commits    *int64    `json:"commits,omitempty"`
	ChangedAt  time.Time `json:"changedAt"`
	PushedAs   string    `json:"pushedAs,omitempty"`
	LeftOut    int64     `json:"leftOut,omitempty"`
}
