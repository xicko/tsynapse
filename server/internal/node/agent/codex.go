package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/version"
)

const (
	codexName = "codex"

	codexCommand  = "command"
	codexInput    = "terminal input"
	codexChange   = "file change"
	codexNetwork  = "network access"
	codexSearch   = "web search"
	codexReviewer = "user"
	codexReviews  = "auto_review"

	codexUnsupported = -32601
	codexQueueLength = 20
)

type codexLimits struct {
	Approval string
	Sandbox  string
}

var codexPolicies = map[string]codexLimits{
	policyAsk:      {Approval: "on-request", Sandbox: "read-only"},
	policyEdit:     {Approval: "on-request", Sandbox: "workspace-write"},
	policyReadOnly: {Approval: "never", Sandbox: "read-only"},
	policyAuto:     {Approval: "on-request", Sandbox: "workspace-write"},
}

type codex struct{}

func (codex) name() string {
	return codexName
}

func (codex) launch(run run) (launch, error) {
	if _, known := codexPolicies[run.policy]; !known {
		return launch{}, fmt.Errorf("the approval policy %q is not known", run.policy)
	}
	distrust, err := codexDistrust(run.directory)
	if err != nil {
		return launch{}, err
	}
	return launch{
		arguments:   []string{"app-server", "--config", distrust},
		environment: environment(os.Environ(), run.program),
		close:       func() {},
	}, nil
}

func codexDistrust(directory string) (string, error) {
	if !utf8.ValidString(directory) {
		return "", errors.New("the name of the folder is not valid text")
	}
	var folders []string
	for folder := filepath.Clean(directory); ; folder = filepath.Dir(folder) {
		folders = append(folders, tomlText(folder)+`={trust_level="untrusted"}`)
		if folder == filepath.Dir(folder) {
			return "projects={" + strings.Join(folders, ",") + "}", nil
		}
	}
}

func tomlText(text string) string {
	var quoted strings.Builder
	quoted.WriteByte('"')
	for _, character := range text {
		switch {
		case character == '"' || character == '\\':
			quoted.WriteByte('\\')
			quoted.WriteRune(character)
		case unicode.IsControl(character):
			fmt.Fprintf(&quoted, `\u%04X`, character)
		default:
			quoted.WriteRune(character)
		}
	}
	quoted.WriteByte('"')
	return quoted.String()
}

func (codex) converse(run run, write func(message any) error) conversation {
	talk := &codexConversation{
		run:      run,
		write:    write,
		replies:  map[int]codexReply{},
		asked:    map[string]context.CancelFunc{},
		changes:  map[string]string{},
		open:     map[string]bool{},
		steering: true,
		drafts:   codexDrafts{live: run.live},
		chosen:   run.choices(),
	}
	talk.mutex.Lock()
	defer talk.mutex.Unlock()
	params := map[string]any{"clientInfo": map[string]string{"name": "tsynapse", "title": "tsynapse", "version": version.Current()}}
	if run.isPlanning() {
		params["capabilities"] = map[string]bool{"experimentalApi": true}
	}
	talk.call("initialize", params, talk.initialized)
	return talk
}

type codexReply func(result json.RawMessage, failure error)

type codexConversation struct {
	run    run
	write  func(message any) error
	drafts codexDrafts

	mutex    sync.Mutex
	last     int
	replies  map[int]codexReply
	asked    map[string]context.CancelFunc
	changes  map[string]string
	threadID string
	turnID   string
	finished string
	busy     bool
	steering bool
	halting  bool
	stopping bool
	stops    int
	running  string
	open     map[string]bool
	behind   openWork
	queue    []prompt
	plan     codexPlan
	chosen   choices
	uses     nodelink.AgentRunning

	instructions string

	hasNewPolicy bool
	compacting   bool
	review       codexReview
}

type codexMessage struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *codexError     `json:"error,omitempty"`
}

type codexError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Info    json.RawMessage `json:"codexErrorInfo,omitempty"`
}

type codexTurn struct {
	ID     string      `json:"id"`
	Status string      `json:"status"`
	Error  *codexError `json:"error"`
}

func (c *codexConversation) call(method string, params any, reply codexReply) {
	c.last++
	c.replies[c.last] = reply
	if err := c.write(map[string]any{"id": c.last, "method": method, "params": params}); err != nil {
		delete(c.replies, c.last)
		reply(nil, err)
	}
}

func (c *codexConversation) initialized(_ json.RawMessage, failure error) {
	if failure != nil {
		c.run.report.fail("codex did not start: " + failure.Error())
		return
	}
	if err := c.write(map[string]any{"method": "initialized", "params": struct{}{}}); err != nil {
		return
	}
	c.learnInstructions(c.openThread)
}

func (c *codexConversation) openThread() {
	limits := codexPolicies[c.run.policy]
	reviewer := c.reviewer(c.run.policy)
	params := map[string]any{
		"cwd":               c.run.directory,
		"approvalPolicy":    limits.Approval,
		"approvalsReviewer": reviewer,
		"sandbox":           limits.Sandbox,
	}
	if c.run.model != "" {
		params["model"] = c.run.model
	}
	if c.run.asks {
		params["config"] = map[string]bool{codexAsks: true}
	}
	if c.instructions != "" {
		params["developerInstructions"] = c.instructions
	}
	method := "thread/start"
	if c.run.resumeToken != "" {
		method = "thread/resume"
		params["threadId"] = c.run.resumeToken
		params["excludeTurns"] = true
	}
	c.call(method, params, func(result json.RawMessage, failure error) {
		if c.losesReviewer(reviewer, failure) {
			c.openThread()
			return
		}
		c.opened(result, failure)
	})
}

func (c *codexConversation) opened(result json.RawMessage, failure error) {
	var answer struct {
		Thread struct {
			ID string `json:"id"`
		} `json:"thread"`
	}
	if failure == nil {
		failure = json.Unmarshal(result, &answer)
	}
	if failure == nil && answer.Thread.ID == "" {
		failure = errors.New("the answer has no thread")
	}
	if failure != nil {
		c.run.report.fail("codex did not open the conversation: " + failure.Error())
		return
	}
	c.plan.settings = c.planSettings(result)
	c.threadID = answer.Thread.ID
	c.run.report.resumeWith(c.threadID)
	c.opensWith(result)
	c.isReviewedBy(result)
	c.advance()
}

func (c *codexConversation) send(said prompt) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if len(c.queue) >= codexQueueLength {
		return nodelink.Errorf(nodelink.CodeUnavailable, "%d messages already wait for the agent", codexQueueLength)
	}
	c.queue = append(c.queue, said)
	c.run.report.working()
	c.supersede()
	c.advance()
	return nil
}

func (c *codexConversation) advance() {
	if c.threadID == "" || c.busy || len(c.queue) == 0 || (c.turnID != "" && !c.steering) {
		return
	}
	said := c.queue[0]
	if said.isCompaction() && c.turnID != "" {
		return
	}
	c.queue = c.queue[1:]
	if said.isCompaction() {
		c.compact()
		return
	}
	c.busy = true
	params := map[string]any{"threadId": c.threadID, "input": codexInputs(said)}
	if c.turnID == "" {
		c.choose(params)
		c.guide(params)
		c.expects(params)
		c.begin(said, params)
		return
	}
	params["expectedTurnId"] = c.turnID
	stops := c.stops
	c.call("turn/steer", params, func(_ json.RawMessage, failure error) { c.steered(said, stops, failure) })
}

func (c *codexConversation) started(result json.RawMessage, failure error) {
	c.busy = false
	var answer struct {
		Turn codexTurn `json:"turn"`
	}
	if failure == nil {
		failure = json.Unmarshal(result, &answer)
	}
	if failure != nil {
		c.run.report.fail("codex did not start the turn: " + failure.Error())
		return
	}
	c.tellsRunning()
	c.follow(answer.Turn.ID)
}

func (c *codexConversation) steered(said prompt, stops int, failure error) {
	c.busy = false
	if failure != nil {
		c.putBack(said, stops)
		c.steering = false
	}
	c.advance()
	c.rest()
}

func (c *codexConversation) follow(turnID string) {
	if turnID == "" || turnID == c.finished {
		return
	}
	if c.turnID != turnID {
		c.steering = true
	}
	c.turnID = turnID
	c.run.report.working()
	c.advance()
}

func (c *codexConversation) complete(turn codexTurn) {
	c.finished = turn.ID
	c.turnID = ""
	c.steering = true
	halted := c.halting || c.stopping
	c.halting, c.stopping = false, false
	c.leaveDrafts(turn.Status == "interrupted")
	if turn.Status == "failed" {
		reason := "codex ended the turn with an error"
		if turn.Error != nil && turn.Error.Message != "" {
			reason = turn.Error.Message
		}
		if c.isLimited(turn) {
			c.restUntilReset(reason)
			return
		}
		c.run.report.fail(reason)
		return
	}
	if turn.Status == "interrupted" && !halted {
		c.run.report.problem("the turn was interrupted")
	}
	if halted {
		c.run.report.idle()
	}
	if turn.Status == "completed" && !halted {
		c.presents()
	}
	c.advance()
	c.rest()
}

func (c *codexConversation) rest() {
	if c.turnID == "" && !c.busy && len(c.queue) == 0 && c.plan.withdraw == nil {
		c.stopping = false
		c.behind.tell(len(c.open), c.run.report)
		c.run.report.idle()
	}
}

func (c *codexConversation) receive(line []byte) {
	var message codexMessage
	if json.Unmarshal(line, &message) != nil {
		return
	}
	switch {
	case message.Method != "" && len(message.ID) > 0:
		c.request(message)
	case message.Method != "":
		c.notice(message)
	default:
		c.answered(message)
	}
}

func (c *codexConversation) answered(message codexMessage) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	var id int
	if json.Unmarshal(message.ID, &id) != nil {
		return
	}
	reply, found := c.replies[id]
	if !found {
		return
	}
	delete(c.replies, id)
	if message.Error != nil {
		reply(nil, errors.New(message.Error.Message))
		return
	}
	reply(message.Result, nil)
}

func (c *codexConversation) notice(message codexMessage) {
	if c.streams(message) {
		return
	}
	var params struct {
		ThreadID  string          `json:"threadId"`
		Turn      codexTurn       `json:"turn"`
		Item      json.RawMessage `json:"item"`
		RequestID json.RawMessage `json:"requestId"`
		Error     codexError      `json:"error"`
		WillRetry bool            `json:"willRetry"`
	}
	if json.Unmarshal(message.Params, &params) != nil {
		return
	}
	switch message.Method {
	case "item/started":
		c.itemStarted(params.Item)
		if c.isOwnTurn(params.ThreadID) {
			c.drafts.begin(params.Item)
		}
		return
	case "item/completed":
		c.run.lands(c.drafts.take(params.Item), func() { c.itemCompleted(params.Item) })
		c.notePlan(params.ThreadID, params.Item)
		return
	case "error":
		if !params.WillRetry && params.Error.Message != "" {
			c.run.report.problem(params.Error.Message)
		}
		return
	}
	switch message.Method {
	case "account/rateLimits/updated":
		c.allows(message.Params)
		return
	case codexReviewed:
		c.wasReviewed(message.Params)
		return
	case codexReviewWarning:
		c.warns(message.Params)
		return
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	own := params.ThreadID == "" || params.ThreadID == c.threadID
	switch {
	case message.Method == "turn/started" && own:
		c.running = params.Turn.ID
		c.compacted()
		c.follow(params.Turn.ID)
		c.stopTurn()
	case message.Method == "turn/completed" && own:
		c.complete(params.Turn)
	case message.Method == "thread/compacted" && own:
		c.compacted()
		c.rest()
	case message.Method == "thread/tokenUsage/updated" && own:
		c.spends(message.Params)
	case message.Method == "thread/settings/updated" && own:
		c.settled(message.Params)
		c.isReviewedNow(message.Params)
	case message.Method == "turn/plan/updated" && own:
		c.lists(message.Params)
	case message.Method == "model/rerouted" && own:
		c.rerouted(message.Params)
	case message.Method == "serverRequest/resolved":
		if withdraw := c.asked[string(params.RequestID)]; withdraw != nil {
			withdraw()
		}
	}
}

func (c *codexConversation) respond(id json.RawMessage, result any) {
	_ = c.write(map[string]any{"id": id, "result": result})
}

func (c *codexConversation) refuse(id json.RawMessage) {
	_ = c.write(map[string]any{"id": id, "error": codexError{Code: codexUnsupported, Message: "this client does not support the request"}})
}

func (c *codexConversation) steerAfter(decision nodelink.AgentDecision) {
	if decision.Allowed || decision.Expired || decision.Reason == "" {
		return
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.turnID != "" && len(c.queue) < codexQueueLength {
		c.queue = append(c.queue, prompt{text: denial(decision.Reason)})
		c.advance()
	}
}
