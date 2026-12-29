//go:build darwin || linux

package agenttest

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type memory struct {
	path string
}

type remembered struct {
	At      string `json:"uuid"`
	Text    string `json:"text"`
	IsAsked bool   `json:"asked,omitempty"`
	Client  string `json:"client,omitempty"`
	Subtype string `json:"subtype,omitempty"`
	BackTo  string `json:"backTo,omitempty"`
	Began   int64  `json:"began,omitempty"`

	Type string      `json:"type,omitempty"`
	Goal *claudeGoal `json:"attachment,omitempty"`
}

type rememberer interface {
	recalls() memory
}

func recall(actor actor) {
	knowing, able := actor.(rememberer)
	if !able {
		must(errors.New("this agent remembers nothing"))
	}
	var said []string
	for _, line := range knowing.recalls().read() {
		if line.Subtype != "" || line.Goal != nil {
			continue
		}
		said = append(said, strings.ReplaceAll(line.Text, "\n", " "))
	}
	actor.say("recalls " + strings.Join(said, " | "))
}

func homeOf(program string) string {
	home, err := os.UserHomeDir()
	must(err)
	return filepath.Join(home, program)
}

func (m memory) exists() bool {
	_, err := os.Stat(m.path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		must(err)
	}
	return err == nil
}

func (m memory) keep(lines ...remembered) {
	must(os.MkdirAll(filepath.Dir(m.path), 0o700))
	file, err := os.OpenFile(m.path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	must(err)
	written := json.NewEncoder(file)
	written.SetEscapeHTML(false)
	for _, line := range lines {
		must(written.Encode(line))
	}
	must(file.Close())
}

func (m memory) read() []remembered {
	return withoutRewound(m.lines())
}

func (m memory) lines() []remembered {
	content, err := os.ReadFile(m.path)
	must(err)
	var lines []remembered
	for line := range bytes.Lines(content) {
		var known remembered
		must(json.Unmarshal(line, &known))
		lines = append(lines, known)
	}
	return lines
}

func (m memory) copyTo(other memory, through string) bool {
	lines := m.read()
	if through != "" {
		last := -1
		for index := range slices.Backward(lines) {
			if lines[index].At == through {
				last = index
				break
			}
		}
		if last < 0 {
			return false
		}
		lines = lines[:last+1]
	}
	other.keep(lines...)
	return true
}

func claudeMemory(sessionID string) memory {
	return memory{path: filepath.Join(homeOf(".claude"), "projects", "stand-in", sessionID+".jsonl")}
}

func codexMemory(threadID string) memory {
	return memory{path: filepath.Join(homeOf(".codex"), threadID)}
}

func ConversationIn(program, conversation string) string {
	if program == "codex" {
		return codexMemory(conversation).path
	}
	return claudeMemory(conversation).path
}

func ConversationsOf(program string) string {
	return filepath.Dir(ConversationIn(program, "any"))
}

func (c *fakeClaude) recalls() memory {
	return claudeMemory(c.sessionID)
}

func (c *fakeCodex) recalls() memory {
	return codexMemory(c.threadID)
}

func (c *fakeCodex) remembers(item map[string]any) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if text, isText := item["text"].(string); isText && item["type"] == "agentMessage" {
		c.recalls().keep(remembered{At: c.turnID, Text: text})
	}
}
