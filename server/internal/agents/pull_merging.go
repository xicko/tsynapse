package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	oneLookTimeout = time.Minute
	mostRefusals   = 3
	checksGivenUp  = 30 * time.Minute
)

var (
	soonOver = []string{waitsForChecks, waitsForQuiet, nodelink.MergeUnknown}
	byRules  = []string{waitsForChecks, waitsForReview, nodelink.MergeBlocked, nodelink.MergeBehind}
	notByNow = []string{waitsForFailed, waitsForLateChecks, waitsForChange, waitsForDiscussions}

	errGitHubSilent = errors.New("GitHub did not answer the computer")
	errKeptByGitHub = errors.New("GitHub does not turn off its automatic merge")
)

type mergeLook struct {
	again    time.Duration
	atGitHub bool
	refusals int32
	ended    wording.Text
	outcome  core.Outcome
}

func (s *Service) expectMerges() {
	poke.Send(s.mergesMoved)
}

func (s *Service) mergeWhatIsReady(ctx context.Context) (next time.Duration, isAny bool, err error) {
	return careForDue(ctx, s.now, s.queries.ListAgentPullMerges, func(row store.AgentPullMerge) time.Time { return row.LookAt }, s.careForMerge)
}

func mergeKept(row store.AgentPullMerge) pullKept {
	return pullKept{projectID: row.ProjectID, number: row.Number, title: row.Title, nodeID: row.NodeID, login: row.Login, seenAt: row.SeenAt, movedAt: row.TurnedOnAt}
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
		repair, err := s.repairStandingOf(ctx, row.ProjectID, found)
		if err != nil {
			return err
		}
		look, row.SeenAt = s.decideOnMerge(ctx, row, found, repair), s.now()
	}
	if !look.ended.IsEmpty() {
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
	switch because := s.whyLeft(ctx, mergeKept(row)); {
	case because.IsEmpty():
	case because == loginGone:
		return s.stopMerging(ctx, row, because), nil, nil
	default:
		return mergeLook{ended: leftAtGitHub(row, noLongerMerged(because)), outcome: core.Refused}, nil, nil
	}
	isAllowed, err := s.queries.MayChangeGitHub(ctx, row.NodeID)
	if err != nil {
		return mergeLook{}, nil, fmt.Errorf("find out if a computer may write to GitHub: %w", err)
	}
	if !isAllowed {
		return s.stopMerging(ctx, row, wording.Say("changes on GitHub through %s were turned off", s.computerInWords(ctx, row.NodeID))), nil, nil
	}
	if !s.isLinked(row.NodeID) {
		return mergeLook{again: looksSoon, atGitHub: row.AtGithub}, nil, nil
	}
	read, err := s.lookAtPull(ctx, row.NodeID, row.Directory, row.Number)
	if nodelink.HasCode(err, nodelink.CodeNotFound) {
		return mergeLook{ended: noLongerMerged(wording.Say("it is gone")), outcome: core.Refused}, nil, nil
	}
	if err != nil {
		s.logger.Warn("a pull request was not looked at", "node", row.NodeID, "pullRequest", row.Number, "error", err)
	}
	return mergeLook{again: looksLater, atGitHub: row.AtGithub}, read.PullRequest, nil
}

func noLongerMerged(because wording.Text) wording.Text {
	return wording.Say("No longer merged by itself: %s", because)
}

func leftAtGitHub(row store.AgentPullMerge, ended wording.Text) wording.Text {
	if !row.ToldGithub {
		return ended
	}
	return stillAtGitHub(ended)
}

func stillAtGitHub(ended wording.Text) wording.Text {
	return wording.Say("%s. GitHub may still merge it", ended)
}

func (s *Service) decideOnMerge(ctx context.Context, row store.AgentPullMerge, found *nodelink.AgentWholePullRequest, repair repairStanding) mergeLook {
	missing := waitsFor(found, row.Checks, s.now())
	switch {
	case found.State == nodelink.PullRequestMerged:
		return mergeLook{ended: wording.Say("Merged into %s", found.Base)}
	case found.State != nodelink.PullRequestOpen:
		return mergeLook{ended: wording.Say("Closed without a merge")}
	case found.Fork && found.Head != row.Head:
		return s.stopMerging(ctx, row, wording.Say("something was pushed to it from another repository, so look at it again"))
	case found.Base != row.Base:
		return s.stopMerging(ctx, row, wording.Say("it would go into another branch now, %s", found.Base))
	case !mayMergeByItself(found):
		return s.stopMerging(ctx, row, wording.Say("the project or the repository merges in another way now"))
	case row.AtGithub && !found.Merge.Later:
		return mergeLook{ended: noLongerMerged(wording.Say("that was turned off on GitHub"))}
	case s.isStill(found, mergeKept(row)):
		return s.stopMerging(ctx, row, nothingMoved())
	case row.FewerSince != nil && s.now().Sub(*row.FewerSince) >= checksGivenUp:
		return s.stopMerging(ctx, row, wording.Say("only %d of %d checks began within %d minutes", checksOf(found), row.Checks, int(checksGivenUp.Minutes())))
	case repair == repairRuns, found.Merge.Later && slices.Contains(notByNow, missing):
		return s.holdMerge(ctx, row, found)
	case found.Merge.Later && repair == notReadYet:
		return s.readFirst(ctx, row, true)
	case found.Merge.Later:
		return mergeLook{again: looksLater, atGitHub: true}
	}
	return s.mergeIfReady(ctx, row, found, missing, repair)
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

func (s *Service) holdMerge(ctx context.Context, row store.AgentPullMerge, found *nodelink.AgentWholePullRequest) mergeLook {
	if found.Merge.Later || row.ToldGithub {
		err := s.takeFromGitHub(ctx, row)
		if errors.Is(err, errKeptByGitHub) {
			return mergeLook{ended: stillAtGitHub(noLongerMerged(wording.Say("it has to wait, but GitHub does not turn off its automatic merge"))), outcome: core.Refused}
		}
		if err != nil {
			s.logger.Warn("a merge was not taken back from GitHub", "pullRequest", row.Number, "error", err)
		}
	}
	return mergeLook{again: looksSoon}
}

func (s *Service) readFirst(ctx context.Context, row store.AgentPullMerge, isAtGitHub bool) mergeLook {
	if err := s.queries.LookAtAgentPullRepair(ctx, store.LookAtAgentPullRepairParams{Now: s.now(), ProjectID: row.ProjectID, Number: row.Number}); err != nil {
		s.logger.Warn("look at a pull request before it is merged", "pullRequest", row.Number, "error", err)
	}
	poke.Send(s.repairsMoved)
	return mergeLook{again: looksSoon, atGitHub: isAtGitHub}
}

func (s *Service) mergeIfReady(ctx context.Context, row store.AgentPullMerge, found *nodelink.AgentWholePullRequest, missing string, repair repairStanding) mergeLook {
	look := mergeLook{again: looksLater}
	if slices.Contains(soonOver, missing) {
		look.again = looksSoon
	}
	ask := nodelink.AgentMergeAsk{AgentPullRequestAsk: nodelink.AgentPullRequestAsk{Directory: row.Directory, Number: row.Number}, Head: found.Head, Method: row.Method}
	isForGitHub := found.Merge.MayLater && slices.Contains(byRules, missing) && isHeldByRule(found)
	switch {
	case missing != "" && !isForGitHub:
		return look
	case repair == notReadYet:
		return s.readFirst(ctx, row, false)
	case isForGitHub:
		return s.leaveToGitHub(ctx, row, ask, look)
	}
	done, err := s.tellGitHub(ctx, row, nodelink.MethodAgentMergePullRequest, ask)
	switch {
	case err != nil:
		s.logger.Warn("a merge is not confirmed", "node", row.NodeID, "pullRequest", row.Number, "error", err)
		return mergeLook{again: looksSoon}
	case done.Hindrance == "":
		return mergeLook{ended: wording.Say("Merged into %s", found.Base), outcome: core.Succeeded}
	case known(done.Hindrance, mergeHindrances, gitHubRefused) == gitHubRefused:
		if refusals := row.Refusals + 1; refusals < mostRefusals {
			return mergeLook{again: looksSoon, refusals: refusals}
		}
		return mergeLook{ended: wording.Say("Not merged: GitHub refused it. %s", done.Said), outcome: core.Refused}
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

func (s *Service) stopMerging(ctx context.Context, row store.AgentPullMerge, because wording.Text) mergeLook {
	if row.ToldGithub {
		err := s.takeFromGitHub(ctx, row)
		if errors.Is(err, errKeptByGitHub) {
			return mergeLook{ended: stillAtGitHub(noLongerMerged(because)), outcome: core.Refused}
		}
		if err != nil {
			return mergeLook{again: looksSoon}
		}
	}
	return mergeLook{ended: noLongerMerged(because), outcome: core.Refused}
}

func (s *Service) takeFromGitHub(ctx context.Context, row store.AgentPullMerge) error {
	done, err := s.tellGitHub(ctx, row, nodelink.MethodAgentMergeNever, nodelink.AgentPullRequestAsk{Directory: row.Directory, Number: row.Number})
	switch {
	case err == nil && done.Hindrance != "":
		return s.keptByGitHub(ctx, row, done.Said)
	case err != nil && !nodelink.HasCode(err, nodelink.CodeNotFound):
		return err
	}
	return s.noteToldGitHub(ctx, row, false)
}

func (s *Service) keptByGitHub(ctx context.Context, row store.AgentPullMerge, said string) error {
	times, err := s.queries.CountAgentPullKeptByGitHub(context.WithoutCancel(ctx), store.CountAgentPullKeptByGitHubParams{ProjectID: row.ProjectID, Number: row.Number})
	if err != nil {
		return fmt.Errorf("count how often GitHub kept a merge: %w", err)
	}
	if times < mostRefusals {
		return fmt.Errorf("GitHub refused %d times to turn off its automatic merge: %s", times, said)
	}
	return errKeptByGitHub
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
	if err := s.pushPull(ctx, mergeKept(row), look.ended); err != nil {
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
