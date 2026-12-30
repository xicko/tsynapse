package agent

import (
	"cmp"
	"context"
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
	claudeModes = map[string]string{policyAsk: "default", policyEdit: "acceptEdits", policyReadOnly: "plan", policyAuto: claudeAuto}

	claudeAlwaysOff     = []string{"EnterPlanMode"}
	claudeReadOnlyOff   = []string{"Bash", "PowerShell", "Monitor", "Edit", "Write", "NotebookEdit", "mcp__*"}
	claudeReadOnlyTools = []string{"Read", "Glob", "Grep", "WebFetch", "WebSearch"}
)

type claude struct{}

func (claude) name() string {
	return claudeName
}

func (c claude) launch(run run) (launch, error) {
	if _, known := claudeModes[run.policy]; !known {
		return launch{}, fmt.Errorf("the approval policy %q is not known", run.policy)
	}
	variables := append(environment(os.Environ(), run.program), "CLAUDE_CODE_EMIT_SESSION_STATE_EVENTS=1", claudeForwards)
	settings := map[string]any{
		"useAutoModeDuringPlan": false,
		"permissions":           run.claudePermissions(),
	}
	if len(run.serversOff) > 0 {
		settings[claudeDenies] = deniedByClaude(run.serversOff)
	}
	if run.isClaudeAuto() {
		variables = append(variables, claudeUnchecked)
	} else {
		settings["disableAutoMode"] = "disable"
	}
	release := func() {}
	if run.policy == policyReadOnly {
		variables = append(variables, claudeNoTimers)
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
	if run.asks {
		settings["disableAllHooks"] = false
	}
	if run.crew != nil {
		variables = append(variables, run.crew.Environment())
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
		"--permission-mode", run.claudeMode(),
		"--disallowedTools", strings.Join(run.claudeOff(), ","),
		"--append-system-prompt", joined(claudeInstructions, run.aboutComputers(), run.aboutHeavyWork()),
	}
	arguments = append(arguments, run.claudeCrew()...)
	arguments = append(arguments, run.claudeOptions()...)
	arguments = append(arguments, run.claudeSuggestions()...)
	if run.model != "" {
		arguments = append(arguments, "--model", run.model)
	}
	if run.effort != "" {
		arguments = append(arguments, "--effort", run.effort)
	}
	return launch{arguments: append(arguments, c.opens(run)...), environment: variables, close: release}, nil
}

func (claude) converse(run run, write func(message any) error) conversation {
	helpers := newClaudeHelpers(run.report)
	if run.loops == nil {
		run.loops = &claudeLoops{report: run.report}
	}
	if run.requests != nil {
		run.requests.knows(helpers)
	}
	return &claudeConversation{
		run: run, report: run.report, goOn: run.goOn, write: write, drafts: claudeDrafts{live: run.live}, chosen: run.choices(),
		checks:     claudeChecks{live: run.live, open: map[string]string{}},
		unanswered: map[string]bool{}, tools: map[string]claudeStep{}, asked: map[string]context.CancelFunc{}, supersede: func() {},
		hearings: map[string]claudeHearing{}, helpers: helpers, goals: newClaudeGoals(run),
	}
}

type claudeConversation struct {
	run    run
	drafts claudeDrafts
	checks claudeChecks
	report reporter
	write  func(message any) error
	tools  map[string]claudeStep
	spoke  bool
	isHeld bool
	goOn   bool
	resets int64
	tries  int
	next   string
	tasks  claudeTasks
	room   claudeRoom
	chosen choices

	helpers *claudeHelpers
	goals   *claudeGoals

	title   claudeNaming
	running claudeRunning
	acting  claudeActing

	mutex       sync.Mutex
	hearings    map[string]claudeHearing
	unanswered  map[string]bool
	sawResult   bool
	sawIdleness bool
	asked       map[string]context.CancelFunc
	supersede   context.CancelFunc
}

type claudeInput struct {
	Type    string        `json:"type"`
	UUID    string        `json:"uuid"`
	Parent  *string       `json:"parent_tool_use_id"`
	Message claudeMessage `json:"message"`
}

type claudeMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

func (c *claudeConversation) send(said prompt) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if err := said.take(); err != nil {
		return err
	}
	if !isCommand(said.text) {
		said.preface = joined(said.preface, c.run.loops.farewell())
	}
	content, err := claudeContent(said)
	if err != nil {
		return err
	}
	c.titleFrom(said.text)
	id := cmp.Or(said.id, uuid.NewString())
	c.unanswered[id] = true
	c.sawResult, c.sawIdleness = false, false
	c.goals.goesOn()
	c.report.working()
	c.run.loops.expects(content)
	if said.again {
		c.next = id
		if err := c.write(claudeInterrupt(false)); err != nil {
			return err
		}
	}
	err = c.write(claudeInput{Type: "user", UUID: id, Message: claudeMessage{Role: "user", Content: content}})
	if err != nil {
		delete(c.unanswered, id)
		return err
	}
	c.supersede()
	return nil
}

type claudeEvent struct {
	Type        string          `json:"type"`
	UUID        string          `json:"uuid"`
	Subtype     string          `json:"subtype"`
	SessionID   string          `json:"session_id"`
	State       string          `json:"state"`
	Version     string          `json:"claude_code_version"`
	Parent      *string         `json:"parent_tool_use_id"`
	IsSynthetic bool            `json:"isSynthetic"`
	Message     json.RawMessage `json:"message"`
	Told        json.RawMessage `json:"tool_use_result"`

	AgentID     string `json:"agent_id"`
	Kind        string `json:"subagent_type"`
	Description string `json:"task_description"`
}

func (e claudeEvent) kind() string {
	if e.Type == "system" {
		return e.Type + "/" + e.Subtype
	}
	return e.Type
}

func (e claudeEvent) helper() string {
	if e.Parent == nil {
		return ""
	}
	return *e.Parent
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

	Models map[string]claudeModelUse `json:"modelUsage"`

	Origin struct {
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
		cannotRead(c.report, line)
		return
	}
	if event.Version != "" {
		c.report.madeBy(event.Version)
	}
	c.report.meets(knownClaudeMessages, event.kind(), "")
	switch event.Type {
	case "stream_event":
		c.hears()
		c.drafts.stream(line)
	case "control_response":
		c.controlled(line)
	case "control_request":
		c.hosts(line)
	case "control_cancel_request":
		c.withdraws(line)
	case "system":
		switch event.Subtype {
		case "init":
			c.begins(line)
			c.tellsMode(line, true)
			c.askTitle()
		case "api_retry":
			c.retries(line)
			return
		case "compact_boundary":
			c.compacted(line)
		case "status":
			c.tellsStatus(line)
			c.tellsMode(line, false)
		case "permission_denied":
			c.wasDenied(line)
		case "permission_check_status":
			c.checks.follow(line)
		}
		c.tasks.follow(event.Subtype, line, c.report)
		c.helpers.follow(event.Subtype, line)
		c.system(event)
	case "command_lifecycle":
		c.wakes(line)
	case "rate_limit_event":
		c.limited(line)
	case "prompt_suggestion":
		c.suggested(line)
	case "assistant", "user":
		c.content(event)
		c.makesSureOfAuto()
	case "result":
		var result claudeResult
		if json.Unmarshal(line, &result) == nil {
			c.room.measure(result.Models)
			c.room.tell(c.report)
			c.finish(result)
			c.goals.changes()
			c.askUsage()
		}
	}
}

func (c *claudeConversation) system(event claudeEvent) {
	switch {
	case event.Subtype == "init" && event.Parent == nil:
		if event.SessionID != "" {
			c.report.resumeWith(event.SessionID)
			c.goals.follows(event.SessionID)
		}
		c.works()
	case event.Subtype == "session_state_changed" && event.State == "running":
		c.works()
	case event.Subtype == "session_state_changed" && event.State == "idle":
		c.mutex.Lock()
		defer c.mutex.Unlock()
		c.sawIdleness = true
		c.settle()
	}
}

func (c *claudeConversation) works() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.sawIdleness = false
	c.isHeld = len(c.unanswered) == 0 && c.run.loops.hasStopped()
	if !c.isHeld {
		c.report.working()
	}
}

func (c *claudeConversation) goesOnUnasked() {
	if c.isHeld {
		c.isHeld = false
		c.report.working()
	}
}

func (c *claudeConversation) content(event claudeEvent) {
	var message struct {
		claudeWriting
		Model   string          `json:"model"`
		Usage   *claudeUsage    `json:"usage"`
		Content json.RawMessage `json:"content"`
	}
	var blocks []claudeBlock
	if json.Unmarshal(event.Message, &message) != nil || json.Unmarshal(message.Content, &blocks) != nil {
		return
	}
	if event.IsSynthetic || message.Model == claudeSynthetic {
		c.goals.changes()
	}
	if event.IsSynthetic && c.goals.halts(blocks) {
		_ = c.interrupt()
	}
	if len(blocks) != 1 {
		event.Told = nil
	}
	if event.Type == "assistant" && event.Parent == nil {
		c.runsOn(message.Model)
		c.room.spend(message.Model, message.Usage)
		c.room.tell(c.report)
	}
	if event.Parent != nil && len(blocks) > 0 {
		_, isCalled := c.tools[*event.Parent]
		c.helpers.meets(event, claudeTexts(blocks), isCalled)
	}
	for _, block := range blocks {
		switch {
		case block.Type == "text" && event.Type == "assistant" && event.Parent != nil:
			c.helpers.says(*event.Parent, block.Text)
		case block.Type == "text" && event.Type == "assistant":
			c.goesOnUnasked()
			c.spoke = true
			c.run.lands(c.drafts.take(message.ID), func() { c.report.message(block.Text) })
			c.report.answered(event.place())
		case block.Type == "tool_use":
			c.starts(block, event.helper())
		case block.Type == "tool_result":
			c.ends(block, event.Told, event.helper())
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
	if c.run.loops.wasRefused() {
		c.isHeld = false
		return
	}
	spoke := c.spoke
	c.spoke = false
	c.checks.leave()
	c.showsWaiting()
	hasFailed := result.IsError || result.Subtype != "success"
	isOverloaded := hasFailed && result.Status != nil && *result.Status == overloadedCode
	if !isOverloaded {
		c.hears()
	}
	if hasFailed || result.isCutShort() {
		c.leaveDrafts()
	}
	if c.breaksOff(result) {
		return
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
		if isOverloaded {
			c.report.failOverloaded(claudeFailure(result))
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
		c.helpers.rest()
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
	return fmt.Sprintf("claude ended the turn with %s", strings.ReplaceAll(result.Subtype, "_", " "))
}
