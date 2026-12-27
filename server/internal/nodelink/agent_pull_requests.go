package nodelink

import "time"

const (
	MethodAgentPullRequests     = "agent.pullRequests"
	MethodAgentPullRequest      = "agent.pullRequest"
	MethodAgentPullRequestFiles = "agent.pullRequestFiles"
)

const (
	CheckPassed  = "passed"
	CheckFailed  = "failed"
	CheckRunning = "running"
	CheckSkipped = "skipped"

	ReviewCommented = "commented"
	ReviewDismissed = "dismissed"
)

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

type AgentPullRequestAsk struct {
	Directory string `json:"directory"`
	Number    int64  `json:"number"`
}

type AgentPullRequestRead struct {
	Obstacle    string                 `json:"obstacle,omitempty"`
	PullRequest *AgentWholePullRequest `json:"pullRequest,omitempty"`
}

type AgentWholePullRequest struct {
	AgentOpenPullRequest

	Head    string                   `json:"head"`
	Fork    bool                     `json:"fork,omitempty"`
	Files   int64                    `json:"files,omitempty"`
	Body    string                   `json:"body,omitempty"`
	Runs    []AgentCheckRun          `json:"runs,omitempty"`
	Commits []AgentPullRequestCommit `json:"commits,omitempty"`
	Remarks []AgentPullRequestRemark `json:"remarks,omitempty"`

	CommitsInAll int64 `json:"commitsInAll,omitempty"`
	RemarksInAll int64 `json:"remarksInAll,omitempty"`
}

type AgentCheckRun struct {
	Name  string `json:"name"`
	State string `json:"state"`
	URL   string `json:"url,omitempty"`
}

type AgentPullRequestCommit struct {
	ID     string    `json:"id"`
	Title  string    `json:"title"`
	Author string    `json:"author,omitempty"`
	At     time.Time `json:"at"`
}

type AgentPullRequestRemark struct {
	Author string    `json:"author,omitempty"`
	Review string    `json:"review,omitempty"`
	Body   string    `json:"body,omitempty"`
	Lines  int64     `json:"lines,omitempty"`
	URL    string    `json:"url,omitempty"`
	At     time.Time `json:"at"`
}

type AgentPullRequestFiles struct {
	Obstacle string                 `json:"obstacle,omitempty"`
	Items    []AgentPullRequestFile `json:"items,omitempty"`
}

type AgentPullRequestFile struct {
	AgentChange

	Hidden string `json:"hidden,omitempty"`
}

func (a AgentPullRequests) Met() string     { return a.Obstacle }
func (a AgentPullRequestRead) Met() string  { return a.Obstacle }
func (a AgentPullRequestFiles) Met() string { return a.Obstacle }
