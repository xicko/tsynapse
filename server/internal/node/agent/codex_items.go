package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type codexItem struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	Text      string          `json:"text"`
	Command   string          `json:"command"`
	Folder    string          `json:"cwd"`
	Status    string          `json:"status"`
	Output    string          `json:"aggregatedOutput"`
	ExitCode  *int            `json:"exitCode"`
	Actions   []codexAction   `json:"commandActions"`
	Changes   []codexFile     `json:"changes"`
	Server    string          `json:"server"`
	Tool      string          `json:"tool"`
	Arguments json.RawMessage `json:"arguments"`
	Result    json.RawMessage `json:"result"`
	Error     *codexError     `json:"error"`
	Query     string          `json:"query"`
	Action    json.RawMessage `json:"action"`
}

type codexFile struct {
	Path string          `json:"path"`
	Kind json.RawMessage `json:"kind"`
	Diff string          `json:"diff"`
}

func (c *codexConversation) itemStarted(encoded json.RawMessage) {
	var item codexItem
	if json.Unmarshal(encoded, &item) != nil {
		return
	}
	report := c.run.report
	switch item.Type {
	case "commandExecution":
		c.follows(item.ID, true)
		report.tool(c.run.codexCommandStep(item), clipped(render(filled(field{"command", item.Command}, field{"folder", item.Folder})), outputLimit))
	case "fileChange":
		changes := codexChanges(item.Changes)
		c.mutex.Lock()
		c.changes[item.ID] = changes
		c.mutex.Unlock()
		report.tool(c.run.codexChangeStep(item), clipped(changes, outputLimit))
	case "mcpToolCall", "dynamicToolCall":
		report.tool(c.run.codexToolStep(item), clipped(render(fieldsOf(item.Arguments)), outputLimit))
	case "webSearch":
		report.tool(codexSearchStep(item), clipped(render(filled(field{"query", item.Query})), outputLimit))
	}
}

func (c *codexConversation) itemCompleted(encoded json.RawMessage) {
	var item codexItem
	if json.Unmarshal(encoded, &item) != nil {
		return
	}
	report := c.run.report
	failed := item.Status != "completed"
	switch item.Type {
	case "agentMessage", "plan":
		report.message(item.Text)
	case "commandExecution":
		c.follows(item.ID, false)
		output := item.Output
		if item.ExitCode != nil && *item.ExitCode != 0 {
			output = strings.TrimRight(output, "\n") + fmt.Sprintf("\nexit code %d", *item.ExitCode)
		}
		report.result(c.run.codexCommandStep(item), stepResult{output: orStatus(output, item.Status), failed: failed})
	case "fileChange":
		c.mutex.Lock()
		delete(c.changes, item.ID)
		c.mutex.Unlock()
		done := stepResult{output: item.Status, failed: failed}
		if !failed {
			done.changes = c.run.codexFileChanges(item.Changes)
		}
		report.result(c.run.codexChangeStep(item), done)
	case "mcpToolCall", "dynamicToolCall":
		output := string(item.Result)
		if item.Error != nil {
			output = item.Error.Message
		}
		report.result(c.run.codexToolStep(item), stepResult{output: orStatus(output, item.Status), failed: failed})
	case "webSearch":
		report.result(codexSearchStep(item), stepResult{})
	case "contextCompaction":
		report.shortened()
	}
}

func orStatus(output, status string) string {
	if strings.TrimSpace(output) == "" || output == "null" {
		return status
	}
	return output
}

func codexTool(item codexItem) string {
	if item.Server == "" {
		return item.Tool
	}
	return item.Server + "." + item.Tool
}

func codexChanges(changes []codexFile) string {
	fields := make([]field, 0, len(changes)*2)
	for _, change := range changes {
		fields = append(fields, field{codexKind(change.Kind), change.Path}, field{"diff", change.Diff})
	}
	return render(fields)
}

func codexKind(kind json.RawMessage) string {
	var name string
	if json.Unmarshal(kind, &name) == nil && name != "" {
		return name
	}
	var tagged struct {
		Type string `json:"type"`
	}
	if json.Unmarshal(kind, &tagged) == nil && tagged.Type != "" {
		return tagged.Type
	}
	return "change"
}

var codexCommandKinds = map[string]string{"": codexCommand, "command": codexCommand, "writeStdin": codexInput}

var codexRoutine = []string{
	"approvalId", "availableDecisions", "command", "commandActions", "cwd", "environmentId", "grantRoot", "itemId", "kind",
	"networkApprovalContext", "proposedExecpolicyAmendment", "proposedNetworkPolicyAmendments", "reason", "startedAtMs", "threadId", "turnId",
}

type codexRequest struct {
	Kind      string `json:"kind"`
	ItemID    string `json:"itemId"`
	Command   string `json:"command"`
	Folder    string `json:"cwd"`
	Reason    string `json:"reason"`
	GrantRoot string `json:"grantRoot"`
	Network   *struct {
		Host     string `json:"host"`
		Protocol string `json:"protocol"`
	} `json:"networkApprovalContext"`
}

func (c *codexConversation) request(message codexMessage) {
	switch message.Method {
	case "item/commandExecution/requestApproval", "item/fileChange/requestApproval":
		var request codexRequest
		if json.Unmarshal(message.Params, &request) != nil || codexCommandKinds[request.Kind] == "" {
			c.run.report.problem("codex sent a request that this computer cannot show, so it is denied")
			c.respond(message.ID, codexAnswer(nodelink.AgentDecision{}))
			return
		}
		tool, fields := c.describe(message.Method, request)
		c.consult(message.ID, codexAsking(tool, request, fields, codexExtras(message.Params)))
	case codexQuestion:
		c.inquires(message)
	case "item/permissions/requestApproval":
		c.run.report.problem("codex asked for wider permissions, which are always denied")
		c.respond(message.ID, map[string]any{"permissions": struct{}{}})
	case "mcpServer/elicitation/request":
		c.run.report.problem("a tool server asked a question, which is always declined")
		c.respond(message.ID, map[string]any{"action": "decline", "content": nil})
	default:
		c.refuse(message.ID)
	}
}

func (c *codexConversation) describe(method string, request codexRequest) (string, []field) {
	if method == "item/fileChange/requestApproval" {
		c.mutex.Lock()
		changes := c.changes[request.ItemID]
		c.mutex.Unlock()
		if changes == "" {
			changes = "codex did not describe the change"
		}
		return codexChange, filled(field{"writes below", request.GrantRoot}, field{"reason", request.Reason}, field{"changes", changes})
	}
	if request.Network != nil {
		return codexNetwork, filled(
			field{"host", request.Network.Host},
			field{"protocol", request.Network.Protocol},
			field{"command", request.Command},
			field{"folder", request.Folder},
			field{"reason", request.Reason},
		)
	}
	tool := codexCommandKinds[request.Kind]
	command := request.Command
	if command == "" {
		command = "codex did not show it"
	}
	return tool, filled(field{tool, command}, field{"folder", request.Folder}, field{"reason", request.Reason})
}

func codexExtras(params json.RawMessage) []field {
	return slices.DeleteFunc(fieldsOf(params), func(extra field) bool {
		return extra.value == "null" || slices.Contains(codexRoutine, extra.name)
	})
}

func (c *codexConversation) consult(id json.RawMessage, asked asking) {
	if c.run.policy == policyReadOnly || c.run.isPlanning() {
		c.respond(id, codexAnswer(nodelink.AgentDecision{}))
		return
	}
	ctx, withdraw := context.WithCancel(context.Background())
	c.mutex.Lock()
	c.asked[string(id)] = withdraw
	c.mutex.Unlock()
	go func() {
		decision := c.run.decide(ctx, asked)
		withdrawn := ctx.Err() != nil
		c.mutex.Lock()
		delete(c.asked, string(id))
		c.halting = c.halting || (decision.Expired && !withdrawn && c.turnID != "")
		c.mutex.Unlock()
		withdraw()
		if withdrawn {
			decision = nodelink.AgentDecision{}
		}
		c.respond(id, codexAnswer(decision))
		c.steerAfter(decision)
	}()
}

func codexAnswer(decision nodelink.AgentDecision) map[string]string {
	switch {
	case decision.Allowed:
		return map[string]string{"decision": "accept"}
	case decision.Expired:
		return map[string]string{"decision": "cancel"}
	default:
		return map[string]string{"decision": "decline"}
	}
}
