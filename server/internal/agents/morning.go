package agents

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	morningTitle    = "While you were away"
	morningKey      = "morning"
	morningCategory = "morning"
	morningInterval = 30 * time.Second
	morningLateness = 3 * time.Hour
	morningUseful   = 12 * time.Hour
	eveningBegins   = 18
	mostAtMorning   = 200
)

type AgentMorning struct {
	Since    time.Time      `json:"since" doc:"18:00 of the day before, in the time zone of the phone"`
	Finished int64          `json:"finished" doc:"How many tasks are done. Sessions that handed a task over count as one"`
	Failed   int64          `json:"failed"`
	Waiting  int64          `json:"waiting" doc:"The agents that wait for an answer, or stopped because nobody gave one"`
	Working  int64          `json:"working" doc:"The agents that are not done yet"`
	Items    []AgentSession `json:"items" nullable:"false" doc:"What a schedule, a hand-over, a restart or the reset of a usage limit started or continued, the last changed first"`
}

type ending int

const (
	unanswered ending = iota
	unfinished
	finished
	broken
	ended
)

type night struct {
	since    time.Time
	sessions []store.AgentSession
	finished int64
	failed   int64
	waiting  int64
	working  int64
	hasNews  bool
}

func (s *Service) registerMorning(api huma.API) {
	huma.Register(api, core.Operation("get-agent-morning", http.MethodGet, "/agent-morning", tag, "Tell what agents did by themselves since the evening before", http.StatusOK), s.getMorning)
}

func (s *Service) getMorning(ctx context.Context, _ *core.Empty) (*core.Output[AgentMorning], error) {
	zone, _, err := s.morningSettings(ctx)
	if err != nil {
		return nil, err
	}
	past, err := s.nightBefore(ctx, s.now().In(zone))
	if err != nil {
		return nil, err
	}
	known, err := s.describeSessions(ctx, past.sessions...)
	if err != nil {
		return nil, err
	}
	told := AgentMorning{
		Since: past.since.UTC(), Finished: past.finished, Failed: past.failed, Waiting: past.waiting, Working: past.working,
		Items: make([]AgentSession, 0, len(past.sessions)),
	}
	for _, session := range past.sessions {
		told.Items = append(told.Items, known.listed(session))
	}
	return &core.Output[AgentMorning]{Body: told}, nil
}

func (s *Service) morningSettings(ctx context.Context) (zone *time.Location, at string, err error) {
	settings, err := s.settings.Current(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("read when the morning is: %w", err)
	}
	if settings.TimeZone == "" {
		return time.UTC, "", nil
	}
	zone, err = time.LoadLocation(settings.TimeZone)
	if err != nil {
		return nil, "", fmt.Errorf("load the time zone of the owner: %w", err)
	}
	return zone, settings.MorningAt, nil
}

func (s *Service) nightBefore(ctx context.Context, now time.Time) (night, error) {
	year, month, day := now.Date()
	past := night{since: time.Date(year, month, day-1, eveningBegins, 0, 0, 0, now.Location())}
	sessions, err := s.queries.ListAgentSessionsThatRanByThemselves(ctx, store.ListAgentSessionsThatRanByThemselvesParams{Since: past.since, LimitNote: limitNote, RowLimit: mostAtMorning})
	if err != nil {
		return night{}, fmt.Errorf("list what agents did by themselves: %w", err)
	}
	past.sessions = sessions
	tasks := map[uuid.UUID]ending{}
	for _, session := range sessions {
		past.hasNews = past.hasNews || session.LastSequence > session.SeenThrough
		task, how := session.ID, endingOf(session)
		if session.ChainID != nil {
			task = *session.ChainID
		}
		if known, isKnown := tasks[task]; !isKnown || how < known {
			tasks[task] = how
		}
	}
	for _, how := range tasks {
		switch how {
		case unanswered:
			past.waiting++
		case unfinished:
			past.working++
		case finished:
			past.finished++
		case broken:
			past.failed++
		case ended:
		}
	}
	return past, nil
}

func endingOf(session store.AgentSession) ending {
	switch {
	case session.State == stateWaiting || session.Unanswered != "":
		return unanswered
	case !isTurnOver(session):
		return unfinished
	case session.State == stateIdle:
		return finished
	case session.State == stateFailed:
		return broken
	default:
		return ended
	}
}

func (n *night) words() string {
	var parts []string
	for _, part := range []struct {
		count     int64
		one, many string
	}{
		{n.finished, "finished", "finished"},
		{n.failed, "failed", "failed"},
		{n.waiting, "waits for your answer", "wait for your answer"},
		{n.working, "still works", "still work"},
	} {
		if part.count == 0 {
			continue
		}
		verb, noun := part.many, ""
		if len(parts) == 0 {
			noun = "agents "
		}
		if part.count == 1 {
			verb, noun = part.one, strings.Replace(noun, "agents", "agent", 1)
		}
		parts = append(parts, fmt.Sprintf("%d %s%s", part.count, noun, verb))
	}
	return strings.Join(parts, ", ")
}

func (s *Service) watchMornings(ctx context.Context) {
	ticker := time.NewTicker(morningInterval)
	defer ticker.Stop()
	for {
		if err := s.tellMorning(ctx); err != nil && !errors.Is(err, context.Canceled) {
			s.logger.Error("tell what agents did by themselves", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) tellMorning(ctx context.Context) error {
	zone, at, err := s.morningSettings(ctx)
	if err != nil || at == "" {
		return err
	}
	now := s.now().In(zone)
	clock, err := time.Parse("15:04", at)
	if err != nil {
		return fmt.Errorf("read the time of the morning: %w", err)
	}
	year, month, day := now.Date()
	due := time.Date(year, month, day, clock.Hour(), clock.Minute(), 0, 0, zone)
	if now.Before(due) || now.Sub(due) > morningLateness {
		return nil
	}
	begun, err := s.queries.BeginAgentMorning(ctx, now.Format(time.DateOnly))
	if err != nil {
		return fmt.Errorf("note that the morning was told: %w", err)
	}
	if begun == 0 {
		return nil
	}
	past, err := s.nightBefore(ctx, now)
	if err != nil {
		return err
	}
	if body := past.words(); past.hasNews && body != "" {
		err = s.push.Send(ctx, core.Message{
			Title: wording.AsIs(morningTitle), Body: wording.AsIs(body), Category: morningCategory, Key: morningKey, ExpiresAt: now.Add(morningUseful).UTC(), OnlyPushed: true,
		})
	}
	if err != nil {
		return fmt.Errorf("push what agents did by themselves: %w", err)
	}
	return nil
}
