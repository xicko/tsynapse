package agents

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	looksSoon   = time.Minute
	looksLater  = 5 * time.Minute
	settlesFor  = time.Minute
	waitsAtMost = 14 * 24 * time.Hour
)

var loginGone = wording.Say("the login that turned it on may no longer use this hub")

type pullKept struct {
	projectID uuid.UUID
	number    int64
	title     string
	nodeID    string
	login     string
	seenAt    time.Time
	movedAt   time.Time
}

func nudge(moved chan struct{}) {
	select {
	case moved <- struct{}{}:
	default:
	}
}

func (s *Service) keepCaring(ctx context.Context, what string, moved <-chan struct{}, look func(ctx context.Context) (next time.Duration, isAny bool, err error)) {
	for {
		next, isAny, err := look(ctx)
		if err != nil && ctx.Err() == nil {
			s.logger.Error(what, "error", err)
			next, isAny = looksSoon, true
		}
		var due <-chan time.Time
		if isAny {
			due = time.After(max(next, time.Second))
		}
		select {
		case <-ctx.Done():
			return
		case <-due:
		case <-moved:
		}
	}
}

func careForDue[Row any](ctx context.Context, now func() time.Time, list func(ctx context.Context) ([]Row, error), dueAt func(row Row) time.Time, care func(ctx context.Context, row Row) error) (next time.Duration, isAny bool, err error) {
	rows, err := list(ctx)
	if err != nil {
		return 0, false, fmt.Errorf("list the pull requests to look after: %w", err)
	}
	var failures []error
	for _, row := range rows {
		if now().Before(dueAt(row)) {
			break
		}
		failures = append(failures, care(ctx, row))
	}
	if err := errors.Join(failures...); err != nil {
		return 0, false, err
	}
	rows, err = list(ctx)
	if err != nil || len(rows) == 0 {
		return 0, false, err
	}
	return dueAt(rows[0]).Sub(now()), true, nil
}

func (s *Service) whyLeft(ctx context.Context, kept pullKept) wording.Text {
	switch {
	case s.now().Sub(kept.seenAt) >= waitsAtMost:
		return wording.Say("%s could not look at it for %d days", s.computerInWords(ctx, kept.nodeID), daysOf(waitsAtMost))
	case !s.mayUse(identity.Caller{Login: kept.login}):
		return loginGone
	default:
		return wording.Text{}
	}
}

func (s *Service) isStill(found *nodelink.AgentWholePullRequest, kept pullKept) bool {
	return s.now().Sub(latest(found.ChangedAt, kept.movedAt)) >= waitsAtMost
}

func nothingMoved() wording.Text {
	return wording.Say("nothing happened for %d days", daysOf(waitsAtMost))
}

func daysOf(span time.Duration) int {
	return int(span.Hours() / 24)
}

func latest(one, other time.Time) time.Time {
	if one.After(other) {
		return one
	}
	return other
}

func (s *Service) pushPull(ctx context.Context, kept pullKept, body wording.Text) error {
	project, err := s.queries.GetAgentProject(ctx, kept.projectID)
	if err != nil {
		return fmt.Errorf("read the project of a pull request: %w", err)
	}
	number := strconv.FormatInt(kept.number, 10)
	err = s.push.Send(ctx, core.Message{
		Title:      wording.AsIs(shorten.Line(fmt.Sprintf("%s: #%s %s", projectName(project), number, kept.title), pushLimit)),
		Body:       inOneMessage(body),
		Category:   core.CategoryAgents,
		Key:        "pull:" + kept.projectID.String() + "#" + number,
		OnlyPushed: true,
		Data:       map[string]string{"projectId": kept.projectID.String(), "pullRequest": number},
	})
	if err != nil {
		return fmt.Errorf("tell the end of a pull request: %w", err)
	}
	return nil
}
