package agents

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	handOverOpening = "You take over a task in this folder from another coding agent"

	wordsLookedAt   = 200
	requestsPassed  = 5
	answersPassed   = 3
	filesPassed     = 200
	firstTextLimit  = 20_000
	laterTextLimit  = 4_000
	workedElsewhere = "Another agent worked on this task in the meantime and did not finish it. The files in this folder are different now, so look at them before you go on."
	sharedPrompt    = limitPrompt + " " + workedElsewhere
)

var taskMarks = map[string]string{nodelink.TaskPending: "[ ]", nodelink.TaskWorking: "[~]", nodelink.TaskDone: "[x]"}

func shortHandOver(provider string) string {
	return "Go on with the task of " + nameOf(provider) + ", which stopped at its usage limit."
}

func isHandOver(event nodelink.AgentEvent) bool {
	return event.Kind == kindPrompt && strings.HasPrefix(event.Text, handOverOpening)
}

func (s *Service) handOverText(ctx context.Context, next store.AgentSession) (string, error) {
	if next.HandedFrom == nil {
		return next.Prompt, nil
	}
	before, err := s.find(ctx, *next.HandedFrom)
	if errors.Is(err, errUnknownSession) {
		return next.Prompt, nil
	}
	if err != nil {
		return "", err
	}
	work, err := s.earlierWork(ctx, next, before)
	opening := handOverOpening + ", " + nameOf(before.Provider) + ". It stopped in the middle, because its usage limit is reached. What it did is in the files here, so look at them first and then finish what is open. A program put the rest of this message together from the earlier session."
	return paragraphs(append([]string{opening}, work...)...), err
}

func (s *Service) earlierWork(ctx context.Context, next, before store.AgentSession) ([]string, error) {
	words, err := s.queries.ListAgentWords(ctx, store.ListAgentWordsParams{SessionID: before.ID, Before: math.MaxInt64, RowLimit: wordsLookedAt})
	if err != nil {
		return nil, fmt.Errorf("read what an agent was told and answered: %w", err)
	}
	slices.Reverse(words)
	name := nameOf(before.Provider)
	changed, _ := s.changesOf(ctx, before)
	return []string{
		s.firstPrompt(ctx, next, before),
		section("What the owner wrote later", strings.Join(lastWords(words, kindPrompt, requestsPassed), "\n\n")),
		section("What the manager of the project, another agent, wrote later", strings.Join(lastWords(words, managerPrompt, requestsPassed), "\n\n")),
		section("The last answers of "+name, strings.Join(lastWords(words, "message", answersPassed), "\n\n")),
		section("The goal that the owner set", goalLines(before)),
		section("The list of tasks of "+name, taskLines(keptTasks(before))),
		section("Files that changed since "+name+" began", fileLines(changed)),
	}, nil
}

func paragraphs(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(part string) bool { return part == "" }), "\n\n")
}

func section(title, text string) string {
	if strings.TrimSpace(text) == "" {
		return ""
	}
	return "# " + title + "\n\n" + text
}

func (s *Service) firstPrompt(ctx context.Context, next, before store.AgentSession) string {
	first := before
	if next.ChainID != nil && *next.ChainID != before.ID {
		if origin, err := s.find(ctx, *next.ChainID); err == nil {
			first = origin
		}
	}
	prompt, err := s.promptLeft(ctx, first)
	if err != nil {
		s.logger.Error("read the first message that an agent still knows", "session", first.ID, "error", err)
	}
	asked := "What the owner asked for first"
	if crewSender(prompt) != "" {
		asked = "What the manager of the project, another agent, asked for first"
	}
	return section(asked, shorten.Counted(prompt, firstTextLimit))
}

func (s *Service) promptLeft(ctx context.Context, session store.AgentSession) (string, error) {
	if len(session.Rewound) == 0 || session.RemovedThrough > 0 {
		return session.Prompt, nil
	}
	left, err := s.queries.GetFirstAgentPrompt(ctx, session.ID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return session.Prompt, fmt.Errorf("read the first message that is left: %w", err)
	}
	return left, nil
}

func writerOf(said store.ListAgentWordsRow) string {
	switch said.Detail {
	case automaticPrompt, handOverPrompt, managerPrompt, crewPrompt:
		return said.Detail
	default:
		return said.Kind
	}
}

func lastWords(words []store.ListAgentWordsRow, writer string, count int) []string {
	var found []string
	for index, said := range words {
		isFirst := said.Kind == kindPrompt && index == 0
		if writerOf(said) != writer || isFirst || strings.TrimSpace(said.Body) == "" {
			continue
		}
		found = append(found, shorten.Counted(said.Body, laterTextLimit))
	}
	return found[max(0, len(found)-count):]
}

func taskLines(tasks []nodelink.AgentTask) string {
	lines := make([]string, 0, len(tasks))
	for _, task := range tasks {
		lines = append(lines, "- "+taskMarks[task.State]+" "+task.Text)
	}
	return strings.Join(lines, "\n")
}

func (s *Service) changesOf(ctx context.Context, session store.AgentSession) (found nodelink.AgentChanges, isKnown bool) {
	err := s.call(ctx, changesTimeout, session.NodeID, nodelink.MethodAgentChanges, nodelink.AgentChangesAsk{SessionID: session.ID.String()}, &found)
	if err != nil {
		s.logger.Info("the next agent does not hear which files changed", "session", session.ID, "error", err)
	}
	return found, err == nil
}

func fileLines(found nodelink.AgentChanges) string {
	lines := make([]string, 0, len(found.Files))
	for _, file := range found.Files[:min(len(found.Files), filesPassed)] {
		lines = append(lines, "- "+shorten.Line(file.Path, detailLimit))
	}
	if left := int64(len(found.Files)-len(lines)) + found.Unlisted; left > 0 {
		lines = append(lines, fmt.Sprintf("- and %d more", left))
	}
	return strings.Join(lines, "\n")
}

func (s *Service) firstRequest(ctx context.Context, session store.AgentSession) (request, error) {
	asked := request{text: session.Prompt, attachments: append([]uuid.UUID{}, session.Attachments...)}
	var err error
	switch session.BegunBy {
	case begunByHandOver:
		asked.text, err = s.handOverText(ctx, session)
	case begunByOpinion:
		asked.text, err = s.opinionRequest(ctx, session)
	}
	return asked, err
}
