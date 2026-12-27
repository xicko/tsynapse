package agents

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/agents/store"
)

const handedOverMore = "the task was handed over 3 times within a day, so this session does not continue by itself"

type chains struct {
	members map[uuid.UUID][]store.AgentSession
	goesOn  map[uuid.UUID]bool
}

func (s *Service) chainsOf(ctx context.Context, rows ...store.AgentSession) (chains, error) {
	known := chains{members: map[uuid.UUID][]store.AgentSession{}}
	var ids []uuid.UUID
	for _, row := range rows {
		if row.ChainID != nil {
			ids = append(ids, *row.ChainID)
		}
	}
	if len(ids) == 0 {
		return known, nil
	}
	members, err := s.queries.ListAgentChains(ctx, ids)
	if err != nil {
		return known, fmt.Errorf("list the sessions of a task: %w", err)
	}
	for _, member := range members {
		known.members[*member.ChainID] = append(known.members[*member.ChainID], member)
	}
	known.goesOn, err = s.betweenTurns(ctx, members)
	return known, err
}

func (c chains) others(session store.AgentSession) []store.AgentSession {
	if session.ChainID == nil {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(c.members[*session.ChainID]), func(member store.AgentSession) bool { return member.ID == session.ID })
}

func (c chains) isAtWork(session store.AgentSession) bool {
	return !isResting(session.State) || session.Continues == continuesRestart || c.goesOn[session.ID]
}

func (c chains) othersWork(session store.AgentSession) bool {
	return slices.ContainsFunc(c.others(session), c.isAtWork)
}

func (s *Service) workedSince(ctx context.Context, known chains, session store.AgentSession) (store.AgentSession, bool, error) {
	for _, member := range known.others(session) {
		if member.HandedFrom != nil && *member.HandedFrom == session.ID && sameMoment(session.HandedFor, session.ContinueAt) {
			return member, true, nil
		}
	}
	last, err := s.queries.FindLastPromptedAgentSession(ctx, session.ChainID)
	if errors.Is(err, pgx.ErrNoRows) || last == session.ID {
		return store.AgentSession{}, false, nil
	}
	if err != nil {
		return store.AgentSession{}, false, fmt.Errorf("find who worked last on a task: %w", err)
	}
	for _, member := range known.others(session) {
		if member.ID == last {
			return member, true, nil
		}
	}
	return store.AgentSession{}, false, nil
}

func (c chains) describe(session store.AgentSession) *AgentHandOver {
	told := AgentHandOver{Choice: session.HandsOver}
	members := c.others(session)
	var last uuid.UUID
	for _, member := range members {
		if session.HandedFrom != nil && *session.HandedFrom == member.ID {
			told.FromID, told.FromProvider = member.ID.String(), member.Provider
		}
		if member.HandedFrom != nil && *member.HandedFrom == session.ID && member.ID.String() > last.String() {
			last, told.ToID, told.ToProvider = member.ID, member.ID.String(), member.Provider
		}
	}
	told.Waits = session.Continues == continuesLimit && c.othersWork(session)
	if told == (AgentHandOver{}) {
		return nil
	}
	return &told
}

type turn struct {
	waits   bool
	settled bool
	shared  bool
}

func (s *Service) turnOf(ctx context.Context, session store.AgentSession) (turn, error) {
	if session.ChainID == nil || session.Continues != continuesLimit {
		return turn{}, nil
	}
	known, err := s.chainsOf(ctx, session)
	if err != nil {
		return turn{}, err
	}
	if known.othersWork(session) {
		return turn{waits: true}, nil
	}
	other, isShared, err := s.workedSince(ctx, known, session)
	if err != nil || !isShared {
		return turn{}, err
	}
	held, words := verdictOf(other)
	if words == "" {
		return turn{shared: true}, nil
	}
	if s.now().Before(dueAt(session)) {
		waiting, err := s.queries.ListWaitingAgentMessages(ctx, session.ID)
		if err != nil {
			return turn{}, fmt.Errorf("list waiting agent messages: %w", err)
		}
		if held != "" || len(waiting) > 0 {
			return turn{waits: true}, nil
		}
	}
	return turn{settled: true}, s.giveWay(ctx, session, held, words)
}

func verdictOf(other store.AgentSession) (held, words string) {
	name := nameOf(other.Provider)
	switch {
	case other.State == stateStopped || other.QueueHeld == heldStopped:
		return heldStopped, fmt.Sprintf("%s was stopped, so this session does not continue by itself", name)
	case other.QueueHeld == heldUnanswered:
		return heldUnanswered, fmt.Sprintf("nobody answered %s, so this session does not continue by itself", name)
	case other.State == stateIdle && other.Continues == "" && other.QueueHeld == "":
		return "", fmt.Sprintf("%s finished its turn, so this session does not continue by itself", name)
	default:
		return "", ""
	}
}

func (s *Service) giveWay(ctx context.Context, session store.AgentSession, held, words string) error {
	_, err := s.change(ctx, session.ID, func(_ context.Context, made *change) error {
		if made.session.Continues != continuesLimit || !sameMoment(made.session.ContinueAt, session.ContinueAt) {
			return nil
		}
		made.goOnNever()
		made.session.QueueHeld = held
		made.note(made.session.State, "", words)
		return nil
	})
	if err != nil {
		return fmt.Errorf("let a session rest after another one: %w", err)
	}
	return nil
}
