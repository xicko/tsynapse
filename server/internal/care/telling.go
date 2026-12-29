package care

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/care/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	usefulFor  = 3 * 24 * time.Hour
	remindings = 7 * 24 * time.Hour
	allKey     = "problems"
)

type story struct {
	problem       store.Problem
	isMuted       bool
	onlyElsewhere bool
}

type outcome struct {
	news  []story
	ended []string
	open  int
}

func countOpen(known map[string]store.Problem) int {
	var open int
	for _, problem := range known {
		if problem.SolvedAt == nil {
			open++
		}
	}
	return open
}

func (o *outcome) add(before, after store.Problem) (isNew bool) {
	wasOpen := before.Kind != "" && before.SolvedAt == nil
	switch isOpen := after.SolvedAt == nil; {
	case isOpen && !wasOpen:
		o.open++
		return true
	case wasOpen && !isOpen:
		o.open--
		o.ended = append(o.ended, keyOf(after))
	}
	return false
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
			news = append(news, story{problem: problem, isMuted: isMuted, onlyElsewhere: check.OnlyElsewhere})
		}
	}
	slices.SortFunc(news, func(a, b story) int { return strings.Compare(a.problem.Title, b.problem.Title) })
	return news
}

func (s *Service) tell(ctx context.Context, after outcome) error {
	var opened, over []store.Problem
	var notOn string
	for _, one := range after.news {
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
			if one.onlyElsewhere {
				notOn = one.problem.DeviceID
			}
		}
	}
	message := messageAbout(opened...)
	if len(opened) == 1 {
		message.ExcludeDeviceID = notOn
	}
	if err := s.send(ctx, message, opened...); err != nil {
		return err
	}
	ending := messageAfter(over...)
	s.takeBack(after, ending.Key)
	return s.send(ctx, ending, over...)
}

func (s *Service) takeBack(after outcome, replacedBy string) {
	outdated := slices.DeleteFunc(after.ended, func(key string) bool { return key == replacedBy })
	if len(after.ended) > 0 && after.open == 0 {
		outdated = append(outdated, allKey)
	}
	if len(outdated) > 0 {
		s.dependencies.Push.Withdraw(outdated...)
	}
}

func (s *Service) send(ctx context.Context, message core.Message, about ...store.Problem) error {
	if len(about) == 0 {
		return nil
	}
	message.Category = core.CategoryProblems
	message.OnlyPushed = true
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
		texts := textsOf(only)
		return core.Message{
			Title:  texts.Title,
			Body:   cmp.Or(texts.Action, texts.Detail),
			Key:    keyOf(only),
			Urgent: only.Urgent,
			Data:   dataOf(only),
		}
	}
	var titles []wording.Text
	for _, problem := range problems {
		titles = append(titles, textsOf(problem).Title)
	}
	return core.Message{
		Title: wording.Say("%d things need attention", len(problems)),
		Body:  wording.Join(titles, "\n"),
		Key:   allKey,
	}
}

func messageAfter(problems ...store.Problem) core.Message {
	if len(problems) == 0 {
		return core.Message{}
	}
	var lines []wording.Text
	for _, problem := range problems {
		lines = append(lines, textsOf(problem).Over)
	}
	message := core.Message{Title: wording.Say("Solved"), Body: wording.Join(lines, "\n"), Key: allKey + ":over"}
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
