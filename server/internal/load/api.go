package load

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "agents"

type AgentLoadList struct {
	Items    []ComputerLoad        `json:"items" nullable:"false" doc:"The connected computers that offer agents and answered"`
	Problems []ComputerLoadProblem `json:"problems" nullable:"false" doc:"The connected computers that did not"`
}

type ComputerLoad struct {
	NodeID     string        `json:"nodeId"`
	MeasuredAt time.Time     `json:"measuredAt"`
	Seconds    float64       `json:"seconds" doc:"How long the time is that the shares of the processor are the mean of. It ends at measuredAt"`
	Processor  ProcessorLoad `json:"processor"`
	Memory     MemoryLoad    `json:"memory"`
	Sessions   []SessionLoad `json:"sessions" nullable:"false" doc:"The agent sessions whose program runs there"`
	Limit      *HeldLimit    `json:"limit,omitempty" doc:"What holds there now. Missing when that computer does not limit agents"`
	Heavy      []HeavyWork   `json:"heavy,omitempty" nullable:"false" doc:"The queue of heavy commands of that computer in its order. More than one runs only where that computer is set to allow it. Missing when it is empty"`
}

type HeavyWork struct {
	SessionID string    `json:"sessionId,omitempty" format:"uuid" doc:"Missing when somebody started it outside of a session"`
	Command   string    `json:"command" doc:"The first words of it"`
	State     string    `json:"state" enum:"running,waiting"`
	Since     time.Time `json:"since" doc:"When it began to run or to wait"`
}

type HeldLimit struct {
	Percent     int    `json:"percent" doc:"What all agents of the computer may take together of its processors. 100 is no limit, at 0 they are paused"`
	Automatic   bool   `json:"automatic" doc:"True when nobody chose it, so the computer did"`
	InUse       bool   `json:"inUse" doc:"True when an automatic limit leaves room for the person who uses the computer now"`
	Approximate bool   `json:"approximate" doc:"True when the system has no exact limit, so agents work in short turns"`
	Problem     string `json:"problem,omitempty" doc:"Why the limit does not hold" translate:"yes"`
}

type AgentLoadLimit struct {
	NodeID    string    `json:"nodeId"`
	Percent   *int32    `json:"percent,omitempty" doc:"Missing when the computer chooses by itself"`
	ChangedAt time.Time `json:"changedAt"`

	PausedAt      *time.Time `json:"pausedAt,omitempty" doc:"Since when it is 0 because all agents were paused at once. Missing when it was chosen for this computer alone"`
	FormerPercent *int32     `json:"formerPercent,omitempty" doc:"What it goes back to when all agents go on. Missing when it was not paused with the others, or when the computer chose by itself"`
}

type AgentLoadLimitList struct {
	Items []AgentLoadLimit `json:"items" nullable:"false" doc:"The computers for which somebody chose a limit"`
}

type ChangedAgentLoadLimit struct {
	AgentLoadLimit
	Holds   bool   `json:"holds" doc:"True when the computer took it at once. Otherwise it holds as soon as the computer connects"`
	Problem string `json:"problem,omitempty" doc:"Why the computer did not take it" translate:"yes"`
}

type limitInput struct {
	NodeID string `path:"nodeId" maxLength:"200"`
	Body   struct {
		Percent *int32 `json:"percent,omitempty" minimum:"0" maximum:"100" doc:"Without it the computer chooses by itself"`
	}
}

type ProcessorLoad struct {
	Count  int     `json:"count" doc:"How many threads the processors run at once, as the system counts them"`
	Agents float64 `json:"agents" doc:"In percent of the whole computer: 100 is every processor at work"`
	Others float64 `json:"others" doc:"What everything else takes, in percent of the whole computer"`
}

type MemoryLoad struct {
	Total  int64 `json:"total" doc:"In bytes, like the other two"`
	Agents int64 `json:"agents" doc:"Only what belongs to the agents alone, not what they share with other programs"`
	Others int64 `json:"others" doc:"What everything else holds, without what the system can give back at once"`
}

type SessionLoad struct {
	SessionID string  `json:"sessionId" format:"uuid"`
	Processor float64 `json:"processor" doc:"In percent of the whole computer, with everything that the agent started"`
	Memory    int64   `json:"memory" doc:"In bytes, with everything that the agent started"`
	Processes int     `json:"processes"`
	ProjectID string  `json:"projectId,omitempty" format:"uuid" doc:"The project of the session. Missing when the hub does not know the session"`
}

type ComputerLoadProblem struct {
	NodeID   string `json:"nodeId"`
	Message  string `json:"message" translate:"yes"`
	Outdated bool   `json:"outdated,omitempty" doc:"True when tsynapse on that computer is too old to measure"`
}

type loadInput struct {
	NodeID string `query:"nodeId" maxLength:"200" doc:"Ask only this computer"`
}

type ChangedAgentLoadLimitList struct {
	Items []ChangedAgentLoadLimit `json:"items" nullable:"false" doc:"The computers whose limit changed"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("get-agent-load", http.MethodGet, "/agent-load", tag, "Ask the connected computers what their agents take of the processor and the memory now", http.StatusOK), s.read)
	huma.Register(api, core.Operation("list-agent-load-limits", http.MethodGet, "/agent-load-limits", tag, "List how much agents may take of each computer", http.StatusOK), s.listLimits)
	huma.Register(api, core.Operation("set-agent-load-limit", http.MethodPut, "/agent-load-limits/{nodeId}", tag, "Choose how much all agents of a computer may take of its processors together", http.StatusOK), s.setLimit)
	huma.Register(api, core.Operation("pause-all-agents", http.MethodPut, "/agent-pause", tag, "Pause the agents of every computer. Nothing is ended, and a computer that was paused before stays as it is", http.StatusOK), s.pauseAll)
	huma.Register(api, core.Operation("resume-all-agents", http.MethodDelete, "/agent-pause", tag, "Let the agents go on that were paused together, each computer with the limit it had before", http.StatusOK), s.resumeAll)
}
