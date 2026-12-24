package agent

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const codexMoved = "Moved to: "

var codexShells = []string{"sh", "bash", "zsh"}

type codexAction struct {
	Type  string `json:"type"`
	Path  string `json:"path"`
	Query string `json:"query"`
}

type codexPage struct {
	Type    string   `json:"type"`
	Query   string   `json:"query"`
	Queries []string `json:"queries"`
	URL     string   `json:"url"`
}

func (r run) codexCommandStep(item codexItem) step {
	described := step{call: item.ID, tool: codexCommand, action: actionRun, about: firstLine(unwrapped(item.Command))}
	if len(item.Actions) == 0 {
		return described
	}
	var paths, queries []string
	for _, action := range item.Actions {
		switch {
		case action.Type == "read" && action.Path != "":
			if path := r.relative(action.Path); !slices.Contains(paths, path) {
				paths = append(paths, path)
			}
		case action.Type == "search" && action.Query != "":
			queries = append(queries, action.Query)
		default:
			return described
		}
	}
	switch {
	case len(queries) == 0:
		described.action, described.about = actionRead, andMore(paths)
	case len(paths) == 0:
		described.action, described.about = actionSearch, andMore(queries)
	}
	return described
}

func unwrapped(command string) string {
	program, rest, _ := strings.Cut(command, " ")
	flag, script, found := strings.Cut(rest, " ")
	name := program[strings.LastIndexAny(program, `/\`)+1:]
	if !found || !slices.Contains(codexShells, name) || (flag != "-c" && flag != "-lc") || len(script) < 2 {
		return command
	}
	quote, inside := script[0], script[1:len(script)-1]
	if script[len(script)-1] != quote {
		return command
	}
	switch quote {
	case '\'':
		inside = strings.NewReplacer(`'\''`, `'`, `'"'"'`, `'`).Replace(inside)
	case '"':
		inside = strings.NewReplacer(`\\`, `\`, `\"`, `"`, `\$`, `$`, "\\`", "`").Replace(inside)
	default:
		return command
	}
	return inside
}

func (r run) codexChangeStep(item codexItem) step {
	paths := make([]string, 0, len(item.Changes))
	for _, change := range item.Changes {
		paths = append(paths, r.relative(change.Path))
	}
	return step{call: item.ID, tool: codexChange, action: actionEdit, about: andMore(paths)}
}

func (r run) codexToolStep(item codexItem) step {
	return r.describe(item.ID, codexTool(item), actionOther, fieldsOf(item.Arguments))
}

func codexSearchStep(item codexItem) step {
	described := step{call: item.ID, tool: codexSearch, action: actionSearch, about: firstLine(item.Query)}
	var page codexPage
	if json.Unmarshal(item.Action, &page) != nil {
		return described
	}
	switch {
	case page.URL != "":
		described.action, described.about = actionFetch, firstLine(page.URL)
	case page.Query != "":
		described.about = firstLine(page.Query)
	case len(page.Queries) > 0:
		described.about = andMore(page.Queries)
	}
	return described
}

func (r run) codexFileChanges(files []codexFile) []nodelink.AgentChange {
	var list changeList
	for _, file := range files {
		change := nodelink.AgentChange{Kind: kindChange, Path: r.relative(file.Path)}
		lines := contentLines(file.Diff)
		switch codexKind(file.Kind) {
		case "add":
			change.Kind = kindCreate
			if !isUnified(lines) {
				lines = createdDiff(file.Diff)
			}
		case "delete":
			change.Kind = kindDelete
			if !isUnified(lines) {
				lines = deletedDiff(file.Diff)
			}
		default:
			var target string
			lines, target = codexUpdate(lines, file.Kind)
			if target != "" {
				change.Kind, change.From, change.Path = kindMove, change.Path, r.relative(target)
			}
		}
		list.add(change, lines)
	}
	return list.items
}

func codexUpdate(lines []string, kind json.RawMessage) ([]string, string) {
	var tagged struct {
		Target string `json:"move_path"`
	}
	_ = json.Unmarshal(kind, &tagged)
	if start := slices.IndexFunc(lines, func(line string) bool { return strings.HasPrefix(line, "@@") }); start > 0 {
		lines = lines[start:]
	}
	if last := len(lines) - 1; last >= 0 && strings.HasPrefix(lines[last], codexMoved) {
		lines = lines[:last]
		for len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
	}
	return lines, tagged.Target
}
