package agents

import (
	"context"
	"fmt"
	"time"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

type AgentTokenDays struct {
	Days  []time.Time     `json:"days" nullable:"false" doc:"When each day began, the oldest first"`
	Items []AgentTokenDay `json:"items" nullable:"false" doc:"A project has no item for a day on which its agents used nothing. What a deleted session used is not here any more"`
}

type AgentTokenDay struct {
	Day       time.Time   `json:"day" doc:"When the day began"`
	ProjectID string      `json:"projectId,omitempty" doc:"Missing for the sessions without a project"`
	Tokens    AgentTokens `json:"tokens"`
}

func (s *Service) tokenDays(ctx context.Context, input *core.DaysInput) (*core.Output[AgentTokenDays], error) {
	began, err := input.Began(s.now())
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.SumTokensOfAgentDays(ctx, store.SumTokensOfAgentDaysParams{Days: began, Since: began[0]})
	if err != nil {
		return nil, fmt.Errorf("sum the tokens of each day: %w", err)
	}
	used := AgentTokenDays{Days: began, Items: make([]AgentTokenDay, 0, len(rows))}
	for _, row := range rows {
		item := AgentTokenDay{Day: began[row.Day-1], Tokens: AgentTokens{Input: row.Input, CacheWrite: row.CacheWrite, CacheRead: row.CacheRead, Output: row.Output}}
		if row.ProjectID != nil {
			item.ProjectID = row.ProjectID.String()
		}
		used.Items = append(used.Items, item)
	}
	return &core.Output[AgentTokenDays]{Body: used}, nil
}
