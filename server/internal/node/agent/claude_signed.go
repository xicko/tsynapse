package agent

import (
	"context"
	"slices"
)

type stepAnswer struct {
	Output stepOutput `json:"hookSpecificOutput"`
}

type stepOutput struct {
	Event    string `json:"hookEventName"`
	Decision string `json:"permissionDecision"`
	Reason   string `json:"permissionDecisionReason,omitempty"`
}

func (c *claudeRequests) steps(ctx context.Context, request permissionRequest, run run) (answer stepAnswer, isDangerous bool) {
	c.awaitsName(ctx, request)
	c.mutex.Lock()
	asked := c.asking(request)
	c.mutex.Unlock()
	decision, isDangerous := run.decideStep(ctx, asked)
	if !isDangerous {
		return stepAnswer{}, false
	}
	if !decision.Allowed {
		return stepAnswer{Output: stepOutput{Event: toolEvent, Decision: "deny", Reason: denial(decision.Reason)}}, true
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.signed = append(c.signed, request.identity())
	c.signed = c.signed[max(0, len(c.signed)-mostSettled):]
	return stepAnswer{Output: stepOutput{Event: toolEvent, Decision: "allow"}}, true
}

func (c *claudeRequests) wasSigned(asked claudeIdentity) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	at := slices.IndexFunc(c.signed, func(known claudeIdentity) bool { return known.useID != "" && known == asked })
	if at < 0 {
		return false
	}
	c.signed = slices.Delete(c.signed, at, at+1)
	return true
}
