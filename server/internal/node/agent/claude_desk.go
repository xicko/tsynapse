package agent

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	deskPath        = "/permission"
	deskVariable    = "AGENT_APPROVAL_TOKEN"
	deskBodyLimit   = 8 << 20
	permissionEvent = "PermissionRequest"
)

type desk struct {
	run    run
	token  string
	server *http.Server
	host   string
}

func openDesk(run run) (*desk, error) {
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("listen for permission requests: %w", err)
	}
	opened := &desk{run: run, token: rand.Text(), host: listener.Addr().String()}
	opened.server = &http.Server{
		Handler:           http.HandlerFunc(opened.serve),
		ReadHeaderTimeout: 10 * time.Second,
		ErrorLog:          slog.NewLogLogger(slog.DiscardHandler, slog.LevelError),
	}
	go func() { _ = opened.server.Serve(listener) }()
	return opened, nil
}

func (d *desk) close() {
	_ = d.server.Close()
	d.run.requests.close()
}

func (d *desk) variable() string {
	return deskVariable + "=" + d.token
}

func (d *desk) hooks() map[string]any {
	return map[string]any{permissionEvent: []any{map[string]any{"hooks": []any{map[string]any{
		"type":           "http",
		"url":            "http://" + d.host + deskPath,
		"timeout":        int((d.run.patience + answerMargin).Seconds()),
		"headers":        map[string]string{"Authorization": "Bearer $" + deskVariable},
		"allowedEnvVars": []string{deskVariable},
		"onFailure":      "block",
	}}}}}
}

type permissionRequest struct {
	Event  string          `json:"hook_event_name"`
	Tool   string          `json:"tool_name"`
	Input  json.RawMessage `json:"tool_input"`
	Folder string          `json:"cwd"`
	UseID  string          `json:"tool_use_id"`

	AgentID   string `json:"agent_id"`
	AgentType string `json:"agent_type"`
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
	given := received.Header.Get("Authorization")
	known := subtle.ConstantTimeCompare([]byte(given), []byte("Bearer "+d.token)) == 1
	if !known || received.Host != d.host || received.Header.Get("Origin") != "" {
		http.Error(response, "forbidden", http.StatusForbidden)
		return
	}
	if received.Method != http.MethodPost || received.URL.Path != deskPath {
		http.NotFound(response, received)
		return
	}
	var request permissionRequest
	body, err := io.ReadAll(http.MaxBytesReader(response, received.Body, deskBodyLimit))
	if err == nil {
		err = json.Unmarshal(body, &request)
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
	response.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(response).Encode(answerFor(decision))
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
