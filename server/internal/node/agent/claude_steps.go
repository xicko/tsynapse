package agent

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const claudeCreated = "File created"

var (
	claudeActions = map[string]string{
		"Bash": actionRun, "PowerShell": actionRun,
		"Read": actionRead, "NotebookRead": actionRead,
		"Edit": actionEdit, "Write": actionEdit, "MultiEdit": actionEdit, "NotebookEdit": actionEdit,
		"Glob": actionSearch, "Grep": actionSearch, "LS": actionSearch, "WebSearch": actionSearch, "ToolSearch": actionSearch,
		"WebFetch": actionFetch,
		"Agent":    actionTask, "Task": actionTask,
	}
	claudeEditors = []string{"Edit", "Write", "MultiEdit"}
)

type claudeStep struct {
	step
	input     json.RawMessage
	arguments string
	quiet     bool
	lists     bool
	waits     bool
	showsData bool
}

type claudeEdit struct {
	Path       string  `json:"file_path"`
	Content    *string `json:"content"`
	Old        string  `json:"old_string"`
	New        string  `json:"new_string"`
	ReplaceAll bool    `json:"replace_all"`
	Edits      []struct {
		Old        string `json:"old_string"`
		New        string `json:"new_string"`
		ReplaceAll bool   `json:"replace_all"`
	} `json:"edits"`
}

type claudePatch struct {
	Type    string  `json:"type"`
	Path    string  `json:"filePath"`
	Content string  `json:"content"`
	Hunks   *[]hunk `json:"structuredPatch"`
}

func (c *claudeConversation) starts(block claudeBlock, helper string) {
	if slices.Contains(claudeTalks, block.Name) {
		c.tools[block.ID] = claudeStep{quiet: true}
		return
	}
	action := claudeActions[block.Name]
	if action == "" {
		action = actionOther
	}
	c.run.loops.hears(block)
	fields := fieldsOf(block.Input)
	started := claudeStep{step: c.run.describe(block.ID, block.Name, action, fields)}
	started.helper = helper
	if action == actionTask {
		started.starts = c.helpers.begins(block)
	}
	c.helpers.uses(helper, block.ID)
	started.arguments = shorten.Counted(render(fields), started.limit())
	started.lists = slices.Contains(claudeTaskTools, block.Name) && (helper == "" || block.Name != claudeTodos)
	started.waits = started.lists
	started.showsData = showsData(block.Name)
	if started.lists || slices.Contains(claudeEditors, block.Name) {
		started.input = block.Input
	}
	c.tools[block.ID] = started
	if !started.waits {
		c.run.report.tool(started.step, started.arguments)
	}
}

func (c *claudeConversation) ends(block claudeBlock, told json.RawMessage, helper string) {
	started, known := c.tools[block.ToolUseID]
	delete(c.tools, block.ToolUseID)
	c.checks.end(block.ToolUseID)
	if started.quiet {
		return
	}
	if !known {
		started.call, started.helper = block.ToolUseID, helper
	}
	output := claudeOutput(block.Content)
	if started.showsData {
		output = firstText(block.Content)
	}
	done := c.helpers.returns(block.ToolUseID, told, stepResult{output: output, failed: block.IsError})
	if started.lists {
		c.endsList(started, told, done)
		return
	}
	if started.input != nil && !done.failed {
		done.changes = c.run.claudeChanges(started.input, told, done.output)
	}
	c.run.report.result(started.step, done)
}

func (r run) claudeChanges(input, told json.RawMessage, output string) []nodelink.AgentChange {
	var edit claudeEdit
	if json.Unmarshal(input, &edit) != nil || edit.Path == "" {
		return nil
	}
	var list changeList
	change := nodelink.AgentChange{Kind: kindChange, Path: r.relative(edit.Path)}
	var patch claudePatch
	if json.Unmarshal(told, &patch) == nil && patch.Hunks != nil {
		if patch.Type == kindCreate {
			change.Kind = kindCreate
			list.add(change, createdDiff(patch.Content))
			return list.items
		}
		var lines []string
		for _, hunk := range *patch.Hunks {
			lines = append(lines, hunk.diff()...)
		}
		list.add(change, lines)
		return list.items
	}
	if edit.Content != nil {
		if !strings.HasPrefix(output, claudeCreated) {
			return nil
		}
		change.Kind = kindCreate
		list.add(change, createdDiff(*edit.Content))
		return list.items
	}
	if lines := edit.diff(); len(lines) > 0 {
		list.add(change, lines)
	}
	return list.items
}

func (e claudeEdit) diff() []string {
	if len(e.Edits) == 0 {
		if e.ReplaceAll {
			return nil
		}
		return replacedDiff(e.Old, e.New)
	}
	var lines []string
	for _, edit := range e.Edits {
		if edit.ReplaceAll {
			return nil
		}
		lines = append(lines, replacedDiff(edit.Old, edit.New)...)
	}
	return lines
}
