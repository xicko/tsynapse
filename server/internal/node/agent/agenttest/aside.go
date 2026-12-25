//go:build darwin || linux

package agenttest

import (
	"bufio"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	AsideAnswer = "Ann waits for an answer."

	asideSuffix = ".aside"
	askedSuffix = ".asked"
)

type Asked struct {
	Arguments    []string `json:"arguments,omitempty"`
	Variables    []string `json:"variables,omitempty"`
	Model        string   `json:"model,omitempty"`
	Instructions string   `json:"instructions,omitempty"`
	Text         string   `json:"text"`
	Folder       string   `json:"folder"`
	Holds        []string `json:"holds,omitempty"`
}

type asideAnswer struct {
	Tools  []string `json:"tools"`
	IsOld  bool     `json:"isOld"`
	UsesIt bool     `json:"usesIt"`
}

func (c *Computer) TellAside(program string, tools []string, isOld, usesIt bool) {
	c.t.Helper()
	c.tells(program+asideSuffix, map[string]any{"tools": tools, "isOld": isOld, "usesIt": usesIt})
}

func (c *Computer) Asked(program string) (Asked, bool) {
	c.t.Helper()
	content, err := fs.ReadFile(os.DirFS(c.Programs), program+askedSuffix)
	if errors.Is(err, fs.ErrNotExist) {
		return Asked{}, false
	}
	if err != nil {
		c.t.Fatal(err)
	}
	var asked Asked
	if err := json.Unmarshal(content, &asked); err != nil {
		c.t.Fatal(err)
	}
	return asked, true
}

func asideWanted() (wanted asideAnswer) {
	folder, name := filepath.Split(os.Args[0])
	content, err := fs.ReadFile(os.DirFS(folder), name+asideSuffix)
	if err == nil {
		must(json.Unmarshal(content, &wanted))
	}
	return wanted
}

func (a Asked) note() {
	folder, err := os.Getwd()
	must(err)
	a.Folder = folder
	entries, err := os.ReadDir(folder)
	must(err)
	for _, entry := range entries {
		a.Holds = append(a.Holds, entry.Name())
	}
	encoded, err := json.Marshal(a)
	must(err)
	place, name := filepath.Split(os.Args[0])
	programs, err := os.OpenRoot(place)
	must(err)
	must(programs.WriteFile(name+askedSuffix, encoded, 0o600))
	must(programs.Close())
}

func isAside(arguments []string) bool {
	return slices.Contains(arguments, "--system-prompt")
}

func answerAside(arguments []string) int {
	var message claudeUserMessage
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadBytes('\n')
	must(err)
	must(json.Unmarshal(line, &message))
	variables := slices.DeleteFunc(os.Environ(), func(one string) bool {
		return !strings.HasPrefix(one, "CLAUDE_CODE_DISABLE") && !strings.HasPrefix(one, "ENABLE_CLAUDEAI")
	})
	Asked{Arguments: arguments, Variables: variables, Text: string(message.Message.Content)}.note()
	output := json.NewEncoder(os.Stdout)
	must(output.Encode(map[string]any{"type": "system", "subtype": "init", "tools": append([]string{}, asideWanted().Tools...)}))
	must(output.Encode(map[string]any{"type": "result", "subtype": "success", "is_error": false, "result": AsideAnswer}))
	return 0
}

type codexAside struct {
	IsIsolated   bool     `json:"isolatedDynamicTools"`
	IsEphemeral  bool     `json:"ephemeral"`
	Environments []string `json:"environments"`
	Tools        []string `json:"dynamicTools"`
	Instructions string   `json:"baseInstructions"`
	Model        string   `json:"model"`
}

func (c *fakeCodex) opensAside(frame codexFrame) bool {
	var wanted codexAside
	must(json.Unmarshal(frame.Params, &wanted))
	if !wanted.IsIsolated {
		return false
	}
	if !wanted.IsEphemeral || wanted.Environments == nil || wanted.Tools == nil || len(wanted.Environments)+len(wanted.Tools) > 0 || !c.planning.experimental {
		c.emit(codexRefusal(frame.ID, "unexpected settings of an isolated thread"))
		return true
	}
	c.aside = &wanted
	result := map[string]any{"thread": map[string]any{"id": "thr_aside"}}
	if !asideWanted().IsOld {
		result["isolatedDynamicTools"] = true
	}
	c.emit(map[string]any{"id": frame.ID, "result": result})
	return true
}

func (c *fakeCodex) answersAside(frame codexFrame, params codexParams) {
	text := scriptIn(params.Input)
	Asked{Model: c.aside.Model, Instructions: c.aside.Instructions, Text: text}.note()
	item := func(kind, text string) {
		c.emit(map[string]any{"method": "item/completed", "params": map[string]any{"item": map[string]any{"type": kind, "text": text}}})
	}
	c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"turn": map[string]any{"id": "turn_1", "status": "inProgress"}}})
	item("userMessage", text)
	if asideWanted().UsesIt {
		item("commandExecution", "")
	}
	item("agentMessage", AsideAnswer)
	c.emit(map[string]any{"method": "turn/completed", "params": map[string]any{"turn": map[string]any{"id": "turn_1", "status": "completed"}}})
}
