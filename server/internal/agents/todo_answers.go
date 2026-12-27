package agents

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	todoIsDone     = "Done."
	longestPutAway = 366 * 24 * time.Hour
)

var (
	errUnknownTodo   = errors.New("this is no longer left for you, the agent took it back")
	errTodoSettled   = errors.New("this was settled already")
	errTodoChanged   = errors.New("the agent changed the words of this, or an answer did not get through. Read it again")
	errTodoAnswer    = errors.New("choose one of the answers or write one")
	errTodoToldOf    = errors.New("the agent was told already, write to it instead")
	errTodoLaterWhen = errors.New("later has to be a time within the next year")
)

type todoReply struct {
	id       uuid.UUID
	revision int64
	choice   *int64
	text     string
}

type settledTodo struct {
	id       uuid.UUID
	revision int64
	status   string
	answer   string
}

func (r todoReply) settles(todo store.AgentTodo) (settled settledTodo, words string, err error) {
	settled = settledTodo{id: todo.ID, revision: r.revision, status: todoAnswered, answer: r.text}
	words = r.text
	if r.choice != nil {
		if *r.choice < 0 || *r.choice >= int64(len(todo.Choices)) {
			return settled, "", errTodoAnswer
		}
		chosen := todo.Choices[*r.choice]
		settled.answer = strings.TrimSpace(chosen + "\n\n" + r.text)
		words = strings.TrimSpace(withoutMentions(chosen) + "\n\n" + r.text)
	}
	if settled.answer == "" {
		if todo.Kind == nodelink.LeftQuestion {
			return settled, "", errTodoAnswer
		}
		settled.status = todoDone
	}
	return settled, cmp.Or(words, todoIsDone), nil
}

func (s *Service) answerTodo(ctx context.Context, caller identity.Caller, given todoReply) (store.AgentTodo, error) {
	todo, err := s.findTodo(ctx, given.id)
	if err != nil {
		return store.AgentTodo{}, err
	}
	settled, words, err := given.settles(todo)
	switch {
	case err != nil:
		return todo, err
	case todo.Status != todoOpen && todo.MessageID != nil && todo.Status == settled.status && todo.Answer == settled.answer:
		return todo, nil
	case todo.Status != todoOpen:
		return todo, errTodoSettled
	case todo.Revision != given.revision:
		return todo, errTodoChanged
	}
	author, err := s.find(ctx, todo.SessionID)
	if err != nil {
		return todo, err
	}
	taker, err := s.takerOf(ctx, author)
	if err != nil {
		return todo, err
	}
	text := quoted(todo.Body) + "\n\n" + words
	if taker.ID != author.ID {
		text = "\"" + withoutMentions(shorten.Line(author.Title, titleLimit)) + "\" left this for me:\n\n" + text
	}
	asked := request{text: text, afterTurn: taker.State == stateWaiting && s.knowsQueue(taker.NodeID), settles: &settled}
	_, err = s.say(ctx, caller, taker.ID, asked, fmt.Sprintf("todo-%s-%d", todo.ID, todo.Revision))
	s.recordOutcome(ctx, messageAction, taker.ID, err)
	s.noteUse(ctx, taker.ID, err)
	s.announceTodos(todo.SessionID)
	if err != nil {
		return todo, err
	}
	return s.findTodo(ctx, todo.ID)
}

func (s *Service) takerOf(ctx context.Context, author store.AgentSession) (store.AgentSession, error) {
	obstacle := whyItCannotGoOn(author)
	if obstacle == nil || author.ProjectID == nil {
		return author, obstacle
	}
	project, err := s.queries.GetAgentProject(ctx, *author.ProjectID)
	if err != nil {
		return author, fmt.Errorf("read the project of what is left for the owner: %w", err)
	}
	if project.ManagerID == nil || *project.ManagerID == author.ID {
		return author, obstacle
	}
	manager, err := s.find(ctx, *project.ManagerID)
	if err != nil {
		return author, err
	}
	if whyItCannotGoOn(manager) != nil {
		return author, obstacle
	}
	return manager, nil
}

func whyItCannotGoOn(session store.AgentSession) error {
	switch {
	case isActive(session.State):
		return nil
	case session.ResumeToken == "":
		return errCannotContinue
	case session.WorktreeRemoved:
		return errWorktreeRemoved
	default:
		return nil
	}
}

func (r request) settleTodo(ctx context.Context, queries *store.Queries, messageID uuid.UUID, now time.Time) error {
	if r.settles == nil {
		return nil
	}
	settled, err := queries.SettleAgentTodo(ctx, store.SettleAgentTodoParams{
		ID: r.settles.id, Revision: r.settles.revision, Status: r.settles.status, Answer: r.settles.answer, MessageID: messageID, SettledAt: now,
	})
	if err != nil {
		return fmt.Errorf("settle what was left for the owner: %w", err)
	}
	if settled == 0 {
		return errTodoSettled
	}
	return nil
}

type todoWishes struct {
	revision int64
	done     *bool
	isLater  bool
	later    *time.Time
}

func (s *Service) changeTodo(ctx context.Context, id uuid.UUID, wanted todoWishes) (store.AgentTodo, error) {
	var changed store.AgentTodo
	err := pgx.BeginFunc(ctx, s.database, func(tx pgx.Tx) error {
		queries := s.queries.WithTx(tx)
		todo, err := queries.LockAgentTodo(ctx, id)
		if errors.Is(err, pgx.ErrNoRows) {
			return errUnknownTodo
		}
		if err != nil {
			return fmt.Errorf("read what is left for the owner: %w", err)
		}
		if err := wanted.fit(todo, s.now()); err != nil {
			return err
		}
		after := store.ChangeAgentTodoParams{ID: id, Status: todo.Status, SettledAt: todo.SettledAt, LaterUntil: todo.LaterUntil}
		switch {
		case wanted.done == nil:
		case *wanted.done && todo.Status == todoOpen:
			after.Status, after.SettledAt = todoDone, new(s.now())
		case !*wanted.done:
			after.Status, after.SettledAt = todoOpen, nil
		}
		if wanted.isLater {
			after.LaterUntil = wanted.later
		}
		changed, err = queries.ChangeAgentTodo(ctx, after)
		if err != nil {
			return fmt.Errorf("change what is left for the owner: %w", err)
		}
		return nil
	})
	if err != nil {
		return store.AgentTodo{}, err
	}
	s.announceTodos(changed.SessionID)
	return changed, nil
}

func (w todoWishes) fit(todo store.AgentTodo, now time.Time) error {
	opens, closes := w.done != nil && !*w.done, w.done != nil && *w.done
	switch {
	case todo.Revision != w.revision:
		return errTodoChanged
	case opens && todo.MessageID != nil:
		return errTodoToldOf
	case (closes || w.isLater) && todo.Status == todoAnswered, w.isLater && todo.Status == todoDone && !opens:
		return errTodoSettled
	case w.later != nil && (!w.later.After(now) || w.later.Sub(now) > longestPutAway):
		return errTodoLaterWhen
	default:
		return nil
	}
}
