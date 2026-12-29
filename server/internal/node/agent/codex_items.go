package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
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

func (c *codexConversation) itemStarted(encoded json.RawMessage, helper string) {
	var item codexItem
	if json.Unmarshal(encoded, &item) != nil {
		return
	}
	begins := func(used step, arguments string) {
		used.helper = helper
		c.run.report.tool(used, shorten.Counted(arguments, used.limit()))
	}
	switch item.Type {
	case "commandExecution":
		c.follows(item.ID, helper == "")
		begins(c.run.codexCommandStep(item), render(filled(field{"command", item.Command}, field{"folder", item.Folder})))
	case "fileChange":
		changes := codexChanges(item.Changes)
		c.mutex.Lock()
		c.changes[item.ID] = changes
		c.mutex.Unlock()
		begins(c.run.codexChangeStep(item), changes)
	case "mcpToolCall", "dynamicToolCall":
		begins(c.run.codexToolStep(item), render(fieldsOf(item.Arguments)))
	case "webSearch":
		begins(codexSearchStep(item), render(filled(field{"query", item.Query})))
	}
}

func (c *codexConversation) itemCompleted(encoded json.RawMessage, helper string) {
	var item codexItem
	if json.Unmarshal(encoded, &item) != nil {
		return
	}
	report := c.run.report
	report.meets(knownCodexItems, item.Type, codexItemKind)
	ends := func(used step, done stepResult) {
		used.helper = helper
		report.result(used, done)
	}
	failed := item.Status != "completed"
	switch item.Type {
	case "collabAgentToolCall":
		c.helpers.teams(encoded, helper)
	case "subAgentActivity":
		c.helpers.acts(encoded, helper)
	case "agentMessage", "plan":
		if helper != "" {
			c.helpers.says(helper, item.Text)
			return
		}
		report.message(item.Text)
	case "commandExecution":
		c.follows(item.ID, false)
		output := item.Output
		if item.ExitCode != nil && *item.ExitCode != 0 {
			output = strings.TrimRight(output, "\n") + fmt.Sprintf("\nexit code %d", *item.ExitCode)
		}
		ends(c.run.codexCommandStep(item), stepResult{output: orStatus(output, item.Status), failed: failed})
	case "fileChange":
		c.mutex.Lock()
		delete(c.changes, item.ID)
		c.mutex.Unlock()
		done := stepResult{output: item.Status, failed: failed}
		if !failed {
			done.changes = c.run.codexFileChanges(item.Changes)
		}
		ends(c.run.codexChangeStep(item), done)
	case "mcpToolCall", "dynamicToolCall":
		output := string(item.Result)
		if item.Server == crew.Name {
			output = codexCrewOutput(item.Result)
		}
		if item.Error != nil {
			output = item.Error.Message
		}
		ends(c.run.codexToolStep(item), stepResult{output: orStatus(output, item.Status), failed: failed})
	case "webSearch":
		ends(codexSearchStep(item), stepResult{})
	case "contextCompaction":
		if helper == "" {
			report.tells(shortenedDetail)
		}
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
	ThreadID  string `json:"threadId"`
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
		asked := codexAsking(tool, request, fields, codexExtras(message.Params))
		if helper, _ := c.sourceOf(request.ThreadID); helper != "" {
			asked.helper = c.helpers.asking(helper)
		}
		c.consult(message.ID, asked)
	case codexQuestion:
		c.inquires(message)
	case "item/permissions/requestApproval":
		c.run.report.problem("codex asked for wider permissions, which are always denied")
		c.respond(message.ID, map[string]any{"permissions": struct{}{}})
	case "mcpServer/elicitation/request":
		c.run.report.problem("a tool server asked a question, which is always declined")
		c.respond(message.ID, map[string]any{"action": "decline", "content": nil})
	default:
		c.run.report.meets(knownCodexRequests, message.Method, "")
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
	if c.isReadOnly() || c.run.isPlanning() {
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
