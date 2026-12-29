//go:build darwin || linux

package agenttest

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type fakeClaude struct {
	dials      claudeDials
	disallowed []string
	tools      []string
	allowed    []string
	settings   claudeSettings
	sessionID  string

	input chan claudeUserMessage
	mutex sync.Mutex
	used  int

	listed int

	partial bool
	unsaved bool
	spoken  int
	turning turning

	answered []string
	ended    bool
	holds    bool

	timers []json.RawMessage

	steps      int
	hasReached bool

	suggests  bool
	suggested string

	hosted  bool
	blocked int
	ways    []string
	replies map[string]chan claudeReplied
}

type claudeSettings struct {
	Denied []struct {
		Name string `json:"serverName"`
	} `json:"deniedMcpServers"`
	DisableAutoMode string `json:"disableAutoMode"`
	Permissions     struct {
		DisableBypass string   `json:"disableBypassPermissionsMode"`
		Allow         []string `json:"allow"`
	} `json:"permissions"`
	Hooks map[string][]struct {
		Matcher string       `json:"matcher"`
		Hooks   []claudeHook `json:"hooks"`
	} `json:"hooks"`
}

type claudeHook struct {
	Type      string            `json:"type"`
	URL       string            `json:"url"`
	Timeout   int               `json:"timeout"`
	Headers   map[string]string `json:"headers"`
	Variables []string          `json:"allowedEnvVars"`
	OnFailure string            `json:"onFailure"`
}

type claudeUserMessage struct {
	Type    string `json:"type"`
	UUID    string `json:"uuid"`
	Message struct {
		Role    string        `json:"role"`
		Content claudeContent `json:"content"`
	} `json:"message"`

	fires bool
}

func runClaude(arguments []string) int {
	if len(arguments) == 1 && arguments[0] == "--version" {
		fmt.Println(ClaudeVersion + " (Claude Code)")
		return 0
	}
	if len(arguments) == 1 && arguments[0] == "--help" {
		fmt.Print(helpOfClaude())
		return 0
	}
	if slices.Equal(arguments, []string{"auth", "status"}) {
		if isLoggedOut() {
			fmt.Println(`{"loggedIn": false, "authMethod": "none", "loginExpiresAt": null}`)
			return 1
		}
		fmt.Println(`{"loggedIn": true, "authMethod": "claude.ai"}`)
		return 0
	}
	if isAside(arguments) {
		return answerAside(arguments)
	}
	flags := flag.NewFlagSet("claude", flag.ContinueOnError)
	print := flags.Bool("print", false, "")
	verbose := flags.Bool("verbose", false, "")
	inputFormat := flags.String("input-format", "text", "")
	outputFormat := flags.String("output-format", "text", "")
	sources := flags.String("setting-sources", "user,project,local", "")
	settings := flags.String("settings", "{}", "")
	mode := flags.String("permission-mode", "default", "")
	disallowed := flags.String("disallowedTools", "", "")
	tools := flags.String("tools", "default", "")
	partial := flags.Bool("include-partial-messages", false, "")
	host := flags.String("permission-prompt-tool", "", "")
	flags.String("append-system-prompt", "", "")
	flags.Bool("strict-mcp-config", false, "")
	flags.String("mcp-config", "", "")
	model := flags.String("model", "", "")
	effort := flags.String("effort", "", "")
	unsaved := flags.Bool("no-session-persistence", false, "")
	fresh := flags.String("session-id", "", "")
	resumed := flags.String("resume", "", "")
	forks := flags.Bool("fork-session", false, "")
	flags.Bool("disable-slash-commands", false, "")
	through := flags.String("resume-session-at", "", "")
	suggests := flags.String("prompt-suggestions", "", "")
	if err := flags.Parse(arguments); err != nil || flags.NArg() > 0 {
		fmt.Fprintln(os.Stderr, "error: unknown option")
		return 1
	}
	if !*print || !*verbose || *inputFormat != "stream-json" || *outputFormat != "stream-json" || *sources != "user" && *resumed == "" {
		fmt.Fprintln(os.Stderr, "error: unexpected combination of options")
		return 1
	}
	if *suggests != "" && isMarked(outdatedSuffix) {
		fmt.Fprintln(os.Stderr, "error: unknown option '--prompt-suggestions'")
		return 1
	}
	agent := &fakeClaude{
		dials: claudeDials{Mode: *mode, Model: *model, Effort: *effort}, disallowed: strings.Split(*disallowed, ","), input: make(chan claudeUserMessage, 100),
		partial: *partial, unsaved: *unsaved, hosted: *host == "stdio", replies: map[string]chan claudeReplied{},
		suggests: *suggests == "true",
	}
	if *tools != "default" {
		agent.tools = strings.Split(*tools, ",")
	}
	agent.allowed = userRules()
	must(json.Unmarshal([]byte(*settings), &agent.settings))
	if *mode == claudeAuto && isMarked(outdatedSuffix) {
		fmt.Fprintln(os.Stderr, "error: option '--permission-mode <mode>' argument 'auto' is invalid")
		return 1
	}
	agent.startsIn()
	if !*unsaved && !agent.remember(claudeOpening{fresh: *fresh, resumed: *resumed, forks: *forks, through: *through}) {
		fmt.Fprintln(os.Stderr, "No conversation found with session ID: "+*resumed)
		return 1
	}
	go agent.listen()
	for message := range agent.input {
		agent.turn(message)
	}
	return 0
}

func userRules() []string {
	home, err := os.UserHomeDir()
	must(err)
	content, err := fs.ReadFile(os.DirFS(home), ".claude/settings.json")
	if err != nil {
		return nil
	}
	var settings struct {
		Permissions struct {
			Allow []string `json:"allow"`
		} `json:"permissions"`
	}
	must(json.Unmarshal(content, &settings))
	return settings.Permissions.Allow
}

func (c *fakeClaude) offers(tool string) bool {
	external := strings.HasPrefix(tool, "mcp__")
	if slices.Contains(c.disallowed, tool) || (external && slices.Contains(c.disallowed, "mcp__*")) {
		return false
	}
	return external || c.tools == nil || slices.Contains(c.tools, tool)
}

type claudeOpening struct {
	fresh   string
	resumed string
	forks   bool
	through string
}

func (c *fakeClaude) remember(opening claudeOpening) bool {
	c.sessionID = opening.resumed
	switch {
	case opening.resumed == "":
		c.sessionID = opening.fresh
		c.recalls().keep()
		return true
	case !c.recalls().exists():
		return false
	case opening.forks:
		before := c.recalls()
		c.sessionID = uuid.NewString()
		return before.copyTo(c.recalls(), opening.through)
	default:
		return true
	}
}

func (c *fakeClaude) keep(line remembered) {
	if !c.unsaved {
		c.recalls().keep(line)
	}
}

func (c *fakeClaude) listen() {
	defer close(c.input)
	reader := bufio.NewReader(os.Stdin)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return
		}
		if c.obeys(line) {
			continue
		}
		var message claudeUserMessage
		must(json.Unmarshal(line, &message))
		if message.Type != "user" || message.Message.Role != "user" || message.UUID == "" {
			must(fmt.Errorf("unexpected input of type %q", message.Type))
		}
		c.input <- message
	}
}

func (c *fakeClaude) emit(message map[string]any) {
	message["session_id"] = c.sessionID
	encoded, err := json.Marshal(message)
	must(err)
	c.mutex.Lock()
	defer c.mutex.Unlock()
	_, err = os.Stdout.Write(append(encoded, '\n'))
	must(err)
}

func (c *fakeClaude) invent(kind string) {
	c.emit(map[string]any{"type": "system", "subtype": kind})
}

func (c *fakeClaude) turn(message claudeUserMessage) {
	isAsked, script, answer := message.UUID != "", string(message.Message.Content), ""
	c.answered, c.ended, c.holds = nil, false, false
	c.turning.begin()
	if message.fires {
		if !c.begins(script) {
			return
		}
	} else if isAsked {
		c.answered = []string{message.UUID}
		c.submits(script)
		var kept string
		kept, script, answer = c.pursues(script)
		c.keep(remembered{At: message.UUID, Text: kept, IsAsked: true})
		c.emit(map[string]any{"type": "system", "subtype": "session_state_changed", "state": "running"})
	}
	c.emit(map[string]any{"type": "system", "subtype": "init", "claude_code_version": ClaudeVersion, "permissionMode": c.dial().Mode, "model": c.dial().model(), "tools": c.shown()})
	if answer != "" {
		c.emit(map[string]any{"type": "assistant", "parent_tool_use_id": nil, "message": map[string]any{
			"role": "assistant", "content": []any{map[string]any{"type": "text", "text": answer}}, "id": c.messageID(), "model": "<synthetic>",
		}})
	}
	perform(c, script)
	c.goesTowardGoal(answer != "" && script == "")
	if c.isInterrupted() && !c.ended {
		c.result(map[string]any{"subtype": "error_during_execution", "is_error": true, "errors": []string{"[ede_diagnostic] stop_reason=tool_use"}, "terminal_reason": c.turning.reason})
	}
	c.tellTimers()
	if !c.ended {
		c.result(map[string]any{"subtype": "success", "is_error": false, "result": "done"})
	}
	if len(c.input) == 0 && !c.holds {
		c.emit(map[string]any{"type": "system", "subtype": "session_state_changed", "state": "idle"})
		c.suggest()
	}
}

func (c *fakeClaude) suggest() {
	if c.suggests && c.suggested != "" && !c.dial().quiet {
		c.emit(map[string]any{"type": "prompt_suggestion", "suggestion": c.suggested, "uuid": uuid.NewString()})
	}
	c.suggested = ""
}

func (c *fakeClaude) result(details map[string]any) {
	c.ended = true
	details["type"] = "result"
	if len(c.answered) == 0 {
		details["origin"] = map[string]any{"kind": "task-notification"}
	} else {
		details["user_message_uuid"] = c.answered[len(c.answered)-1]
		details["user_message_uuids"] = c.answered
	}
	details["modelUsage"] = c.dial().use()
	c.emit(details)
}

func (c *fakeClaude) say(text string) {
	c.write(words(text))
}

func (c *fakeClaude) tell(text string) {
	c.assistant(map[string]any{"type": "text", "text": text})
}

func (c *fakeClaude) assistant(block map[string]any) {
	message := map[string]any{"role": "assistant", "content": []any{block}, "id": c.messageID(), "model": c.dial().model()}
	if usage := c.usage(); usage != nil {
		message["usage"] = usage
	}
	id := uuid.NewString()
	if text, isText := block["text"].(string); isText {
		c.keep(remembered{At: id, Text: text})
	}
	c.emit(map[string]any{"type": "assistant", "uuid": id, "parent_tool_use_id": nil, "message": message})
}

func (c *fakeClaude) await() string {
	var message claudeUserMessage
	var open bool
	select {
	case message, open = <-c.input:
	case <-c.turning.over.Done():
		return ""
	}
	if !open {
		os.Exit(0)
	}
	c.answered = append(c.answered, message.UUID)
	c.keep(remembered{At: message.UUID, Text: string(message.Message.Content), IsAsked: true})
	return string(message.Message.Content)
}

func (c *fakeClaude) fail(reason string) {
	c.result(map[string]any{"subtype": "success", "is_error": true, "result": reason})
}

func (c *fakeClaude) hasFailed() bool {
	return c.ended
}

func (c *fakeClaude) use(tool string, input json.RawMessage) {
	if !c.offers(tool) {
		c.say(tool + " does not exist")
		return
	}
	c.mutex.Lock()
	c.used++
	id := fmt.Sprintf("toolu_%d", c.used)
	c.mutex.Unlock()
	c.assistant(map[string]any{"type": "tool_use", "id": id, "name": tool, "input": input})
	allowed, reason := c.permitted(claudeAsked{tool: tool, useID: id, input: input})
	result := map[string]any{"type": "tool_result", "tool_use_id": id, "content": tool + " finished"}
	if allowed {
		recordUse(tool)
		if told := c.taskTold(tool, input); told != "" {
			result["content"] = told
		}
	} else {
		result["content"] = []any{map[string]any{"type": "text", "text": reason}}
		result["is_error"] = true
	}
	message := map[string]any{"type": "user", "parent_tool_use_id": nil, "message": map[string]any{"role": "user", "content": []any{result}}}
	if told := patchOf(tool, input); allowed && told != nil {
		message["tool_use_result"] = told
	}
	c.emit(message)
}

func (c *fakeClaude) permitted(asked claudeAsked) (bool, string) {
	mode := c.dial().Mode
	if answer := c.askBefore(asked); answer.Decision != "" {
		return answer.Decision == "allow", answer.Reason
	}
	switch tool, input := asked.tool, asked.input; {
	case slices.Contains(taskTools, tool), mode == "bypassPermissions", tool == "Read" && c.reaches(tool, input), slices.Contains(c.allowed, tool),
		mode == "acceptEdits" && (tool == "Edit" || tool == "Write") && c.reaches(tool, input):
		return true, ""
	case mode == claudeAuto && (tool == "Edit" || tool == "Write") && c.reaches(tool, input):
		return true, ""
	case mode == claudeAuto:
		return c.classifies(asked)
	case mode == "plan" && !c.hosted:
		return false, "plan mode does not allow " + tool
	}
	verdict := c.consult(asked)
	return verdict.Behavior == "allow", verdict.Message
}

func (c *fakeClaude) askHook(ctx context.Context, hook claudeHook, asked claudeAsked) claudeVerdict {
	failed := claudeVerdict{Behavior: "deny", Message: "the hook failed"}
	folder, err := os.Getwd()
	must(err)
	sent := map[string]any{
		"session_id":      c.sessionID,
		"cwd":             folder,
		"permission_mode": "default",
		"hook_event_name": "PermissionRequest",
		"tool_name":       asked.tool,
		"tool_input":      asked.input,
	}
	if asked.helper != "" {
		sent["agent_id"], sent["agent_type"] = asked.helper, asked.kind
	}
	content, isTaken := hook.post(ctx, sent)
	if !isTaken {
		return failed
	}
	if len(content) == 0 {
		return claudeVerdict{}
	}
	var answer struct {
		Output struct {
			Event    string        `json:"hookEventName"`
			Decision claudeVerdict `json:"decision"`
		} `json:"hookSpecificOutput"`
	}
	if json.Unmarshal(content, &answer) != nil || answer.Output.Event != "PermissionRequest" {
		return claudeVerdict{Behavior: "deny", Message: "the hook answered with something else"}
	}
	return answer.Output.Decision
}

func (h claudeHook) post(ctx context.Context, sent map[string]any) (content []byte, isTaken bool) {
	body, err := json.Marshal(sent)
	must(err)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, h.URL, bytes.NewReader(body))
	must(err)
	request.Header.Set("Content-Type", "application/json")
	for name, value := range h.Headers {
		for _, variable := range h.Variables {
			value = strings.ReplaceAll(value, "$"+variable, os.Getenv(variable))
		}
		request.Header.Set(name, value)
	}
	client := http.Client{Timeout: time.Duration(h.Timeout) * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return nil, false
	}
	defer func() { _ = response.Body.Close() }()
	content, err = io.ReadAll(response.Body)
	return content, err == nil && response.StatusCode == http.StatusOK
}
