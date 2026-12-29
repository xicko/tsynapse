package agents

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
)

type AgentOpinionSubject struct {
	Sequence   int64  `json:"sequence,omitempty" minimum:"1" doc:"The message of the agent to look at"`
	ApprovalID string `json:"approvalId,omitempty" format:"uuid" doc:"The plan to look at, while it waits for an answer"`
	Changes    bool   `json:"changes,omitempty" doc:"Review everything that the session changed. The opinion then names the newest message at that time"`
}

type AgentOpinionChoicesInput struct {
	PathInput
	Sequence   int64  `query:"sequence" minimum:"0" doc:"The message of the agent to look at"`
	ApprovalID string `query:"approvalId" format:"uuid" doc:"The plan to look at"`
	Changes    bool   `query:"changes" doc:"Everything that the session changed. One of the three is needed"`
}

type AgentOpinionChoice struct {
	Provider string       `json:"provider" doc:"For example claude or codex"`
	Same     bool         `json:"same,omitempty" doc:"It is the agent that wrote the result. It begins anew and does not know what it thought"`
	Left     *float64     `json:"left,omitempty" doc:"What is left of the fullest limit of its account, in percent. Missing when nobody knows it"`
	ResetsAt *time.Time   `json:"resetsAt,omitempty" doc:"When that limit starts again"`
	Usual    *AgentTokens `json:"usual,omitempty" doc:"What its last opinions took on average. Missing before the first one was counted"`
	Obstacle string       `json:"obstacle,omitempty" doc:"Why it cannot be asked now, in words" translate:"yes"`
}

type AgentOpinionChoices struct {
	Items      []AgentOpinionChoice `json:"items" nullable:"false" doc:"The agents on the computer of the session, the one to ask first"`
	TextTokens int64                `json:"textTokens" doc:"About how many tokens the text is that it gets. The files that it reads come on top"`
}

type AskOpinionInput struct {
	PathInput
	IdempotencyKey string `header:"Idempotency-Key" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one opinion. The same request sent again with it answers with the opinion that it started already"`
	Body           struct {
		Provider string `json:"provider" minLength:"1" maxLength:"40" doc:"Who is asked"`
		AgentOpinionSubject
	}
}

type AgentOpinion struct {
	SessionID string       `json:"sessionId" format:"uuid" doc:"The session that gives it. It may only read, no list of sessions has it, and it can be read, stopped, deleted and asked further like any other"`
	Provider  string       `json:"provider"`
	Model     string       `json:"model,omitempty" doc:"The model that answers. Missing until the agent named it"`
	State     string       `json:"state" enum:"working,done,stopped,failed"`
	Text      string       `json:"text,omitempty" doc:"The opinion in Markdown, once it is done"`
	Failure   string       `json:"failure,omitempty" doc:"Why there is none" translate:"yes"`
	Tokens    *AgentTokens `json:"tokens,omitempty" doc:"What it took. At most a minute old"`
	CreatedAt time.Time    `json:"createdAt"`
	AgentOpinionSubject
}

type AgentOpinionList struct {
	Items []AgentOpinion `json:"items" nullable:"false" doc:"The newest first, at most 50"`
}

func (s *Service) registerOpinions(api huma.API) {
	huma.Register(api, core.Operation("list-agent-opinion-choices", http.MethodGet, "/agent-sessions/{sessionId}/opinion-choices", tag, "List who can give a second opinion on a plan, an answer or the changes, and about what it takes", http.StatusOK), s.listOpinionChoices)
	huma.Register(api, core.Operation("list-agent-opinions", http.MethodGet, "/agent-sessions/{sessionId}/opinions", tag, "List the second opinions on what this session planned and answered", http.StatusOK), s.listOpinions)
	huma.Register(api, core.Operation("ask-agent-opinion", http.MethodPost, "/agent-sessions/{sessionId}/opinions", tag, "Let another agent, or a new session of the same one, read a plan, an answer or the changes and the files, and say what it thinks", http.StatusCreated), s.askOpinion)
}

func (s *Service) listOpinionChoices(ctx context.Context, input *AgentOpinionChoicesInput) (*PrivateOutput[AgentOpinionChoices], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, about, err := subjectFrom(&input.PathInput, AgentOpinionSubject{Sequence: input.Sequence, ApprovalID: input.ApprovalID, Changes: input.Changes})
	if err != nil {
		return nil, err
	}
	choices, err := s.opinionChoices(ctx, sessionID, about)
	if err != nil {
		return nil, problem(clientError(err))
	}
	return &PrivateOutput[AgentOpinionChoices]{CacheControl: privateAnswer, Body: choices}, nil
}

func (s *Service) listOpinions(ctx context.Context, input *PathInput) (*PrivateOutput[AgentOpinionList], error) {
	if _, err := callerOf(ctx); err != nil {
		return nil, err
	}
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	if _, err := s.find(ctx, sessionID); err != nil {
		return nil, problem(err)
	}
	opinions, err := s.opinionsOf(ctx, sessionID)
	if err != nil {
		return nil, err
	}
	return &PrivateOutput[AgentOpinionList]{CacheControl: privateAnswer, Body: AgentOpinionList{Items: opinions}}, nil
}

func (s *Service) askOpinion(ctx context.Context, input *AskOpinionInput) (*core.Output[AgentOpinion], error) {
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	sessionID, about, err := subjectFrom(&input.PathInput, input.Body.AgentOpinionSubject)
	if err != nil {
		return nil, err
	}
	made, err := s.beginOpinion(ctx, sessionID, about, order{caller: caller, key: input.IdempotencyKey}, storable(input.Body.Provider))
	s.recordOutcome(ctx, opinionAction, sessionID, err)
	if err != nil {
		return nil, problem(clientError(err))
	}
	s.noteStart(ctx, made)
	return &core.Output[AgentOpinion]{Body: toOpinion(made, "", "")}, nil
}

func subjectFrom(input *PathInput, wanted AgentOpinionSubject) (sessionID uuid.UUID, about subject, err error) {
	if sessionID, err = sessionIDFrom(input); err != nil {
		return uuid.UUID{}, subject{}, err
	}
	named := 0
	for _, isNamed := range []bool{wanted.Sequence > 0, wanted.ApprovalID != "", wanted.Changes} {
		if isNamed {
			named++
		}
	}
	if named != 1 {
		return uuid.UUID{}, subject{}, huma.Error422UnprocessableEntity("name a message, a plan or the changes")
	}
	about = subject{sequence: wanted.Sequence, changes: wanted.Changes}
	if wanted.ApprovalID != "" {
		approvalID, err := approvalIDFrom(&ApprovalPathInput{ApprovalID: wanted.ApprovalID})
		if err != nil {
			return uuid.UUID{}, subject{}, err
		}
		about.approval = &approvalID
	}
	return sessionID, about, nil
}
