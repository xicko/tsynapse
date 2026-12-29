package agent

import (
	"bytes"
	"encoding/json"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	goalClear       = goalMessage + " clear"
	claudeSynthetic = "<synthetic>"
	claudeGoalCheck = "Stop hook feedback:"
)

var (
	claudeGoalEnds = map[string]string{
		nodelink.GoalReached: goalStates[goalComplete],
		nodelink.GoalFailed:  "the work on the goal ended before it was reached: %s",
	}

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
		Type         string `json:"type"`
		Condition    string `json:"condition"`
		Reason       string `json:"reason"`
		IsUnfinished bool   `json:"unfinished"`
		IsMet        bool   `json:"met"`
		HasFailed    bool   `json:"failed"`
		IsWord       bool   `json:"sentinel"`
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

func (e claudeGoalEntry) told() nodelink.AgentGoal {
	now := nodelink.AgentGoal{Text: e.Status.Condition, State: nodelink.GoalActive, Reason: e.Status.Reason}
	switch {
	case e.Status.IsMet && e.Status.IsWord:
		return nodelink.AgentGoal{State: nodelink.GoalRemoved}
	case e.Status.HasFailed, e.Status.IsUnfinished:
		now.State = nodelink.GoalFailed
	case e.Status.IsMet:
		now.State = nodelink.GoalReached
	}
	return now
}
