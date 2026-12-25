package agent

import (
	"context"
	"encoding/json"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	claudeQuestion = "AskUserQuestion"
	claudePlan     = "ExitPlanMode"
	claudeNetwork  = "SandboxNetworkAccess"
	claudeMayUse   = "can_use_tool"
	claudePlanning = "plan"
)

var claudeTalks = []string{claudeQuestion, claudePlan}

type claudeCall struct {
	ID      string `json:"request_id"`
	Request struct {
		Subtype string          `json:"subtype"`
		Tool    string          `json:"tool_name"`
		Input   json.RawMessage `json:"input"`
		UseID   string          `json:"tool_use_id"`
		AgentID string          `json:"agent_id"`
	} `json:"request"`
}

type claudeReply struct {
	Type     string        `json:"type"`
	Response claudeReplied `json:"response"`
}

type claudeReplied struct {
	Subtype  string         `json:"subtype"`
	ID       string         `json:"request_id"`
	Response *claudeVerdict `json:"response,omitempty"`
	Error    string         `json:"error,omitempty"`
}

type claudeVerdict struct {
	Behavior    string             `json:"behavior"`
	Input       json.RawMessage    `json:"updatedInput,omitempty"`
	Permissions []claudePermission `json:"updatedPermissions,omitempty"`
	Message     string             `json:"message,omitempty"`
	Interrupt   bool               `json:"interrupt,omitempty"`
}

type claudePermission struct {
	Type        string `json:"type"`
	Mode        string `json:"mode"`
	Destination string `json:"destination"`
}

func (r run) claudeMode() string {
	if r.isPlanning() {
		return claudePlanning
	}
	return r.claudeModeOf(r.policy)
}

func (r run) claudeOff() []string {
	off := slices.Clone(claudeAlwaysOff)
	if !r.asks {
		off = append(off, claudeQuestion)
	}
	if !r.isPlanning() {
		off = append(off, claudePlan)
	}
	if r.policy == policyReadOnly {
		off = append(off, claudeReadOnlyOff...)
	}
	return off
}

func (r run) claudeOptions() []string {
	var options []string
	if r.asks {
		options = append(options, "--permission-prompt-tool", "stdio")
	}
	if r.policy == policyReadOnly {
		tools := claudeReadOnlyTools
		if r.asks {
			tools = append(slices.Clone(tools), claudeQuestion)
		}
		options = append(options, "--tools", strings.Join(tools, ","))
	}
	return options
}

func (c *claudeConversation) hosts(line []byte) {
	var call claudeCall
	err := json.Unmarshal(line, &call)
	if call.ID == "" {
		return
	}
	switch tool := call.Request.Tool; {
	case call.Request.Subtype != claudeMayUse:
		c.report.meets(knownClaudeRequests, call.Request.Subtype, "control_request/")
		c.reply(claudeReplied{Subtype: "error", ID: call.ID, Error: "this client does not support the request"})
	case err != nil, tool == "", !c.run.asks && slices.Contains(claudeTalks, tool):
		c.rules(call.ID, claudeVerdict{Behavior: "deny", Message: denial(unreadable)})
	case tool == claudeQuestion:
		c.inquires(call)
	case tool == claudePlan:
		c.presents(call)
	case c.run.policy == policyReadOnly:
		c.rules(call.ID, claudeVerdict{Behavior: "deny", Message: denial(onlyReads)})
	default:
		c.permits(call)
	}
}

func (c *claudeConversation) permits(call claudeCall) {
	request := permissionRequest{Tool: call.Request.Tool, Input: call.Request.Input, UseID: call.Request.UseID, AgentID: call.Request.AgentID}
	c.run.requests.calls(request, call.ID, func(decision nodelink.AgentDecision) {
		if !decision.Allowed {
			c.rules(call.ID, claudeVerdict{Behavior: "deny", Message: denial(decision.Reason), Interrupt: decision.Expired})
			return
		}
		c.rules(call.ID, claudeVerdict{Behavior: "allow", Input: call.Request.Input})
	})
}

func (c *claudeConversation) withdraws(line []byte) {
	var call claudeCall
	if json.Unmarshal(line, &call) != nil {
		return
	}
	c.mutex.Lock()
	withdraw := c.asked[call.ID]
	delete(c.asked, call.ID)
	c.mutex.Unlock()
	if withdraw != nil {
		withdraw()
		return
	}
	c.run.requests.withdraws(call.ID)
}

func (c *claudeConversation) reply(replied claudeReplied) {
	_ = c.write(claudeReply{Type: "control_response", Response: replied})
}

func (c *claudeConversation) rules(callID string, verdict claudeVerdict) {
	c.reply(claudeReplied{Subtype: "success", ID: callID, Response: &verdict})
}

func (c *claudeConversation) consults(ctx context.Context, withdraw func(), callID string, asked asking, judge func(nodelink.AgentDecision) claudeVerdict) {
	c.mutex.Lock()
	c.asked[callID] = withdraw
	c.mutex.Unlock()
	go func() {
		defer withdraw()
		decision := c.run.decide(ctx, asked)
		c.mutex.Lock()
		defer c.mutex.Unlock()
		if _, stillWaits := c.asked[callID]; stillWaits {
			delete(c.asked, callID)
			c.rules(callID, judge(decision))
		}
	}()
}

func (c *claudeConversation) inquires(call claudeCall) {
	inquiries, err := inquiriesIn(call.Request.Input)
	if err != nil {
		c.report.problem("claude asked a question that cannot be shown")
		c.rules(call.ID, claudeVerdict{Behavior: "deny", Message: undecided(nodelink.AgentDecision{Reason: err.Error()})})
		return
	}
	ctx, withdraw := context.WithCancel(context.Background())
	c.consults(ctx, withdraw, call.ID, questionAsking(inquiries), func(decision nodelink.AgentDecision) claudeVerdict {
		replies := repliesTo(inquiries, decision)
		if replies == nil {
			return claudeVerdict{Behavior: "deny", Message: undecided(decision), Interrupt: decision.Expired}
		}
		input, err := claudeAnswered(call.Request.Input, inquiries, replies)
		if err != nil {
			return claudeVerdict{Behavior: "deny", Message: undecided(decision)}
		}
		return claudeVerdict{Behavior: "allow", Input: input}
	})
}

func claudeAnswered(input json.RawMessage, inquiries []inquiry, replies [][]string) (json.RawMessage, error) {
	var answered map[string]json.RawMessage
	if err := json.Unmarshal(input, &answered); err != nil {
		return nil, err
	}
	answers := make(map[string]string, len(inquiries))
	for index, inquiry := range inquiries {
		answers[inquiry.Text] = strings.Join(replies[index], ", ")
	}
	encoded, err := json.Marshal(answers)
	if err != nil {
		return nil, err
	}
	answered["answers"] = encoded
	return json.Marshal(answered)
}

func (c *claudeConversation) presents(call claudeCall) {
	if !c.run.isPlanning() {
		c.rules(call.ID, claudeVerdict{Behavior: "allow", Input: call.Request.Input})
		return
	}
	var presented struct {
		Plan string `json:"plan"`
	}
	if json.Unmarshal(call.Request.Input, &presented) != nil || strings.TrimSpace(presented.Plan) == "" {
		c.rules(call.ID, claudeVerdict{Behavior: "deny", Message: "The plan is empty. Write the plan and present it again."})
		return
	}
	c.report.message(presented.Plan)
	ctx, withdraw := context.WithCancel(context.Background())
	c.mutex.Lock()
	c.supersede = withdraw
	c.mutex.Unlock()
	c.consults(ctx, withdraw, call.ID, planAsking(presented.Plan), func(decision nodelink.AgentDecision) claudeVerdict {
		switch {
		case decision.Allowed:
			c.run.mayChange()
			return claudeVerdict{Behavior: "allow", Input: call.Request.Input, Permissions: []claudePermission{
				{Type: "setMode", Mode: c.run.claudeModeOf(c.chosen.policy), Destination: "session"},
			}}
		case ctx.Err() != nil:
			return claudeVerdict{Behavior: "deny", Message: superseded}
		case decision.Expired || decision.Reason == "":
			return claudeVerdict{Behavior: "deny", Message: "The user did not approve the plan.", Interrupt: true}
		default:
			return claudeVerdict{Behavior: "deny", Message: replan(decision.Reason)}
		}
	})
}
