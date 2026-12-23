package care

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/care/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	category   = "problems"
	usefulFor  = 3 * 24 * time.Hour
	remindings = 7 * 24 * time.Hour
	overTitle  = "Solved"
)

type story struct {
	problem store.Problem
	isMuted bool
}

func (s *Service) untold(check core.Check, known map[string]store.Problem, isMuted bool) []story {
	now := s.dependencies.Now()
	var news []story
	for _, problem := range known {
		isDue := problem.AwaitsEnd
		if problem.SolvedAt == nil {
			isLate := !check.Once && problem.ToldAt != nil && now.Sub(*problem.ToldAt) >= remindings
			isDue = !isMuted && (problem.Level > problem.ToldLevel || isLate)
		}
		if isDue {
			news = append(news, story{problem: problem, isMuted: isMuted})
		}
	}
	slices.SortFunc(news, func(a, b story) int { return strings.Compare(a.problem.Title, b.problem.Title) })
	return news
}

func (s *Service) tell(ctx context.Context, news []story) error {
	var opened, over []store.Problem
	for _, one := range news {
		switch {
		case one.isMuted:
			if err := s.remember(ctx, []store.Problem{one.problem}); err != nil {
				return err
			}
		case one.problem.SolvedAt != nil:
			over = append(over, one.problem)
		case one.problem.Urgent:
			if err := s.send(ctx, messageAbout(one.problem), one.problem); err != nil {
				return err
			}
		default:
			opened = append(opened, one.problem)
		}
	}
	if err := s.send(ctx, messageAbout(opened...), opened...); err != nil {
		return err
	}
	return s.send(ctx, messageAfter(over...), over...)
}

func (s *Service) send(ctx context.Context, message core.Message, about ...store.Problem) error {
	if len(about) == 0 {
		return nil
	}
	message.Category = category
	message.ExpiresAt = s.dependencies.Now().Add(usefulFor)
	if err := s.dependencies.Push.Send(ctx, message); err != nil {
		return fmt.Errorf("tell the owner about a problem: %w", err)
	}
	return s.remember(ctx, about)
}

func (s *Service) remember(ctx context.Context, told []store.Problem) error {
	now := s.dependencies.Now()
	for _, problem := range told {
		problem.AwaitsEnd = problem.SolvedAt == nil
		if problem.SolvedAt == nil {
			problem.ToldAt = &now
			problem.ToldLevel = problem.Level
		}
		if err := s.queries.StoreProblem(ctx, store.StoreProblemParams(problem)); err != nil {
			return fmt.Errorf("remember that the owner knows about a problem: %w", err)
		}
	}
	return nil
}

func messageAbout(problems ...store.Problem) core.Message {
	switch len(problems) {
	case 0:
		return core.Message{}
	case 1:
		only := problems[0]
		return core.Message{
			Title:  only.Title,
			Body:   strings.TrimSpace(only.Detail + " " + only.Action),
			Key:    keyOf(only),
			Urgent: only.Urgent,
			Data:   dataOf(only),
		}
	}
	var titles []string
	for _, problem := range problems {
		titles = append(titles, problem.Title)
	}
	return core.Message{
		Title: fmt.Sprintf("%d things need attention", len(problems)),
		Body:  strings.Join(titles, "\n"),
		Key:   category,
	}
}

func messageAfter(problems ...store.Problem) core.Message {
	if len(problems) == 0 {
		return core.Message{}
	}
	var lines []string
	for _, problem := range problems {
		lines = append(lines, problem.Over)
	}
	message := core.Message{Title: overTitle, Body: strings.Join(lines, "\n"), Key: category + ":over"}
	if len(problems) == 1 {
		message.Key, message.Data = keyOf(problems[0]), dataOf(problems[0])
	}
	return message
}

func keyOf(problem store.Problem) string {
	return "problem:" + problem.Kind + ":" + problem.Subject
}

func dataOf(problem store.Problem) map[string]string {
	if problem.DeviceID == "" {
		return nil
	}
	return map[string]string{"deviceId": problem.DeviceID}
}
