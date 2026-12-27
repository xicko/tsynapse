package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	looksSoon      = time.Minute
	looksLater     = 5 * time.Minute
	oneLookTimeout = time.Minute
	waitsAtMost    = 14 * 24 * time.Hour
	mostRefusals   = 3
	checksGivenUp  = 30 * time.Minute

	notMerged        = "Not merged: "
	noLongerByItself = "No longer merged by itself: "
)

var (
	soonOver = []string{waitsForChecks, waitsForQuiet, nodelink.MergeUnknown}
	byRules  = []string{waitsForChecks, waitsForReview, nodelink.MergeBlocked, nodelink.MergeBehind}
	notByNow = []string{waitsForFailed, waitsForLateChecks, waitsForChange, waitsForDiscussions}

	errGitHubSilent = errors.New("GitHub did not answer the computer")
)

type mergeLook struct {
	again    time.Duration
	atGitHub bool
	refusals int32
	ended    string
	outcome  core.Outcome
}

func (s *Service) expectMerges() {
	select {
	case s.mergesMoved <- struct{}{}:
	default:
	}
}

func (s *Service) keepMerging(ctx context.Context) {
	for {
		next, isAny, err := s.mergeWhatIsReady(ctx)
		if err != nil && ctx.Err() == nil {
			s.logger.Error("merge pull requests that are ready", "error", err)
			next, isAny = looksSoon, true
		}
		var due <-chan time.Time
		if isAny {
			due = time.After(max(next, time.Second))
		}
		select {
		case <-ctx.Done():
			return
		case <-due:
		case <-s.mergesMoved:
		}
	}
}

func (s *Service) mergeWhatIsReady(ctx context.Context) (next time.Duration, isAny bool, err error) {
	rows, err := s.queries.ListAgentPullMerges(ctx)
	if err != nil {
		return 0, false, fmt.Errorf("list the pull requests that are merged by themselves: %w", err)
	}
	var failures []error
	for _, row := range rows {
		if s.now().Before(row.LookAt) {
			break
		}
		if err := s.careForMerge(ctx, row); err != nil {
			failures = append(failures, fmt.Errorf("look after pull request %d: %w", row.Number, err))
		}
	}
	if len(failures) > 0 {
		return 0, false, errors.Join(failures...)
	}
	rows, err = s.queries.ListAgentPullMerges(ctx)
	if err != nil || len(rows) == 0 {
		return 0, false, err
	}
	return rows[0].LookAt.Sub(s.now()), true, nil
}

func (s *Service) careForMerge(ctx context.Context, listed store.AgentPullMerge) error {
	ctx, cancel := context.WithTimeout(ctx, oneLookTimeout)
	defer cancel()
	release, err := s.holdPull(ctx, listed.ProjectID, listed.Number)
	if err != nil {
		return err
	}
	defer release()
	row, isOn, err := s.findMerge(ctx, listed.ProjectID, listed.Number)
	if err != nil || !isOn {
		return err
	}
	ctx = identity.WithCaller(ctx, identity.Caller{Login: row.Login, DeviceID: row.DeviceID, DeviceName: row.TurnedOnBy})
	look, found, err := s.lookForMerge(ctx, row)
	if err != nil {
		return err
	}
	if found != nil {
		row.FewerSince = s.fewerSince(row, found)
		look, row.SeenAt = s.decideOnMerge(ctx, row, found), s.now()
	}
	if look.ended != "" {
		return s.endMerge(context.WithoutCancel(ctx), row, look)
	}
	if found != nil {
		row.Checks = max(row.Checks, checksOf(found))
	}
	err = s.queries.PlanAgentPullMerge(ctx, store.PlanAgentPullMergeParams{ProjectID: row.ProjectID, Number: row.Number, LookAt: s.now().Add(look.again), AtGithub: look.atGitHub, Refusals: look.refusals, SeenAt: row.SeenAt, Checks: row.Checks, FewerSince: row.FewerSince})
	if err != nil {
		return fmt.Errorf("plan the next look: %w", err)
	}
	return nil
}

func (s *Service) lookForMerge(ctx context.Context, row store.AgentPullMerge) (look mergeLook, found *nodelink.AgentWholePullRequest, err error) {
	if s.now().Sub(row.SeenAt) >= waitsAtMost {
		return mergeLook{ended: noLongerByItself + s.computer(ctx, row.NodeID) + " could not look at it for " + daysText(waitsAtMost) + leftAtGitHub(row), outcome: core.Refused}, nil, nil
	}
	if !s.mayUse(identity.Caller{Login: row.Login}) {
		return s.stopMerging(ctx, row, "the login that turned it on may no longer use this hub"), nil, nil
	}
	isAllowed, err := s.queries.MayChangeGitHub(ctx, row.NodeID)
	if err != nil {
		return mergeLook{}, nil, fmt.Errorf("find out if a computer may write to GitHub: %w", err)
	}
	if !isAllowed {
		return s.stopMerging(ctx, row, "changes on GitHub through "+s.computer(ctx, row.NodeID)+" were turned off"), nil, nil
	}
	if !s.isLinked(row.NodeID) {
		return mergeLook{again: looksSoon, atGitHub: row.AtGithub}, nil, nil
	}
	read, err := s.lookAtPull(ctx, row.NodeID, row.Directory, row.Number)
	if nodelink.HasCode(err, nodelink.CodeNotFound) {
		return mergeLook{ended: noLongerByItself + "it is gone", outcome: core.Refused}, nil, nil
	}
	if err != nil {
		s.logger.Warn("a pull request was not looked at", "node", row.NodeID, "pullRequest", row.Number, "error", err)
	}
	return mergeLook{again: looksLater, atGitHub: row.AtGithub}, read.PullRequest, nil
}

func daysText(span time.Duration) string {
	return fmt.Sprintf("%d days", int(span.Hours()/24))
}

func leftAtGitHub(row store.AgentPullMerge) string {
	if !row.ToldGithub {
		return ""
	}
	return ". GitHub may still merge it"
}

func (s *Service) decideOnMerge(ctx context.Context, row store.AgentPullMerge, found *nodelink.AgentWholePullRequest) mergeLook {
	switch quiet := s.now().Sub(latest(found.ChangedAt, row.TurnedOnAt)); {
	case found.State == nodelink.PullRequestMerged:
		return mergeLook{ended: "Merged into " + found.Base}
	case found.State != nodelink.PullRequestOpen:
		return mergeLook{ended: "Closed without a merge"}
	case found.Fork && found.Head != row.Head:
		return s.stopMerging(ctx, row, "something was pushed to it from another repository, so look at it again")
	case found.Base != row.Base:
		return s.stopMerging(ctx, row, "it would go into another branch now, "+found.Base)
	case !mayMergeByItself(found):
		return s.stopMerging(ctx, row, "the project or the repository merges in another way now")
	case row.AtGithub && !found.Merge.Later:
		return mergeLook{ended: noLongerByItself + "that was turned off on GitHub"}
	case quiet >= waitsAtMost:
		return s.stopMerging(ctx, row, "nothing happened for "+daysText(waitsAtMost))
	case row.FewerSince != nil && s.now().Sub(*row.FewerSince) >= checksGivenUp:
		return s.stopMerging(ctx, row, fmt.Sprintf("only %d of %d checks began within %d minutes", checksOf(found), row.Checks, int(checksGivenUp.Minutes())))
	case found.Merge.Later && slices.Contains(notByNow, waitsFor(found, row.Checks, s.now())):
		return s.holdMerge(ctx, row)
	case found.Merge.Later:
		return mergeLook{again: looksLater, atGitHub: true}
	}
	return s.mergeIfReady(ctx, row, found)
}

func (s *Service) fewerSince(row store.AgentPullMerge, found *nodelink.AgentWholePullRequest) *time.Time {
	if waitsFor(found, row.Checks, s.now()) != waitsForLateChecks {
		return nil
	}
	if row.FewerSince != nil {
		return row.FewerSince
	}
	return new(s.now())
}

func (s *Service) holdMerge(ctx context.Context, row store.AgentPullMerge) mergeLook {
	if err := s.takeFromGitHub(ctx, row); err != nil {
		s.logger.Warn("a merge was not taken back from GitHub", "pullRequest", row.Number, "error", err)
	}
	return mergeLook{again: looksSoon}
}

func (s *Service) mergeIfReady(ctx context.Context, row store.AgentPullMerge, found *nodelink.AgentWholePullRequest) mergeLook {
	missing := waitsFor(found, row.Checks, s.now())
	look := mergeLook{again: looksLater}
	if slices.Contains(soonOver, missing) {
		look.again = looksSoon
	}
	ask := nodelink.AgentMergeAsk{AgentPullRequestAsk: nodelink.AgentPullRequestAsk{Directory: row.Directory, Number: row.Number}, Head: found.Head, Method: row.Method}
	switch {
	case missing != "" && found.Merge.MayLater && slices.Contains(byRules, missing) && isHeldByRule(found):
		return s.leaveToGitHub(ctx, row, ask, look)
	case missing != "":
		return look
	}
	done, err := s.tellGitHub(ctx, row, nodelink.MethodAgentMergePullRequest, ask)
	switch {
	case err != nil:
		s.logger.Warn("a merge is not confirmed", "node", row.NodeID, "pullRequest", row.Number, "error", err)
		return mergeLook{again: looksSoon}
	case done.Hindrance == "":
		return mergeLook{ended: "Merged into " + found.Base, outcome: core.Succeeded}
	case known(done.Hindrance, mergeHindrances, gitHubRefused) == gitHubRefused:
		if refusals := row.Refusals + 1; refusals < mostRefusals {
			return mergeLook{again: looksSoon, refusals: refusals}
		}
		return mergeLook{ended: notMerged + "GitHub refused it. " + done.Said, outcome: core.Refused}
	default:
		return mergeLook{again: looksSoon}
	}
}

func (s *Service) leaveToGitHub(ctx context.Context, row store.AgentPullMerge, ask nodelink.AgentMergeAsk, look mergeLook) mergeLook {
	if err := s.noteToldGitHub(ctx, row, true); err != nil {
		s.logger.Warn("a merge was not left to GitHub", "pullRequest", row.Number, "error", err)
		return look
	}
	done, err := s.tellGitHub(ctx, row, nodelink.MethodAgentMergeLater, ask)
	switch {
	case err != nil:
		s.logger.Warn("a merge for later is not confirmed", "node", row.NodeID, "pullRequest", row.Number, "error", err)
		return mergeLook{again: looksSoon}
	case done.Hindrance != "":
		if err := s.noteToldGitHub(ctx, row, false); err != nil {
			s.logger.Warn("a refused merge for later was not noted", "pullRequest", row.Number, "error", err)
		}
		return look
	default:
		return mergeLook{again: looksLater, atGitHub: true}
	}
}

func (s *Service) noteToldGitHub(ctx context.Context, row store.AgentPullMerge, isTold bool) error {
	err := s.queries.NoteAgentPullToldGitHub(context.WithoutCancel(ctx), store.NoteAgentPullToldGitHubParams{ProjectID: row.ProjectID, Number: row.Number, ToldGithub: isTold})
	if err != nil {
		return fmt.Errorf("note what GitHub was told about a merge: %w", err)
	}
	return nil
}

func isHeldByRule(found *nodelink.AgentWholePullRequest) bool {
	return found.Merge.Hindrance == nodelink.MergeBlocked || found.Merge.Hindrance == nodelink.MergeBehind
}

func latest(one, other time.Time) time.Time {
	if one.After(other) {
		return one
	}
	return other
}

func (s *Service) stopMerging(ctx context.Context, row store.AgentPullMerge, because string) mergeLook {
	if row.ToldGithub {
		if err := s.takeFromGitHub(ctx, row); err != nil {
			return mergeLook{again: looksSoon}
		}
	}
	return mergeLook{ended: noLongerByItself + because, outcome: core.Refused}
}

func (s *Service) takeFromGitHub(ctx context.Context, row store.AgentPullMerge) error {
	done, err := s.tellGitHub(ctx, row, nodelink.MethodAgentMergeNever, nodelink.AgentPullRequestAsk{Directory: row.Directory, Number: row.Number})
	if err == nil && done.Hindrance != "" {
		return errGitHubSilent
	}
	if err != nil && !nodelink.HasCode(err, nodelink.CodeNotFound) {
		return err
	}
	return s.noteToldGitHub(ctx, row, false)
}

func (s *Service) tellGitHub(ctx context.Context, row store.AgentPullMerge, method string, ask any) (done nodelink.AgentPullRequestDone, err error) {
	if err := s.call(ctx, gitHubChangeTimeout, row.NodeID, method, ask, &done); err != nil {
		return done, err
	}
	if done.Obstacle != "" {
		return done, errGitHubSilent
	}
	return done, nil
}

func (s *Service) endMerge(ctx context.Context, row store.AgentPullMerge, look mergeLook) error {
	if err := s.pushPull(ctx, row, look.ended); err != nil {
		return err
	}
	if err := s.queries.EndAgentPullMerge(ctx, store.EndAgentPullMergeParams{ProjectID: row.ProjectID, Number: row.Number}); err != nil {
		return fmt.Errorf("end the merge of a pull request: %w", err)
	}
	if look.outcome != "" {
		s.record(ctx, mergeAction, pullTarget(row.NodeID, row.ProjectID, row.Number), look.outcome)
	}
	return nil
}

func (s *Service) pushPull(ctx context.Context, row store.AgentPullMerge, body string) error {
	project, err := s.queries.GetAgentProject(ctx, row.ProjectID)
	if err != nil {
		return fmt.Errorf("read the project of a pull request: %w", err)
	}
	number := strconv.FormatInt(row.Number, 10)
	err = s.push.Send(ctx, core.Message{
		Title:       oneLine(fmt.Sprintf("%s: #%s %s", projectName(project), number, row.Title), pushLimit),
		Body:        oneLine(body, pushLimit),
		Category:    pushCategory,
		Key:         "pull:" + row.ProjectID.String() + "#" + number,
		OnComputers: true,
		Data:        map[string]string{"projectId": row.ProjectID.String(), "pullRequest": number},
	})
	if err != nil {
		return fmt.Errorf("tell the end of a pull request: %w", err)
	}
	return nil
}
