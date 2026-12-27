package accounts

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/accounts/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const keepsUseFor = 35 * 24 * time.Hour

type AgentLimitDays struct {
	Days  []time.Time     `json:"days" nullable:"false" doc:"When each day began, the oldest first"`
	Items []AgentLimitDay `json:"items" nullable:"false" doc:"A day without an item is one on which the hub saw nothing used"`
}

type AgentLimitDay struct {
	AccountID string    `json:"accountId"`
	Name      string    `json:"name" doc:"Of the limit, as in the list of accounts"`
	Day       time.Time `json:"day" doc:"When the day began"`
	Points    float64   `json:"points" doc:"How many percent of the whole limit were used on that day. A limit of a few hours can begin anew many times, so it can have more than 100"`
}

func (s *Service) days(ctx context.Context, input *core.DaysInput) (*core.Output[AgentLimitDays], error) {
	began, err := input.Began(s.now())
	if err != nil {
		return nil, err
	}
	rows, err := s.queries.SumLimitUse(ctx, store.SumLimitUseParams{Days: began, Since: began[0]})
	if err != nil {
		return nil, fmt.Errorf("sum what was used of the limits: %w", err)
	}
	used := AgentLimitDays{Days: began, Items: make([]AgentLimitDay, 0, len(rows))}
	for _, row := range rows {
		used.Items = append(used.Items, AgentLimitDay{AccountID: row.AccountID, Name: row.Name, Day: began[row.Day-1], Points: row.Points})
	}
	return &core.Output[AgentLimitDays]{Body: used}, nil
}

func addUse(ctx context.Context, queries *store.Queries, told store.SaveAccountParams) error {
	row, err := queries.FindAccountBefore(ctx, store.FindAccountBeforeParams{ID: told.ID, MeasuredAt: told.MeasuredAt})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find what was used before: %w", err)
	}
	before, err := toAccount(row)
	if err != nil {
		return err
	}
	after, err := toAccount(store.AgentAccount(told))
	if err != nil {
		return err
	}
	for _, limit := range after.Limits {
		points := limit.usedSince(before.Limits, told.MeasuredAt)
		if points <= 0 {
			continue
		}
		use := store.AddLimitUseParams{AccountID: told.ID, Name: limit.Name, At: told.MeasuredAt.Truncate(nodelink.TokenSpan), Points: points}
		if err := queries.AddLimitUse(ctx, use); err != nil {
			return fmt.Errorf("add what was used of a limit: %w", err)
		}
	}
	return nil
}

func (l AgentAccountLimit) usedSince(before []AgentAccountLimit, now time.Time) float64 {
	for _, earlier := range before {
		if earlier.Name != l.Name {
			continue
		}
		if earlier.ResetsAt != nil && !earlier.ResetsAt.After(now) {
			return l.Used
		}
		return l.Used - earlier.Used
	}
	return 0
}
