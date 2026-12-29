package care

import (
	"cmp"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/care/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	enoughLooks = 2
	sameProblem = 24 * time.Hour
)

type place struct {
	kind    string
	subject string
}

type counts struct {
	seen map[place]int
	gone map[place]int
}

func newCounts() counts {
	return counts{seen: map[place]int{}, gone: map[place]int{}}
}

func (c counts) weigh(check core.Check, known map[string]store.Problem, findings []core.Finding, now time.Time) []store.Problem {
	kind := check.Kind
	var changed []store.Problem
	named := map[string]bool{}
	for _, finding := range findings {
		finding.Subject = cmp.Or(finding.Subject, finding.DeviceID)
		named[finding.Subject] = true
		at := place{kind: kind, subject: finding.Subject}
		before, isKnown := known[finding.Subject]
		if !isKnown || before.SolvedAt != nil {
			if c.isThere(at, finding) {
				changed = append(changed, opened(check, before, finding, now))
			}
			continue
		}
		level := max(finding.Level, min(before.Level, finding.Keeps))
		if level > 0 {
			delete(c.gone, at)
			if after := updated(before, finding, level); after != before {
				changed = append(changed, after)
			}
		} else if c.isGone(at) {
			changed = append(changed, closed(before, finding.Over, now))
		}
	}
	for subject, before := range known {
		if named[subject] {
			continue
		}
		at := place{kind: kind, subject: subject}
		delete(c.seen, at)
		if before.SolvedAt == nil && c.isGone(at) {
			changed = append(changed, closed(before, wording.Text{}, now))
		}
	}
	slices.SortFunc(changed, func(a, b store.Problem) int { return cmp.Compare(a.Subject, b.Subject) })
	return changed
}

func (c counts) isThere(at place, finding core.Finding) bool {
	if finding.Level == 0 {
		delete(c.seen, at)
		return false
	}
	c.seen[at]++
	if c.seen[at] < enoughLooks && !finding.Sure {
		return false
	}
	delete(c.seen, at)
	delete(c.gone, at)
	return true
}

func (c counts) isGone(at place) bool {
	c.gone[at]++
	if c.gone[at] < enoughLooks {
		return false
	}
	delete(c.gone, at)
	return true
}

func opened(check core.Check, before store.Problem, finding core.Finding, now time.Time) store.Problem {
	after := worded(store.Problem{Kind: check.Kind, Subject: finding.Subject, Since: now}, finding)
	if isBack(check, before, after, now) {
		after.ToldAt = before.ToldAt
		after.ToldLevel = min(before.ToldLevel, after.Level)
	}
	return after
}

func isBack(check core.Check, before, after store.Problem, now time.Time) bool {
	return !check.AgainEachTime && before.SolvedAt != nil && now.Sub(*before.SolvedAt) < sameProblem && !after.Urgent
}

func updated(before store.Problem, finding core.Finding, level int32) store.Problem {
	after := before
	if finding.Level == level {
		after = worded(before, finding)
	}
	after.Level = level
	after.ToldLevel = min(after.ToldLevel, after.Level)
	return after
}

func worded(problem store.Problem, finding core.Finding) store.Problem {
	problem.DeviceID = finding.DeviceID
	problem.Level = finding.Level
	problem.Urgent = finding.Urgent
	problem.Title, problem.Texts.Title = finding.Title.String(), finding.Title
	problem.Detail, problem.Texts.Detail = finding.Detail.String(), finding.Detail
	problem.Action, problem.Texts.Action = finding.Action.String(), finding.Action
	return problem
}

func closed(before store.Problem, over wording.Text, now time.Time) store.Problem {
	after := before
	after.SolvedAt = &now
	after.Over, after.Texts.Over = over.String(), over
	after.AwaitsEnd = before.AwaitsEnd && !over.IsEmpty()
	return after
}
