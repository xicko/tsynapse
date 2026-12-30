//go:build darwin || linux

package agenttest

import (
	"bufio"
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type codexFrame struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  json.RawMessage `json:"error,omitempty"`
}

type codexParams struct {
	ThreadID     string `json:"threadId"`
	Folder       string `json:"cwd"`
	Approval     string `json:"approvalPolicy"`
	Reviewer     string `json:"approvalsReviewer"`
	Sandbox      string `json:"sandbox"`
	ExpectedTurn string `json:"expectedTurnId"`
	TurnID       string `json:"turnId"`
	LastTurn     string `json:"lastTurnId"`
	ServerName   string `json:"serverName"`
	Name         string `json:"name"`
	BeforeTurn   string `json:"beforeTurnId"`
	Client       string `json:"clientUserMessageId"`
	Cursor       string `json:"cursor"`
	Layers       bool   `json:"includeLayers"`

	Input []codexInput `json:"input"`

	codexGuidance
	codexDials
}

type fakeCodex struct {
	mutex    sync.Mutex
	count    int
	threadID string
	turnID   string
	limits   codexParams
	servers  []string
	steered  chan string
	answers  map[string]chan json.RawMessage
	failure  string
	resets   int64
	turning  turning
	trust    map[string]string
	given    map[string]json.RawMessage
	planning codexPlanning
	stiff    bool
	shelves  []string
	aside    *codexAside
	steps    int
	next     *time.Timer
}

func runCodex(arguments []string) int {
	switch {
	case len(arguments) == 1 && arguments[0] == "--version":
		fmt.Println("codex-cli " + CodexVersion)
		return 0
	case slices.Equal(arguments, []string{"login", "status"}):
		if isLoggedOut() {
			fmt.Fprintln(os.Stderr, "Not logged in")
			return 1
		}
		fmt.Fprintln(os.Stderr, "Logged in using ChatGPT")
		return 0
	case slices.Equal(arguments, []string{"app-server", "--help"}):
		fmt.Println("Usage: codex app-server [OPTIONS]")
		if !hasMark(withoutOption) {
			fmt.Println("  -c, --config <key=value>")
		}
		return 0
	case len(arguments) == 0 || arguments[0] != "app-server" || !areSettings(arguments[1:]):
		fmt.Fprintln(os.Stderr, "error: unexpected argument")
		return 2
	}
	agent := &fakeCodex{trust: trustGiven(arguments[1:]), steered: make(chan string, 100), answers: map[string]chan json.RawMessage{}}
	reader := bufio.NewReader(os.Stdin)
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if agent.isWorking() {
				time.Sleep(time.Hour)
			}
			return 0
		}
		var frame codexFrame
		must(json.Unmarshal(line, &frame))
		agent.take(frame)
	}
}

func (c *fakeCodex) isWorking() bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.turnID != ""
}

func (c *fakeCodex) emit(message map[string]any) {
	encoded, err := json.Marshal(message)
	must(err)
	_, err = os.Stdout.Write(append(encoded, '\n'))
	must(err)
}

func (c *fakeCodex) invent(kind string) {
	c.send(map[string]any{"method": kind, "params": map[string]any{"threadId": c.threadID}})
}

func (c *fakeCodex) send(message map[string]any) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.emit(message)
}

func (c *fakeCodex) take(frame codexFrame) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	var params codexParams
	if len(frame.Params) > 0 {
		must(json.Unmarshal(frame.Params, &params))
	}
	switch frame.Method {
	case "":
		if waiting := c.answers[string(frame.ID)]; waiting != nil {
			delete(c.answers, string(frame.ID))
			waiting <- frame.Result
		}
	case "initialize":
		c.planning.experimental = params.Capabilities.Experimental
		c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"userAgent": "tsyn/" + CodexVersion + " (Linux)"}})
	case "initialized":
	case "account/read":
		c.emit(map[string]any{"id": frame.ID, "result": codexAccount()})
	case "account/rateLimits/read":
		c.emit(map[string]any{"id": frame.ID, "result": told(usageSuffix, c.rateLimits())})
	case "model/list":
		c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"nextCursor": nil, "data": []map[string]any{
			{"id": "gpt-fake", "model": "gpt-fake", "displayName": "GPT Fake", "hidden": false, "isDefault": true, "supportedReasoningEfforts": codexEfforts("low", "high", "Not one")},
			{"id": "gpt-secret", "model": "gpt-secret", "displayName": "GPT Secret", "hidden": true},
			{"id": "bad", "model": "not a model", "displayName": "Bad", "hidden": false},
		}}})
	case giveSkills:
		c.takeSkills(frame)
	case "skills/list":
		c.emit(map[string]any{"id": frame.ID, "result": c.skills(params)})
	case "config/read":
		c.emit(map[string]any{"id": frame.ID, "result": c.settings(params)})
	case "mcpServer/oauth/login":
		c.login(frame, params.Name)
	case "mcpServerStatus/list":
		c.listMCP(frame, params.ServerName)
	case "thread/compact/start":
		c.startCompaction(frame, params)
	case "thread/start", "thread/resume", "thread/fork":
		if !c.opensAside(frame) && !c.resumesOnly(frame, params) {
			c.open(frame, params)
		}
	case "thread/turns/list":
		c.listTurns(frame, params)
	case "thread/revert":
		c.revert(frame, params)
	case "thread/read":
		if !codexMemory(params.ThreadID).exists() {
			c.emit(codexRefusal(frame.ID, "thread not found"))
			return
		}
		c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"thread": map[string]any{"id": params.ThreadID}}})
	case "turn/start":
		if c.aside != nil {
			c.answersAside(frame, params)
			return
		}
		before := c.limits.codexDials
		if refusal := c.refusesReviewer(params); refusal != "" {
			c.emit(codexRefusal(frame.ID, refusal))
			return
		}
		if err := c.guided(params); err != nil {
			c.emit(codexRefusal(frame.ID, err.Error()))
			return
		}
		c.turnTo(params)
		c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"turn": map[string]any{"id": c.nextTurn(), "status": "inProgress"}}})
		c.tellSettings(before)
		c.beginTurn(scriptIn(params.Input), params.Client)
	case "turn/interrupt":
		c.obey(frame, params)
	case "turn/steer":
		if c.turnID == "" || params.ExpectedTurn != c.turnID {
			c.emit(map[string]any{"id": frame.ID, "error": map[string]any{"code": -32600, "message": "no active turn to steer"}})
			return
		}
		c.steered <- scriptIn(params.Input)
		c.emit(map[string]any{"id": frame.ID, "result": map[string]any{"turnId": c.turnID}})
	default:
		if c.directs(frame) {
			return
		}
		c.emit(map[string]any{"id": frame.ID, "error": map[string]any{"code": -32601, "message": "unknown method"}})
	}
}

func (c *fakeCodex) nextTurn() string {
	return fmt.Sprintf("turn_%d", c.count+1)
}

func (c *fakeCodex) beginTurn(script, client string) {
	c.stays()
	c.turnID = c.nextTurn()
	c.count++
	c.emit(map[string]any{"method": "turn/started", "params": map[string]any{"threadId": c.threadID, "turn": map[string]any{"id": c.turnID, "status": "inProgress"}}})
	c.turning.begin()
	c.recalls().keep(remembered{At: c.turnID, Text: script, IsAsked: true, Client: client, Began: time.Now().UnixMicro()})
	go c.turn(c.turnID, script)
}

func (c *fakeCodex) open(frame codexFrame, params codexParams) {
	if refusal := c.refusesTrust(params.Config); refusal != "" {
		c.emit(codexRefusal(frame.ID, refusal))
		return
	}
	folder, err := os.Getwd()
	must(err)
	if params.Reviewer == "" || params.Folder != folder {
		c.emit(codexRefusal(frame.ID, "unexpected thread settings"))
		return
	}
	if refusal := c.refusesReviewer(params); refusal != "" {
		c.emit(codexRefusal(frame.ID, refusal))
		return
	}
	if name := c.leavesOut(params.Config); name != "" {
		c.emit(codexRefusal(frame.ID, "failed to load configuration: invalid transport in `mcp_servers."+name+"`"))
		return
	}
	directory := homeOf(".codex")
	must(os.MkdirAll(directory, 0o700))
	c.trustProject(directory, params)
	c.limits, c.given = params, params.Config
	c.planning.asks = string(params.Config["features.default_mode_request_user_input"]) == "true"
	c.threadID = params.ThreadID
	if frame.Method != "thread/start" && !c.recalls().exists() {
		c.emit(codexRefusal(frame.ID, "thread not found"))
		return
	}
	if frame.Method != "thread/resume" {
		c.threadID = fmt.Sprintf("thr_%d", os.Getpid())
		c.recalls().keep()
	}
	if frame.Method == "thread/fork" && !codexMemory(params.ThreadID).copyTo(c.recalls(), params.LastTurn) {
		c.emit(codexRefusal(frame.ID, "turn not found"))
		return
	}
	c.count = len(c.recalls().read())
	c.emit(map[string]any{"id": frame.ID, "result": map[string]any{
		"thread": map[string]any{"id": c.threadID}, "model": cmp.Or(params.Model, codexModel), "reasoningEffort": cmp.Or(params.Effort, codexEffort),
		"sandbox": map[string]any{"type": codexSandboxes[params.Sandbox]}, "approvalsReviewer": c.reviewer(),
	}})
	if goal := c.recalls().goal(); frame.Method == "thread/resume" && goal != nil {
		c.tellGoal("")
		c.goesTowardGoal()
	}
}

func (c *fakeCodex) turn(turnID, script string) {
	c.failure = ""
	c.follows(script)
	c.mutex.Lock()
	defer c.mutex.Unlock()
	for len(c.steered) > 0 && c.failure == "" && !c.isInterrupted() {
		steered := <-c.steered
		c.mutex.Unlock()
		perform(c, steered)
		c.mutex.Lock()
	}
	turn := map[string]any{"id": turnID, "status": "completed"}
	if c.failure != "" {
		turn["status"] = "failed"
		turn["error"] = map[string]any{"message": c.failure, "codexErrorInfo": c.reason()}
	}
	if c.isInterrupted() {
		turn["status"] = "interrupted"
	}
	c.turnID = ""
	c.emit(map[string]any{"method": "turn/completed", "params": map[string]any{"threadId": c.threadID, "turn": turn}})
	if turn["status"] == "completed" {
		c.continues()
	}
}

func (c *fakeCodex) item(method string, item map[string]any) {
	if method == "item/completed" {
		c.remembers(item)
	}
	c.send(map[string]any{"method": method, "params": map[string]any{"threadId": c.threadID, "item": item}})
}

func (c *fakeCodex) say(text string) {
	c.write(words(text))
}

func (c *fakeCodex) tell(text string) {
	c.item("item/completed", map[string]any{"type": "agentMessage", "id": "msg", "text": text})
}

func (c *fakeCodex) await() string {
	select {
	case steered := <-c.steered:
		return steered
	case <-c.turning.over.Done():
		return ""
	}
}

func (c *fakeCodex) hasFailed() bool {
	return c.failure != ""
}

func (c *fakeCodex) fail(reason string) {
	c.failure = reason
}

func (c *fakeCodex) interrupt(command string) {
	c.mutex.Lock()
	c.count++
	id := json.RawMessage(strconv.Itoa(1000 + c.count))
	c.emit(map[string]any{"id": id, "method": "item/commandExecution/requestApproval", "params": map[string]any{
		"itemId": "item", "threadId": c.threadID, "turnId": c.turnID, "command": command,
	}})
	c.mutex.Unlock()
	awaitSignal(interruptedFile)
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.emit(map[string]any{"method": "serverRequest/resolved", "params": map[string]any{"threadId": c.threadID, "requestId": id}})
	c.turning.stop("")
}

func (c *fakeCodex) use(tool string, input json.RawMessage) {
	c.mutex.Lock()
	c.count++
	id := fmt.Sprintf("item_%d", c.count)
	c.mutex.Unlock()
	var fields struct {
		Command string `json:"command"`
		Path    string `json:"file_path"`
		Diff    string `json:"diff"`
	}
	must(json.Unmarshal(input, &fields))
	edits := tool == "Edit" || tool == "Write"
	item := map[string]any{"type": "commandExecution", "id": id, "command": fields.Command, "cwd": c.limits.Folder, "status": "inProgress"}
	if edits {
		item = map[string]any{"type": "fileChange", "id": id, "status": "inProgress", "changes": []any{
			map[string]any{"path": fields.Path, "kind": map[string]any{"type": "update"}, "diff": fields.Diff},
		}}
	}
	c.item("item/started", item)
	item["status"] = "declined"
	if c.permitted(tool, id, edits, fields.Command) {
		recordUse(tool)
		item["status"] = "completed"
		item["aggregatedOutput"] = tool + " finished"
	}
	c.item("item/completed", item)
}

func (c *fakeCodex) permitted(tool, itemID string, edits bool, command string) bool {
	switch {
	case c.limits.Sandbox == "danger-full-access", tool == "Read", edits && c.limits.Sandbox == "workspace-write":
		return true
	case c.limits.Approval != "on-request":
		return false
	case c.reviewer() == codexReviews:
		return c.reviews(itemID, command)
	}
	params := map[string]any{"itemId": itemID, "threadId": c.threadID, "turnId": c.turnID, "reason": "needs to leave the sandbox"}
	method := "item/fileChange/requestApproval"
	if !edits {
		method = "item/commandExecution/requestApproval"
		params["command"] = command
		params["cwd"] = c.limits.Folder
	}
	var answer struct {
		Decision string `json:"decision"`
	}
	must(json.Unmarshal(c.request(method, params), &answer))
	if answer.Decision == "cancel" {
		c.turning.stop("")
	}
	return strings.HasPrefix(answer.Decision, "accept")
}

func (c *fakeCodex) request(method string, params map[string]any) json.RawMessage {
	answer := make(chan json.RawMessage, 1)
	c.mutex.Lock()
	c.count++
	id := json.RawMessage(strconv.Itoa(1000 + c.count))
	c.answers[string(id)] = answer
	c.emit(map[string]any{"id": id, "method": method, "params": params})
	c.mutex.Unlock()
	if method != "item/tool/requestUserInput" {
		return <-answer
	}
	select {
	case reply := <-answer:
		return reply
	case <-c.turning.over.Done():
		c.send(map[string]any{"method": "serverRequest/resolved", "params": map[string]any{"threadId": c.threadID, "requestId": id}})
		return nil
	}
}

func areSettings(arguments []string) bool {
	if hasMark(withoutOption) {
		return len(arguments) == 0
	}
	return len(arguments) == 2 && arguments[0] == "--config"
}
