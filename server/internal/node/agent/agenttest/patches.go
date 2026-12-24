//go:build darwin || linux

package agenttest

import (
	"encoding/json"
	"strings"
)

const patchedLine = 10

func patchOf(tool string, input json.RawMessage) map[string]any {
	var edit struct {
		Path    string `json:"file_path"`
		Content string `json:"content"`
		Old     string `json:"old_string"`
		New     string `json:"new_string"`
	}
	must(json.Unmarshal(input, &edit))
	switch {
	case tool == "Write" && edit.Content != "":
		return map[string]any{"type": "create", "filePath": edit.Path, "content": edit.Content, "structuredPatch": []any{}, "originalFile": nil}
	case tool == "Edit" && edit.Old != "":
		older, newer := strings.Split(edit.Old, "\n"), strings.Split(edit.New, "\n")
		var lines []string
		for _, line := range older {
			lines = append(lines, "-"+line)
		}
		for _, line := range newer {
			lines = append(lines, "+"+line)
		}
		return map[string]any{"filePath": edit.Path, "oldString": edit.Old, "newString": edit.New, "structuredPatch": []any{
			map[string]any{"oldStart": patchedLine, "oldLines": len(older), "newStart": patchedLine, "newLines": len(newer), "lines": lines},
		}}
	default:
		return nil
	}
}
