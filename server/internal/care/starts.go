package care

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/care/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/version"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	restartKind    = "restarts"
	restartSubject = "hub"
	restartWindow  = 10 * time.Minute
	restartLimit   = 3
	restartMemory  = time.Hour
	keptStarts     = 100
	endTimeout     = 5 * time.Second
	longestReason  = 300
)

type Start struct {
	service *Service
	id      uuid.UUID
}

func (s *Service) Begin(ctx context.Context) (Start, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Start{}, fmt.Errorf("name a start of the hub: %w", err)
	}
	if err := s.queries.AddStart(ctx, store.AddStartParams{ID: id, Version: version.Current(), StartedAt: s.dependencies.Now()}); err != nil {
		return Start{}, fmt.Errorf("store a start of the hub: %w", err)
	}
	if err := s.queries.ForgetStarts(ctx, keptStarts); err != nil {
		return Start{}, fmt.Errorf("forget old starts of the hub: %w", err)
	}
	return Start{service: s, id: id}, nil
}

func (s Start) End(ctx context.Context, problem error) {
	wasAsked := ctx.Err() != nil
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), endTimeout)
	defer cancel()
	reason := ""
	if problem != nil && !wasAsked {
		reason = brief(problem.Error())
	}
	if err := s.service.queries.EndStart(ctx, store.EndStartParams{ID: s.id, EndedAt: s.service.dependencies.Now(), Reason: reason}); err != nil {
		s.service.dependencies.Logger.Error("store why the hub stops", "error", err)
	}
}

func brief(text string) string {
	letters := []rune(text)
	if len(letters) <= longestReason {
		return text
	}
	return string(letters[:longestReason-1]) + "…"
}

func (s *Service) restartCheck() core.Check {
	return core.Check{Kind: restartKind, Label: wording.Say("The hub stops by itself"), Look: s.lookAtRestarts}
}

func (s *Service) lookAtRestarts(ctx context.Context) ([]core.Finding, error) {
	starts, err := s.queries.ListStarts(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the starts of the hub: %w", err)
	}
	return []core.Finding{aboutRestarts(starts, s.dependencies.Now())}, nil
}

func aboutRestarts(starts []store.HubStart, now time.Time) core.Finding {
	finding := core.Finding{Subject: restartSubject, Sure: true, Urgent: true, Over: wording.Say("The hub has been running for an hour again.")}
	recent := 0
	lastReason := ""
	for index := range len(starts) - 1 {
		start, before := starts[index], starts[index+1]
		isUnplanned := before.EndedAt == nil || before.Reason != ""
		age := now.Sub(start.StartedAt)
		if !isUnplanned || age > restartMemory {
			continue
		}
		finding.Keeps = 1
		if age <= restartWindow {
			recent++
			if lastReason == "" {
				lastReason = before.Reason
			}
		}
	}
	if recent < restartLimit {
		return finding
	}
	finding.Level = 1
	finding.Title = wording.Say("The hub stops again and again")
	finding.Detail = wording.Say("It started %d times in 10 minutes.", recent)
	finding.Action = wording.Say("Look into ~/tsynapse/hub.sh logs. If an update did it, go back with ~/tsynapse/hub.sh back.")
	if lastReason != "" {
		finding.Action = wording.Say("The last reason: %s. %s", lastReason, finding.Action)
	}
	return finding
}
