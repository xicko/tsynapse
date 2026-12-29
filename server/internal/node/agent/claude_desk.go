package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/loopback"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	deskPath        = "/permission"
	deskVariable    = "AGENT_APPROVAL_TOKEN"
	deskBodyLimit   = 8 << 20
	permissionEvent = "PermissionRequest"
	toolEvent       = "PreToolUse"
	stopEvent       = "Stop"
	promptEvent     = "UserPromptSubmit"
	hookPatience    = 5 * time.Second
)

type desk struct {
	run  run
	page *loopback.Page
}

func openDesk(run run) (*desk, error) {
	opened := &desk{run: run}
	page, err := loopback.Open(deskPath, deskVariable, http.HandlerFunc(opened.serve))
	if err != nil {
		return nil, fmt.Errorf("take permission requests: %w", err)
	}
	opened.page = page
	return opened, nil
}

func (d *desk) close() {
	d.page.Close()
	d.run.requests.close()
}

func (d *desk) variable() string {
	return d.page.Environment()
}

func (d *desk) hooks() map[string]any {
	asks := d.hook(d.run.patience + answerMargin)
	asks["onFailure"] = "block"
	hooks := map[string]any{
		permissionEvent: []any{map[string]any{"hooks": []any{asks}}},
		stopEvent:       []any{map[string]any{"hooks": []any{d.hook(hookPatience)}}},
		promptEvent:     []any{map[string]any{"hooks": []any{d.hook(hookPatience)}}},
	}
	if d.run.decideStep != nil {
		hooks[toolEvent] = []any{map[string]any{"matcher": strings.Join(claudeStepTools, "|"), "hooks": []any{asks}}}
	}
	return hooks
}

func (d *desk) hook(patience time.Duration) map[string]any {
	return map[string]any{
		"type":           "http",
		"url":            d.page.Address(),
		"timeout":        int(patience.Seconds()),
		"headers":        map[string]string{"Authorization": "Bearer $" + deskVariable},
		"allowedEnvVars": []string{deskVariable},
	}
}

type permissionRequest struct {
	Event  string          `json:"hook_event_name"`
	Tool   string          `json:"tool_name"`
	Input  json.RawMessage `json:"tool_input"`
	Folder string          `json:"cwd"`
	UseID  string          `json:"tool_use_id"`

	AgentID   string `json:"agent_id"`
	AgentType string `json:"agent_type"`

	Crons  *[]claudeCron `json:"session_crons"`
	Prompt string        `json:"prompt"`
	Source string        `json:"source"`
}

type permissionAnswer struct {
	Output permissionOutput `json:"hookSpecificOutput"`
}

type permissionOutput struct {
	Event    string             `json:"hookEventName"`
	Decision permissionDecision `json:"decision"`
}

type permissionDecision struct {
	Behavior string `json:"behavior"`
	Message  string `json:"message,omitempty"`

	Interrupt bool `json:"interrupt,omitempty"`
}

func (d *desk) serve(response http.ResponseWriter, received *http.Request) {
	if received.Method != http.MethodPost {
		http.NotFound(response, received)
		return
	}
	var request permissionRequest
	body, err := io.ReadAll(http.MaxBytesReader(response, received.Body, deskBodyLimit))
	if err == nil {
		err = json.Unmarshal(body, &request)
	}
	if err == nil && request.Event == stopEvent {
		d.run.loops.tell(request.Crons, time.Now())
		return
	}
	if err == nil && request.Event == promptEvent {
		if d.run.loops.refuses(request.Prompt, request.Source) {
			respond(response, refusedByOwner())
			return
		}
		d.run.report.working()
		return
	}
	if err == nil && request.Event == toolEvent && d.run.decideStep != nil {
		if answer, isDangerous := d.run.requests.steps(received.Context(), request, d.run); isDangerous {
			respond(response, answer)
		}
		return
	}
	if err == nil && (request.Event != permissionEvent || request.Tool == "") {
		err = errors.New("not a permission request")
	}
	if err != nil {
		http.Error(response, "the request is not valid", http.StatusBadRequest)
		return
	}
	if slices.Contains(claudeTalks, request.Tool) {
		return
	}
	decision, isDecided := d.run.requests.hooks(received.Context(), request)
	if !isDecided {
		return
	}
	respond(response, answerFor(decision))
}

func respond(response http.ResponseWriter, answer any) {
	response.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(response).Encode(answer)
}

func answerFor(decision nodelink.AgentDecision) permissionAnswer {
	answer := permissionAnswer{Output: permissionOutput{Event: permissionEvent, Decision: permissionDecision{Behavior: "allow"}}}
	if !decision.Allowed {
		answer.Output.Decision = permissionDecision{Behavior: "deny", Message: denial(decision.Reason), Interrupt: decision.Expired}
	}
	return answer
}

func denial(reason string) string {
	if reason == "" {
		return "The user denied this request."
	}
	return "This request was denied: " + reason
}
