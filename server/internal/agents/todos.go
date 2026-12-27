package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	todoOpen     = "open"
	todoAnswered = "answered"
	todoDone     = "done"

	todoLimit         = 300
	todoChoiceLimit   = 100
	todoChoicesAtMost = 6
	openTodosAtMost   = 20
	todosToldAtMost   = 100
	settledTodosTold  = 24 * time.Hour
)

const (
	errReaderLeaves    = crewRefusalError("A session that may only read leaves nothing for the owner here. Say it in your answer.")
	errNoTodoKind      = crewRefusalError("The kind is question, try or do.")
	errNoTodoText      = crewRefusalError("Say in one sentence what you leave for the owner.")
	errLongTodo        = crewRefusalError("This is too long for the list. Write one sentence of at most 300 characters. The owner finds the rest in your answer.")
	errOnlyQuestions   = crewRefusalError("Only a question has choices.")
	errTodoChoices     = crewRefusalError("Give 2 to 6 different choices of at most 100 characters, or none.")
	errManyTodos       = crewRefusalError("20 entries of this session are open, and more would bury the others. Join or take away some with replace_left_for_owner.")
	errNoTodoNamed     = crewRefusalError("Name the entries, as list_left_for_owner gives them.")
	errNoSuchTodo      = crewRefusalError("One of these entries is not open any more, or not yours. Look at list_left_for_owner.")
	errSeveralTodos    = crewRefusalError("Several entries fit one of these ids. Give more of it.")
	errDifferentTodos  = crewRefusalError("These entries are of different kinds. Say which kind the new one is.")
	nothingLeftForUser = "Nothing is left for the owner."
)

type writtenTodo struct {
	kind    string
	text    string
	choices []string
	goesOn  bool
}

func todoFrom(wanted nodelink.LeftForOwner) (writtenTodo, error) {
	if !slices.Contains([]string{nodelink.LeftQuestion, nodelink.LeftToTry, nodelink.LeftToDo}, wanted.Kind) {
		return writtenTodo{}, errNoTodoKind
	}
	written := writtenTodo{kind: wanted.Kind, text: shorten.Line(wanted.Text, todoLimit+1), choices: []string{}}
	switch {
	case written.text == "":
		return writtenTodo{}, errNoTodoText
	case utf8.RuneCountInString(written.text) > todoLimit:
		return writtenTodo{}, errLongTodo
	case wanted.Kind != nodelink.LeftQuestion && len(wanted.Choices) > 0:
		return writtenTodo{}, errOnlyQuestions
	case len(wanted.Choices) == 1 || len(wanted.Choices) > todoChoicesAtMost:
		return writtenTodo{}, errTodoChoices
	}
	written.goesOn = wanted.GoesOn && wanted.Kind != nodelink.LeftQuestion
	for _, choice := range wanted.Choices {
		choice = shorten.Line(choice, todoChoiceLimit+1)
		if choice == "" || utf8.RuneCountInString(choice) > todoChoiceLimit || slices.Contains(written.choices, choice) {
			return writtenTodo{}, errTodoChoices
		}
		written.choices = append(written.choices, choice)
	}
	return written, nil
}

func (s *Service) leaveForOwner(ctx context.Context, asking seat, wanted nodelink.LeftForOwner) (string, error) {
	if asking.session.ApprovalPolicy == readOnlyPolicy {
		return "", errReaderLeaves
	}
	written, err := todoFrom(wanted)
	if err != nil {
		return "", err
	}
	said := ""
	err = s.locked(ctx, asking.session.ID, func(ctx context.Context, queries *store.Queries, session store.AgentSession) error {
		open, err := queries.ListOpenAgentTodos(ctx, session.ID)
		if err != nil {
			return fmt.Errorf("list what a session left for the owner: %w", err)
		}
		for _, earlier := range open {
			if strings.EqualFold(earlier.Body, written.text) {
				said = "This is in the list already, as " + todoHandle(earlier) + "."
				return nil
			}
		}
		if len(open) >= openTodosAtMost {
			return errManyTodos
		}
		todo, err := written.create(ctx, queries, session, s.now())
		if err != nil {
			return err
		}
		said = fmt.Sprintf("The owner finds it in the list, as %s. Open entries of this session: %d.", todoHandle(todo), len(open)+1)
		return nil
	})
	if err != nil {
		return "", err
	}
	s.announceTodos(asking.session.ID)
	return said, nil
}

func (w writtenTodo) create(ctx context.Context, queries *store.Queries, session store.AgentSession, now time.Time) (store.AgentTodo, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return store.AgentTodo{}, fmt.Errorf("name what is left for the owner: %w", err)
	}
	todo, err := queries.CreateAgentTodo(ctx, store.CreateAgentTodoParams{
		ID: id, SessionID: session.ID, Kind: w.kind, Body: w.text, Choices: w.choices, GoesOn: w.goesOn, Sequence: session.LastSequence, CreatedAt: now,
	})
	if err != nil {
		return store.AgentTodo{}, fmt.Errorf("keep what is left for the owner: %w", err)
	}
	return todo, nil
}

func (s *Service) todosInReach(ctx context.Context, queries *store.Queries, asking seat) ([]store.AgentTodo, error) {
	reach := store.ListAgentTodosInReachParams{SessionID: asking.session.ID, ChainID: asking.session.ChainID, SettledAfter: s.now().Add(-settledTodosTold)}
	if asking.role == nodelink.CrewManager {
		reach.ProjectID = &asking.project.ID
	}
	todos, err := queries.ListAgentTodosInReach(ctx, reach)
	if err != nil {
		return nil, fmt.Errorf("list what is left for the owner: %w", err)
	}
	return todos, nil
}

func (s *Service) listLeftForOwner(ctx context.Context, asking seat, _ struct{}) (string, error) {
	todos, err := s.todosInReach(ctx, s.queries, asking)
	if err != nil {
		return "", err
	}
	if len(todos) == 0 {
		return nothingLeftForUser, nil
	}
	ids := make([]uuid.UUID, 0, len(todos))
	for _, todo := range todos {
		ids = append(ids, todo.SessionID)
	}
	sessions, err := s.queries.ListNamedAgentSessions(ctx, ids)
	if err != nil {
		return "", fmt.Errorf("list who left something for the owner: %w", err)
	}
	authors := map[uuid.UUID]string{}
	for _, session := range sessions {
		authors[session.ID] = "from " + calledIn(session) + " (" + handleOf(session) + ")"
	}
	authors[asking.session.ID] = "from you"
	open, settled := []string{"Open:"}, []string{"Settled by the owner within the last day:"}
	for _, todo := range todos[max(0, len(todos)-todosToldAtMost):] {
		line := s.todoLine(todo, authors[todo.SessionID])
		if todo.Status == todoOpen {
			open = append(open, line)
		} else {
			settled = append(settled, line)
		}
	}
	var parts []string
	for _, group := range [][]string{open, settled} {
		if len(group) > 1 {
			parts = append(parts, group...)
		}
	}
	return strings.Join(parts, "\n\n"), nil
}

func (s *Service) todoLine(todo store.AgentTodo, author string) string {
	line := fmt.Sprintf("%s, %s, %s, %s ago", todoHandle(todo), todo.Kind, author, roughly(s.now().Sub(todo.CreatedAt)))
	text := todo.Body
	if len(todo.Choices) > 0 {
		text += "\nChoices: " + strings.Join(todo.Choices, " / ")
	}
	switch todo.Status {
	case todoAnswered:
		return line + ":\n\n" + quoted(text) + "\n\nThe owner answered:\n\n" + quoted(todo.Answer)
	case todoDone:
		return line + ", done:\n\n" + quoted(text)
	default:
		return line + ":\n\n" + quoted(text)
	}
}

func (s *Service) replaceLeftForOwner(ctx context.Context, asking seat, wanted nodelink.LeftChange) (string, error) {
	if asking.session.ApprovalPolicy == readOnlyPolicy {
		return "", errReaderLeaves
	}
	said, touched := "", []uuid.UUID{asking.session.ID}
	err := s.locked(ctx, asking.session.ID, func(ctx context.Context, queries *store.Queries, session store.AgentSession) error {
		named, err := s.todosNamed(ctx, queries, asking, wanted.Entries)
		if err != nil {
			return err
		}
		for _, todo := range named {
			touched = append(touched, todo.SessionID)
		}
		if strings.TrimSpace(wanted.Text) == "" {
			said = "The owner does not see it any more."
			return takeAway(ctx, queries, named)
		}
		written, err := rewritten(named, wanted)
		if err != nil {
			return err
		}
		if len(named) == 1 {
			said = "The entry " + todoHandle(named[0]) + " has the new words."
			return written.reword(ctx, queries, named[0])
		}
		if err := takeAway(ctx, queries, named); err != nil {
			return err
		}
		joined, err := written.create(ctx, queries, session, s.now())
		said = fmt.Sprintf("One entry took the place of %d, as %s. Its answer comes to you.", len(named), todoHandle(joined))
		return err
	})
	if err != nil {
		return "", err
	}
	s.announceTodos(touched...)
	return said, nil
}

func (s *Service) todosNamed(ctx context.Context, queries *store.Queries, asking seat, names []string) ([]store.AgentTodo, error) {
	todos, err := s.todosInReach(ctx, queries, asking)
	if err != nil {
		return nil, err
	}
	var named []store.AgentTodo
	for _, name := range names {
		name = strings.ToLower(strings.TrimSpace(name))
		if len(name) < shortestHandle {
			return nil, errNoTodoNamed
		}
		found := slices.DeleteFunc(slices.Clone(todos), func(todo store.AgentTodo) bool {
			return todo.Status != todoOpen || !strings.HasSuffix(todo.ID.String(), name)
		})
		switch {
		case len(found) == 0:
			return nil, errNoSuchTodo
		case len(found) > 1:
			return nil, errSeveralTodos
		case !slices.ContainsFunc(named, func(todo store.AgentTodo) bool { return todo.ID == found[0].ID }):
			named = append(named, found[0])
		}
	}
	if len(named) == 0 {
		return nil, errNoTodoNamed
	}
	return named, nil
}

func rewritten(named []store.AgentTodo, wanted nodelink.LeftChange) (writtenTodo, error) {
	entry := nodelink.LeftForOwner{Kind: wanted.Kind, Text: wanted.Text, Choices: wanted.Choices}
	if entry.Kind == "" {
		entry.Kind = named[0].Kind
		if slices.ContainsFunc(named, func(todo store.AgentTodo) bool { return todo.Kind != entry.Kind }) {
			return writtenTodo{}, errDifferentTodos
		}
	}
	isAlone := len(named) == 1
	if isAlone && wanted.Choices == nil && entry.Kind == nodelink.LeftQuestion {
		entry.Choices = named[0].Choices
	}
	switch {
	case wanted.GoesOn != nil:
		entry.GoesOn = *wanted.GoesOn
	case isAlone:
		entry.GoesOn = named[0].GoesOn
	}
	return todoFrom(entry)
}

func (w writtenTodo) reword(ctx context.Context, queries *store.Queries, todo store.AgentTodo) error {
	changed, err := queries.RewordAgentTodo(ctx, store.RewordAgentTodoParams{ID: todo.ID, Kind: w.kind, Body: w.text, Choices: w.choices, GoesOn: w.goesOn})
	if err != nil {
		return fmt.Errorf("reword what is left for the owner: %w", err)
	}
	if changed == 0 {
		return errNoSuchTodo
	}
	return nil
}

func takeAway(ctx context.Context, queries *store.Queries, todos []store.AgentTodo) error {
	ids := make([]uuid.UUID, 0, len(todos))
	for _, todo := range todos {
		ids = append(ids, todo.ID)
	}
	removed, err := queries.RemoveOpenAgentTodos(ctx, ids)
	if err != nil {
		return fmt.Errorf("take away what is left for the owner: %w", err)
	}
	if removed != int64(len(ids)) {
		return errNoSuchTodo
	}
	return nil
}

func todoHandle(todo store.AgentTodo) string {
	written := todo.ID.String()
	return written[len(written)-handleLength:]
}

func (s *Service) announceTodos(sessionIDs ...uuid.UUID) {
	slices.SortFunc(sessionIDs, func(left, right uuid.UUID) int { return strings.Compare(left.String(), right.String()) })
	for _, id := range slices.Compact(sessionIDs) {
		s.events.Publish(events.AgentTodosUpdated, events.AgentTodosData{SessionID: id.String()})
	}
}

func (s *Service) announceDueTodos(ctx context.Context, after time.Time) (time.Time, error) {
	now := s.now()
	due, err := s.queries.ListAgentTodosDueAgain(ctx, store.ListAgentTodosDueAgainParams{After: after, Now: now})
	if err != nil {
		return after, fmt.Errorf("list what is due again for the owner: %w", err)
	}
	s.announceTodos(due...)
	return now, nil
}

func (s *Service) findTodo(ctx context.Context, id uuid.UUID) (store.AgentTodo, error) {
	todo, err := s.queries.GetAgentTodo(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.AgentTodo{}, errUnknownTodo
	}
	if err != nil {
		return store.AgentTodo{}, fmt.Errorf("read what is left for the owner: %w", err)
	}
	return todo, nil
}
