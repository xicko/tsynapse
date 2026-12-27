package agents

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
)

const forkAction = "agent.fork"

type AgentForkLink struct {
	SessionID string `json:"sessionId" format:"uuid" doc:"The other session"`
	Sequence  int64  `json:"sequence" doc:"The answer, in the session that was there first"`
	Title     string `json:"title" doc:"The title of the other session"`
}

type AgentForkPointInput struct {
	PathInput
	Sequence int64 `path:"sequence" minimum:"1" doc:"The message of the agent to go on from"`
}

type AgentForkPoint struct {
	Obstacle string `json:"obstacle,omitempty" enum:"working,unknown,newest_only,gone,worktree_removed,older_program" doc:"Why no session can go on from this answer: the agent still works on it, nobody knows where it is in the conversation, the agent can only go on from its newest answer, the conversation or the worktree is no longer on the computer, or the agent there is too old"`
}

type ForkAgentInput struct {
	PathInput
	IdempotencyKey string `header:"Idempotency-Key" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one new session. The same request sent again with it answers with the session that it started already"`
	Body           struct {
		Sequence    int64    `json:"sequence" minimum:"1" doc:"The message of the agent to go on from. The new session knows everything up to it and nothing after it"`
		Prompt      string   `json:"prompt" maxLength:"100000" doc:"Empty only together with attachments"`
		Attachments []string `json:"attachments,omitempty" nullable:"false" maxItems:"20" uniqueItems:"true" doc:"The ids of the uploaded pictures and files that go with the prompt"`
	}
}

func (s *Service) registerForks(api huma.API) {
	huma.Register(api, core.Operation("check-agent-fork", http.MethodGet, "/agent-sessions/{sessionId}/fork-points/{sequence}", tag, "Ask the computer whether a new session can go on from an answer", http.StatusOK), s.getForkPoint)
	huma.Register(api, core.Operation("fork-agent-session", http.MethodPost, "/agent-sessions/{sessionId}/forks", tag, "Go on from an answer in a new session with the same agent, settings and folder. Files are not taken back, and this session stays as it is", http.StatusCreated), s.forkSession)
}

func (s *Service) getForkPoint(ctx context.Context, input *AgentForkPointInput) (*PrivateOutput[AgentForkPoint], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nil, problem(err)
	}
	_, obstacle, err := s.checkedForkPoint(ctx, session, input.Sequence)
	if err != nil {
		return nil, problem(clientError(err))
	}
	return &PrivateOutput[AgentForkPoint]{CacheControl: privateAnswer, Body: AgentForkPoint{Obstacle: obstacle}}, nil
}

func (s *Service) forkSession(ctx context.Context, input *ForkAgentInput) (*core.Output[AgentSession], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(&input.PathInput)
	if err != nil {
		return nil, err
	}
	asked := order{caller: caller, prompt: storable(input.Body.Prompt), key: input.IdempotencyKey}
	if asked.attachments, err = core.ParseIDs("body.attachments", input.Body.Attachments); err != nil {
		return nil, err
	}
	if strings.TrimSpace(asked.prompt) == "" && len(asked.attachments) == 0 {
		return nil, blank("body.prompt")
	}
	made, err := s.fork(ctx, sessionID, input.Body.Sequence, asked)
	s.recordOutcome(ctx, forkAction, sessionID, err)
	if err != nil {
		return nil, problem(clientError(err))
	}
	s.noteStart(ctx, made)
	return s.answerWith(ctx, made)
}

type forks struct {
	origins  map[uuid.UUID]string
	made     map[uuid.UUID][]AgentForkLink
	opinions map[uuid.UUID]int64
}

func (s *Service) forksOf(ctx context.Context, rows ...store.AgentSession) (forks, error) {
	known := forks{origins: map[uuid.UUID]string{}, made: map[uuid.UUID][]AgentForkLink{}, opinions: map[uuid.UUID]int64{}}
	if len(rows) == 0 {
		return known, nil
	}
	wanted := store.ListLinkedAgentForksParams{Origins: []uuid.UUID{}}
	for _, row := range rows {
		wanted.Sources = append(wanted.Sources, row.ID)
		for _, origin := range []*uuid.UUID{row.ForkedFrom, row.OpinionOf} {
			if origin != nil {
				wanted.Origins = append(wanted.Origins, *origin)
			}
		}
	}
	linked, err := s.queries.ListLinkedAgentForks(ctx, wanted)
	if err != nil {
		return known, fmt.Errorf("list the sessions that went on from an answer: %w", err)
	}
	for _, other := range linked {
		known.origins[other.ID] = other.Title
		if other.ForkedFrom != nil {
			known.made[*other.ForkedFrom] = append(known.made[*other.ForkedFrom], AgentForkLink{SessionID: other.ID.String(), Sequence: other.ForkedAt, Title: other.Title})
		}
		if other.OpinionOf != nil {
			known.opinions[*other.OpinionOf]++
		}
	}
	return known, nil
}

func (f forks) link(origin *uuid.UUID, sequence int64) *AgentForkLink {
	if origin == nil {
		return nil
	}
	title, isThere := f.origins[*origin]
	if !isThere {
		return nil
	}
	return &AgentForkLink{SessionID: origin.String(), Sequence: sequence, Title: title}
}
