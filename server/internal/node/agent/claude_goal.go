package agent

import (
	"bytes"
	"encoding/json"
)

const goalClear = goalMessage + " clear"

var (
	claudeGoalSign    = []byte(`"goal_status"`)
	claudeGoalCommand = []byte("<command-name>" + goalMessage + "</command-name>")

	claudeClearsGoal = []string{
		"--print", "--verbose",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--tools", "",
		"--disallowedTools", "mcp__*",
		"--strict-mcp-config",
		"--setting-sources", "",
		"--settings", `{"disableArtifact":true}`,
	}
)

type claudeGoalEntry struct {
	Type   string `json:"type"`
	Status struct {
		Type      string `json:"type"`
		Condition string `json:"condition"`
		IsMet     bool   `json:"met"`
		HasFailed bool   `json:"failed"`
		IsWord    bool   `json:"sentinel"`
	} `json:"attachment"`
}

func claudeGoalIn(line []byte) (entry claudeGoalEntry, isGoal bool) {
	if !bytes.Contains(line, claudeGoalSign) || json.Unmarshal(line, &entry) != nil {
		return claudeGoalEntry{}, false
	}
	return entry, entry.Type == "attachment" && entry.Status.Type == "goal_status"
}

func (e claudeGoalEntry) isActive() bool {
	return !e.Status.IsMet && !e.Status.HasFailed
}

func (e claudeGoalEntry) begins() bool {
	return e.Status.IsWord && e.isActive()
}
