package agents

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

const changeTodoAction = "agent.todo.change"

type AgentTodo struct {
	ID           string     `json:"id" format:"uuid"`
	SessionID    string     `json:"sessionId" format:"uuid" doc:"The session that left it"`
	SessionTitle string     `json:"sessionTitle"`
	Role         string     `json:"role,omitempty" enum:"manager,worker" doc:"What that session is in its project. Missing for another conversation"`
	ProjectID    string     `json:"projectId,omitempty" format:"uuid"`
	ProjectName  string     `json:"projectName,omitempty"`
	Sequence     int64      `json:"sequence" doc:"The newest event of the session when it was left, so the place in the conversation"`
	Kind         string     `json:"kind" enum:"question,try,do" doc:"A question that can wait, something to try, or something that only the owner can do"`
	Text         string     `json:"text" doc:"One sentence of an agent. Show it as plain text"`
	Choices      []string   `json:"choices" nullable:"false" doc:"The answers that the agent offers for a question. Another one is always possible"`
	GoesOn       bool       `json:"goesOn,omitempty" doc:"The agent goes on as soon as it is done, so answer it instead of only ticking it off"`
	Revision     int64      `json:"revision" doc:"Changes with the words. An answer names the one that the owner read"`
	Status       string     `json:"status" enum:"open,answered,done"`
	Answer       string     `json:"answer,omitempty" doc:"What the owner answered"`
	Told         bool       `json:"told,omitempty" doc:"An agent got a message about it, so it cannot be opened again"`
	LaterUntil   *time.Time `json:"laterUntil,omitempty" doc:"The owner put it away until then"`
	CreatedAt    time.Time  `json:"createdAt"`
	SettledAt    *time.Time `json:"settledAt,omitempty"`
}

type TodosInput struct {
	core.PageInput
	State     string `query:"state" enum:"open,later,settled" default:"open" doc:"What waits for the owner now, what was put away until later, or what is answered or done"`
	ProjectID string `query:"projectId" format:"uuid" doc:"Only what the sessions of this project left"`
	SessionID string `query:"sessionId" format:"uuid" doc:"Only what this session left"`
}

type TodoPathInput struct {
	TodoID string `path:"todoId" format:"uuid"`
}

type AnswerTodoInput struct {
	TodoPathInput
	Body struct {
		Revision int64  `json:"revision" minimum:"1" doc:"The revision that the owner read"`
		Choice   *int64 `json:"choice,omitempty" minimum:"0" maximum:"5" doc:"The position of the taken choice. The first is 0"`
		Text     string `json:"text,omitempty" maxLength:"4000" doc:"An answer in own words, or more words to a choice. Without both, something to try or to do is done, and the agent is told so"`
	}
}

type ChangeTodoInput struct {
	TodoPathInput
	Body struct {
		Revision   int64   `json:"revision" minimum:"1" doc:"The revision that the owner read"`
		Done       *bool   `json:"done,omitempty" doc:"True ticks it off without a word to the agent, false opens it again"`
		LaterUntil *string `json:"laterUntil,omitempty" maxLength:"40" doc:"The time until which it is put away, as in RFC 3339. Empty brings it back now"`
	}
}

func (s *Service) registerTodos(api huma.API) {
	huma.Register(api, core.Operation("list-agent-todos", http.MethodGet, "/agent-todos", tag, "List what agents left for the owner, the newest first", http.StatusOK), s.listTodos)
	answer := core.Operation("answer-agent-todo", http.MethodPost, "/agent-todos/{todoId}/answer", tag, "Answer what an agent left for the owner", http.StatusOK)
	answer.Description = "The answer goes to the session as a message of the owner, with the words of the agent quoted. When that session cannot go on, the manager of its project gets it. A refused message leaves the entry open."
	huma.Register(api, answer, s.sendTodoAnswer)
	huma.Register(api, core.Operation("change-agent-todo", http.MethodPatch, "/agent-todos/{todoId}", tag, "Tick off what an agent left for the owner, or put it away until later", http.StatusOK), s.patchTodo)
}

func (s *Service) listTodos(ctx context.Context, input *TodosInput) (*core.Output[core.Page[AgentTodo]], error) {
	before, err := core.DecodeCursor(input.Cursor)
	if err != nil {
		return nil, err
	}
	wanted := store.ListAgentTodosParams{Before: before, State: input.State, Now: s.now(), RowLimit: int64(input.Limit) + 1}
	if input.ProjectID != "" {
		projectID, err := projectIDFrom(input.ProjectID)
		if err != nil {
			return nil, err
		}
		wanted.ProjectID = &projectID
	}
	if input.SessionID != "" {
		sessionID, err := sessionIDFrom(&PathInput{SessionID: input.SessionID})
		if err != nil {
			return nil, err
		}
		wanted.SessionID = &sessionID
	}
	rows, err := s.queries.ListAgentTodos(ctx, wanted)
	if err != nil {
		return nil, fmt.Errorf("list what is left for the owner: %w", err)
	}
	known, err := s.todoAuthors(ctx, rows...)
	if err != nil {
		return nil, err
	}
	page := core.NewPage(rows, input.Limit, known.todo, func(row store.AgentTodo) uuid.UUID { return row.ID })
	return &core.Output[core.Page[AgentTodo]]{Body: page}, nil
}

func (s *Service) sendTodoAnswer(ctx context.Context, input *AnswerTodoInput) (*core.Output[AgentTodo], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	id, err := input.id()
	if err != nil {
		return nil, err
	}
	answered, err := s.answerTodo(ctx, caller, todoReply{
		id: id, revision: input.Body.Revision, choice: input.Body.Choice, text: strings.TrimSpace(storable(input.Body.Text)),
	})
	if err != nil {
		return nil, problem(clientError(err))
	}
	return s.answerWithTodo(ctx, answered)
}

func (s *Service) patchTodo(ctx context.Context, input *ChangeTodoInput) (*core.Output[AgentTodo], error) {
	id, err := input.id()
	if err != nil {
		return nil, err
	}
	wanted := todoWishes{revision: input.Body.Revision, done: input.Body.Done}
	if until := input.Body.LaterUntil; until != nil {
		wanted.isLater = true
		if *until != "" {
			moment, err := time.Parse(time.RFC3339, *until)
			if err != nil {
				return nil, problem(errTodoLaterWhen)
			}
			wanted.later = &moment
		}
	}
	changed, err := s.changeTodo(ctx, id, wanted)
	if err != nil {
		return nil, problem(err)
	}
	s.record(ctx, changeTodoAction, id.String(), core.Succeeded)
	return s.answerWithTodo(ctx, changed)
}

func (i TodoPathInput) id() (uuid.UUID, error) {
	id, err := uuid.Parse(i.TodoID)
	if err != nil {
		return uuid.UUID{}, problem(errUnknownTodo)
	}
	return id, nil
}

func (s *Service) answerWithTodo(ctx context.Context, row store.AgentTodo) (*core.Output[AgentTodo], error) {
	known, err := s.todoAuthors(ctx, row)
	if err != nil {
		return nil, err
	}
	return &core.Output[AgentTodo]{Body: known.todo(row)}, nil
}

type todoAuthors struct {
	askers
	projects map[uuid.UUID]string
}

func (s *Service) todoAuthors(ctx context.Context, rows ...store.AgentTodo) (todoAuthors, error) {
	ids := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.SessionID)
	}
	sessions, err := s.askersNamed(ctx, ids)
	known := todoAuthors{askers: sessions, projects: map[uuid.UUID]string{}}
	if err != nil {
		return known, err
	}
	var projectIDs []uuid.UUID
	for _, session := range sessions.sessions {
		if session.ProjectID != nil {
			projectIDs = append(projectIDs, *session.ProjectID)
		}
	}
	projects, err := s.queries.FindAgentProjects(ctx, projectIDs)
	if err != nil {
		return known, fmt.Errorf("list the projects of what is left for the owner: %w", err)
	}
	for _, project := range projects {
		known.projects[project.ID] = projectName(project)
	}
	return known, nil
}

func (a todoAuthors) todo(row store.AgentTodo) AgentTodo {
	session := a.sessions[row.SessionID]
	todo := AgentTodo{
		ID: row.ID.String(), SessionID: row.SessionID.String(), SessionTitle: session.Title, Sequence: row.Sequence,
		Kind: row.Kind, Text: row.Body, Choices: row.Choices, GoesOn: row.GoesOn, Revision: row.Revision,
		Status: row.Status, Answer: row.Answer, Told: row.MessageID != nil,
		LaterUntil: row.LaterUntil, CreatedAt: row.CreatedAt, SettledAt: row.SettledAt,
	}
	todo.ProjectID, todo.Role = a.roles.of(session)
	if session.ProjectID != nil {
		todo.ProjectName = cmp.Or(a.projects[*session.ProjectID], session.Title)
	}
	return todo
}
