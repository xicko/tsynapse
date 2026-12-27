package agents

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const oneRepairTimeout = 2 * time.Minute

type repairLook struct {
	again   time.Duration
	isOver  bool
	because wording.Text
}

func repairEnds(because wording.Text) repairLook {
	return repairLook{isOver: true, because: because}
}

func (s *Service) repairWhatNeedsIt(ctx context.Context) (next time.Duration, isAny bool, err error) {
	return careForDue(ctx, s.now, s.queries.ListAgentPullRepairs, func(row store.AgentPullRepair) time.Time { return row.LookAt }, s.careForRepair)
}

func repairKept(row *store.AgentPullRepair) pullKept {
	return pullKept{projectID: row.ProjectID, number: row.Number, title: row.Title, nodeID: row.NodeID, login: row.Login, seenAt: row.SeenAt, movedAt: row.TurnedOnAt}
}

func (s *Service) careForRepair(ctx context.Context, listed store.AgentPullRepair) error {
	ctx, cancel := context.WithTimeout(ctx, oneRepairTimeout)
	defer cancel()
	release, err := s.holdPull(ctx, listed.ProjectID, listed.Number)
	if err != nil {
		return err
	}
	defer release()
	row, isOn, err := s.findRepair(ctx, listed.ProjectID, listed.Number)
	if err != nil || !isOn {
		return err
	}
	maker := identity.Caller{Login: row.Login, DeviceID: row.DeviceID, DeviceName: row.TurnedOnBy}
	ctx = identity.WithCaller(ctx, maker)
	look, err := s.lookForRepair(ctx, &row, maker)
	if err != nil {
		return err
	}
	if look.isOver {
		isEnded, err := s.endRepair(ctx, &row, look.because)
		if err != nil || isEnded {
			return err
		}
		look.again = looksSoon
	}
	err = s.queries.SaveAgentPullRepair(context.WithoutCancel(ctx), store.SaveAgentPullRepairParams{
		ProjectID: row.ProjectID, Number: row.Number, LookAt: s.now().Add(look.again), SeenAt: row.SeenAt, ReadThrough: row.ReadThrough,
		Repairs: row.Repairs, RepairedHead: row.RepairedHead, SessionID: row.SessionID,
		RunID: row.RunID, RunText: row.RunText, RunFrom: row.RunFrom, RunBegun: row.RunBegun, AnsweredHead: row.AnsweredHead,
	})
	if err != nil {
		return fmt.Errorf("plan the next look at a repair: %w", err)
	}
	return nil
}

func (s *Service) endRepair(ctx context.Context, row *store.AgentPullRepair, because wording.Text) (isEnded bool, err error) {
	if !because.IsEmpty() {
		if isEnded, err := s.tellRepairEnd(ctx, row, because); err != nil || !isEnded {
			return false, err
		}
	}
	if err := s.queries.EndAgentPullRepair(context.WithoutCancel(ctx), store.EndAgentPullRepairParams{ProjectID: row.ProjectID, Number: row.Number}); err != nil {
		return false, fmt.Errorf("end the repairs of a pull request: %w", err)
	}
	s.expectMerges()
	return true, nil
}

func (s *Service) tellRepairEnd(ctx context.Context, row *store.AgentPullRepair, because wording.Text) (isTold bool, err error) {
	target := pullTarget(row.NodeID, row.ProjectID, row.Number)
	merge, isMerging, err := s.findMerge(ctx, row.ProjectID, row.Number)
	if err != nil {
		return false, err
	}
	if !isMerging {
		s.record(ctx, repairByItselfAction, target, core.Refused)
		return true, s.pushPull(ctx, repairKept(row), wording.Say("No longer repaired by itself: %s", because))
	}
	if merge.ToldGithub {
		err := s.takeFromGitHub(ctx, merge)
		if err != nil && !errors.Is(err, errKeptByGitHub) && s.now().Sub(row.SeenAt) < waitsAtMost {
			s.logger.Warn("a merge was not taken back after the last repair", "pullRequest", row.Number, "error", err)
			return false, nil
		}
		merge.ToldGithub = err != nil
	}
	s.record(ctx, repairByItselfAction, target, core.Refused)
	return true, s.endMerge(context.WithoutCancel(ctx), merge, mergeLook{ended: leftAtGitHub(merge, wording.Say("No longer repaired or merged by itself: %s", because)), outcome: core.Refused})
}

func (s *Service) lookForRepair(ctx context.Context, row *store.AgentPullRepair, maker identity.Caller) (repairLook, error) {
	if because := s.whyLeft(ctx, repairKept(row)); !because.IsEmpty() {
		return repairEnds(because), nil
	}
	if row.RunID != nil {
		return s.followRepair(ctx, row, maker)
	}
	if !s.isLinked(row.NodeID) {
		return repairLook{again: looksSoon}, nil
	}
	read, err := s.lookAtPull(ctx, row.NodeID, row.Directory, row.Number)
	switch {
	case nodelink.HasCode(err, nodelink.CodeNotFound):
		return repairEnds(wording.Say("it is gone")), nil
	case err != nil:
		s.logger.Warn("a pull request was not looked at", "node", row.NodeID, "pullRequest", row.Number, "error", err)
		return repairLook{again: looksLater}, nil
	case read.PullRequest == nil:
		return repairLook{again: looksLater}, nil
	}
	row.SeenAt = s.now()
	switch {
	case read.PullRequest.State != nodelink.PullRequestOpen:
		return repairLook{isOver: true}, nil
	case read.PullRequest.Merge.Hindrance == mayNotWrite:
		return repairEnds(wording.Say("the account of the GitHub CLI may no longer write to the repository")), nil
	case s.isStill(read.PullRequest, repairKept(row)):
		return repairEnds(nothingMoved()), nil
	}
	return s.repairIfNeeded(ctx, row, read.PullRequest)
}

func (s *Service) followRepair(ctx context.Context, row *store.AgentPullRepair, maker identity.Caller) (repairLook, error) {
	if row.SessionID == nil && !row.RunBegun && row.RunFrom == "" {
		return repairEnds(wording.Say("the session was deleted")), nil
	}
	progress, err := s.DeliverPrompt(ctx, core.ScheduledPrompt{
		RunID: *row.RunID, Maker: maker, Text: row.RunText, Title: shorten.Line(fmt.Sprintf("#%d %s", row.Number, row.Title), questionTitleLimit),
		SessionID: idText(row.SessionID), Begun: row.RunBegun,
		NodeID: row.NodeID, Provider: row.Provider, Directory: row.Directory, Model: row.Model, Effort: row.Effort,
		ApprovalPolicy: row.ApprovalPolicy, WorktreeFrom: row.RunFrom, BegunBy: begunByRepair,
	})
	if err != nil {
		return repairLook{}, err
	}
	if s.isLinked(row.NodeID) {
		row.SeenAt = s.now()
	}
	if sessionID, err := uuid.Parse(progress.SessionID); err == nil {
		row.SessionID = &sessionID
	}
	row.RunBegun = row.RunBegun || progress.Sent
	switch progress.State {
	case core.PromptFinished:
		row.RunID, row.RunText, row.RunFrom, row.RunBegun = nil, "", "", false
	case core.PromptWaits, core.PromptWorks:
	case core.PromptFailed:
		return repairEnds(wording.Known(progress.Reason)), nil
	case core.PromptDropped:
		return repairEnds(wording.Say("what was sent to the agent was taken back")), nil
	}
	return repairLook{again: looksSoon}, nil
}

func (s *Service) repairIfNeeded(ctx context.Context, row *store.AgentPullRepair, found *nodelink.AgentWholePullRequest) (repairLook, error) {
	isFailing := found.Failed > 0 && found.Running == 0
	isRepaired, isAnswered := found.Head == row.RepairedHead, found.Head == row.AnsweredHead
	calm := repairLook{again: looksLater}
	if found.Running > 0 {
		calm.again = looksSoon
	}
	switch {
	case found.Running > 0 && (isRepaired || isAnswered):
		return calm, nil
	case isFailing && isRepaired:
		return repairEnds(wording.Say("the agent ended its turn, and the checks still fail")), nil
	case isAnswered:
		return repairEnds(wording.Say("the agent ended its turn without a push, so read what it says")), nil
	}
	row.RepairedHead, row.AnsweredHead = "", ""
	switch {
	case !isFailing && !found.ChangedAt.After(row.ReadThrough):
		return calm, nil
	case s.now().Sub(found.ChangedAt) < settlesFor:
		return repairLook{again: looksSoon}, nil
	}
	wishes, err := s.wishesOf(ctx, row.NodeID, row.Directory, found, row.ReadThrough)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return repairEnds(wording.Say("tsynapse on the computer is too old for it")), nil
	}
	if err != nil {
		s.logger.Warn("the comments of a pull request were not read", "node", row.NodeID, "pullRequest", row.Number, "error", err)
		wishes.Obstacle = nodelink.PullRequestUnreachable
	}
	if wishes.Obstacle != "" {
		return repairLook{again: looksLater}, nil
	}
	if !isFailing && len(wishes.Items) == 0 {
		row.ReadThrough = clock.Later(wishes.Through, found.ChangedAt)
		return calm, nil
	}
	if row.Repairs >= mostRepairs {
		return repairEnds(wording.Say("it still needs a repair after %d of them. Look at it before you turn it on again", mostRepairs)), nil
	}
	session, isBusy, err := s.whoRepairs(ctx, row, wishes.Folder)
	switch {
	case err != nil:
		return repairLook{}, err
	case isBusy:
		return calm, nil
	case session == nil && wishes.From == "":
		return repairEnds(wording.Say("neither its branch nor %s is on the computer", shorten.Line(found.Base, branchLimit))), nil
	}
	return repairLook{}, s.planRepair(row, found, wishes, session, isFailing)
}

func (s *Service) planRepair(row *store.AgentPullRepair, found *nodelink.AgentWholePullRequest, wishes nodelink.AgentPullWishes, session *uuid.UUID, isFailing bool) error {
	runID, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("name a repair: %w", err)
	}
	row.RunID, row.SessionID, row.RunFrom, row.RunBegun = &runID, session, wishes.From, false
	row.RunText = repairText(found, wishes.Items, isFailing)
	row.ReadThrough = wishes.Through
	if !wishes.More {
		row.ReadThrough = clock.Later(wishes.Through, found.ChangedAt)
	}
	row.Repairs++
	if isFailing {
		row.RepairedHead = found.Head
	}
	if len(wishes.Items) > 0 {
		row.AnsweredHead = found.Head
	}
	s.expectMerges()
	return nil
}

func (s *Service) whoRepairs(ctx context.Context, row *store.AgentPullRepair, folder string) (sessionID *uuid.UUID, isBusy bool, err error) {
	var asked []uuid.UUID
	if row.SessionID != nil {
		asked = append(asked, *row.SessionID)
	}
	if folder != "" {
		there, err := s.queries.ListLastAgentSessionsInFolders(ctx, store.ListLastAgentSessionsInFoldersParams{NodeID: row.NodeID, Folders: []string{folder}})
		if err != nil {
			return nil, false, fmt.Errorf("find the agent of a pull request: %w", err)
		}
		for _, one := range there {
			asked = append(asked, one.ID)
		}
	}
	for _, id := range asked {
		session, err := s.find(ctx, id)
		if errors.Is(err, errUnknownSession) {
			continue
		}
		if err != nil {
			return nil, false, err
		}
		if canRepair(session) {
			return &id, !isTurnOver(session), nil
		}
	}
	return nil, false, nil
}

func canRepair(session store.AgentSession) bool {
	return (isActive(session.State) || session.ResumeToken != "") && !session.WorktreeRemoved && !session.IsQuestion && session.OpinionOf == nil && session.ApprovalPolicy != readOnlyPolicy
}
