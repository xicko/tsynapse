package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mergeWhenReadyAction = "agent.github.merge_when_ready"
	mergeByHandAction    = "agent.github.merge_by_hand"

	waitsForChecks      = "checks_running"
	waitsForFailed      = "checks_failed"
	waitsForChange      = "changes_wanted"
	waitsForReview      = "review"
	waitsForDiscussions = "discussions"
	waitsForQuiet       = "quiet"
	waitsForRepair      = "repair"
	waitsForLateChecks  = "checks_missing"

	checksComeWithin = 5 * time.Minute
)

var (
	notByItself = []string{"ended", "queue", mayNotWrite}

	errOlderMerge = core.Problem(http.StatusConflict, olderNode, "tsynapse on this computer is too old to tell when a pull request is ready. Update it under Devices.")
)

type AgentMergeWhenReady struct {
	On       bool       `json:"on"`
	By       string     `json:"by,omitempty" doc:"The name of the device that turned it on"`
	Since    *time.Time `json:"since,omitempty"`
	AtGitHub bool       `json:"atGitHub,omitempty" doc:"GitHub merges it by itself, as soon as the rules of the repository are met. While it is off: GitHub would"`
	WaitsFor string     `json:"waitsFor,omitempty" enum:"draft,conflicts,checks_failed,checks_running,changes_wanted,review,discussions,behind,blocked,unknown,quiet,repair,checks_missing" doc:"What is missing for the merge. blocked is a rule of the repository, checks_missing means that fewer checks began since the last push than before, unknown means that GitHub still looks, quiet that something was pushed or written a moment ago, and repair that an agent works on it. Missing when nothing is"`
}

func (s *Service) mergeOf(ctx context.Context, input *PullRequestPathInput, found *nodelink.AgentWholePullRequest) (*AgentMergeWhenReady, error) {
	projectID, err := projectIDFrom(input.ProjectID)
	if err != nil {
		return nil, err
	}
	row, isOn, err := s.findMerge(ctx, projectID, input.Number)
	if err != nil {
		return nil, err
	}
	repair, err := s.repairStandingOf(ctx, projectID, found)
	waits := waitsFor(found, row.Checks, s.now())
	switch {
	case repair == repairRuns:
		waits = waitsForRepair
	case repair == notReadYet && waits == "":
		waits = waitsForQuiet
	}
	switch {
	case err != nil:
		return nil, err
	case found.State == nodelink.PullRequestOpen && isOn:
		return &AgentMergeWhenReady{On: true, By: row.TurnedOnBy, Since: &row.TurnedOnAt, AtGitHub: row.AtGithub, WaitsFor: waits}, nil
	case mayMergeByItself(found):
		return &AgentMergeWhenReady{WaitsFor: waits, AtGitHub: found.Merge.MayLater && isHeldByRule(found)}, nil
	}
	return nil, nil
}

func (s *Service) findMerge(ctx context.Context, projectID uuid.UUID, number int64) (row store.AgentPullMerge, isOn bool, err error) {
	row, err = s.queries.GetAgentPullMerge(ctx, store.GetAgentPullMergeParams{ProjectID: projectID, Number: number})
	if errors.Is(err, pgx.ErrNoRows) {
		return store.AgentPullMerge{}, false, nil
	}
	if err != nil {
		return store.AgentPullMerge{}, false, fmt.Errorf("find out if a pull request is merged by itself: %w", err)
	}
	return row, true, nil
}

func mayMergeByItself(found *nodelink.AgentWholePullRequest) bool {
	return found.State == nodelink.PullRequestOpen && found.Merge.Command == nil && found.Merge.OpenDiscussions != nil && !slices.Contains(notByItself, found.Merge.Hindrance)
}

func waitsFor(found *nodelink.AgentWholePullRequest, checksBefore int64, now time.Time) string {
	merge, checks, quiet := found.Merge, checksOf(found), now.Sub(found.ChangedAt)
	switch {
	case merge.Hindrance == "draft" || merge.Hindrance == "conflicts":
		return merge.Hindrance
	case found.Failed > 0:
		return waitsForFailed
	case found.Running > 0:
		return waitsForChecks
	case checks < checksBefore && quiet >= settlesFor:
		return waitsForLateChecks
	case checks < checksBefore:
		return waitsForQuiet
	case found.Review == nodelink.ReviewChangesWanted || merge.ChangesWanted > 0:
		return waitsForChange
	case found.Review == nodelink.ReviewRequired || merge.AskedReviews > 0:
		return waitsForReview
	case merge.OpenDiscussions != nil && *merge.OpenDiscussions > 0:
		return waitsForDiscussions
	case merge.Hindrance != "":
		return known(merge.Hindrance, []string{nodelink.MergeBlocked, nodelink.MergeBehind}, nodelink.MergeUnknown)
	case quiet < settlesFor, checks == 0 && quiet < checksComeWithin:
		return waitsForQuiet
	default:
		return ""
	}
}

func checksOf(found *nodelink.AgentWholePullRequest) int64 {
	return found.Passed + found.Failed + found.Running
}

func (s *Service) mergeWhenReady(ctx context.Context, input *MergePullRequestInput) (*core.Output[AgentPullRequestDone], error) {
	asked := input.Body
	target, err := s.pullToChange(ctx, mergeWhenReadyAction, &input.PullRequestPathInput, asked.PullRequestPlace)
	if err != nil {
		return nil, err
	}
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	if caller.Login == "" {
		return nil, huma.Error403Forbidden("only a person can turn this on")
	}
	projectID, err := projectIDFrom(input.ProjectID)
	if err != nil {
		return nil, err
	}
	release, err := s.holdPull(ctx, projectID, input.Number)
	if err != nil {
		return nil, err
	}
	defer release()
	found, err := s.lookAtPull(ctx, asked.NodeID, asked.Directory, input.Number)
	switch {
	case err != nil:
		return nil, core.NodeError(err)
	case found.PullRequest == nil:
		return nil, huma.Error502BadGateway("GitHub did not answer this computer. Try again")
	case found.PullRequest.Merge.OpenDiscussions == nil:
		return nil, errOlderMerge
	case found.PullRequest.Merge.Command != nil:
		return nil, huma.Error409Conflict("this project merges with a command of its own, which only a person starts")
	}
	held := ""
	switch {
	case !mayMergeByItself(found.PullRequest):
		held = known(found.PullRequest.Merge.Hindrance, mergeHindrances, gitHubRefused)
	case found.PullRequest.Head != asked.Head:
		held = "moved"
	}
	if held != "" {
		s.record(ctx, mergeWhenReadyAction, target, core.Refused)
		return &core.Output[AgentPullRequestDone]{Body: AgentPullRequestDone{Hindrance: held}}, nil
	}
	err = s.queries.MergeAgentPullWhenReady(ctx, store.MergeAgentPullWhenReadyParams{
		ProjectID: projectID, Number: input.Number, Title: shorten.To(storable(found.PullRequest.Title), pullRequestTitleMax),
		NodeID: asked.NodeID, Directory: asked.Directory, Head: asked.Head, Base: found.PullRequest.Base, Method: asked.Method,
		Login: caller.Login, DeviceID: caller.DeviceID, TurnedOnBy: core.CallerName(ctx, s.devices, caller), Checks: checksOf(found.PullRequest), Now: s.now(),
	})
	if err != nil {
		return nil, fmt.Errorf("note that a pull request is merged by itself: %w", err)
	}
	s.record(ctx, mergeWhenReadyAction, target, core.Succeeded)
	s.expectMerges()
	return &core.Output[AgentPullRequestDone]{}, nil
}

func (s *Service) mergeByHand(ctx context.Context, input *PullRequestPathInput) (*core.Empty, error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	projectID, err := projectIDFrom(input.ProjectID)
	if err != nil {
		return nil, err
	}
	release, err := s.holdPull(ctx, projectID, input.Number)
	if err != nil {
		return nil, err
	}
	defer release()
	row, isOn, err := s.findMerge(ctx, projectID, input.Number)
	if err != nil || !isOn {
		return &core.Empty{}, err
	}
	target := pullTarget(row.NodeID, projectID, row.Number)
	if row.ToldGithub {
		if err := s.takeFromGitHub(ctx, row); err != nil {
			s.record(ctx, mergeByHandAction, target, core.Failed)
			return nil, huma.Error503ServiceUnavailable("GitHub may still merge it, because it could not be told through this computer. Try again, or turn it off on GitHub")
		}
	}
	if err := s.queries.EndAgentPullMerge(ctx, store.EndAgentPullMergeParams{ProjectID: projectID, Number: row.Number}); err != nil {
		return nil, fmt.Errorf("no longer merge a pull request by itself: %w", err)
	}
	s.record(ctx, mergeByHandAction, target, core.Succeeded)
	return &core.Empty{}, nil
}

func (s *Service) holdPull(ctx context.Context, projectID uuid.UUID, number int64) (release func(), err error) {
	release, err = s.locks.acquire(ctx, uuid.NewSHA1(projectID, strconv.AppendInt(nil, number, 10)))
	if err != nil {
		return nil, fmt.Errorf("wait for a pull request: %w", err)
	}
	return release, nil
}

func (s *Service) lookAtPull(ctx context.Context, nodeID, folder string, number int64) (found nodelink.AgentPullRequestRead, err error) {
	err = s.call(ctx, pullRequestsTimeout, nodeID, nodelink.MethodAgentPullRequest, nodelink.AgentPullRequestAsk{Directory: folder, Number: number}, &found)
	return found, err
}
