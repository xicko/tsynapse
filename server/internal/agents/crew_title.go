package agents

import (
	"context"
	"fmt"
	"strings"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	titleByNobody  = ""
	titleByPerson  = "person"
	titleByManager = "manager"
	titleByWorker  = "worker"

	workTitleLimit = 80

	errNoWorkNamed = crewRefusalError("Say in a few words what you work on.")
)

var withoutFrames = strings.NewReplacer(`"`, "", "“", "", "”", "", "(", "", ")", "", "@", "")

func writerOfTitle(title, writer string) string {
	switch {
	case shorten.Line(title, titleLimit) == "":
		return titleByNobody
	case writer == "":
		return titleByPerson
	default:
		return writer
	}
}

func calledIn(worker store.AgentSession) string {
	if worker.TitleBy == titleByWorker {
		return `"` + worker.Title + `"`
	}
	return worker.Title
}

func (s *Service) nameWork(ctx context.Context, asking seat, wanted nodelink.CrewWork) (string, error) {
	title := shorten.Line(withoutFrames.Replace(wanted.What), workTitleLimit)
	if title == "" {
		return "", errNoWorkNamed
	}
	if err := s.retitle(ctx, &asking.session, title, titleByWorker); err != nil {
		return "", err
	}
	if asking.session.TitleBy == titleByPerson {
		return "The owner gave you a name, and it stays.", nil
	}
	return "The owner sees now what you work on.", nil
}

func (s *Service) renameWorker(ctx context.Context, worker *store.AgentSession, name string) string {
	title := shorten.Line(name, workTitleLimit)
	if title == "" {
		return ""
	}
	if err := s.retitle(ctx, worker, title, titleByManager); err != nil {
		s.logger.Error("give a worker the name of its new task", "session", worker.ID, "error", err)
		return " Its name could not be changed."
	}
	if worker.TitleBy == titleByPerson {
		return " It keeps its name, because the owner wrote it."
	}
	return ""
}

func (s *Service) retitle(ctx context.Context, worker *store.AgentSession, title, writer string) error {
	changed, err := s.queries.RetitleAgentWorker(ctx, store.RetitleAgentWorkerParams{ID: worker.ID, Title: title, TitleBy: writer})
	if err != nil {
		return fmt.Errorf("change the name of a worker: %w", err)
	}
	current, err := s.find(ctx, worker.ID)
	if err != nil {
		return err
	}
	*worker = current
	if changed > 0 {
		s.events.Publish(events.AgentSessionUpdated, events.AgentSessionData{SessionID: worker.ID.String()})
		poke.Send(s.workMoved)
	}
	return nil
}
