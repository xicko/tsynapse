package tmux

import (
	"path/filepath"
	"slices"
	"strings"
)

var (
	knownAgents = []string{
		"aider", "amp", "claude", "codex", "copilot", "crush", "cursor-agent", "droid", "gemini", "omp", "opencode", "pi", "qwen",
	}
	interpreters   = []string{"bun", "deno", "node", "nodejs", "python", "python3", "uv"}
	scriptEndings  = []string{".js", ".mjs", ".cjs", ".py"}
	versionsFolder = "versions"
)

type process struct {
	path      string
	arguments []string
}

func agentIn(running process) string {
	names := []string{nameOf(running.path), folderOfVersions(running.path)}
	if len(running.arguments) > 0 {
		called := nameOf(running.arguments[0])
		names = append(names, called)
		if slices.Contains(interpreters, called) {
			names = append(names, scriptOf(running.arguments[1:]))
		}
	}
	for _, name := range names {
		if slices.Contains(knownAgents, name) {
			return name
		}
	}
	return ""
}

func nameOf(path string) string {
	return filepath.Base(path)
}

func folderOfVersions(path string) string {
	folder := filepath.Dir(path)
	if filepath.Base(folder) != versionsFolder {
		return ""
	}
	return filepath.Base(filepath.Dir(folder))
}

func scriptOf(arguments []string) string {
	for _, argument := range arguments {
		if strings.HasPrefix(argument, "-") {
			continue
		}
		script := nameOf(argument)
		if slices.Contains(scriptEndings, filepath.Ext(script)) {
			script = strings.TrimSuffix(script, filepath.Ext(script))
		}
		return script
	}
	return ""
}
