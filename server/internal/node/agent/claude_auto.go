package agent

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	claudeTitle     = "Claude Code"
	claudeAuto      = "auto"
	claudeModeList  = "--permission-mode <mode>"
	claudeUnchecked = "CLAUDE_CODE_DISABLE_UNCHECKED_ACTIONS_ERROR=1"
)

var claudeOwnDenials = []string{"hook", "permissionPromptTool"}

type claudeActing struct {
	isKnown    bool
	isChanging bool
	isPaused   bool
	because    string
}

func hasClaudeAuto(help string) bool {
	_, described, isKnown := strings.Cut(help, claudeModeList)
	listed, _, _ := strings.Cut(described, "\n  -")
	return isKnown && strings.Contains(listed, `"`+claudeAuto+`"`)
}

func (r run) isClaudeAuto() bool {
	return r.policy == policyAuto && r.withoutAuto == ""
}

func (r run) claudeModeOf(policy string) string {
	if policy == policyAuto && !r.isClaudeAuto() {
		policy = policyAsk
	}
	return claudeModes[policy]
}

func (c *claudeConversation) isMeantToBeAuto() bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return !c.run.isPlanning() && c.chosen.policy == policyAuto && !c.acting.isChanging && !c.acting.isPaused
}

func (c *claudeConversation) isActingKnown() bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.acting.isKnown
}

func (c *claudeConversation) tellsMode(line []byte, isBeginning bool) {
	var told struct {
		Mode string `json:"permissionMode"`
	}
	if json.Unmarshal(line, &told) != nil || told.Mode == "" || !c.isMeantToBeAuto() {
		return
	}
	switch {
	case told.Mode == claudeAuto:
		c.acts(policyAuto, "")
	case isBeginning && !c.isActingKnown():
		c.asksForAuto()
	case told.Mode == claudeModes[policyEdit]:
		c.acts(policyEdit, c.whyNotAuto())
	default:
		c.acts(policyAsk, c.whyNotAuto())
	}
}

func (c *claudeConversation) whyNotAuto() string {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.acting.because != "" {
		return c.acting.because
	}
	return nodelink.AgentRefusesAuto
}

func (c *claudeConversation) acts(policy, because string) {
	c.mutex.Lock()
	c.acting.isKnown, c.acting.because = true, because
	c.mutex.Unlock()
	c.report.acts(policy, because)
}

func (c *claudeConversation) makesSureOfAuto() {
	if c.isMeantToBeAuto() && !c.isActingKnown() {
		c.asksForAuto()
	}
}

func (c *claudeConversation) asksForAuto() {
	if c.run.withoutAuto != "" {
		c.acts(policyAsk, c.run.withoutAuto)
		return
	}
	c.mutex.Lock()
	c.acting.isKnown = true
	c.mutex.Unlock()
	hear := func(_ json.RawMessage, failure error) {
		switch {
		case !c.isMeantToBeAuto():
		case failure == nil:
			c.acts(policyAuto, "")
		default:
			c.acts(policyAsk, reasonAgainstAuto(failure))
		}
	}
	if err := c.ask(claudeModeRequest(claudeAuto), hear); err != nil {
		hear(nil, err)
	}
}

func reasonAgainstAuto(failure error) string {
	if strings.Contains(failure.Error(), "model") {
		return nodelink.AgentModelHasNoAuto
	}
	return nodelink.AgentRefusesAuto
}

func (c *claudeConversation) changesAuto(isChanging bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.acting.isChanging = isChanging
}

func (c *claudeConversation) entersAuto(ctx context.Context) error {
	if c.keepsForThePlan(policyAuto) {
		return nil
	}
	because := c.run.withoutAuto
	if because == "" {
		failure := c.demand(ctx, claudeModeRequest(claudeAuto))
		if errors.Is(failure, errNoAnswer) {
			return errNeedsRestart
		}
		if failure == nil {
			c.choose(func(chosen *choices) { chosen.policy = policyAuto })
			c.acts(policyAuto, "")
			return nil
		}
		because = reasonAgainstAuto(failure)
	}
	if c.demand(ctx, claudeModeRequest(claudeModes[policyAsk])) != nil {
		return errNeedsRestart
	}
	c.choose(func(chosen *choices) { chosen.policy = policyAuto })
	c.acts(policyAsk, because)
	return nil
}

func (c *claudeConversation) pauseAuto(ctx context.Context, isPaused bool) error {
	c.mutex.Lock()
	c.acting.isPaused = isPaused
	isAuto := c.chosen.policy == policyAuto
	c.mutex.Unlock()
	switch {
	case !isAuto:
		return nil
	case !isPaused:
		return c.entersAuto(ctx)
	}
	err := c.demand(ctx, claudeModeRequest(claudeModes[policyAsk]))
	if err != nil {
		c.mutex.Lock()
		c.acting.isPaused = false
		c.mutex.Unlock()
	}
	return err
}

func (c *claudeConversation) isAutoPaused() bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.acting.isPaused
}

func (c *claudeConversation) wasDenied(line []byte) {
	var told struct {
		Kind   string `json:"decision_reason_type"`
		Reason string `json:"decision_reason"`
	}
	if json.Unmarshal(line, &told) != nil || !c.isMeantToBeAuto() || slices.Contains(claudeOwnDenials, told.Kind) {
		return
	}
	c.report.stoppedBy(claudeTitle, told.Reason)
}
