//go:build darwin || linux

package agenttest

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	RoomSize      = 200_000
	claudeModel   = "claude-fake"
	compactPrompt = "/compact"
	roomAfter     = 4_000

	claudeHelp = `Usage: claude [options] [command] [prompt]

Options:
  --effort <level>                      Effort level for the current session
                                        (low, medium, high, xhigh, max)
  --fork-session                        When resuming, create a new session ID
                                        instead of reusing the original
  --model <model>                       Model for the current session (e.g.
                                        'opus')
  --permission-mode <mode>              Permission mode to use for the session
                                        (choices: "acceptEdits", "auto", "manual",
                                        "plan")
  --permission-prompts <target>         Who answers permission prompts
  --prompt-suggestions [value]          Turn on prompt suggestions
`
)

type steerable interface {
	current() string
	spend(tokens int64)
	compact()
	refuseChanges()
}

func steered(actor actor) steerable {
	able, isAble := actor.(steerable)
	if !isAble {
		must(errors.New("this agent cannot be steered"))
	}
	return able
}

func steer(actor actor, verb, rest string) {
	switch verb {
	case "settings":
		actor.tell(steered(actor).current())
	case "spend":
		tokens, err := strconv.ParseInt(rest, 10, 64)
		must(err)
		steered(actor).spend(tokens)
	case "stiff":
		steered(actor).refuseChanges()
	case compactPrompt:
		steered(actor).compact()
	}
}

type claudeDials struct {
	Mode   string
	Model  string
	Effort string
	stiff  bool
	quiet  bool
	spent  int64
}

type claudeOrder struct {
	Subtype  string `json:"subtype"`
	Mode     string `json:"mode"`
	Model    string `json:"model"`
	Paused   *bool  `json:"paused"`
	Target   string `json:"target_message_uuid"`
	About    string `json:"description"`
	Server   string `json:"serverName"`
	Back     string `json:"callbackUrl"`
	Settings struct {
		Effort string `json:"effortLevel"`
	} `json:"settings"`
}

func (c *fakeClaude) dial() claudeDials {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.dials
}

func (c *fakeClaude) current() string {
	now := c.dial()
	return strings.Join([]string{now.Model, now.Effort, now.Mode}, " ")
}

func (c *fakeClaude) turnMode(mode string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.dials.Mode = mode
	c.leavesAuto()
}

func (c *fakeClaude) refuseChanges() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.dials.stiff = true
}

func (c *fakeClaude) spend(tokens int64) {
	c.mutex.Lock()
	c.dials.spent = tokens
	c.mutex.Unlock()
	c.tell("spent " + strconv.FormatInt(tokens, 10))
}

func (c *fakeClaude) usage() map[string]any {
	spent := c.dial().spent
	if spent == 0 {
		return nil
	}
	return map[string]any{"input_tokens": 1_000, "cache_read_input_tokens": spent - 2_000, "cache_creation_input_tokens": 500, "output_tokens": 500}
}

func (c *fakeClaude) compact() {
	before := c.dial().spent
	c.mutex.Lock()
	c.dials.spent = roomAfter
	c.mutex.Unlock()
	c.emit(map[string]any{"type": "system", "subtype": "status", "status": "compacting"})
	c.emit(map[string]any{"type": "system", "subtype": "compact_boundary", "compact_metadata": map[string]any{
		"trigger": "manual", "pre_tokens": before, "post_tokens": roomAfter,
	}})
	c.emit(map[string]any{"type": "system", "subtype": "status", "status": nil, "compact_result": "success"})
	c.result(map[string]any{"subtype": "success", "is_error": false, "result": ""})
}

func (c *fakeClaude) carryOut(id string, order claudeOrder) {
	var answer map[string]any
	var refusal string
	hasLeft := false
	c.mutex.Lock()
	switch {
	case order.Subtype == "initialize":
		answer = map[string]any{"commands": claudeCommands(), "account": claudeAccount()}
	case order.Subtype == "get_usage" && isMarked(outdatedSuffix):
		refusal = "Unsupported control request subtype: get_usage"
	case order.Subtype == "get_usage":
		answer = told(usageSuffix, claudeUsage())
	case order.Subtype == "mcp_authenticate":
		answer = claudeLogin(order)
	case order.Subtype == "mcp_oauth_callback_url":
		refusal = claudeLogsIn(order)
	case order.Subtype == "mcp_status":
		answer = c.mcpStatus()
	case order.Subtype == "get_context_usage" && !c.dials.stiff:
		answer = claudeContext(c.dials.spent)
	case order.Subtype == "get_settings" && !c.dials.stiff:
		answer = c.dials.applied()
	case order.Subtype == "generate_session_title" && !c.dials.stiff:
		answer = map[string]any{"title": titleIn(order.About)}
	case c.dials.stiff:
		refusal = "Unsupported control request subtype: " + order.Subtype
	case order.Subtype == "set_model":
		c.dials.Model = order.Model
		hasLeft = c.leavesAuto()
	case order.Subtype == "set_permission_mode" && order.Mode == claudeAuto && c.refusesAuto() != "":
		refusal = c.refusesAuto()
	case order.Subtype == "set_permission_mode" && order.Mode != "":
		c.dials.Mode = order.Mode
		answer = map[string]any{"mode": order.Mode}
	case order.Subtype == "apply_flag_settings" && order.Settings.Effort != "":
		c.dials.Effort = order.Settings.Effort
	case order.Subtype == "set_prompt_suggestions_paused" && order.Paused != nil:
		c.dials.quiet = *order.Paused
	case order.Subtype == "rewind_conversation" && order.Target != "":
		answer = c.rewinds(order.Target)
	default:
		must(fmt.Errorf("unexpected control request %q", order.Subtype))
	}
	c.mutex.Unlock()
	if hasLeft {
		c.emit(map[string]any{"type": "system", "subtype": "status", "status": nil, "permissionMode": "default"})
	}
	response := map[string]any{"subtype": "success", "request_id": id, "response": answer}
	if refusal != "" {
		response = map[string]any{"subtype": "error", "request_id": id, "error": refusal}
	}
	c.emit(map[string]any{"type": "control_response", "response": response})
}

func titleIn(prompt string) any {
	for line := range strings.Lines(prompt) {
		if title, isTitle := strings.CutPrefix(strings.TrimSpace(line), "title "); isTitle {
			return title
		}
	}
	return nil
}

func claudeContext(spent int64) map[string]any {
	row := func(id, kind string, tokens int64) map[string]any {
		return map[string]any{"id": id, "name": "Row " + id, "kind": kind, "tokens": tokens, "color": "blue"}
	}
	return map[string]any{
		"totalTokens": spent + 20_000, "maxTokens": RoomSize - 33_000, "rawMaxTokens": RoomSize,
		"categories": []map[string]any{
			row("system_prompt", "used", 3_000), row("system_tools", "used", 12_000), row("mcp_tools", "used", 1_000),
			row("mcp_tools_deferred", "deferred", 50_000), row("memory_files", "used", 4_000), row("messages", "used", spent),
			row("of a later version", "used", 500), row("autocompact_buffer", "buffer", 33_000), row("free_space", "free", RoomSize-53_500-spent),
		},
		"messageBreakdown": map[string]any{"toolCallTokens": 1_000, "toolResultTokens": 30_000, "attachmentTokens": 9_000, "assistantMessageTokens": 5_000},
	}
}

func claudeCommands() []map[string]any {
	folder, err := os.Getwd()
	must(err)
	return []map[string]any{
		{"name": "review", "description": "Look at the\nlast change", "argumentHint": "[branch]"},
		{"name": "compact", "description": "Shorten the conversation", "argumentHint": ""},
		{"name": "not a name", "description": "Never shown", "argumentHint": ""},
		{"name": "only-" + filepath.Base(folder), "description": "", "argumentHint": ""},
	}
}

func claudeUsage() map[string]any {
	resets := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	return map[string]any{"rate_limits_available": true, "rate_limits": map[string]any{
		"five_hour":      map[string]any{"utilization": 42, "resets_at": resets},
		"seven_day":      map[string]any{"utilization": 7, "resets_at": nil},
		"seven_day_opus": nil,
		"model_scoped":   []map[string]any{{"display_name": "Fable", "utilization": 9, "resets_at": resets}},
	}}
}

type codexDials struct {
	Model   string           `json:"model"`
	Effort  string           `json:"effort"`
	Policy  *codexSandboxing `json:"sandboxPolicy"`
	Folders []string         `json:"cwds"`
}

type codexSandboxing struct {
	Type string `json:"type"`
}

var codexSandboxNames = map[string]string{"readOnly": "read-only", "workspaceWrite": "workspace-write"}

func (c *fakeCodex) turnTo(wanted codexParams) {
	if wanted.Model != "" {
		c.limits.Model = wanted.Model
	}
	if wanted.Effort != "" {
		c.limits.Effort = wanted.Effort
	}
	if wanted.Approval != "" {
		c.limits.Approval = wanted.Approval
	}
	if wanted.Reviewer != "" {
		c.limits.Reviewer = wanted.Reviewer
	}
	if sandbox := wanted.Policy; sandbox != nil {
		c.limits.Sandbox = codexSandboxNames[sandbox.Type]
		if c.limits.Sandbox == "" || wanted.Approval != "" && wanted.Reviewer == "" {
			must(errors.New("unexpected settings for a turn"))
		}
	}
}

func (c *fakeCodex) current() string {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	known := []string{c.limits.Model, c.limits.Effort, c.limits.Approval, c.limits.Sandbox}
	if c.reviewer() == codexReviews {
		known = append(known, codexReviews)
	}
	return strings.Join(known, " ")
}

func (c *fakeCodex) refuseChanges() {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.stiff = true
}

func (c *fakeCodex) spend(tokens int64) {
	c.send(map[string]any{"method": "thread/tokenUsage/updated", "params": map[string]any{
		"threadId": c.threadID, "turnId": c.turnID, "tokenUsage": map[string]any{
			"last": map[string]any{"totalTokens": tokens}, "total": map[string]any{"totalTokens": tokens * 3}, "modelContextWindow": RoomSize,
		},
	}})
	c.send(map[string]any{"method": "account/rateLimits/updated", "params": map[string]any{"rateLimits": map[string]any{
		"limitName": nil,
		"primary":   map[string]any{"usedPercent": 42, "windowDurationMins": 300, "resetsAt": time.Now().Add(time.Hour).Unix()},
		"secondary": map[string]any{"usedPercent": 7, "windowDurationMins": 10_080, "resetsAt": nil},
	}}})
}

func (c *fakeCodex) compact() {
	id := c.nextItem("compaction")
	c.item("item/started", map[string]any{"type": "contextCompaction", "id": id})
	c.spend(roomAfter)
	c.item("item/completed", map[string]any{"type": "contextCompaction", "id": id})
	c.send(map[string]any{"method": "thread/compacted", "params": map[string]any{"threadId": c.threadID, "turnId": c.turnID}})
}

func (c *fakeCodex) startCompaction(frame codexFrame, params codexParams) {
	if c.stiff || c.turnID != "" || params.ThreadID != c.threadID {
		c.emit(map[string]any{"id": frame.ID, "error": map[string]any{"code": -32600, "message": "cannot compact now"}})
		return
	}
	c.emit(map[string]any{"id": frame.ID, "result": map[string]any{}})
	c.beginTurn(compactPrompt, "")
}

func (c *fakeCodex) skills(params codexParams) map[string]any {
	folder, err := os.Getwd()
	must(err)
	if len(params.Folders) != 1 || params.Folders[0] != folder {
		must(errors.New("the skills of another folder were asked for"))
	}
	skill := func(name, about string, isEnabled bool) map[string]any {
		return map[string]any{"name": name, "description": about, "enabled": isEnabled, "path": folder, "scope": "user", "interface": nil}
	}
	listed := []map[string]any{skill("review", "Look at the last change", true), skill("asleep", "Turned off", false), skill("only-"+filepath.Base(folder), "", true)}
	for _, name := range c.shelved() {
		listed = append(listed, skill(name, "Given to codex", true))
	}
	return map[string]any{"data": []map[string]any{{"cwd": folder, "errors": []any{}, "skills": listed}}}
}

func codexEfforts(names ...string) []map[string]any {
	var efforts []map[string]any
	for _, name := range names {
		efforts = append(efforts, map[string]any{"reasoningEffort": name, "description": name})
	}
	return efforts
}

func (d claudeDials) use() map[string]any {
	if d.spent == 0 {
		return nil
	}
	return map[string]any{
		d.model() + "[1m]": map[string]any{"contextWindow": RoomSize},
		helperModel:        map[string]any{"contextWindow": 1_000},
	}
}

func orderIn(request json.RawMessage) claudeOrder {
	var order claudeOrder
	must(json.Unmarshal(request, &order))
	return order
}
