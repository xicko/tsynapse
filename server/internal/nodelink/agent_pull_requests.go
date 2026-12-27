package nodelink

import "time"

const MethodAgentPullRequests = "agent.pullRequests"

const MostPullRequests = 50

type AgentPullRequestsAsk struct {
	Directory string `json:"directory"`
	Limit     int    `json:"limit"`
	After     string `json:"after,omitempty"`
}

type AgentPullRequests struct {
	Obstacle string                 `json:"obstacle,omitempty"`
	Total    int64                  `json:"total,omitempty"`
	Items    []AgentOpenPullRequest `json:"items,omitempty"`
	Next     string                 `json:"next,omitempty"`
}

type AgentOpenPullRequest struct {
	AgentPullRequest

	Branch    string    `json:"branch,omitempty"`
	Author    string    `json:"author,omitempty"`
	ChangedAt time.Time `json:"changedAt"`
	Added     int64     `json:"added,omitempty"`
	Removed   int64     `json:"removed,omitempty"`
}
