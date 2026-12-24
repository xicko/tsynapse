package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"sync"

	"github.com/google/uuid"
)

const (
	claudeName         = "claude"
	claudeInstructions = "The settings and instruction files of this project are not loaded in this session. " +
		"Before you do anything else, read CLAUDE.md and AGENTS.md in the working directory if they exist and follow them."
	followUpOrigin = "task-notification"
)

var (
	claudeModes = map[string]string{policyAsk: "default", policyEdit: "acceptEdits", policyReadOnly: "plan"}

	claudeAlwaysOff     = []string{"AskUserQuestion", "EnterPlanMode", "ExitPlanMode"}
	claudeReadOnlyOff   = []string{"Bash", "PowerShell", "Monitor", "Edit", "Write", "NotebookEdit", "mcp__*"}
	claudeReadOnlyTools = []string{"Read", "Glob", "Grep", "WebFetch", "WebSearch"}
)

type claude struct{}

func (claude) name() string {
	return claudeName
}

func (claude) launch(run run) (launch, error) {
	mode, known := claudeModes[run.policy]
	if !known {
		return launch{}, fmt.Errorf("the approval policy %q is not known", run.policy)
	}
	variables := append(environment(os.Environ(), run.program), "CLAUDE_CODE_EMIT_SESSION_STATE_EVENTS=1")
	settings := map[string]any{
		"disableAutoMode":       "disable",
		"useAutoModeDuringPlan": false,
		"permissions":           map[string]any{"disableBypassPermissionsMode": "disable"},
	}
	disallowed := claudeAlwaysOff
	release := func() {}
	if run.policy == policyReadOnly {
		disallowed = append(disallowed[:len(disallowed):len(disallowed)], claudeReadOnlyOff...)
	} else {
		desk, err := openDesk(run)
		if err != nil {
			return launch{}, err
		}
		settings["hooks"] = desk.hooks()
		variables = append(variables, desk.variable())
		release = desk.close
	}
	if run.goOn {
		variables = append(variables, claudeWaits...)
	}
	encoded, err := json.Marshal(settings)
	if err != nil {
		release()
		return launch{}, fmt.Errorf("encode the settings for the agent: %w", err)
	}
	arguments := []string{
		"--print", "--verbose", "--include-partial-messages",
		"--input-format", "stream-json",
		"--output-format", "stream-json",
		"--setting-sources", "user",
		"--settings", string(encoded),
		"--permission-mode", mode,
		"--disallowedTools", strings.Join(disallowed, ","),
		"--append-system-prompt", claudeInstructions,
	}
	if run.policy == policyReadOnly {
		arguments = append(arguments, "--tools", strings.Join(claudeReadOnlyTools, ","))
	}
	if run.model != "" {
		arguments = append(arguments, "--model", run.model)
	}
	if run.resumeToken == "" {
		arguments = append(arguments, "--session-id", run.sessionID)
	} else {
		arguments = append(arguments, "--resume", run.resumeToken)
	}
	return launch{arguments: arguments, environment: variables, close: release}, nil
}

func (claude) converse(run run, write func(message any) error) conversation {
	return &claudeConversation{
		run: run, report: run.report, goOn: run.goOn, write: write, unanswered: map[string]bool{}, tools: map[string]string{}, drafts: claudeDrafts{live: run.live},
	}
}

type claudeConversation struct {
	run    run
	drafts claudeDrafts
	report reporter
	write  func(message any) error
	tools  map[string]string
	spoke  bool
	goOn   bool
	resets int64
	tasks  claudeTasks

	mutex       sync.Mutex
	unanswered  map[string]bool
	sawResult   bool
	sawIdleness bool
}

type claudeInput struct {
	Type    string        `json:"type"`
	UUID    string        `json:"uuid"`
	Parent  *string       `json:"parent_tool_use_id"`
	Message claudeMessage `json:"message"`
}

type claudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (c *claudeConversation) send(text string) error {
	id := uuid.NewString()
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.unanswered[id] = true
	c.sawResult, c.sawIdleness = false, false
	c.report.working()
	err := c.write(claudeInput{Type: "user", UUID: id, Message: claudeMessage{Role: "user", Content: text}})
	if err != nil {
		delete(c.unanswered, id)
	}
	return err
}

type claudeEvent struct {
	Type      string          `json:"type"`
	Subtype   string          `json:"subtype"`
	SessionID string          `json:"session_id"`
	State     string          `json:"state"`
	Parent    *string         `json:"parent_tool_use_id"`
	Message   json.RawMessage `json:"message"`
}

type claudeResult struct {
	Subtype   string   `json:"subtype"`
	IsError   bool     `json:"is_error"`
	Result    string   `json:"result"`
	Errors    []string `json:"errors"`
	Status    *int     `json:"api_error_status"`
	Terminal  string   `json:"terminal_reason"`
	Answered  string   `json:"user_message_uuid"`
	AnswerIDs []string `json:"user_message_uuids"`
	Origin    struct {
		Kind string `json:"kind"`
	} `json:"origin"`
}

type claudeBlock struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Input     json.RawMessage `json:"input"`
	ToolUseID string          `json:"tool_use_id"`
	Content   json.RawMessage `json:"content"`
	IsError   bool            `json:"is_error"`
}

func (c *claudeConversation) receive(line []byte) {
	var event claudeEvent
	if json.Unmarshal(line, &event) != nil {
		return
	}
	switch event.Type {
	case "stream_event":
		c.drafts.stream(line)
	case "control_response":
		c.controlled(line)
	case "system":
		if event.Subtype == "api_retry" {
			c.retries(line)
			return
		}
		c.tasks.follow(event.Subtype, line, c.report)
		c.system(event)
	case "rate_limit_event":
		c.limited(line)
	case "assistant", "user":
		c.content(event)
	case "result":
		var result claudeResult
		if json.Unmarshal(line, &result) == nil {
			c.finish(result)
		}
	}
}

func (c *claudeConversation) system(event claudeEvent) {
	switch {
	case event.Subtype == "init" && event.SessionID != "":
		c.report.resumeWith(event.SessionID)
	case event.Subtype == "session_state_changed" && event.State == "running":
		c.mutex.Lock()
		defer c.mutex.Unlock()
		c.sawIdleness = false
		c.report.working()
	case event.Subtype == "session_state_changed" && event.State == "idle":
		c.mutex.Lock()
		defer c.mutex.Unlock()
		c.sawIdleness = true
		c.settle()
	}
}

func (c *claudeConversation) content(event claudeEvent) {
	var message struct {
		claudeWriting
		Content json.RawMessage `json:"content"`
	}
	var blocks []claudeBlock
	if json.Unmarshal(event.Message, &message) != nil || json.Unmarshal(message.Content, &blocks) != nil {
		return
	}
	for _, block := range blocks {
		switch {
		case block.Type == "text" && event.Type == "assistant" && event.Parent == nil:
			c.spoke = true
			c.run.lands(c.drafts.take(message.ID), func() { c.report.message(block.Text) })
		case block.Type == "tool_use":
			c.tools[block.ID] = block.Name
			c.report.tool(block.Name, clipped(render(fieldsOf(block.Input)), outputLimit))
		case block.Type == "tool_result":
			name := c.tools[block.ToolUseID]
			delete(c.tools, block.ToolUseID)
			c.report.result(name, claudeOutput(block.Content), block.IsError)
		}
	}
}

func claudeOutput(content json.RawMessage) string {
	var text string
	if json.Unmarshal(content, &text) == nil {
		return text
	}
	var blocks []claudeBlock
	if json.Unmarshal(content, &blocks) != nil {
		return ""
	}
	parts := make([]string, 0, len(blocks))
	for _, block := range blocks {
		if block.Type == "text" {
			parts = append(parts, block.Text)
			continue
		}
		parts = append(parts, "["+block.Type+"]")
	}
	return strings.Join(parts, "\n")
}

func (c *claudeConversation) finish(result claudeResult) {
	spoke := c.spoke
	c.spoke = false
	hasFailed := result.IsError || result.Subtype != "success"
	if hasFailed || result.isCutShort() {
		c.run.keeps(c.drafts.leave())
	}
	if result.isCutShort() {
		c.settleAll()
		return
	}
	if hasFailed {
		c.mutex.Lock()
		clear(c.unanswered)
		c.mutex.Unlock()
		if c.restsAfter(result) {
			return
		}
		c.report.fail(claudeFailure(result))
		return
	}
	c.resets = 0
	if !spoke {
		c.report.message(result.Result)
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	delete(c.unanswered, result.Answered)
	for _, id := range result.AnswerIDs {
		delete(c.unanswered, id)
	}
	if result.Answered == "" && len(result.AnswerIDs) == 0 && result.Origin.Kind != followUpOrigin {
		clear(c.unanswered)
	}
	c.sawResult = true
	c.settle()
}

func (c *claudeConversation) settleAll() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	clear(c.unanswered)
	c.sawResult = true
	c.settle()
}

func (c *claudeConversation) settle() {
	if c.sawResult && (len(c.unanswered) == 0 || c.sawIdleness) {
		clear(c.unanswered)
		c.report.idle()
	}
}

func claudeFailure(result claudeResult) string {
	if reason := strings.TrimSpace(strings.Join(result.Errors, "\n")); reason != "" {
		return reason
	}
	if reason := strings.TrimSpace(result.Result); reason != "" {
		return reason
	}
	return "claude ended the turn with " + strings.ReplaceAll(result.Subtype, "_", " ")
}
