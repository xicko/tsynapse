package accounts

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "agents"

type AgentAccount struct {
	ID           string               `json:"id" doc:"Made from the agent, the name and the organization, so the same account has it on every computer"`
	Provider     string               `json:"provider" doc:"For example claude or codex"`
	Name         string               `json:"name,omitempty" doc:"What the agent calls the account, usually an email address. Missing when it does not say"`
	Organization string               `json:"organization,omitempty"`
	Plan         string               `json:"plan,omitempty" doc:"As the agent names it"`
	Limits       []AgentAccountLimit  `json:"limits" nullable:"false" doc:"Only what the agent told. A limit that is not here was not told, which is not the same as unused"`
	Credits      *AgentAccountCredits `json:"credits,omitempty" doc:"What can be used beyond the limits. Missing when it is off or not told"`
	MeasuredAt   time.Time            `json:"measuredAt" doc:"When a computer asked the agent for these values, the newest of all computers"`
	Places       []AgentAccountPlace  `json:"places" nullable:"false" doc:"The computers that use this account"`
}

type AgentAccountLimit struct {
	Name          string     `json:"name" doc:"For example 5 hours, 7 days, or 7 days with the name of a model"`
	Used          float64    `json:"used" doc:"In percent, 0 to 100"`
	ResetsAt      *time.Time `json:"resetsAt,omitempty" doc:"Once this is in the past, used no longer holds"`
	WindowMinutes int64      `json:"windowMinutes,omitempty" doc:"How long the limit counts before it starts again. It began that long before resetsAt. Missing when the computer did not tell it"`
}

type AgentAccountCredits struct {
	Used      *float64   `json:"used,omitempty"`
	Limit     *float64   `json:"limit,omitempty"`
	Balance   *float64   `json:"balance,omitempty" doc:"What is left of the credits that were bought"`
	Unlimited bool       `json:"unlimited,omitempty"`
	Unit      string     `json:"unit,omitempty" doc:"A currency such as USD, or credit"`
	ResetsAt  *time.Time `json:"resetsAt,omitempty"`
}

type AgentAccountPlace struct {
	NodeID    string    `json:"nodeId"`
	Provider  string    `json:"provider"`
	State     string    `json:"state" enum:"read,logged_out,without_limits,unreadable" doc:"read: the agent told its limits. logged_out: nobody logged in to it there. without_limits: it has no subscription, for example because it uses an API key. unreadable: it did not answer, so the values of the account are older"`
	Problem   string    `json:"problem,omitempty" doc:"Why the limits could not be read" translate:"yes"`
	CheckedAt time.Time `json:"checkedAt" doc:"When the computer asked the agent last"`
}

type AgentAccountProblem struct {
	NodeID   string `json:"nodeId"`
	Message  string `json:"message" translate:"yes"`
	Outdated bool   `json:"outdated,omitempty" doc:"True when tsynapse on that computer is too old to ask"`
}

type AgentAccountList struct {
	Items    []AgentAccount        `json:"items" nullable:"false"`
	Without  []AgentAccountPlace   `json:"without" nullable:"false" doc:"The agents on computers whose account is not known, and why"`
	Problems []AgentAccountProblem `json:"problems" nullable:"false" doc:"The connected computers that did not answer. Only a check fills it"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("list-agent-accounts", http.MethodGet, "/agent-accounts", tag, "List the accounts of the coding agents with their limits, as the hub knows them", http.StatusOK), s.list)
	huma.Register(api, core.Operation("list-agent-limit-days", http.MethodGet, "/agent-limit-days", tag, "Read how much of each limit was used on each day, as far as the hub saw it", http.StatusOK), s.days)
	huma.Register(api, core.Operation("check-agent-accounts", http.MethodPost, "/agent-account-checks", tag, "Ask every connected computer for the limits of its accounts, and list them. No agent does any work for it. A computer asks its agents at most once a minute", http.StatusOK), s.check)
}
