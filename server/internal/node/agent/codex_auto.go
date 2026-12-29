package agent

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	codexTitle         = "Codex"
	codexReviewed      = "item/autoApprovalReview/completed"
	codexReviewWarning = "guardianWarning"
	codexUnknownValue  = "unknown variant"
	reviewTookTooLong  = "its check took too long"
)

var codexReviewers = []string{codexReviews, "guardian_subagent"}

type codexReview struct {
	missing  string
	told     string
	isPaused bool
}

func (c *codexConversation) reviewer(policy string) string {
	if policy != policyAuto || c.review.isPaused || c.review.missing != "" || c.run.isPlanning() {
		return codexReviewer
	}
	return codexReviews
}

func (c *codexConversation) pauseAuto(_ context.Context, isPaused bool) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.review.isPaused = isPaused
	c.hasNewPolicy = c.hasNewPolicy || c.chosen.policy == policyAuto
	return nil
}

func (c *codexConversation) losesReviewer(asked string, failure error) bool {
	if failure == nil || asked != codexReviews || c.review.missing != "" {
		return false
	}
	c.review.missing = nodelink.AgentRefusesAuto
	if strings.Contains(failure.Error(), codexUnknownValue) {
		c.review.missing = nodelink.AgentProgramHasNoAuto
	}
	return true
}

func (c *codexConversation) begin(said prompt, params map[string]any) {
	reviewer, isNew := params["approvalsReviewer"].(string)
	if isNew {
		c.review.told = ""
	}
	c.call("turn/start", params, func(result json.RawMessage, failure error) {
		if c.losesReviewer(reviewer, failure) {
			c.busy = false
			c.queue = slices.Insert(c.queue, 0, said)
			c.advance()
			return
		}
		c.started(result, failure)
		if isNew && failure == nil && c.review.told == "" {
			c.review.told = reviewer
			c.tellsReviewer()
		}
	})
}

func (c *codexConversation) isReviewedBy(opened json.RawMessage) {
	var told struct {
		Reviewer string `json:"approvalsReviewer"`
	}
	if json.Unmarshal(opened, &told) != nil {
		return
	}
	c.review.told = told.Reviewer
	if told.Reviewer == "" && c.review.missing == "" {
		c.review.missing = nodelink.AgentProgramHasNoAuto
	}
	c.tellsReviewer()
}

func (c *codexConversation) isReviewedNow(params json.RawMessage) {
	var told struct {
		Settings struct {
			Reviewer string `json:"approvalsReviewer"`
		} `json:"threadSettings"`
	}
	if json.Unmarshal(params, &told) == nil && told.Settings.Reviewer != "" {
		c.review.told = told.Settings.Reviewer
		c.tellsReviewer()
	}
}

func (c *codexConversation) tellsReviewer() {
	switch {
	case c.chosen.policy != policyAuto || c.review.isPaused || c.run.isPlanning():
	case slices.Contains(codexReviewers, c.review.told):
		c.run.report.acts(policyAuto, "")
	case c.review.missing != "":
		c.run.report.acts(policyEdit, c.review.missing)
	default:
		c.run.report.acts(policyEdit, nodelink.AgentRefusesAuto)
	}
}

func (c *codexConversation) wasReviewed(params json.RawMessage) {
	var told struct {
		Review struct {
			Status string `json:"status"`
			Reason string `json:"rationale"`
		} `json:"review"`
	}
	if json.Unmarshal(params, &told) != nil {
		return
	}
	switch told.Review.Status {
	case "denied":
		c.run.report.stoppedBy(codexTitle, told.Review.Reason)
	case "timedOut":
		c.run.report.stoppedBy(codexTitle, reviewTookTooLong)
	}
}

func (c *codexConversation) warns(params json.RawMessage) {
	var told struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(params, &told) == nil && strings.TrimSpace(told.Message) != "" {
		c.run.report.problem(told.Message)
	}
}
