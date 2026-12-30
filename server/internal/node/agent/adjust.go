package agent

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	controlPatience = 5 * time.Second
	changedReason   = "its settings were changed"
)

var (
	errNeedsRestart = errors.New("the agent takes this change only when it starts")
	errOnlyAtRest   = nodelink.Errorf(nodelink.CodeUnavailable, "the agent takes this change only while it is idle")
	errNoAnswer     = errors.New("the agent did not answer a request to change")

	effortPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,39}$`)
	policies      = []string{policyReadOnly, policyAsk, policyEdit, policyAuto}
)

var abilities = []string{nodelink.AgentOffersSettings, nodelink.AgentOffersRoom, nodelink.AgentOffersCommands, nodelink.AgentOffersFiles, nodelink.AgentOffersQueue, nodelink.AgentOffersQuestion, nodelink.AgentOffersNewFolder, nodelink.AgentOffersClone}

type choices struct {
	model  string
	effort string
	policy string
}

func (c choices) check() error {
	switch {
	case c.model != "" && !modelPattern.MatchString(c.model):
		return nodelink.Errorf(nodelink.CodeInvalid, "the model name is not valid")
	case c.effort != "" && !effortPattern.MatchString(c.effort):
		return nodelink.Errorf(nodelink.CodeInvalid, "the effort is not valid")
	case !slices.Contains(policies, c.policy):
		return nodelink.Errorf(nodelink.CodeInvalid, "the approval policy is not known")
	}
	return nil
}

func (e *Executor) adjust(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentAdjust
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the change is not valid")
	}
	wanted := choices{model: request.Model, effort: request.Effort, policy: request.ApprovalPolicy}
	if err := wanted.check(); err != nil {
		return nil, err
	}
	running := e.find(request.SessionID)
	if running == nil || running.run != request.Run {
		return nil, errNotRunning
	}
	if request.Again != "" && !running.waitsForItsModel() {
		return nil, errNotOverloaded
	}
	event, err := running.adjust(ctx, wanted)
	if err == nil && request.Again != "" {
		err = running.again(ctx, request.Again)
	}
	if err != nil && !errors.Is(err, errNotOverloaded) {
		return nil, err
	}
	return nodelink.AgentAdjusted{Event: event}, nil
}

func (s *session) adjust(ctx context.Context, wanted choices) (event int64, err error) {
	s.taking.Lock()
	defer s.taking.Unlock()
	s.mutex.Lock()
	talk := s.conversation
	isOver := s.ending != "" || talk == nil
	s.mutex.Unlock()
	if isOver {
		return 0, errNotRunning
	}
	whileRunning, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(s.context, cancel)()
	before := talk.choices()
	if wanted.policy != before.policy {
		s.checkAgain(whileRunning, checksAgainDetail)
	}
	err = talk.adjust(whileRunning, wanted)
	event = s.tellChange(before, talk.choices())
	if errors.Is(err, errNeedsRestart) {
		return 0, s.leaveFor(ctx, changedReason)
	}
	return event, err
}

func (s *session) tellChange(before, now choices) (event int64) {
	if isStricter(now.policy, before.policy) {
		s.forgetRepeats()
	}
	if now.model != before.model || now.effort != before.effort {
		s.forgetRunning()
	}
	settings := nodelink.AgentSettings{Model: now.model, Effort: now.effort, ApprovalPolicy: now.policy}
	return s.add(nodelink.AgentEvent{Kind: "state", Settings: &settings}, true)
}

func isStricter(policy, than string) bool {
	return slices.Index(policies, policy) < slices.Index(policies, than)
}

func (s *session) leaveFor(ctx context.Context, reason string) error {
	s.mutex.Lock()
	isOver := s.ending != ""
	isResting := !isOver && s.state == stateIdle && len(s.asking) == 0 && s.background == 0
	if isResting {
		s.ending, s.reason = stateIdle, reason
	}
	process := s.process
	s.mutex.Unlock()
	if isOver {
		return errNotRunning
	}
	if !isResting {
		return errOnlyAtRest
	}
	process.leave()
	go s.end(stateIdle, "")
	select {
	case <-s.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

type claudeHearing func(answer json.RawMessage, failure error)

func (c *claudeConversation) ask(request map[string]any, hear claudeHearing) error {
	id := uuid.NewString()
	c.mutex.Lock()
	c.hearings[id] = hear
	c.mutex.Unlock()
	err := c.write(claudeControl{Type: "control_request", ID: id, Request: request})
	if err != nil {
		c.mutex.Lock()
		delete(c.hearings, id)
		c.mutex.Unlock()
	}
	return err
}

func (c *claudeConversation) replied(line []byte) bool {
	var told struct {
		Response struct {
			Subtype string          `json:"subtype"`
			ID      string          `json:"request_id"`
			Answer  json.RawMessage `json:"response"`
			Error   string          `json:"error"`
		} `json:"response"`
	}
	if json.Unmarshal(line, &told) != nil {
		return false
	}
	c.mutex.Lock()
	hear, isAsked := c.hearings[told.Response.ID]
	delete(c.hearings, told.Response.ID)
	c.mutex.Unlock()
	if !isAsked {
		return false
	}
	if told.Response.Subtype != "success" {
		hear(nil, errors.New(told.Response.Error))
		return true
	}
	hear(told.Response.Answer, nil)
	return true
}

func (c *claudeConversation) demand(ctx context.Context, request map[string]any) error {
	_, err := c.inquire(ctx, request)
	return err
}

func (c *claudeConversation) inquire(ctx context.Context, request map[string]any) (json.RawMessage, error) {
	type reply struct {
		answer  json.RawMessage
		failure error
	}
	answered := make(chan reply, 1)
	if err := c.ask(request, func(answer json.RawMessage, failure error) { answered <- reply{answer, failure} }); err != nil {
		return nil, err
	}
	enough := time.NewTimer(controlPatience * slowness)
	defer enough.Stop()
	select {
	case told := <-answered:
		return told.answer, told.failure
	case <-ctx.Done():
		return nil, errNoAnswer
	case <-enough.C:
		return nil, errNoAnswer
	}
}

func (c *claudeConversation) choices() choices {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.chosen
}

func (c *claudeConversation) choose(change func(chosen *choices)) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	change(&c.chosen)
}

func (c *claudeConversation) keepsForThePlan(policy string) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if !c.run.isPlanning() {
		return false
	}
	c.chosen.policy = policy
	return true
}

func (c *claudeConversation) adjust(ctx context.Context, wanted choices) error {
	now := c.choices()
	isPolicyChange := wanted.policy != now.policy
	switch {
	case isPolicyChange && (wanted.policy == policyReadOnly || now.policy == policyReadOnly):
		return errNeedsRestart
	case isPolicyChange && wanted.policy == policyAuto && c.run.policy != policyAuto:
		return errNeedsRestart
	case wanted.model == "" && now.model != "", wanted.effort == "" && now.effort != "":
		return errNeedsRestart
	}
	c.changesAuto(true)
	defer c.changesAuto(false)
	if wanted.model != now.model {
		if c.demand(ctx, map[string]any{"subtype": "set_model", "model": wanted.model}) != nil {
			return errNeedsRestart
		}
		c.choose(func(chosen *choices) { chosen.model = wanted.model })
	}
	if wanted.effort != now.effort {
		settings := map[string]any{"effortLevel": wanted.effort}
		if c.demand(ctx, map[string]any{"subtype": "apply_flag_settings", "settings": settings}) != nil {
			return errNeedsRestart
		}
		c.choose(func(chosen *choices) { chosen.effort = wanted.effort })
	}
	if wanted.policy == policyAuto && !c.isAutoPaused() && (isPolicyChange || wanted.model != now.model) {
		return c.entersAuto(ctx)
	}
	if isPolicyChange && !c.keepsForThePlan(wanted.policy) {
		if c.demand(ctx, claudeModeRequest(claudeModes[wanted.policy])) != nil {
			_ = c.ask(claudeModeRequest(c.run.claudeModeOf(now.policy)), func(json.RawMessage, error) {})
			return errNeedsRestart
		}
		c.choose(func(chosen *choices) { chosen.policy = wanted.policy })
	}
	return nil
}

func claudeModeRequest(mode string) map[string]any {
	return map[string]any{"subtype": "set_permission_mode", "mode": mode}
}

var codexSandboxes = map[string]string{"read-only": "readOnly", "workspace-write": "workspaceWrite"}

func (c *codexConversation) choices() choices {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.chosen
}

func (c *codexConversation) adjust(_ context.Context, wanted choices) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if wanted.model == "" && c.chosen.model != "" || wanted.effort == "" && c.chosen.effort != "" {
		return errNeedsRestart
	}
	if isStricter(wanted.policy, c.chosen.policy) && !c.run.isPlanning() {
		switch {
		case c.busy, c.turnID != "", c.aim.waiting != nil:
			return errOnlyAtRest
		case c.aim.isActive():
			return errNeedsRestart
		}
	}
	c.hasNewPolicy = c.hasNewPolicy || wanted.policy != c.chosen.policy
	c.chosen = wanted
	return nil
}

func (c *codexConversation) choose(params map[string]any) {
	if c.chosen.model != "" && c.chosen.model != c.uses.Model {
		params["model"] = c.chosen.model
	}
	if c.chosen.effort != "" {
		params["effort"] = c.chosen.effort
	}
	if c.hasNewPolicy {
		limits := codexPolicies[c.chosen.policy]
		params["approvalPolicy"] = limits.Approval
		params["approvalsReviewer"] = c.reviewer(c.chosen.policy)
		params["sandboxPolicy"] = map[string]any{"type": codexSandboxes[limits.Sandbox]}
	}
}

func (c *codexConversation) isReadOnly() bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.chosen.policy == policyReadOnly
}
