package agent

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	actionRun    = "run"
	actionRead   = "read"
	actionEdit   = "edit"
	actionSearch = "search"
	actionFetch  = "fetch"
	actionTask   = "task"
	actionOther  = "other"

	aboutLimit = 300
)

var (
	pathFields  = []string{"file_path", "notebook_path", "path"}
	aboutFields = map[string][]string{
		actionRun:    {"command"},
		actionRead:   pathFields,
		actionEdit:   pathFields,
		actionSearch: {"pattern", "query", "path"},
		actionFetch:  {"url", "query"},
		actionTask:   {"description", "prompt"},
		actionOther:  {"command", "file_path", "notebook_path", "path", "url", "query", "pattern", "name", "worker", "what", "device", "skill", "title", "subject", "description"},
	}
)

type step struct {
	call   string
	tool   string
	action string
	about  string
	isTask bool
	helper string
	starts nodelink.AgentHelper
}

type stepResult struct {
	output  string
	failed  bool
	changes []nodelink.AgentChange
}

func (r run) describe(call, tool, action string, fields []field) step {
	described := step{call: call, tool: tool, action: action}
	shown := aboutFields[action]
	if leavesForOwner(tool) {
		shown = []string{"text"}
	}
	for _, name := range shown {
		index := slices.IndexFunc(fields, func(field field) bool { return field.name == name && strings.TrimSpace(field.value) != "" })
		if index < 0 {
			continue
		}
		value := fields[index].value
		if name == "command" {
			value = commandOf(value)
		}
		if slices.Contains(pathFields, name) {
			value = r.relative(value)
		}
		described.about = firstLine(value)
		break
	}
	return described
}

func leavesForOwner(tool string) bool {
	name, isClaude := strings.CutPrefix(tool, claudeCrewTool)
	if !isClaude {
		name = strings.TrimPrefix(tool, crew.Name+".")
	}
	return name != tool && (name == nodelink.LeaveForOwner || name == nodelink.ReplaceLeftForOwner)
}

func commandOf(value string) string {
	var arguments []string
	if json.Unmarshal([]byte(value), &arguments) != nil || len(arguments) == 0 {
		return value
	}
	return nodelink.CommandLine(arguments)
}

func (r run) relative(path string) string {
	if !filepath.IsAbs(path) || !contains(r.directory, path) {
		return path
	}
	relative, err := filepath.Rel(r.directory, path)
	if err != nil {
		return path
	}
	return relative
}

func firstLine(text string) string {
	first, rest, _ := strings.Cut(strings.TrimSpace(text), "\n")
	first = strings.TrimSpace(first)
	shown := shorten.Bytes(first, aboutLimit)
	if len(shown) < len(first) || strings.TrimSpace(rest) != "" {
		shown += " …"
	}
	return shown
}

func andMore(names []string) string {
	switch len(names) {
	case 0:
		return ""
	case 1:
		return firstLine(names[0])
	default:
		return fmt.Sprintf("%s and %d more", firstLine(names[0]), len(names)-1)
	}
}

func (s step) event(kind string) nodelink.AgentEvent {
	call := s.call
	if len(call) > nameLimit {
		call = ""
	}
	event := nodelink.AgentEvent{Kind: kind, Tool: shorten.Bytes(s.tool, nameLimit), Call: call, Action: s.action, About: s.about, IsTask: s.isTask, HelperID: s.helper}
	if s.starts.ID != "" {
		event.Helper = &nodelink.AgentHelper{ID: s.starts.ID}
		if kind == "tool" {
			*event.Helper = s.starts
		}
	}
	return event
}
