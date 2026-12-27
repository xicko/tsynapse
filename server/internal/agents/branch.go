package agents

import (
	"cmp"
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	branchTimeout       = 18 * time.Second
	pullRequestTitleMax = 300
	pullRequestHost     = "https://github.com/"
)

var (
	folderObstacles = append([]string{nodelink.ObstacleNoFolder}, branchObstacles...)

	pullRequestStates = []string{nodelink.PullRequestOpen, nodelink.PullRequestClosed, nodelink.PullRequestMerged}
	reviews           = []string{nodelink.ReviewApproved, nodelink.ReviewChangesWanted, nodelink.ReviewRequired}
	unknownReasons    = []string{
		nodelink.PullRequestNoRemote, nodelink.PullRequestOtherHost, nodelink.PullRequestNoProgram,
		nodelink.PullRequestSignedOut, nodelink.PullRequestNoAccess, nodelink.PullRequestUnreachable,
	}

	errNoBranchState = core.Problem(http.StatusConflict, olderNode, core.TooOld(core.ThisComputer, "tell the state of a branch"))
)

type AgentSessionBranch struct {
	Obstacle    string            `json:"obstacle,omitempty" enum:"no_folder,no_git,no_repository,slow,above,no_commit,unreadable" doc:"Why nothing is known about the branch. The rest is empty then"`
	Name        string            `json:"name,omitempty" doc:"The branch that the folder of the session is on. Missing when it is on none"`
	Main        string            `json:"main,omitempty" doc:"The main branch of the repository on GitHub"`
	Uncommitted *int64            `json:"uncommitted,omitempty" doc:"How many files have changes that are not committed. Missing when the folder is too large to compare in time"`
	Unpushed    int64             `json:"unpushed" doc:"How many commits the computer has pushed nowhere, as far as it knows"`
	PullRequest *AgentPullRequest `json:"pullRequest,omitempty" doc:"The open pull request of the branch, or else its last one"`
	Unknown     string            `json:"pullRequestUnknown,omitempty" enum:"no_remote,other_host,no_program,signed_out,no_access,unreachable" doc:"Why it is not known whether there is a pull request. no_program and signed_out are about the GitHub CLI on that computer"`
}

type AgentPullRequest struct {
	Number    int64                  `json:"number"`
	Title     string                 `json:"title"`
	URL       string                 `json:"url"`
	State     string                 `json:"state" enum:"open,closed,merged"`
	Draft     bool                   `json:"draft"`
	Conflicts bool                   `json:"conflicts" doc:"It cannot be merged before somebody solves the conflicts"`
	Review    string                 `json:"review,omitempty" enum:"approved,changes_wanted,required" doc:"Missing when the repository asks for no review and nobody gave one"`
	Base      string                 `json:"base" doc:"The branch that it goes into"`
	Checks    AgentPullRequestChecks `json:"checks"`
}

type AgentPullRequestChecks struct {
	Passed  int64 `json:"passed"`
	Failed  int64 `json:"failed"`
	Running int64 `json:"running"`
}

func (s *Service) registerBranch(api huma.API) {
	huma.Register(api, core.Operation("get-agent-session-branch", http.MethodGet, "/agent-sessions/{sessionId}/branch", tag, "Show the branch of an agent session, its pull request on GitHub and the checks", http.StatusOK), s.getBranch)
}

func (s *Service) getBranch(ctx context.Context, input *PathInput) (*PrivateOutput[AgentSessionBranch], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nil, problem(err)
	}
	if session.IsQuestion {
		return &PrivateOutput[AgentSessionBranch]{CacheControl: privateAnswer, Body: AgentSessionBranch{Obstacle: nodelink.ObstacleNoRepository}}, nil
	}
	if session.WorktreeFrom != "" && (session.WorktreeDirectory == "" || session.WorktreeRemoved) {
		return &PrivateOutput[AgentSessionBranch]{CacheControl: privateAnswer, Body: AgentSessionBranch{Obstacle: nodelink.ObstacleNoFolder}}, nil
	}
	var found nodelink.AgentBranchState
	err = s.call(ctx, branchTimeout, session.NodeID, nodelink.MethodAgentBranch, nodelink.AgentBranchAsk{Directory: workFolder(session)}, &found)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, errNoBranchState
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	return &PrivateOutput[AgentSessionBranch]{CacheControl: privateAnswer, Body: toSessionBranch(found)}, nil
}

func toSessionBranch(found nodelink.AgentBranchState) AgentSessionBranch {
	if found.Obstacle != "" {
		return AgentSessionBranch{Obstacle: known(found.Obstacle, folderObstacles, nodelink.ObstacleUnreadable)}
	}
	branch := AgentSessionBranch{
		Name: shorten.To(found.Name, branchLimit), Main: shorten.To(found.Main, branchLimit), Unpushed: max(found.Unpushed, 0),
		Unknown: known(found.Unknown, unknownReasons, nodelink.PullRequestUnreachable),
	}
	if found.Uncommitted != nil {
		uncommitted := max(*found.Uncommitted, 0)
		branch.Uncommitted = &uncommitted
	}
	if found.PullRequest != nil && strings.HasPrefix(found.PullRequest.URL, pullRequestHost) {
		branch.PullRequest = toPullRequest(*found.PullRequest)
	}
	return branch
}

func toPullRequest(found nodelink.AgentPullRequest) *AgentPullRequest {
	return &AgentPullRequest{
		Number: found.Number, Title: shorten.To(found.Title, pullRequestTitleMax), URL: found.URL,
		State: cmp.Or(known(found.State, pullRequestStates, ""), nodelink.PullRequestClosed), Draft: found.Draft, Conflicts: found.Conflicts,
		Review: known(found.Review, reviews, ""), Base: shorten.To(found.Base, branchLimit),
		Checks: AgentPullRequestChecks{Passed: max(found.Passed, 0), Failed: max(found.Failed, 0), Running: max(found.Running, 0)},
	}
}
