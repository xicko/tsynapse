package agent

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	claudeForwards    = "CLAUDE_CODE_FORWARD_SUBAGENT_TEXT=1"
	claudeNoTimers    = "CLAUDE_CODE_DISABLE_CRON=1"
	claudeHelperTask  = "local_agent"
	claudeInterrupted = "[Request interrupted by user"
	claudeRejected    = "The user doesn't want to proceed"
	claudeLaunched    = "Async agent launched"
	mostEarly         = 100
	namePatience      = 500 * time.Millisecond
)

var claudeLaunches = map[string]bool{"async_launched": true, "remote_launched": true}

type claudeHelpers struct {
	report reporter

	mutex sync.Mutex
	known map[string]*claudeHelper
	tasks map[string]string
	calls map[string]string
	early map[string]claudeTask
	named chan struct{}
}

type claudeHelper struct {
	name         nodelink.AgentHelperName
	works        bool
	isCalled     bool
	inBackground bool
	said         string
}

type claudeHelperReturn struct {
	Status  string        `json:"status"`
	AgentID string        `json:"agentId"`
	Content []claudeBlock `json:"content"`
}

func newClaudeHelpers(report reporter) *claudeHelpers {
	return &claudeHelpers{report: report, known: map[string]*claudeHelper{}, tasks: map[string]string{}, calls: map[string]string{}, early: map[string]claudeTask{}, named: make(chan struct{})}
}

func (h *claudeHelpers) links(taskID, id string) {
	if taskID == "" || h.tasks[taskID] == id {
		return
	}
	h.tasks[taskID] = id
	h.tellsNames()
}

func (h *claudeHelpers) tellsNames() {
	close(h.named)
	h.named = make(chan struct{})
}

func (h *claudeHelpers) awaits(ctx context.Context, agentID string) {
	ctx, cancel := within(ctx, namePatience)
	defer cancel()
	for {
		h.mutex.Lock()
		_, isEarly := h.early[agentID]
		isNamed, named := agentID == "" || h.tasks[agentID] != "" || isEarly, h.named
		h.mutex.Unlock()
		if isNamed {
			return
		}
		select {
		case <-named:
		case <-ctx.Done():
			return
		}
	}
}

func (h *claudeHelpers) begins(block claudeBlock) nodelink.AgentHelper {
	var input struct {
		Description string `json:"description"`
		Prompt      string `json:"prompt"`
		Kind        string `json:"subagent_type"`
	}
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if block.ID == "" || len(block.ID) > nameLimit || len(h.known) >= mostHelpers || json.Unmarshal(block.Input, &input) != nil {
		return nodelink.AgentHelper{}
	}
	begun := nodelink.AgentHelper{ID: block.ID, Description: firstLine(input.Description), Kind: firstLine(input.Kind), Task: shorten.Counted(input.Prompt, helperTextLimit)}
	h.known[block.ID] = &claudeHelper{name: nodelink.AgentHelperName{Description: begun.Description, Kind: begun.Kind}, works: true, isCalled: true}
	return begun
}

func (h *claudeHelpers) meets(event claudeEvent, task string, isCalled bool) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	id := *event.Parent
	if known := h.known[id]; known != nil {
		h.links(event.AgentID, id)
		return
	}
	if event.Type != "user" {
		task = ""
	}
	if len(id) > nameLimit || len(h.known) >= mostHelpers {
		return
	}
	h.links(event.AgentID, id)
	earlier := h.earlier(event)
	if earlier.ID != "" {
		h.links(earlier.ID, id)
		delete(h.early, earlier.ID)
		task = earlier.Prompt
	}
	name := nodelink.AgentHelperName{Description: firstLine(event.Description), Kind: firstLine(event.Kind)}
	h.known[id] = &claudeHelper{name: name, works: true, isCalled: isCalled, inBackground: earlier.isBehind()}
	h.report.helper(id, nodelink.AgentHelper{State: nodelink.HelperWorking, Description: name.Description, Kind: name.Kind, Task: task}, "", "")
}

func (h *claudeHelpers) earlier(event claudeEvent) claudeTask {
	if event.AgentID != "" {
		return h.early[event.AgentID]
	}
	for _, told := range h.early {
		if told.Description == event.Description {
			return told
		}
	}
	return claudeTask{}
}

func (h *claudeHelpers) says(id, text string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if known := h.known[id]; known != nil && known.works && strings.TrimSpace(text) != "" {
		known.said = text
		h.report.helperSays(id, text)
	}
}

func (h *claudeHelpers) uses(id, call string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if known := h.known[id]; known != nil {
		known.said = ""
		h.calls[call] = id
	}
}

func (h *claudeHelpers) returns(call string, told json.RawMessage, done stepResult) stepResult {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	delete(h.calls, call)
	helper := h.known[call]
	if helper == nil || !helper.isCalled {
		return done
	}
	helper.isCalled = false
	var returned claudeHelperReturn
	_ = json.Unmarshal(told, &returned)
	h.links(returned.AgentID, call)
	switch {
	case done.failed && (strings.HasPrefix(done.output, claudeInterrupted) || strings.HasPrefix(done.output, claudeRejected)):
		h.ends(call, nodelink.HelperStopped, "", "")
	case done.failed:
		h.ends(call, nodelink.HelperFailed, "", firstLine(done.output))
	case helper.inBackground, claudeLaunches[returned.Status], strings.HasPrefix(done.output, claudeLaunched):
		helper.inBackground = true
		return stepResult{output: launchedHelper}
	default:
		answer := claudeTexts(returned.Content)
		if answer == "" && helper.said == "" {
			answer = done.output
		}
		h.ends(call, nodelink.HelperFinished, answer, "")
	}
	return done
}

func claudeTexts(blocks []claudeBlock) string {
	var texts []string
	for _, block := range blocks {
		if block.Type == "text" {
			texts = append(texts, block.Text)
		}
	}
	return strings.Join(texts, "\n")
}

func (h *claudeHelpers) ends(id, state, answer, reason string) {
	helper := h.known[id]
	if helper == nil || !helper.works {
		return
	}
	if strings.TrimSpace(answer) == strings.TrimSpace(helper.said) {
		answer = ""
	}
	helper.works = false
	h.report.helper(id, nodelink.AgentHelper{State: state}, answer, reason)
}

func (h *claudeHelpers) follow(subtype string, line []byte) {
	if subtype != "task_started" && subtype != "task_notification" {
		return
	}
	var told claudeTask
	if json.Unmarshal(line, &told) != nil || told.ID == "" {
		return
	}
	h.mutex.Lock()
	defer h.mutex.Unlock()
	id := h.tasks[told.ID]
	if id == "" && h.known[told.UseID] != nil {
		id = told.UseID
		h.links(told.ID, id)
	}
	switch {
	case subtype == "task_notification":
		delete(h.early, told.ID)
		h.notified(id, told)
	case id != "":
		h.goesOn(id, told)
	case told.Type == claudeHelperTask && len(h.early) < mostEarly:
		h.early[told.ID] = told
		h.tellsNames()
	}
}

func (h *claudeHelpers) goesOn(id string, told claudeTask) {
	helper := h.known[id]
	helper.inBackground = helper.inBackground || told.isBehind()
	if !helper.works {
		helper.works, helper.said = true, ""
		h.report.helper(id, nodelink.AgentHelper{State: nodelink.HelperWorking, Task: told.Prompt}, "", "")
	}
}

func (h *claudeHelpers) notified(id string, told claudeTask) {
	helper := h.known[id]
	if helper == nil || helper.isCalled && !helper.inBackground {
		return
	}
	summary := told.Summary
	if summary == told.Description || summary == helper.name.Description {
		summary = ""
	}
	switch told.Status {
	case "completed":
		if helper.said != "" {
			summary = ""
		}
		h.ends(id, nodelink.HelperFinished, summary, "")
	case "failed":
		h.ends(id, nodelink.HelperFailed, "", firstLine(summary))
	default:
		h.ends(id, nodelink.HelperStopped, "", "")
	}
}

func (h *claudeHelpers) rest() {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	for id, helper := range h.known {
		switch {
		case !helper.works || helper.inBackground:
		case helper.isCalled:
			h.ends(id, nodelink.HelperStopped, "", "")
		default:
			h.ends(id, nodelink.HelperFinished, "", "")
		}
	}
}

func (h *claudeHelpers) asking(agentID, kind, call string) *nodelink.AgentHelperName {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	id := h.tasks[agentID]
	if id == "" {
		id = h.calls[call]
	}
	if helper := h.known[id]; helper != nil {
		name := helper.name
		return &name
	}
	if agentID == "" {
		return nil
	}
	return &nodelink.AgentHelperName{Description: firstLine(h.early[agentID].Description), Kind: firstLine(kind)}
}
