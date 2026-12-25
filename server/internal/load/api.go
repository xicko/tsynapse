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
}

type ComputerLoadProblem struct {
	NodeID   string `json:"nodeId"`
	Message  string `json:"message"`
	Outdated bool   `json:"outdated,omitempty" doc:"True when tsynapse on that computer is too old to measure"`
}

type loadInput struct {
	NodeID string `query:"nodeId" maxLength:"200" doc:"Ask only this computer"`
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("get-agent-load", http.MethodGet, "/agent-load", tag, "Ask the connected computers what their agents take of the processor and the memory now", http.StatusOK), s.read)
}
