package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"sync"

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
	launched := launch{
		arguments:   []string{"app-server", "--config", distrust},
		environment: environment(os.Environ(), run.program),
		close:       func() {},
	}
	if run.crew != nil {
		launched.arguments = append(launched.arguments, run.codexCrew()...)
		launched.environment = append(launched.environment, run.crew.Environment())
	}
	return launched, nil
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
		helpers:  newCodexHelpers(run.report),
		chosen:   run.choices(),
		review:   codexReview{missing: run.withoutAuto},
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

	helpers *codexHelpers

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

	instructions   string
	withoutServers map[string]any

	hasNewPolicy bool
	compacting   bool
	review       codexReview
	aim          codexAim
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

func (c *codexConversation) initialized(result json.RawMessage, failure error) {
	if failure != nil {
		c.run.report.fail(fmt.Sprintf("codex did not start: %s", failure))
		return
	}
	var program struct {
		Name string `json:"userAgent"`
	}
	if json.Unmarshal(result, &program) == nil {
		c.namesMessages = codex{}.rewindsWith(versionPattern.FindString(program.Name))
		c.run.report.madeBy(program.Name)
	}
	if err := c.write(map[string]any{"method": "initialized", "params": struct{}{}}); err != nil {
		return
	}
	c.learnSettings(func() { c.takeSkills(c.openThread) })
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
	settings := map[string]any{}
	maps.Copy(settings, c.withoutServers)
	if c.run.asks {
		settings[codexAsks] = true
	}
	if len(settings) > 0 {
		params["config"] = settings
	}
	if c.instructions != "" {
		params["developerInstructions"] = c.instructions
	}
	c.call(c.run.opensThread(params), params, func(result json.RawMessage, failure error) {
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
		c.run.report.fail(fmt.Sprintf("codex did not open the conversation: %s", failure))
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
	if err := said.take(); err != nil {
		return err
	}
	if len(c.queue) >= codexQueueLength {
		return nodelink.Errorf(nodelink.CodeUnavailable, "%d messages already wait for the agent", codexQueueLength)
	}
	if c.aim.isHalted {
		c.aim.isHalted, c.stopping = false, false
	}
	if loop, isLoop := said.loop(); isLoop && loop.Prompt != "" {
		said.text = loop.Prompt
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
		c.names(said, params)
		c.begin(said, params)
		return
	}
	params["expectedTurnId"] = c.turnID
	c.names(said, params)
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
		c.run.report.fail(fmt.Sprintf("codex did not start the turn: %s", failure))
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
		c.run.report.answered(&nodelink.AgentAnswerPlace{Conversation: c.threadID, At: turn.ID})
		c.presents()
	}
	c.advance()
	c.rest()
}

func (c *codexConversation) rest() {
	if c.turnID == "" && !c.busy && len(c.queue) == 0 && c.plan.withdraw == nil {
		c.stopping = false
		c.tellsBehind()
		c.run.report.idle()
	}
}

func (c *codexConversation) receive(line []byte) {
	var message codexMessage
	if json.Unmarshal(line, &message) != nil {
		cannotRead(c.run.report, line)
		return
	}
	switch {
	case message.Method != "" && len(message.ID) > 0:
		c.request(message)
	case message.Method != "":
		c.run.report.meets(knownCodexMessages, message.Method, "")
		c.notice(message)
	case len(message.ID) == 0:
		c.run.report.meets(nil, "", "")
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
	helper, isKnown := c.sourceOf(params.ThreadID)
	switch message.Method {
	case "item/started":
		if isKnown {
			c.itemStarted(params.Item, helper)
			if c.isOwnTurn(params.ThreadID) {
				c.drafts.begin(params.Item)
			}
		}
	case "item/completed":
		if isKnown {
			c.run.lands(c.drafts.take(params.Item), func() { c.itemCompleted(params.Item, helper) })
			c.notePlan(params.ThreadID, params.Item)
		}
	case "error":
		if helper == "" && !params.WillRetry && params.Error.Message != "" {
			c.run.report.problem(params.Error.Message)
		}
	case "account/rateLimits/updated":
		c.allows(message.Params)
	case codexReviewed:
		c.wasReviewed(message.Params)
	case codexReviewWarning:
		c.warns(message.Params)
	case "serverRequest/resolved":
		c.withdraw(params.RequestID)
	default:
		if helper == "" {
			c.noticeOwn(message, params.Turn)
		} else {
			c.noticeHelper(message, helper, params.Turn)
		}
	}
}

func (c *codexConversation) withdraw(request json.RawMessage) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if withdraw := c.asked[string(request)]; withdraw != nil {
		withdraw()
	}
}

func (c *codexConversation) noticeHelper(message codexMessage, helper string, turn codexTurn) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	switch message.Method {
	case "turn/started":
		c.helpers.goesOn(helper)
		c.tellsBehind()
	case "turn/completed":
		c.helpers.completes(helper, turn)
		c.tellsBehind()
	}
}

func (c *codexConversation) noticeOwn(message codexMessage, turn codexTurn) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	switch message.Method {
	case "turn/started":
		c.running = turn.ID
		c.compacted()
		c.follow(turn.ID)
		c.stopTurn()
	case "turn/completed":
		c.complete(turn)
	case "thread/compacted":
		c.compacted()
		c.rest()
	case "thread/goal/updated":
		c.goalChanged(message.Params)
	case "thread/goal/cleared":
		c.goalCleared()
	case "thread/tokenUsage/updated":
		c.spends(message.Params)
	case "thread/settings/updated":
		c.settled(message.Params)
		c.isReviewedNow(message.Params)
	case "turn/plan/updated":
		c.lists(message.Params)
	case "model/rerouted":
		c.rerouted(message.Params)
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
