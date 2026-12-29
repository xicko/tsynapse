package agents

import (
	"context"
	"strings"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/agents/store"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

type ContinueConversationInput struct {
	ConversationID string `path:"conversationId" pattern:"^[A-Za-z0-9][A-Za-z0-9_-]{0,199}$"`
	IdempotencyKey string `header:"Idempotency-Key" pattern:"^[0-9A-Za-z_-]{8,64}$" doc:"Made up by the client for one new session. The same request sent again with it answers with the session that it started already"`
	Body           struct {
		NodeID         string   `json:"nodeId" minLength:"1" maxLength:"64" doc:"The computer that keeps the conversation"`
		Prompt         string   `json:"prompt" maxLength:"100000" doc:"Empty only together with attachments"`
		Attachments    []string `json:"attachments,omitempty" nullable:"false" maxItems:"20" uniqueItems:"true" doc:"The ids of the uploaded pictures and files that go with the prompt"`
		ApprovalPolicy string   `json:"approvalPolicy,omitempty" enum:"ask,read_only,edit,auto" doc:"Without it the session gets what the settings say for its node or its agent, and ask if they say nothing"`
	}
}

func (s *Service) continueConversation(ctx context.Context, input *ContinueConversationInput) (*core.Output[AgentSession], error) {
	if err := personOnly(ctx); err != nil {
		return nil, err
	}
	caller, err := callerOf(ctx)
	if err != nil {
		return nil, err
	}
	asked := order{caller: caller, prompt: storable(input.Body.Prompt), policy: input.Body.ApprovalPolicy, key: input.IdempotencyKey}
	if asked.attachments, err = core.ParseIDs("body.attachments", input.Body.Attachments); err != nil {
		return nil, err
	}
	if strings.TrimSpace(asked.prompt) == "" && len(asked.attachments) == 0 {
		return nil, blank("body.prompt")
	}
	made, err := s.goOnWith(ctx, input.Body.NodeID, input.ConversationID, asked)
	if err != nil {
		return nil, problem(clientError(err))
	}
	s.noteStart(ctx, made)
	return s.answerWith(ctx, made)
}

func (s *Service) goOnWith(ctx context.Context, nodeID, conversationID string, asked order) (store.AgentSession, error) {
	var kept nodelink.AgentConversationPart
	wanted := nodelink.AgentConversationWanted{Conversation: conversationID, Limit: 1}
	if err := s.call(ctx, conversationsPatience, nodeID, nodelink.MethodAgentReadConversation, wanted, &kept); err != nil {
		return store.AgentSession{}, err
	}
	asked.title = shorten.To(storable(kept.Title), titleLimit)
	asked.targets = []AgentTarget{{NodeID: nodeID, Provider: kept.Provider, Directory: kept.Directory}}
	asked.fork = forkOrder{conversation: conversationID, wish: &nodelink.AgentFork{SessionID: uuid.Nil.String(), Conversation: conversationID, Newest: true}}
	if asked.key != "" {
		made, err := s.earlier(ctx, asked)
		if err != nil {
			return store.AgentSession{}, err
		}
		if len(made) > 0 {
			return made[0], asked.compare(made)
		}
	}
	if err := s.needPhoneToStart(ctx, asked); err != nil {
		return store.AgentSession{}, err
	}
	obstacle, err := s.forkObstacle(ctx, nodeID, nodelink.AgentForkCheck{Provider: kept.Provider, Fork: *asked.fork.wish})
	if err != nil {
		return store.AgentSession{}, err
	}
	if obstacle != "" {
		return store.AgentSession{}, forkRefusals[obstacle]
	}
	made, err := s.start(ctx, asked)
	if err != nil {
		return store.AgentSession{}, err
	}
	return made[0], nil
}
