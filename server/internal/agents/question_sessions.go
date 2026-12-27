package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	questionTitleLimit = 80
	untitledQuestion   = "Question"
	questionsListedFor = 7 * 24 * time.Hour
)

var (
	errNoQuestions   = errors.New(core.TooOld(core.ThisComputer, "answer questions"))
	errQuestionAway  = errors.New("this computer is no longer connected, so nobody was asked")
	errQuestionApart = errors.New("a question belongs to no project")
)

func checkTargets(targets []AgentTarget, asManager bool) error {
	for index, target := range targets {
		detail := &huma.ErrorDetail{Location: fmt.Sprintf("body.targets[%d].directory", index), Message: "expected a folder"}
		switch {
		case !target.Question && target.Directory == "":
			return huma.Error422UnprocessableEntity("the folder is missing", detail)
		case target.Question && (target.Directory != "" || target.WorktreeFrom != "" || asManager):
			detail.Message = "expected no folder, no worktree and no manager"
			return huma.Error422UnprocessableEntity("a question works in an empty folder of its own", detail)
		}
	}
	return nil
}

func (s *Service) isAnyQuestionAway(order order) bool {
	return slices.ContainsFunc(order.targets, func(target AgentTarget) bool {
		return target.Question && !s.isLinked(storable(target.NodeID))
	})
}

func (s *Service) questionAway(ctx context.Context, order order) ([]store.AgentSession, error) {
	if order.key == "" {
		return nil, errQuestionAway
	}
	made, err := s.repeated(ctx, order)
	if errors.Is(err, errReused) && len(made) == 0 {
		return nil, errQuestionAway
	}
	return made, err
}

func (o order) titleAt(target AgentTarget) string {
	if target.Question {
		return questionTitle(o.title, o.prompt)
	}
	return titleFor(o.title, target.Provider, target.Directory)
}

func questionTitle(chosen, prompt string) string {
	return cmp.Or(shorten.Line(chosen, titleLimit), shorten.Line(prompt, questionTitleLimit), untitledQuestion)
}

func usualTitle(session store.AgentSession) string {
	if session.IsQuestion {
		return questionTitle("", session.Prompt)
	}
	return titleFor("", session.Provider, session.Directory)
}

func shownDirectory(session store.AgentSession) string {
	if session.IsQuestion {
		return ""
	}
	return session.Directory
}

func (c *change) answersIn(folder string) {
	if c.session.IsQuestion && folder != "" && len(folder) <= folderLimit {
		c.session.Directory = storable(folder)
	}
}

func (s *Service) holdFolderOf(ctx context.Context, session store.AgentSession) (release func(), err error) {
	if session.IsQuestion {
		return func() {}, nil
	}
	return s.holdFolder(ctx, session.NodeID, workFolder(session), session.ID)
}

func (s *Service) archiveQuestions(ctx context.Context) error {
	archived, err := s.queries.ArchiveOldAgentQuestions(ctx, s.now().Add(-questionsListedFor))
	if err != nil {
		return fmt.Errorf("archive old questions: %w", err)
	}
	for _, id := range archived {
		s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: id.String()})
	}
	return nil
}
