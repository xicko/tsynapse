package agenthooks

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/tools"
)

const (
	Command = "agent-hook"
	Claude  = "claude"
	Codex   = "codex"

	claudeEnds  = 5
	codexEnds   = 3
	unsafeMarks = "\"$`\\\n"
)

type handler struct {
	Type    string   `json:"type"`
	Command string   `json:"command"`
	Args    []string `json:"args,omitempty"`
	Async   bool     `json:"async,omitempty"`
	Timeout int      `json:"timeout,omitempty"`
}

type group struct {
	Matcher string    `json:"matcher,omitempty"`
	Hooks   []handler `json:"hooks"`
}

type kind struct {
	asks   bool
	events []string
	wants  func(program string) map[string]group
	called func(one handler) (program string)
}

func Names() []string { return []string{Claude, Codex} }

func Of(name, home string) Settings {
	if name == Codex {
		return Settings{Path: filepath.Join(folderIn("CODEX_HOME", home, ".codex"), "hooks.json"), kind: ofCodex}
	}
	return Settings{Path: filepath.Join(folderIn("CLAUDE_CONFIG_DIR", home, ".claude"), "settings.json"), kind: ofClaude}
}

func Installed(ctx context.Context) []string {
	return slices.DeleteFunc(Names(), func(name string) bool {
		_, err := tools.Find(ctx, name)
		return err != nil || name == Codex && runtime.GOOS == "windows"
	})
}

func folderIn(variable, home, usual string) string {
	if chosen := os.Getenv(variable); chosen != "" {
		return chosen
	}
	return filepath.Join(home, usual)
}

var ofClaude = kind{
	events: []string{eventNews, eventFailed, eventPrompt, eventEnd},
	wants: func(program string) map[string]group {
		behind := []handler{{Type: "command", Command: program, Args: []string{Command, Claude}, Async: true}}
		return map[string]group{
			eventNews:   {Matcher: newsThatCount, Hooks: behind},
			eventFailed: {Hooks: behind},
			eventPrompt: {Hooks: behind},
			eventEnd:    {Hooks: []handler{{Type: "command", Command: program, Args: []string{Command, Claude}, Timeout: claudeEnds}}},
		}
	},
	called: func(one handler) string {
		if !slices.Equal(one.Args, []string{Command, Claude}) {
			return ""
		}
		return one.Command
	},
}

var ofCodex = kind{
	asks:   true,
	events: []string{eventAsked, eventStopped, eventPrompt, eventInterrupted, eventEnd},
	wants: func(program string) map[string]group {
		line := `"` + program + `" ` + Command + " " + Codex
		behind := []handler{{Type: "command", Command: line, Async: true}}
		atOnce := []handler{{Type: "command", Command: line, Timeout: codexEnds}}
		return map[string]group{
			eventAsked:       {Hooks: behind},
			eventStopped:     {Hooks: behind},
			eventPrompt:      {Hooks: behind},
			eventInterrupted: {Hooks: atOnce},
			eventEnd:         {Hooks: atOnce},
		}
	},
	called: func(one handler) string {
		program, isOurs := strings.CutSuffix(one.Command, `" `+Command+" "+Codex)
		if !isOurs {
			return ""
		}
		return strings.TrimPrefix(program, `"`)
	},
}

func (s Settings) NeedsYes() bool {
	if !s.kind.asks || !s.AreOn() {
		return false
	}
	known, err := readSmall(filepath.Join(filepath.Dir(s.Path), "config.toml"))
	if err != nil {
		return true
	}
	return !strings.Contains(string(known), s.Path+":permission_request:")
}

func isThere(program string) bool {
	about, err := fs.Stat(os.DirFS(filepath.Dir(program)), filepath.Base(program))
	return err == nil && about.Mode().IsRegular()
}

type Agents struct {
	home  string
	names []string
}

func Here(ctx context.Context) (Agents, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Agents{}, fmt.Errorf("find the home folder: %w", err)
	}
	return Agents{home: home, names: Installed(ctx)}, nil
}

func In(home string, names ...string) Agents { return Agents{home: home, names: names} }

func Everywhere() (Agents, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Agents{}, fmt.Errorf("find the home folder: %w", err)
	}
	return Agents{home: home, names: Names()}, nil
}

type Watch struct {
	Available  bool
	On         bool
	Silent     []string
	Unreadable bool
	AsksFirst  bool
}

func (a Agents) Look() Watch {
	seen := Watch{Available: len(a.names) > 0}
	for _, name := range a.names {
		settings := Of(name, a.home)
		if settings.AreOn() {
			seen.On = true
		} else {
			seen.Silent = append(seen.Silent, name)
		}
		seen.Unreadable = seen.Unreadable || !settings.AreReadable()
		seen.AsksFirst = seen.AsksFirst || settings.NeedsYes()
	}
	return seen
}

func (a Agents) Set(program string) error {
	return a.each(func(settings Settings) error { return settings.Set(program) })
}

func (a Agents) Remove() error { return a.each(Settings.Remove) }

func (a Agents) Repair(program string) error {
	return a.each(func(settings Settings) error { return settings.Repair(program) })
}

func (a Agents) each(change func(settings Settings) error) error {
	var failures []error
	for _, name := range a.names {
		failures = append(failures, change(Of(name, a.home)))
	}
	return errors.Join(failures...)
}
