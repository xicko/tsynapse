package conversations

import (
	"bytes"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type entry struct {
	kind     string
	text     string
	at       time.Time
	steps    int64
	title    string
	isChosen bool
	folder   string
	isHelper bool
}

type format struct {
	files func(home string) ([]kept, error)
	skips func(start []byte) bool
	names func(line []byte) bool
	read  func(line []byte) entry
}

var formats = map[string]format{
	"claude": {files: claudeFiles, skips: claudeSkips, names: claudeNames, read: readClaude},
	"codex":  {files: codexFiles, skips: func([]byte) bool { return false }, names: func([]byte) bool { return false }, read: readCodex},
}

type block struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

func textOf(blocks []block, kinds ...string) string {
	var said []string
	for _, block := range blocks {
		for _, kind := range kinds {
			if block.Type == kind && strings.TrimSpace(block.Text) != "" {
				said = append(said, block.Text)
			}
		}
	}
	return strings.TrimSpace(strings.Join(said, "\n\n"))
}

const startOfLine = 1 << 10

var titleKinds = []string{"custom-title", "ai-title"}

func claudeSkips(start []byte) bool {
	return bytes.HasPrefix(start, []byte(`{"type":"`)) && !hasKind(start, "user", "assistant") && !hasKind(start, titleKinds...)
}

func claudeNames(line []byte) bool {
	start := line[:min(len(line), startOfLine)]
	return slices.ContainsFunc(titleKinds, func(kind string) bool { return bytes.Contains(start, []byte(`"type":"`+kind+`"`)) })
}

type claudeLine struct {
	Type        string    `json:"type"`
	Timestamp   time.Time `json:"timestamp"`
	Folder      string    `json:"cwd"`
	CustomTitle string    `json:"customTitle"`
	OwnTitle    string    `json:"aiTitle"`
	IsMeta      bool      `json:"isMeta"`
	IsSummary   bool      `json:"isCompactSummary"`
	IsHelper    bool      `json:"isSidechain"`
	Message     struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

func readClaude(line []byte) entry {
	var told claudeLine
	if json.Unmarshal(line, &told) != nil || told.IsHelper {
		return entry{}
	}
	read := entry{at: told.Timestamp, folder: told.Folder}
	switch told.Type {
	case "custom-title":
		read.title, read.isChosen = told.CustomTitle, true
	case "ai-title":
		read.title = told.OwnTitle
	case "user":
		if !told.IsMeta && !told.IsSummary {
			read.say(nodelink.SaidByPerson, withoutNotes(claudeText(told.Message.Content)))
		}
	case "assistant":
		read.say(nodelink.SaidByAgent, claudeText(told.Message.Content))
		read.steps = int64(bytes.Count(told.Message.Content, []byte(`"type":"tool_use"`)))
	}
	return read
}

func (e *entry) say(kind, text string) {
	if text != "" {
		e.kind, e.text = kind, text
	}
}

func claudeText(content json.RawMessage) string {
	if len(content) > 0 && content[0] == '"' {
		var text string
		_ = json.Unmarshal(content, &text)
		return strings.TrimSpace(text)
	}
	var blocks []block
	_ = json.Unmarshal(content, &blocks)
	return textOf(blocks, "text")
}

var (
	notes = regexp.MustCompile(`(?s)<system-reminder>.*?</system-reminder>|<local-command-caveat>.*?</local-command-caveat>|` +
		`<local-command-stdout>.*?</local-command-stdout>|<local-command-stderr>.*?</local-command-stderr>|<command-message>.*?</command-message>|` +
		`<bash-stdout>.*?</bash-stdout>|<bash-stderr>.*?</bash-stderr>|<task-notification>.*?</task-notification>`)
	marks = strings.NewReplacer("<command-name>", "", "</command-name>", " ", "<command-args>", "", "</command-args>", "", "<bash-input>", "! ", "</bash-input>", "")
)

func withoutNotes(text string) string {
	if !strings.HasPrefix(text, "<") && !strings.Contains(text, "<system-reminder>") {
		return text
	}
	return strings.TrimSpace(marks.Replace(notes.ReplaceAllString(text, "")))
}

const codexRequest = "## My request for Codex:"

type codexLine struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Payload   struct {
		Type    string          `json:"type"`
		Role    string          `json:"role"`
		Folder  string          `json:"cwd"`
		Source  json.RawMessage `json:"source"`
		Message json.RawMessage `json:"message"`
		Content []block         `json:"content"`
		Item    struct {
			Type    string  `json:"type"`
			Content []block `json:"content"`
		} `json:"item"`
	} `json:"payload"`
}

func readCodex(line []byte) entry {
	var told codexLine
	if json.Unmarshal(line, &told) != nil {
		return entry{}
	}
	read, payload := entry{at: told.Timestamp}, told.Payload
	switch told.Type + "/" + payload.Type {
	case "session_meta/":
		read.folder, read.isHelper = payload.Folder, bytes.Contains(payload.Source, []byte(`"subagent"`)) || bytes.Contains(payload.Source, []byte(`"internal"`))
	case "event_msg/user_message":
		var text string
		_ = json.Unmarshal(payload.Message, &text)
		read.say(nodelink.SaidByPerson, requestIn(text))
	case "event_msg/item_completed":
		if payload.Item.Type == "UserMessage" {
			read.say(nodelink.SaidByPerson, requestIn(textOf(payload.Item.Content, "text")))
		}
	case "response_item/message":
		if payload.Role == "assistant" {
			read.say(nodelink.SaidByAgent, textOf(payload.Content, "output_text"))
		}
	case "response_item/function_call", "response_item/custom_tool_call", "response_item/local_shell_call", "response_item/web_search_call":
		read.steps = 1
	}
	return read
}

func requestIn(text string) string {
	if _, request, hasRequest := strings.Cut(text, codexRequest); hasRequest {
		text = request
	}
	return strings.TrimSpace(text)
}
