package agent

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/node/github"
	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	gitHubName     = "gh"
	countingFolder = "tsyn-branch-"

	branchPatience = 15 * time.Second
	countPatience  = 8 * time.Second
	gitHubPatience = 10 * time.Second
)

var (
	pullRequestStates = map[github.State]string{
		github.Open:   nodelink.PullRequestOpen,
		github.Closed: nodelink.PullRequestClosed,
		github.Merged: nodelink.PullRequestMerged,
	}
	reviews = map[github.Review]string{
		github.Approved:       nodelink.ReviewApproved,
		github.ChangesWanted:  nodelink.ReviewChangesWanted,
		github.ReviewRequired: nodelink.ReviewRequired,
	}
)

func (e *Executor) findGitHub(ctx context.Context) (string, error) {
	name := gitHubName
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	programs := tools.FindAll(ctx, []string{name}, gitHubFolders(runtime.GOOS, os.Getenv))
	if len(programs) == 0 {
		return "", errNotInstalled
	}
	return programs[0], nil
}

func gitHubFolders(system string, variable func(name string) string) []string {
	if base := variable("PROGRAMFILES"); system == "windows" && filepath.IsAbs(base) {
		return []string{filepath.Join(base, "GitHub CLI")}
	}
	return nil
}

func (e *Executor) branch(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentBranchAsk
	if err := json.Unmarshal(body, &asked); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the folder is not valid")
	}
	ctx, cancel := context.WithTimeout(ctx, branchPatience)
	defer cancel()
	_, _ = e.openFolders()
	directory, err := allowedDirectory(e.allowed(), asked.Directory)
	if err != nil {
		if _, missing := os.Stat(asked.Directory); errors.Is(missing, fs.ErrNotExist) {
			return nodelink.AgentBranchState{Obstacle: nodelink.ObstacleNoFolder}, nil
		}
		return nil, err
	}
	program, err := e.git(ctx)
	if err != nil {
		return nodelink.AgentBranchState{Obstacle: branchObstacle(err)}, nil
	}
	place, err := program.Locate(ctx, directory)
	if err != nil {
		return nodelink.AgentBranchState{Obstacle: branchObstacle(err)}, nil
	}
	if !isAllowed(e.allowed(), place.Top) {
		return nodelink.AgentBranchState{Obstacle: nodelink.ObstacleAbove}, nil
	}
	state, err := program.State(ctx, place)
	if err != nil {
		return nodelink.AgentBranchState{Obstacle: branchObstacle(err)}, nil
	}
	answer := nodelink.AgentBranchState{Name: state.Branch, Unpushed: state.Unpushed}
	var group sync.WaitGroup
	group.Go(func() { answer.Uncommitted = e.countUncommitted(ctx, program, place, state) })
	group.Go(func() { answer.Main, answer.PullRequest, answer.Unknown = e.pullRequestOf(ctx, state) })
	group.Wait()
	return answer, nil
}

func branchObstacle(err error) string {
	if errors.Is(err, git.ErrNoCommit) {
		return nodelink.ObstacleNoCommit
	}
	return obstacleOf(err)
}

func (e *Executor) countUncommitted(ctx context.Context, program git.Program, place git.Place, state git.State) *int64 {
	ctx, cancel := context.WithTimeout(ctx, countPatience)
	defer cancel()
	if enter(ctx, e.tracker.lanes) != nil {
		return nil
	}
	defer func() { <-e.tracker.lanes }()
	folder, err := os.MkdirTemp("", countingFolder)
	if err != nil {
		e.logger.Warn("the files that are not committed are not counted", "error", withoutPath(err))
		return nil
	}
	defer func() {
		if err := os.RemoveAll(folder); err != nil {
			e.logger.Warn("tidy after counting files", "error", withoutPath(err))
		}
	}()
	count, err := program.CountUncommitted(ctx, folder, place, state)
	if err != nil {
		e.logger.Debug("the files that are not committed are not counted", "error", withoutPath(err))
		return nil
	}
	return &count
}

func (e *Executor) pullRequestOf(ctx context.Context, state git.State) (main string, found *nodelink.AgentPullRequest, unknown string) {
	if !state.HasRemote {
		return "", nil, nodelink.PullRequestNoRemote
	}
	repository, isOnGitHub := github.RepositoryAt(state.Remote)
	if !isOnGitHub {
		return "", nil, nodelink.PullRequestOtherHost
	}
	if state.Branch == "" {
		return "", nil, ""
	}
	ctx, cancel := context.WithTimeout(ctx, gitHubPatience)
	defer cancel()
	path, err := e.gitHubs.get(ctx, gitHubName, e.locateGitHub)
	if err != nil {
		return "", nil, nodelink.PullRequestNoProgram
	}
	answer, err := github.New(path, os.Environ()).Look(ctx, repository, state.Branch)
	switch {
	case errors.Is(err, github.ErrSignedOut):
		return "", nil, nodelink.PullRequestSignedOut
	case errors.Is(err, github.ErrNoAccess):
		return "", nil, nodelink.PullRequestNoAccess
	case err != nil:
		e.logger.Debug("GitHub was not asked for a pull request", "error", withoutPath(err))
		return "", nil, nodelink.PullRequestUnreachable
	}
	return answer.Main, toPullRequest(answer.PullRequest), ""
}

func toPullRequest(found *github.PullRequest) *nodelink.AgentPullRequest {
	if found == nil {
		return nil
	}
	return &nodelink.AgentPullRequest{
		Number: found.Number, Title: found.Title, URL: found.URL, State: pullRequestStates[found.State],
		Draft: found.Draft, Conflicts: found.Conflicts, Review: reviews[found.Review], Base: found.Base,
		Passed: found.Checks.Passed, Failed: found.Checks.Failed, Running: found.Checks.Running,
	}
}
