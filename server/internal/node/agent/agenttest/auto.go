//go:build darwin || linux

package agenttest

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	ModelWithoutAuto = "old-model"
	Risky            = "risky"
	BlockedBecause   = "[Destructive or Unwanted Actions] it cannot be undone"

	outdatedSuffix  = ".outdated"
	elsewhereSuffix = ".elsewhere"
	managedSuffix   = ".managed"
	claudeAuto      = "auto"
	codexReviews    = "auto_review"
	blocksInARow    = 3

	unknownReviewer = "Invalid request: unknown variant `auto_review`, expected `user`"
	noAutoForModel  = "Cannot set permission mode to auto: auto mode unavailable for this model"
	noAutoAtAll     = "Cannot set permission mode to auto: auto mode disabled by settings"
)

func (c *Computer) Outdate(program string) {
	c.mark(program, outdatedSuffix)
}

func (c *Computer) OpenElsewhere(program string) {
	c.mark(program, elsewhereSuffix)
}

func (c *Computer) Manage(program string) {
	c.mark(program, managedSuffix)
}

func (c *Computer) mark(program, suffix string) {
	c.t.Helper()
	if err := os.WriteFile(filepath.Join(c.Programs, program+suffix), nil, 0o600); err != nil {
		c.t.Fatal(err)
	}
}

func isMarked(suffix string) bool {
	folder, name := filepath.Split(os.Args[0])
	_, err := fs.Stat(os.DirFS(folder), name+suffix)
	return err == nil
}

func helpOfClaude() string {
	if isMarked(outdatedSuffix) {
		return strings.NewReplacer(`"auto", `, "", "--prompt-suggestions", "").Replace(claudeHelp)
	}
	return claudeHelp
}

func (c *fakeClaude) refusesAuto() string {
	switch {
	case isMarked(managedSuffix), c.settings.DisableAutoMode == "disable":
		return noAutoAtAll
	case c.dials.Model == ModelWithoutAuto:
		return noAutoForModel
	}
	return ""
}

func (c *fakeClaude) startsIn() {
	if c.dials.Mode == claudeAuto && c.refusesAuto() != "" {
		c.dials.Mode = "default"
	}
}

func (c *fakeClaude) leavesAuto() bool {
	if c.dials.Mode != claudeAuto || c.refusesAuto() == "" {
		return false
	}
	c.dials.Mode = "default"
	return true
}

func (c *fakeClaude) classifies(asked claudeAsked) (allowed bool, reason string) {
	if !strings.Contains(string(asked.input), Risky) {
		c.blocked = 0
		return true, ""
	}
	if c.blocked >= blocksInARow {
		verdict := c.consult(asked)
		if verdict.Behavior == "allow" {
			c.blocked = 0
		}
		return verdict.Behavior == "allow", verdict.Message
	}
	c.blocked++
	c.emit(map[string]any{
		"type": "system", "subtype": "permission_denied", "tool_name": asked.tool, "tool_use_id": asked.useID,
		"decision_reason_type": "classifier", "decision_reason": BlockedBecause, "message": "Permission denied. Try another way.",
	})
	return false, "Permission denied. Try another way."
}

func (c *fakeCodex) refusesReviewer(params codexParams) string {
	switch {
	case !slices.Contains([]string{"", "user", codexReviews}, params.Reviewer):
		return "unexpected reviewer"
	case params.Reviewer == codexReviews && isMarked(outdatedSuffix):
		return unknownReviewer
	}
	return ""
}

func (c *fakeCodex) reviewer() string {
	if isMarked(managedSuffix) || c.limits.Reviewer != codexReviews {
		return "user"
	}
	return codexReviews
}

func (c *fakeCodex) reviews(itemID, command string) bool {
	status, reason := "approved", "it is harmless"
	if strings.Contains(command, Risky) {
		status, reason = "denied", BlockedBecause
	}
	if strings.Contains(command, "slow") {
		status, reason = "timedOut", ""
	}
	c.mutex.Lock()
	c.count++
	review := "review_" + strconv.Itoa(c.count)
	c.mutex.Unlock()
	c.send(map[string]any{"method": "item/autoApprovalReview/completed", "params": map[string]any{
		"threadId": c.threadID, "turnId": c.turnID, "reviewId": review, "targetItemId": itemID, "decisionSource": "agent",
		"review": map[string]any{"status": status, "rationale": reason, "riskLevel": "high"},
		"action": map[string]any{"type": "command", "command": command},
	}})
	return status == "approved"
}

func codexRefusal(id json.RawMessage, reason string) map[string]any {
	return map[string]any{"id": id, "error": map[string]any{"code": -32600, "message": reason}}
}
