//go:build darwin || linux

package agenttest

import (
	"encoding/json"
	"os"
	"regexp"
)

type claudeBefore struct {
	Decision string `json:"permissionDecision"`
	Reason   string `json:"permissionDecisionReason"`
}

func (c *fakeClaude) askBefore(asked claudeAsked) claudeBefore {
	groups := c.settings.Hooks["PreToolUse"]
	if len(groups) == 0 || !regexp.MustCompile("^(?:"+groups[0].Matcher+")$").MatchString(asked.tool) {
		return claudeBefore{}
	}
	folder, err := os.Getwd()
	must(err)
	content, isTaken := groups[0].Hooks[0].post(c.turning.over, map[string]any{
		"session_id": c.sessionID, "cwd": folder, "permission_mode": c.dial().Mode, "hook_event_name": "PreToolUse",
		"tool_name": asked.tool, "tool_input": asked.input, "tool_use_id": asked.useID,
	})
	if !isTaken {
		return claudeBefore{Decision: "deny", Reason: "the hook failed"}
	}
	if len(content) == 0 {
		return claudeBefore{}
	}
	var answer struct {
		Output claudeBefore `json:"hookSpecificOutput"`
	}
	must(json.Unmarshal(content, &answer))
	return answer.Output
}
