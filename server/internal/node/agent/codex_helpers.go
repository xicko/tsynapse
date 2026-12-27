package agent

import (
	"encoding/json"
	"slices"
	"strings"
	"sync"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const codexHelperTool = "helper"

var (
	codexCalls = []string{"sendInput", "sendMessage", "followupTask", "resumeAgent"}
	codexEnds  = map[string]string{
		"completed": nodelink.HelperFinished, "errored": nodelink.HelperFailed, "failed": nodelink.HelperFailed,
		"interrupted": nodelink.HelperStopped, "shutdown": nodelink.HelperStopped, "notFound": nodelink.HelperStopped,
	}
)

type codexHelpers struct {
	report reporter

	mutex sync.Mutex
	known map[string]*codexHelper
}

type codexHelper struct {
	name  nodelink.AgentHelperName
	start step
	works bool
	next  string
	said  bool
}

type codexTeam struct {
	ID        string               `json:"id"`
	Tool      string               `json:"tool"`
	Status    string               `json:"status"`
	Prompt    string               `json:"prompt"`
	Receivers []string             `json:"receiverThreadIds"`
	States    map[string]codexPeer `json:"agentsStates"`

	Kind     string `json:"kind"`
	ThreadID string `json:"agentThreadId"`
	Path     string `json:"agentPath"`
}

type codexPeer struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func newCodexHelpers(report reporter) *codexHelpers {
	return &codexHelpers{report: report, known: map[string]*codexHelper{}}
}

func (c *codexConversation) sourceOf(threadID string) (helper string, isKnown bool) {
	c.mutex.Lock()
	isOwn := threadID == "" || c.threadID == "" || threadID == c.threadID
	c.mutex.Unlock()
	if isOwn {
		return "", true
	}
	c.helpers.mutex.Lock()
	defer c.helpers.mutex.Unlock()
	return threadID, c.helpers.known[threadID] != nil
}

func (h *codexHelpers) atWork() int {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	count := 0
	for _, helper := range h.known {
		if helper.works {
			count++
		}
	}
	return count
}

func (h *codexHelpers) teams(encoded json.RawMessage, sender string) {
	var team codexTeam
	if json.Unmarshal(encoded, &team) != nil {
		return
	}
	h.mutex.Lock()
	defer h.mutex.Unlock()
	about := firstLine(team.Prompt)
	switch {
	case team.Tool == "spawnAgent" && len(team.Receivers) == 0:
		h.refused(step{call: team.ID, tool: codexHelperTool, action: actionTask, about: about, helper: sender}, team.Status)
	case team.Tool == "spawnAgent":
		h.begins(step{call: team.ID, tool: codexHelperTool, action: actionTask, about: about, helper: sender}, nodelink.AgentHelper{
			ID: team.Receivers[0], Description: about, Task: team.Prompt,
		})
	case slices.Contains(codexCalls, team.Tool) && team.Status == "completed":
		for _, threadID := range team.Receivers {
			h.calls(threadID, team.Prompt)
		}
	}
	for threadID, peer := range team.States {
		if state := codexEnds[peer.Status]; state != "" {
			h.ends(threadID, state, peer.Message)
		}
	}
}

func (h *codexHelpers) acts(encoded json.RawMessage, sender string) {
	var team codexTeam
	if json.Unmarshal(encoded, &team) != nil || team.ThreadID == "" {
		return
	}
	h.mutex.Lock()
	defer h.mutex.Unlock()
	switch team.Kind {
	case "started":
		name := strings.ReplaceAll(team.Path[strings.LastIndex(team.Path, "/")+1:], "_", " ")
		h.begins(step{call: team.ID, tool: codexHelperTool, action: actionTask, about: firstLine(name), helper: sender}, nodelink.AgentHelper{
			ID: team.ThreadID, Description: firstLine(name),
		})
	case "completed", "interrupted":
		h.ends(team.ThreadID, codexEnds[team.Kind], "")
	}
}

func (h *codexHelpers) refused(start step, status string) {
	h.report.tool(start, "")
	h.report.result(start, stepResult{output: status, failed: true})
}

func (h *codexHelpers) begins(start step, told nodelink.AgentHelper) {
	if h.known[told.ID] != nil || len(told.ID) > nameLimit || len(h.known) >= mostHelpers {
		return
	}
	told.Task = shorten.Counted(told.Task, helperTextLimit)
	start.starts = told
	h.known[told.ID] = &codexHelper{name: nodelink.AgentHelperName{Description: told.Description, Kind: told.Kind}, start: start, works: true}
	h.report.tool(start, "")
}

func (h *codexHelpers) calls(threadID, prompt string) {
	helper := h.known[threadID]
	if helper == nil && len(threadID) <= nameLimit && len(h.known) < mostHelpers {
		helper = &codexHelper{name: nodelink.AgentHelperName{Description: firstLine(prompt)}}
		h.known[threadID] = helper
	}
	switch {
	case helper == nil:
	case helper.works:
		h.report.helper(threadID, nodelink.AgentHelper{State: nodelink.HelperWorking, Task: prompt}, "", "")
	default:
		helper.next = prompt
	}
}

func (h *codexHelpers) goesOn(threadID string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	helper := h.known[threadID]
	if helper == nil || helper.works {
		return
	}
	h.report.helper(threadID, nodelink.AgentHelper{
		State: nodelink.HelperWorking, Description: helper.name.Description, Kind: helper.name.Kind, Task: helper.next,
	}, "", "")
	helper.works, helper.said, helper.next = true, false, ""
}

func (h *codexHelpers) says(threadID, text string) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if helper := h.known[threadID]; helper != nil && strings.TrimSpace(text) != "" {
		helper.said = true
		h.report.helperSays(threadID, text)
	}
}

func (h *codexHelpers) completes(threadID string, turn codexTurn) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	message := ""
	if turn.Error != nil {
		message = turn.Error.Message
	}
	state := codexEnds[turn.Status]
	if state == "" {
		state = nodelink.HelperStopped
	}
	h.ends(threadID, state, message)
}

func (h *codexHelpers) ends(threadID, state, message string) {
	helper := h.known[threadID]
	if helper == nil || !helper.works {
		return
	}
	helper.works = false
	answer, reason := "", ""
	switch {
	case state == nodelink.HelperFailed:
		reason = firstLine(message)
	case state == nodelink.HelperFinished && !helper.said:
		answer = message
	}
	h.report.helper(threadID, nodelink.AgentHelper{State: state}, answer, reason)
	if helper.start.call != "" {
		h.report.result(helper.start, stepResult{failed: state != nodelink.HelperFinished})
		helper.start.call = ""
	}
}

func (h *codexHelpers) asking(threadID string) *nodelink.AgentHelperName {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if helper := h.known[threadID]; helper != nil {
		name := helper.name
		return &name
	}
	return &nodelink.AgentHelperName{}
}
