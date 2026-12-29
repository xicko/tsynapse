package agents

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

type AgentAtWork struct {
	SessionID string    `json:"sessionId" format:"uuid"`
	Title     string    `json:"title" doc:"For a worker with the name of its project in front"`
	NodeID    string    `json:"nodeId"`
	Computer  string    `json:"computer" doc:"The name of the computer"`
	Since     time.Time `json:"since" doc:"When the request was made, or else when the turn began"`

	Request *AgentAtWorkRequest `json:"request,omitempty" doc:"What the owner has to answer first. Missing while the agent waits for nothing"`
}

type AgentAtWorkRequest struct {
	ID   string `json:"id" format:"uuid"`
	Kind string `json:"kind" enum:"permission,question,plan"`
	Tool string `json:"tool,omitempty"`
}

type AgentAtWorkList struct {
	Items []AgentAtWork `json:"items" nullable:"false" doc:"The ones that wait for the owner first, and then the longest first"`
}

func (s *Service) registerAtWork(api huma.API) {
	huma.Register(api, core.Operation("list-agents-at-work", http.MethodGet, "/agents-at-work", tag, "List the agents that work or wait for the owner now, in few words, for a widget", http.StatusOK), s.listAtWork)
}

func (s *Service) listAtWork(ctx context.Context, _ *struct{}) (*PrivateOutput[AgentAtWorkList], error) {
	found, err := s.findWork(ctx, &s.workers, s.now().Round(0))
	if err != nil {
		return nil, err
	}
	begun, err := s.turnBeginnings(ctx, found)
	if err != nil {
		return nil, err
	}
	items := make([]AgentAtWork, 0, len(found.sessions))
	for _, session := range found.sessions {
		item := AgentAtWork{
			SessionID: session.ID.String(), Title: shorten.To(s.pushTitle(ctx, session), pushLimit),
			NodeID: session.NodeID, Computer: s.computer(ctx, session.NodeID), Since: begun[session.ID],
		}
		if asked, isAsking := found.asked[session.ID]; isAsking {
			item.Since = asked.CreatedAt
			item.Request = &AgentAtWorkRequest{ID: asked.ID.String(), Kind: asked.Kind, Tool: shorten.To(asked.Tool, toolLimit)}
		}
		items = append(items, item)
	}
	slices.SortStableFunc(items, func(left, right AgentAtWork) int {
		if (left.Request == nil) != (right.Request == nil) {
			if left.Request != nil {
				return -1
			}
			return 1
		}
		return left.Since.Compare(right.Since)
	})
	return &PrivateOutput[AgentAtWorkList]{CacheControl: privateAnswer, Body: AgentAtWorkList{Items: items}}, nil
}

func (s *Service) turnBeginnings(ctx context.Context, found foundWork) (map[uuid.UUID]time.Time, error) {
	rows, err := s.queries.ListAgentTurnBeginnings(ctx, sessionIDsOf(found.sessions))
	if err != nil {
		return nil, fmt.Errorf("list when the turns of agents began: %w", err)
	}
	begun := make(map[uuid.UUID]time.Time, len(rows))
	for _, row := range rows {
		begun[row.ID] = row.At
	}
	return begun, nil
}
