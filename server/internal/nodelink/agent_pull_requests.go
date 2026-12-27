package nodelink

import "time"

const (
	MethodAgentPullRequests     = "agent.pullRequests"
	MethodAgentPullRequest      = "agent.pullRequest"
	MethodAgentPullRequestFiles = "agent.pullRequestFiles"
	MethodAgentMergePullRequest = "agent.mergePullRequest"
	MethodAgentCommentOnRequest = "agent.commentOnPullRequest"
	MethodAgentMergeLater       = "agent.mergePullRequestLater"
	MethodAgentMergeNever       = "agent.mergePullRequestNever"
	MethodAgentPullWishes       = "agent.pullRequestWishes"
)

const (
	CheckPassed  = "passed"
	CheckFailed  = "failed"
	CheckRunning = "running"
	CheckSkipped = "skipped"

	MergeByCommit = "merge"
	MergeBySquash = "squash"
	MergeByRebase = "rebase"

	MergeUnknown = "unknown"
	MergeBlocked = "blocked"
	MergeBehind  = "behind"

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

	Public bool       `json:"public,omitempty"`
	Merge  AgentMerge `json:"merge"`
}

type AgentMerge struct {
	Method    string             `json:"method,omitempty"`
	Hindrance string             `json:"hindrance,omitempty"`
	Command   *AgentMergeCommand `json:"command,omitempty"`

	MayLater        bool   `json:"mayLater,omitempty"`
	Later           bool   `json:"later,omitempty"`
	AskedReviews    int64  `json:"askedReviews,omitempty"`
	ChangesWanted   int64  `json:"changesWanted,omitempty"`
	OpenDiscussions *int64 `json:"openDiscussions,omitempty"`
}

type AgentMergeCommand struct {
	Line      string `json:"line"`
	Script    string `json:"script"`
	Directory string `json:"directory"`
}

type AgentMergeAsk struct {
	AgentPullRequestAsk

	Head   string `json:"head"`
	Method string `json:"method"`
}

type AgentCommentAsk struct {
	AgentPullRequestAsk

	Body string `json:"body"`
}

type AgentPullRequestDone struct {
	Obstacle  string `json:"obstacle,omitempty"`
	Hindrance string `json:"hindrance,omitempty"`
	Said      string `json:"said,omitempty"`
}

type AgentPullWishesAsk struct {
	AgentPullRequestAsk

	Branch string    `json:"branch"`
	Base   string    `json:"base"`
	Head   string    `json:"head"`
	Since  time.Time `json:"since"`
}

type AgentPullWishes struct {
	Obstacle string          `json:"obstacle,omitempty"`
	Items    []AgentPullWish `json:"items,omitempty"`
	Through  time.Time       `json:"through"`
	More     bool            `json:"more,omitempty"`
	Folder   string          `json:"folder,omitempty"`
	From     string          `json:"from,omitempty"`
}

type AgentPullWish struct {
	Author string    `json:"author"`
	Body   string    `json:"body"`
	Path   string    `json:"path,omitempty"`
	Line   int64     `json:"line,omitempty"`
	URL    string    `json:"url,omitempty"`
	Cut    bool      `json:"cut,omitempty"`
	At     time.Time `json:"at"`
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
