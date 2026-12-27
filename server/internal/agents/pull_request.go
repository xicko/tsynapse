package agents

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	pullRequestBodyMax = 70_000
	pullRequestListMax = 100
	checkNameMax       = 200
	linkMax            = 2000
	mergeLineMax       = 1000
)

var (
	checkStates  = []string{nodelink.CheckPassed, nodelink.CheckFailed, nodelink.CheckRunning, nodelink.CheckSkipped}
	givenReviews = []string{nodelink.ReviewApproved, nodelink.ReviewChangesWanted, nodelink.ReviewCommented, nodelink.ReviewDismissed}
)

type PullRequestPathInput struct {
	ProjectPathInput
	Number int64 `path:"number" minimum:"1" maximum:"9007199254740991"`
}

type AgentPullRequestAnswer struct {
	Obstacle    string                 `json:"obstacle,omitempty" enum:"signed_out,no_program,older_computer,no_access,unreachable,no_git,slow,unreadable,above,no_folder,no_repository,no_remote,other_host,no_computer" doc:"Why it is not known, as in the list"`
	NodeID      string                 `json:"nodeId,omitempty" doc:"The computer that asked GitHub, or the one with the obstacle"`
	Directory   string                 `json:"directory,omitempty" doc:"The folder of the project there, where an agent can go on with the pull request"`
	MayChange   bool                   `json:"mayChange" doc:"Comments and merges through this computer were allowed once"`
	PullRequest *AgentWholePullRequest `json:"pullRequest,omitempty"`

	RepairByItself *AgentRepairByItself `json:"repairByItself,omitempty" doc:"Missing when it cannot be turned on: the pull request is not open or comes from another repository, or the computer runs an older version of tsyn"`
	MergeWhenReady *AgentMergeWhenReady `json:"mergeWhenReady,omitempty" doc:"Missing when it cannot be turned on: the pull request is not open, the login may not merge, a command or a queue does it, or the computer runs an older version of tsyn"`
}

type AgentWholePullRequest struct {
	AgentOpenPullRequest

	Head     string                   `json:"head" doc:"The last commit of the branch"`
	Fork     bool                     `json:"fork,omitempty" doc:"The branch is in a copy of the repository that belongs to somebody else"`
	Files    int64                    `json:"files" doc:"How many files changed"`
	Body     string                   `json:"body,omitempty" doc:"Markdown, written by whoever opened it"`
	Runs     []AgentCheckRun          `json:"runs" nullable:"false" doc:"At most 100 of the checks"`
	Commits  []AgentPullRequestCommit `json:"commits" nullable:"false" doc:"The last 100, the oldest first"`
	Comments []AgentPullRequestRemark `json:"comments" nullable:"false" doc:"The last comments and reviews, the oldest first"`

	CommitsInAll  int64 `json:"commitsInAll"`
	CommentsInAll int64 `json:"commentsInAll"`

	Public bool       `json:"public" doc:"Everybody can read it"`
	Merge  AgentMerge `json:"merge"`
}

type AgentMerge struct {
	Method    string             `json:"method,omitempty" enum:"merge,squash,rebase" doc:"The way that GitHub offers this login first"`
	Hindrance string             `json:"hindrance,omitempty" enum:"ended,draft,moved,conflicts,behind,blocked,queue,no_right,unknown,refused" doc:"What holds a merge back. blocked is a rule of the repository, queue its merge queue, and unknown means that GitHub still looks"`
	Command   *AgentMergeCommand `json:"command,omitempty" doc:"The command that the project has of its own for a merge"`
}

type AgentMergeCommand struct {
	Line      string `json:"line" doc:"What to run"`
	Script    string `json:"script" doc:"What the project says that it does"`
	Directory string `json:"directory" doc:"Where to run it"`
}

type AgentCheckRun struct {
	Name  string `json:"name"`
	State string `json:"state" enum:"passed,failed,running,skipped"`
	URL   string `json:"url,omitempty" doc:"Where its output is"`
}

type AgentPullRequestCommit struct {
	ID     string    `json:"id"`
	Title  string    `json:"title"`
	Author string    `json:"author,omitempty"`
	At     time.Time `json:"at"`
}

type AgentPullRequestRemark struct {
	Author string    `json:"author,omitempty" doc:"Missing when that account is gone"`
	Review string    `json:"review,omitempty" enum:"approved,changes_wanted,commented,dismissed" doc:"Missing for a comment that is no review"`
	Body   string    `json:"body,omitempty" doc:"Markdown"`
	Lines  int64     `json:"lines,omitempty" doc:"How many comments on lines belong to the review"`
	URL    string    `json:"url,omitempty"`
	At     time.Time `json:"at"`
}

type AgentPullRequestFiles struct {
	Obstacle string                 `json:"obstacle,omitempty" enum:"signed_out,no_program,older_computer,no_access,unreachable,no_git,slow,unreadable,above,no_folder,no_repository,no_remote,other_host,no_computer" doc:"Why they are not known, as in the list"`
	NodeID   string                 `json:"nodeId,omitempty"`
	Items    []AgentPullRequestFile `json:"items" nullable:"false" doc:"The first 100"`
}

type AgentPullRequestFile struct {
	AgentChange

	Hidden string `json:"hidden,omitempty" enum:"binary,large" doc:"Why the file has no lines here"`
}

func (s *Service) readPullRequest(ctx context.Context, input *PullRequestPathInput) (*PrivateOutput[AgentPullRequestAnswer], error) {
	found, at, obstacle, err := askForOne[nodelink.AgentPullRequestRead](ctx, s, input, nodelink.MethodAgentPullRequest)
	if err != nil {
		return nil, err
	}
	answer := AgentPullRequestAnswer{Obstacle: obstacle, NodeID: at.nodeID, Directory: at.folder}
	if found.PullRequest == nil {
		return &PrivateOutput[AgentPullRequestAnswer]{CacheControl: privateAnswer, Body: answer}, nil
	}
	answer.PullRequest = toWholePullRequest(*found.PullRequest)
	if answer.MayChange, err = s.queries.MayChangeGitHub(ctx, at.nodeID); err != nil {
		return nil, fmt.Errorf("find out if a computer may write to GitHub: %w", err)
	}
	if answer.RepairByItself, err = s.repairOf(ctx, input, found.PullRequest); err != nil {
		return nil, err
	}
	if answer.MergeWhenReady, err = s.mergeOf(ctx, input, found.PullRequest); err != nil {
		return nil, err
	}
	return &PrivateOutput[AgentPullRequestAnswer]{CacheControl: privateAnswer, Body: answer}, nil
}

func (s *Service) listPullRequestFiles(ctx context.Context, input *PullRequestPathInput) (*PrivateOutput[AgentPullRequestFiles], error) {
	found, at, obstacle, err := askForOne[nodelink.AgentPullRequestFiles](ctx, s, input, nodelink.MethodAgentPullRequestFiles)
	if err != nil {
		return nil, err
	}
	files := AgentPullRequestFiles{Obstacle: obstacle, NodeID: at.nodeID, Items: []AgentPullRequestFile{}}
	for _, file := range found.Items[:min(len(found.Items), pullRequestListMax)] {
		files.Items = append(files.Items, AgentPullRequestFile{
			AgentChange: toChange(file.AgentChange, fileDiffMax), Hidden: known(file.Hidden, hiddenReasons, nodelink.HiddenLarge),
		})
	}
	return &PrivateOutput[AgentPullRequestFiles]{CacheControl: privateAnswer, Body: files}, nil
}

func askForOne[T interface{ Met() string }](ctx context.Context, s *Service, input *PullRequestPathInput, method string) (found T, from projectFolder, obstacle string, err error) {
	if _, err := callerOf(ctx); err != nil {
		return found, projectFolder{}, "", err
	}
	projectID, err := projectIDFrom(input.ProjectID)
	if err != nil {
		return found, projectFolder{}, "", err
	}
	return askProject[T](ctx, s, projectID, method, func(folder string) any {
		return nodelink.AgentPullRequestAsk{Directory: folder, Number: input.Number}
	})
}

func toWholePullRequest(found nodelink.AgentWholePullRequest) *AgentWholePullRequest {
	whole := &AgentWholePullRequest{
		AgentOpenPullRequest: toOpenPullRequest(found.AgentOpenPullRequest),
		Head:                 shorten.To(found.Head, checkNameMax), Fork: found.Fork, Files: max(found.Files, 0), Body: shorten.Counted(storable(found.Body), pullRequestBodyMax),
		Runs: []AgentCheckRun{}, Commits: []AgentPullRequestCommit{}, Comments: []AgentPullRequestRemark{},
		CommitsInAll: max(found.CommitsInAll, 0), CommentsInAll: max(found.RemarksInAll, 0),
		Public: found.Public, Merge: toMerge(found.Merge),
	}
	for _, run := range found.Runs[:min(len(found.Runs), pullRequestListMax)] {
		whole.Runs = append(whole.Runs, AgentCheckRun{Name: shorten.To(run.Name, checkNameMax), State: known(run.State, checkStates, nodelink.CheckRunning), URL: webLink(run.URL)})
	}
	for _, commit := range found.Commits[:min(len(found.Commits), pullRequestListMax)] {
		whole.Commits = append(whole.Commits, AgentPullRequestCommit{
			ID: shorten.To(commit.ID, checkNameMax), Title: shorten.To(commit.Title, pullRequestTitleMax), Author: shorten.To(commit.Author, authorLimit), At: commit.At,
		})
	}
	for _, remark := range found.Remarks[:min(len(found.Remarks), pullRequestListMax)] {
		whole.Comments = append(whole.Comments, AgentPullRequestRemark{
			Author: shorten.To(remark.Author, authorLimit), Review: known(remark.Review, givenReviews, nodelink.ReviewCommented),
			Body: shorten.Counted(storable(remark.Body), pullRequestBodyMax), Lines: max(remark.Lines, 0), URL: webLink(remark.URL), At: remark.At,
		})
	}
	return whole
}

func toMerge(found nodelink.AgentMerge) AgentMerge {
	merge := AgentMerge{Method: known(found.Method, mergeMethods, ""), Hindrance: known(found.Hindrance, mergeHindrances, nodelink.MergeUnknown)}
	if command := found.Command; command != nil && isOneLine(command.Line) && isOneLine(command.Directory) {
		merge.Command = &AgentMergeCommand{Line: command.Line, Script: shorten.To(command.Script, mergeLineMax), Directory: command.Directory}
	}
	return merge
}

func isOneLine(text string) bool {
	return text != "" && len(text) <= mergeLineMax && !strings.ContainsFunc(text, unicode.IsControl)
}

func webLink(address string) string {
	parsed, err := url.Parse(address)
	if err != nil || len(address) > linkMax || parsed.Scheme != "https" && parsed.Scheme != "http" || parsed.Host == "" {
		return ""
	}
	return address
}
