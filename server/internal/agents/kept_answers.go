package agents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	takeBackAnswerAction = "agent.take_back_answer"

	decisionAllow = "allow"
	decisionDeny  = "deny"

	cameTooLate = "the computer was not back in time to get the answer"
)

var (
	errNoKeptAnswer  = errors.New("no answer waits for the computer any more")
	errOtherQuestion = nodelink.Errorf(nodelink.CodeForbidden, "the approval belongs to another question")
)

type AgentKeptAnswer struct {
	Decision   string        `json:"decision" enum:"allow,deny"`
	Reason     string        `json:"reason,omitempty" translate:"no"`
	ForSession bool          `json:"forSession,omitempty"`
	Answers    []AgentAnswer `json:"answers,omitempty" nullable:"false"`
	GivenBy    string        `json:"givenBy" doc:"The device that gave it"`
	GivenAt    time.Time     `json:"givenAt"`
}

type keptAnswer struct {
	AgentKeptAnswer
	Name  string   `json:"name"`
	Login string   `json:"login"`
	Tags  []string `json:"tags,omitempty"`
}

func (k keptAnswer) given() answer {
	return answer{
		allow: k.Decision == decisionAllow, forSession: k.ForSession, reason: k.Reason, answers: k.Answers,
		deviceID: k.GivenBy, by: k.Name, sender: identity.Caller{Login: k.Login, Tags: k.Tags},
	}
}

func (k keptAnswer) isRepeatedBy(given answer) bool {
	own := k.given()
	return len(given.always) == 0 && own.allow == given.allow && own.forSession == given.forSession && own.reason == given.reason &&
		slices.EqualFunc(own.answers, given.answers, func(one, other AgentAnswer) bool { return reflect.DeepEqual(one, other) })
}

func (k keptAnswer) isOverruledBy(given answer, kind string) bool {
	return k.Decision == decisionAllow && !given.allow && kind != kindQuestion
}

func keptIn(approval store.AgentApproval) (*keptAnswer, error) {
	if approval.KeptAnswer == nil {
		return nil, nil
	}
	var kept keptAnswer
	if err := json.Unmarshal(approval.KeptAnswer, &kept); err != nil {
		return nil, fmt.Errorf("read a kept answer: %w", err)
	}
	return &kept, nil
}

func (c *change) keep(ctx context.Context, approvalID uuid.UUID, given answer) (store.AgentApproval, error) {
	kept := keptAnswer{
		AgentKeptAnswer: AgentKeptAnswer{
			Decision: decisionDeny, Reason: given.reason, ForSession: given.forSession, Answers: given.answers, GivenBy: given.deviceID, GivenAt: c.now,
		},
		Name: given.by, Login: given.sender.Login, Tags: given.sender.Tags,
	}
	if given.allow {
		kept.Decision = decisionAllow
	}
	encoded, err := json.Marshal(kept)
	if err != nil {
		return store.AgentApproval{}, fmt.Errorf("encode a kept answer: %w", err)
	}
	return c.replaceKept(ctx, approvalID, encoded)
}

func (c *change) replaceKept(ctx context.Context, approvalID uuid.UUID, encoded []byte) (store.AgentApproval, error) {
	approval, err := c.queries.KeepAgentAnswer(ctx, store.KeepAgentAnswerParams{ID: approvalID, KeptAnswer: encoded})
	if err != nil {
		return store.AgentApproval{}, fmt.Errorf("keep an answer for an agent: %w", err)
	}
	c.approvals = append(c.approvals, approval)
	return approval, nil
}

func (s *Service) passKept(ctx context.Context, made *change, current store.AgentApproval, tool, summary string) (store.AgentApproval, error) {
	kept, err := keptIn(current)
	if err != nil || kept == nil || current.Status != statusPending || !made.now.Before(current.ExpiresAt) {
		return current, err
	}
	if current.Tool != tool || current.Summary != summary {
		return current, errOtherQuestion
	}
	given := kept.given()
	counts, err := s.stillCounts(ctx, given)
	if err != nil {
		return current, err
	}
	if !counts {
		asksAgain, err := made.replaceKept(ctx, current.ID, nil)
		made.asked = &asksAgain
		return asksAgain, err
	}
	return made.decide(ctx, current, given)
}

func (s *Service) stillCounts(ctx context.Context, given answer) (bool, error) {
	if !s.mayUse(given.sender) {
		return false, nil
	}
	device, err := s.devices.Find(ctx, given.deviceID)
	if err != nil && !errors.Is(err, core.ErrNotFound) {
		return false, fmt.Errorf("find the device of a kept answer: %w", err)
	}
	return !given.allow || !device.HasNoAccess, nil
}

func (s *Service) takeBackAnswer(ctx context.Context, approvalID uuid.UUID) (store.AgentApproval, error) {
	asked, err := s.findApproval(ctx, approvalID)
	if err != nil {
		return store.AgentApproval{}, err
	}
	ctx = context.WithoutCancel(ctx)
	approval := asked
	_, err = s.change(ctx, asked.SessionID, func(ctx context.Context, made *change) error {
		current, err := made.queries.GetAgentApproval(ctx, approvalID)
		if err != nil {
			return fmt.Errorf("read an agent approval: %w", err)
		}
		if current.Status != statusPending || current.KeptAnswer == nil {
			return errNoKeptAnswer
		}
		approval, err = made.replaceKept(ctx, approvalID, nil)
		return err
	})
	outcome := core.Succeeded
	if err != nil {
		outcome = core.Failed
	}
	if errors.Is(err, errNoKeptAnswer) {
		outcome = core.Refused
	}
	s.record(ctx, takeBackAnswerAction, approvalID.String(), outcome)
	return approval, err
}
