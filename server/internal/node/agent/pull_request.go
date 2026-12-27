package agent

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/github"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	bodyLimit    = 64 << 10
	remarkLimit  = 16 << 10
	remarksLimit = 128 << 10

	fileDiffLimit  = 128 << 10
	filesDiffLimit = 768 << 10
)

var fileKinds = map[string]string{"added": kindCreate, "copied": kindCreate, "removed": kindDelete, "renamed": kindMove}

func (e *Executor) pullRequest(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	whole, err := askOne(ctx, e, body, pullRequestsPatience, func(ctx context.Context, place onGitHub, number int64) (nodelink.AgentWholePullRequest, error) {
		found, err := place.program.Read(ctx, place.repository, number)
		if err != nil {
			return nodelink.AgentWholePullRequest{}, err
		}
		whole := toWholePullRequest(found)
		whole.Merge.Command = mergeCommandIn(place.top, number)
		return whole, nil
	})
	if err != nil {
		met, err := e.metOnTheWay(err)
		return nodelink.AgentPullRequestRead{Obstacle: met}, err
	}
	return nodelink.AgentPullRequestRead{PullRequest: &whole}, nil
}

func (e *Executor) pullRequestFiles(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	files, err := askOne(ctx, e, body, pullRequestsPatience, func(ctx context.Context, place onGitHub, number int64) ([]github.File, error) {
		return place.program.Files(ctx, place.repository, number)
	})
	if err != nil {
		met, err := e.metOnTheWay(err)
		return nodelink.AgentPullRequestFiles{Obstacle: met}, err
	}
	var answer nodelink.AgentPullRequestFiles
	left := filesDiffLimit
	for _, file := range files {
		change := nodelink.AgentChange{Kind: kindOfFile(file.Status), Path: shorten.Bytes(file.Path, pathLimit), Added: file.Added, Removed: file.Removed}
		if change.Kind == kindMove {
			change.From = shorten.Bytes(file.From, pathLimit)
		}
		shown := nodelink.AgentPullRequestFile{AgentChange: change}
		switch {
		case file.Patch != "":
			shown.Diff, shown.Omitted = boundedDiff(contentLines(file.Patch), min(fileDiffLimit, left))
			left -= len(shown.Diff)
		case file.IsBinary():
			shown.Hidden = nodelink.HiddenBinary
		case file.Added+file.Removed > 0:
			shown.Hidden = nodelink.HiddenLarge
		}
		answer.Items = append(answer.Items, shown)
	}
	return answer, nil
}

func askOne[T any](ctx context.Context, e *Executor, body json.RawMessage, patience time.Duration, ask func(ctx context.Context, place onGitHub, number int64) (T, error)) (T, error) {
	var asked nodelink.AgentPullRequestAsk
	var none T
	if err := json.Unmarshal(body, &asked); err != nil || asked.Number < 1 {
		return none, nodelink.Errorf(nodelink.CodeInvalid, "the number of the pull request is not valid")
	}
	ctx, cancel := within(ctx, patience)
	defer cancel()
	place, err := e.onGitHub(ctx, asked.Directory)
	if err != nil {
		return none, err
	}
	return ask(ctx, place, asked.Number)
}

func kindOfFile(status string) string {
	if kind, isKnown := fileKinds[status]; isKnown {
		return kind
	}
	return kindChange
}

func toWholePullRequest(found github.Whole) nodelink.AgentWholePullRequest {
	whole := nodelink.AgentWholePullRequest{
		AgentOpenPullRequest: toOpenPullRequest(found.OpenPullRequest),
		Head:                 found.Head, Fork: found.IsFork, Files: found.Files, Body: cutText(found.Body, bodyLimit),
		CommitsInAll: found.CommitsInAll, RemarksInAll: found.RemarksInAll,
		Public: found.IsPublic, Merge: nodelink.AgentMerge{
			Method: mergeMethods[found.MergesBy], Hindrance: string(found.Hindrance),
			MayLater: found.MayMergeLater, Later: found.MergesLater, AskedReviews: found.AskedReviews, ChangesWanted: found.ChangesWanted, OpenDiscussions: &found.OpenDiscussions,
		},
	}
	for _, run := range found.Runs {
		whole.Runs = append(whole.Runs, nodelink.AgentCheckRun{Name: run.Name, State: string(run.Outcome), URL: run.URL})
	}
	for _, commit := range found.Commits {
		whole.Commits = append(whole.Commits, nodelink.AgentPullRequestCommit{ID: commit.ID, Title: commit.Title, Author: commit.Author, At: commit.At})
	}
	left := remarksLimit
	for _, remark := range slices.Backward(found.Remarks) {
		text := cutText(remark.Body, remarkLimit)
		if left -= len(text); left < 0 {
			break
		}
		whole.Remarks = append(whole.Remarks, nodelink.AgentPullRequestRemark{
			Author: remark.Author, Review: reviews[remark.Review], Body: text, Lines: remark.Lines, URL: remark.URL, At: remark.At,
		})
	}
	slices.Reverse(whole.Remarks)
	return whole
}

func cutText(text string, limit int) string {
	text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
	if kept := shorten.Bytes(text, limit); len(kept) < len(text) {
		return kept + "…"
	}
	return text
}
