package nodelink

const MethodAgentBranch = "agent.branch"

const (
	PullRequestNoRemote    = "no_remote"
	PullRequestOtherHost   = "other_host"
	PullRequestNoProgram   = "no_program"
	PullRequestSignedOut   = "signed_out"
	PullRequestNoAccess    = "no_access"
	PullRequestUnreachable = "unreachable"
)

const (
	PullRequestOpen   = "open"
	PullRequestClosed = "closed"
	PullRequestMerged = "merged"

	ReviewApproved      = "approved"
	ReviewChangesWanted = "changes_wanted"
	ReviewRequired      = "required"
)

type AgentBranchAsk struct {
	Directory string `json:"directory"`
}

type AgentBranchState struct {
	Obstacle    string            `json:"obstacle,omitempty"`
	Name        string            `json:"name,omitempty"`
	Main        string            `json:"main,omitempty"`
	Uncommitted *int64            `json:"uncommitted,omitempty"`
	Unpushed    int64             `json:"unpushed,omitempty"`
	Unknown     string            `json:"unknown,omitempty"`
	PullRequest *AgentPullRequest `json:"pullRequest,omitempty"`
}

type AgentPullRequest struct {
	Number    int64  `json:"number"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	State     string `json:"state"`
	Draft     bool   `json:"draft,omitempty"`
	Conflicts bool   `json:"conflicts,omitempty"`
	Review    string `json:"review,omitempty"`
	Base      string `json:"base,omitempty"`
	Passed    int64  `json:"passed,omitempty"`
	Failed    int64  `json:"failed,omitempty"`
	Running   int64  `json:"running,omitempty"`
}
