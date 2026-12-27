package agent

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/github"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const pullRequestsPatience = 10 * time.Second

type obstacle string

func (o obstacle) Error() string { return string(o) }

type onGitHub struct {
	program    github.Program
	repository github.Repository
	top        string
}

func (e *Executor) pullRequests(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentPullRequestsAsk
	if err := json.Unmarshal(body, &asked); err != nil || asked.Limit < 1 || asked.Limit > nodelink.MostPullRequests {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the question for pull requests is not valid")
	}
	ctx, cancel := context.WithTimeout(ctx, pullRequestsPatience)
	defer cancel()
	found, err := e.openPullRequests(ctx, asked)
	if err != nil {
		met, err := e.metOnTheWay(err)
		return nodelink.AgentPullRequests{Obstacle: met}, err
	}
	answer := nodelink.AgentPullRequests{Total: found.Total, Next: found.Next}
	for _, one := range found.Items {
		answer.Items = append(answer.Items, toOpenPullRequest(one))
	}
	return answer, nil
}

func toOpenPullRequest(one github.OpenPullRequest) nodelink.AgentOpenPullRequest {
	return nodelink.AgentOpenPullRequest{
		AgentPullRequest: *toPullRequest(&one.PullRequest),
		Branch:           one.Branch, Author: one.Author, ChangedAt: one.ChangedAt, Added: one.Added, Removed: one.Removed,
	}
}

func (e *Executor) openPullRequests(ctx context.Context, asked nodelink.AgentPullRequestsAsk) (github.OpenPullRequests, error) {
	place, err := e.onGitHub(ctx, asked.Directory)
	if err != nil {
		return github.OpenPullRequests{}, err
	}
	return place.program.Open(ctx, place.repository, asked.Limit, asked.After)
}

func (e *Executor) onGitHub(ctx context.Context, folder string) (onGitHub, error) {
	_, _ = e.openFolders()
	directory, err := allowedDirectory(e.allowed(), folder)
	if err != nil {
		if _, missing := os.Stat(folder); errors.Is(missing, fs.ErrNotExist) {
			return onGitHub{}, obstacle(nodelink.ObstacleNoFolder)
		}
		return onGitHub{}, err
	}
	program, err := e.git(ctx)
	if err != nil {
		return onGitHub{}, obstacle(obstacleOf(err))
	}
	repository, err := program.Locate(ctx, directory)
	if err != nil {
		return onGitHub{}, obstacle(obstacleOf(err))
	}
	if !isAllowed(e.allowed(), repository.Top) {
		return onGitHub{}, obstacle(nodelink.ObstacleAbove)
	}
	home, err := program.Home(ctx, directory)
	if err != nil {
		return onGitHub{}, obstacle(obstacleOf(err))
	}
	if home.Remote == "" {
		return onGitHub{}, obstacle(nodelink.PullRequestNoRemote)
	}
	found, isOnGitHub := github.RepositoryAt(home.Remote)
	if !isOnGitHub {
		return onGitHub{}, obstacle(nodelink.PullRequestOtherHost)
	}
	path, err := e.gitHubs.get(ctx, gitHubName, e.locateGitHub)
	if err != nil {
		return onGitHub{}, obstacle(nodelink.PullRequestNoProgram)
	}
	return onGitHub{program: github.New(path, os.Environ()), repository: found, top: repository.Top}, nil
}

func (e *Executor) metOnTheWay(err error) (string, error) {
	if errors.Is(err, github.ErrNoPullRequest) {
		return "", nodelink.Errorf(nodelink.CodeNotFound, "the repository has no such pull request")
	}
	if refused, isRefused := errors.AsType[*nodelink.Error](err); isRefused {
		return "", refused
	}
	if met, isKnown := errors.AsType[obstacle](err); isKnown {
		return string(met), nil
	}
	return e.whyNotAsked(err), nil
}

func (e *Executor) whyNotAsked(err error) string {
	switch {
	case errors.Is(err, github.ErrSignedOut):
		return nodelink.PullRequestSignedOut
	case errors.Is(err, github.ErrNoAccess):
		return nodelink.PullRequestNoAccess
	default:
		e.logger.Debug("GitHub did not tell of pull requests", "error", withoutPath(err))
		return nodelink.PullRequestUnreachable
	}
}
