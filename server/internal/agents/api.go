package agents

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "agents"

type AgentProvider struct {
	NodeID      string   `json:"nodeId"`
	Name        string   `json:"name" doc:"For example claude or codex"`
	Version     string   `json:"version"`
	Directories []string `json:"directories" nullable:"false" doc:"Where sessions may run on this node"`
}

type AgentProviderList struct {
	Items []AgentProvider `json:"items" nullable:"false"`
}

type AgentSession struct {
	ID             string     `json:"id" format:"uuid"`
	GroupID        string     `json:"groupId,omitempty" format:"uuid" doc:"Shared by sessions started together"`
	NodeID         string     `json:"nodeId"`
	Provider       string     `json:"provider"`
	Directory      string     `json:"directory"`
	Title          string     `json:"title"`
	Prompt         string     `json:"prompt"`
	Model          string     `json:"model,omitempty"`
	ApprovalPolicy string     `json:"approvalPolicy" enum:"ask,read_only,edit"`
	State          string     `json:"state" enum:"starting,working,waiting,idle,stopped,failed"`
	Failure        string     `json:"failure,omitempty"`
	CreatedBy      string     `json:"createdBy"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
	EndedAt        *time.Time `json:"endedAt,omitempty"`
}

type AgentSessionList struct {
	Items []AgentSession `json:"items" nullable:"false"`
}

type AgentTarget struct {
	NodeID    string `json:"nodeId" minLength:"1" maxLength:"64"`
	Provider  string `json:"provider" minLength:"1" maxLength:"40"`
	Directory string `json:"directory" minLength:"1" maxLength:"1000"`
	Model     string `json:"model,omitempty" maxLength:"100"`
}

type StartAgentsInput struct {
	Body struct {
		Prompt         string        `json:"prompt" minLength:"1" maxLength:"100000"`
		Title          string        `json:"title,omitempty" maxLength:"200"`
		ApprovalPolicy string        `json:"approvalPolicy,omitempty" enum:"ask,read_only,edit" default:"ask"`
		Targets        []AgentTarget `json:"targets" minItems:"1" maxItems:"20" doc:"One session starts for each target"`
	}
}

type ListInput struct {
	core.PageInput
	State   string `query:"state" enum:"starting,working,waiting,idle,stopped,failed"`
	GroupID string `query:"groupId" format:"uuid"`
}

type PathInput struct {
	SessionID string `path:"sessionId" format:"uuid"`
}

type AgentMessageInput struct {
	PathInput
	Body struct {
		Text string `json:"text" minLength:"1" maxLength:"100000"`
	}
}

type AgentEvent struct {
	Sequence int64     `json:"sequence"`
	Kind     string    `json:"kind" enum:"prompt,message,tool,result,state,error"`
	Text     string    `json:"text,omitempty"`
	Tool     string    `json:"tool,omitempty"`
	Detail   string    `json:"detail,omitempty"`
	At       time.Time `json:"at"`
}

type AgentEventList struct {
	Items []AgentEvent `json:"items" nullable:"false"`
}

type EventsInput struct {
	PathInput
	After int64 `query:"after" minimum:"0" doc:"Return events after this sequence"`
	Limit int   `query:"limit" minimum:"1" maximum:"500" default:"200"`
}

type AgentApproval struct {
	ID        string     `json:"id" format:"uuid"`
	SessionID string     `json:"sessionId" format:"uuid"`
	Tool      string     `json:"tool"`
	Summary   string     `json:"summary"`
	Status    string     `json:"status" enum:"pending,allowed,denied,expired"`
	Reason    string     `json:"reason,omitempty"`
	DecidedBy string     `json:"decidedBy,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
	DecidedAt *time.Time `json:"decidedAt,omitempty"`
}

type ApprovalsInput struct {
	core.PageInput
	Status string `query:"status" enum:"pending,allowed,denied,expired"`
}

type DecideApprovalInput struct {
	ApprovalID string `path:"approvalId" format:"uuid"`
	Body       struct {
		Decision string `json:"decision" enum:"allow,deny"`
		Reason   string `json:"reason,omitempty" maxLength:"1000"`
	}
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("list-agent-providers", http.MethodGet, "/agent-providers", tag, "List the coding agents installed on each node", http.StatusOK), core.NotImplemented[core.Empty, core.Output[AgentProviderList]])
	huma.Register(api, core.Operation("list-agent-sessions", http.MethodGet, "/agent-sessions", tag, "List agent sessions, newest first", http.StatusOK), core.NotImplemented[ListInput, core.Output[core.Page[AgentSession]]])
	huma.Register(api, core.Operation("start-agent-sessions", http.MethodPost, "/agent-sessions", tag, "Start one session on each target", http.StatusCreated), core.NotImplemented[StartAgentsInput, core.Output[AgentSessionList]])
	huma.Register(api, core.Operation("get-agent-session", http.MethodGet, "/agent-sessions/{sessionId}", tag, "Read an agent session", http.StatusOK), core.NotImplemented[PathInput, core.Output[AgentSession]])
	huma.Register(api, core.Operation("stop-agent-session", http.MethodPost, "/agent-sessions/{sessionId}/stop", tag, "Stop an agent session", http.StatusAccepted), core.NotImplemented[PathInput, core.Empty])
	huma.Register(api, core.Operation("send-agent-message", http.MethodPost, "/agent-sessions/{sessionId}/messages", tag, "Send a message to an agent session", http.StatusAccepted), core.NotImplemented[AgentMessageInput, core.Empty])
	huma.Register(api, core.Operation("list-agent-events", http.MethodGet, "/agent-sessions/{sessionId}/events", tag, "List what an agent session did, oldest first", http.StatusOK), core.NotImplemented[EventsInput, core.Output[AgentEventList]])
	huma.Register(api, core.Operation("list-agent-approvals", http.MethodGet, "/agent-approvals", tag, "List approval requests, newest first", http.StatusOK), core.NotImplemented[ApprovalsInput, core.Output[core.Page[AgentApproval]]])
	huma.Register(api, core.Operation("decide-agent-approval", http.MethodPost, "/agent-approvals/{approvalId}/decision", tag, "Allow or deny a request", http.StatusOK), core.NotImplemented[DecideApprovalInput, core.Output[AgentApproval]])
}
