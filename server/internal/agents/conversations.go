package agents

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	conversationsPatience = 10 * time.Second
	keptTextLimit         = 64 << 10
)

type ConversationSearchInput struct {
	NodeID string `query:"nodeId" required:"true" minLength:"1" maxLength:"64" doc:"The computer to ask. Ask each computer on its own, so that a slow one holds nobody up"`
	Query  string `query:"query" required:"true" minLength:"2" maxLength:"200" doc:"Words that the title and the folder, or one message of a conversation hold, all of them, in any case"`
}

type AgentConversation struct {
	ID        string     `json:"id" doc:"The id that the agent itself gave to the conversation"`
	Provider  string     `json:"provider"`
	Title     string     `json:"title" doc:"The name that a person or the agent gave it, or the beginning of its first prompt"`
	Directory string     `json:"directory" doc:"The folder in which it began. It may be gone"`
	StartedAt *time.Time `json:"startedAt,omitempty"`
	ChangedAt time.Time  `json:"changedAt"`
}

type AgentConversationExcerpt struct {
	Position int64  `json:"position" minimum:"0" doc:"Where the last message with the words is. Read the conversation from here to see it first"`
	Kind     string `json:"kind" enum:"prompt,message"`
	Before   string `json:"before"`
	Match    string `json:"match"`
	After    string `json:"after"`
}

type AgentConversationHit struct {
	Conversation AgentConversation         `json:"conversation"`
	Excerpt      *AgentConversationExcerpt `json:"excerpt,omitempty" doc:"Missing when the title and the folder already hold all the words"`
}

type AgentConversationSearch struct {
	Items     []AgentConversationHit `json:"items" nullable:"false" doc:"The last changed first. Conversations of sessions are not among them, because the search for sessions finds those"`
	Complete  bool                   `json:"complete" doc:"False when there are more, or when the computer did not get through all of them in time"`
	Elsewhere int64                  `json:"elsewhere" doc:"How many conversations of this computer were not looked at, because their folder is not open for agents"`
	Outdated  bool                   `json:"outdated,omitempty" doc:"True when tsynapse on that computer is too old to look for conversations"`
}

type ConversationInput struct {
	ConversationID string `path:"conversationId" pattern:"^[A-Za-z0-9][A-Za-z0-9_-]{0,199}$"`
	NodeID         string `query:"nodeId" required:"true" minLength:"1" maxLength:"64"`
	Provider       string `query:"provider" maxLength:"64" doc:"The agent of the conversation. Without it the id decides, which no two agents share"`
	Before         int64  `query:"before" minimum:"0" doc:"Read what was said before this position. Without it and without from, the newest messages come"`
	From           int64  `query:"from" minimum:"-1" default:"-1" doc:"Read on from this position, with the message that is there. 0 is the beginning"`
	Limit          int    `query:"limit" minimum:"1" maximum:"100" default:"50"`
}

type AgentConversationMessage struct {
	Position int64      `json:"position"`
	Kind     string     `json:"kind" enum:"prompt,message" doc:"A prompt is from a person, a message from the agent"`
	Text     string     `json:"text"`
	Cut      bool       `json:"cut,omitempty" doc:"True when the text was longer"`
	Steps    int64      `json:"steps,omitempty" doc:"How many tools the agent used since the message before this one"`
	At       *time.Time `json:"at,omitempty"`
}

type AgentConversationPart struct {
	Conversation AgentConversation          `json:"conversation"`
	Items        []AgentConversationMessage `json:"items" nullable:"false" doc:"The oldest first"`
	Before       *int64                     `json:"before,omitempty" doc:"Ask before this position for what was said earlier. Missing at the beginning"`
	From         *int64                     `json:"from,omitempty" doc:"Ask from this position for what was said later. Missing at the end"`
}

func (s *Service) registerConversations(api huma.API) {
	huma.Register(api, core.Operation("search-agent-conversations", http.MethodGet, "/agent-conversations", tag, "Search one computer for conversations with an agent that were not started here, for example in a terminal", http.StatusOK), s.searchConversations)
	huma.Register(api, core.Operation("continue-agent-conversation", http.MethodPost, "/agent-conversations/{conversationId}/sessions", tag, "Go on with a conversation in a new session, which begins as a copy of it. The conversation itself stays as it is", http.StatusCreated), s.continueConversation)
	huma.Register(api, core.Operation("read-agent-conversation", http.MethodGet, "/agent-conversations/{conversationId}", tag, "Read a part of a conversation that a computer keeps", http.StatusOK), s.readConversation)
}

func personOnly(ctx context.Context) error {
	caller, err := callerOf(ctx)
	if err == nil && caller.Login == "" {
		err = huma.Error403Forbidden("the conversations on a computer belong to a person, and this device has no login")
	}
	return err
}

func (s *Service) searchConversations(ctx context.Context, input *ConversationSearchInput) (*PrivateOutput[AgentConversationSearch], error) {
	if err := personOnly(ctx); err != nil {
		return nil, err
	}
	known, err := s.queries.ListAgentConversationsOnNode(ctx, input.NodeID)
	if err != nil {
		return nil, fmt.Errorf("list the conversations of sessions: %w", err)
	}
	result := AgentConversationSearch{Items: []AgentConversationHit{}}
	var found nodelink.AgentFoundConversations
	err = s.call(ctx, conversationsPatience, input.NodeID, nodelink.MethodAgentConversations, nodelink.AgentConversationSearch{Query: input.Query, Except: known}, &found)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		result.Outdated = true
		return &PrivateOutput[AgentConversationSearch]{CacheControl: privateAnswer, Body: result}, nil
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	words := searchedWords(input.Query)
	for _, one := range found.Conversations[:min(len(found.Conversations), nodelink.MostFoundConversations)] {
		result.Items = append(result.Items, AgentConversationHit{Conversation: toConversation(one.AgentKeptConversation), Excerpt: toConversationExcerpt(one.Hit, words)})
	}
	result.Complete, result.Elsewhere = found.Complete, found.Elsewhere
	return &PrivateOutput[AgentConversationSearch]{CacheControl: privateAnswer, Body: result}, nil
}

func (s *Service) readConversation(ctx context.Context, input *ConversationInput) (*PrivateOutput[AgentConversationPart], error) {
	if err := personOnly(ctx); err != nil {
		return nil, err
	}
	wanted := nodelink.AgentConversationWanted{Provider: input.Provider, Conversation: input.ConversationID, Before: input.Before, Limit: input.Limit}
	if input.From >= 0 {
		wanted.From = &input.From
	}
	var read nodelink.AgentConversationPart
	if err := s.call(ctx, conversationsPatience, input.NodeID, nodelink.MethodAgentReadConversation, wanted, &read); err != nil {
		return nil, core.NodeError(err)
	}
	part := AgentConversationPart{Conversation: toConversation(read.AgentKeptConversation), Items: []AgentConversationMessage{}, Before: read.Before, From: read.From}
	for _, said := range read.Said[:min(len(read.Said), nodelink.MostReadMessages)] {
		text := shorten.Counted(said.Text, keptTextLimit)
		part.Items = append(part.Items, AgentConversationMessage{
			Position: said.Position, Kind: kindOf(said), Text: text, Cut: said.Cut || len(text) < len(said.Text), Steps: said.Steps, At: momentOf(said.At),
		})
	}
	return &PrivateOutput[AgentConversationPart]{CacheControl: privateAnswer, Body: part}, nil
}

func toConversation(kept nodelink.AgentKeptConversation) AgentConversation {
	return AgentConversation{
		ID: kept.Conversation, Provider: kept.Provider, Title: shorten.To(kept.Title, titleLimit), Directory: shorten.Counted(kept.Directory, folderLimit),
		StartedAt: momentOf(kept.StartedAt), ChangedAt: kept.ChangedAt,
	}
}

func toConversationExcerpt(hit *nodelink.AgentSaid, words []string) *AgentConversationExcerpt {
	if hit == nil {
		return nil
	}
	around := excerptOf(hit.Text, words)
	return &AgentConversationExcerpt{Position: hit.Position, Kind: kindOf(*hit), Before: around.Before, Match: around.Match, After: around.After}
}

func kindOf(said nodelink.AgentSaid) string {
	if said.Kind == nodelink.SaidByPerson {
		return kindPrompt
	}
	return kindMessage
}

func momentOf(at time.Time) *time.Time {
	if at.IsZero() {
		return nil
	}
	return &at
}
