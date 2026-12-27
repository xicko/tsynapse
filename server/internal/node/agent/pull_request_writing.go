package agent

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/github"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	commentLimit = 64 << 10
	saidLimit    = 500

	writingPatience = 16 * time.Second
)

var mergeMethods = map[github.Method]string{
	github.ByCommit: nodelink.MergeByCommit, github.BySquash: nodelink.MergeBySquash, github.ByRebase: nodelink.MergeByRebase,
}

type merging func(program github.Program, ctx context.Context, repository github.Repository, number int64, head string, by github.Method) error

func (e *Executor) mergePullRequest(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	return e.mergeWith(ctx, body, github.Program.Merge)
}

func (e *Executor) mergePullRequestLater(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	return e.mergeWith(ctx, body, github.Program.MergeLater)
}

func (e *Executor) mergePullRequestNever(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	return e.writeToPullRequest(ctx, body, func(ctx context.Context, place onGitHub, number int64) error {
		return place.program.MergeNever(ctx, place.repository, number)
	})
}

func (e *Executor) mergeWith(ctx context.Context, body json.RawMessage, merge merging) (any, error) {
	var asked nodelink.AgentMergeAsk
	if err := json.Unmarshal(body, &asked); err != nil || asked.Head == "" {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the merge is not valid")
	}
	for method, name := range mergeMethods {
		if name == asked.Method {
			return e.writeToPullRequest(ctx, body, func(ctx context.Context, place onGitHub, number int64) error {
				return merge(place.program, ctx, place.repository, number, asked.Head, method)
			})
		}
	}
	return nil, nodelink.Errorf(nodelink.CodeInvalid, "this way to merge is not known")
}

func (e *Executor) commentOnPullRequest(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentCommentAsk
	if err := json.Unmarshal(body, &asked); err != nil || strings.TrimSpace(asked.Body) == "" || len(asked.Body) > commentLimit {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the comment is not valid")
	}
	return e.writeToPullRequest(ctx, body, func(ctx context.Context, place onGitHub, number int64) error {
		return place.program.Comment(ctx, place.repository, number, asked.Body)
	})
}

func (e *Executor) writeToPullRequest(ctx context.Context, body json.RawMessage, write func(ctx context.Context, place onGitHub, number int64) error) (any, error) {
	_, err := askOne(ctx, e, body, writingPatience, func(ctx context.Context, place onGitHub, number int64) (struct{}, error) {
		return struct{}{}, write(ctx, place, number)
	})
	if err == nil {
		return nodelink.AgentPullRequestDone{}, nil
	}
	if held, isHeld := errors.AsType[*github.NotDoneError](err); isHeld {
		return nodelink.AgentPullRequestDone{Hindrance: string(held.Hindrance), Said: shorten.Bytes(held.Said, saidLimit)}, nil
	}
	met, err := e.metOnTheWay(err)
	return nodelink.AgentPullRequestDone{Obstacle: met}, err
}
