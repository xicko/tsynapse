package agents

import (
	"context"
	"slices"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type AgentRoomParts struct {
	Size  int64           `json:"size" doc:"The tokens that fit. 0 when nothing is known"`
	Parts []AgentRoomPart `json:"parts" nullable:"false" doc:"What takes the space, estimated by the agent itself. Empty when it does not run, or does not say more than how full it is"`
}

type AgentRoomPart struct {
	Kind   string `json:"kind" enum:"messages,results,files,memory,tools,skills,instructions,other,reserve,free" doc:"results is what tools were asked and answered, tools is their description, reserve is kept for summing up. A new kind can come, count it as other"`
	Tokens int64  `json:"tokens"`
}

func (s *Service) readRoomParts(ctx context.Context, input *PathInput) (*core.Output[AgentRoomParts], error) {
	sessionID, err := sessionIDFrom(input)
	if err != nil {
		return nil, err
	}
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return nil, problem(err)
	}
	shown := AgentRoomParts{Parts: []AgentRoomPart{}}
	if !isActive(session.State) || !s.isLinked(session.NodeID) {
		return &core.Output[AgentRoomParts]{Body: shown}, nil
	}
	var told nodelink.AgentRoomParts
	wanted := nodelink.AgentRoomWanted{SessionID: sessionID.String(), Run: session.Run}
	err = s.call(ctx, sendTimeout, session.NodeID, nodelink.MethodAgentRoom, wanted, &told)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return &core.Output[AgentRoomParts]{Body: shown}, nil
	}
	if err != nil {
		return nil, problem(clientError(err))
	}
	shown.Size = max(told.Size, 0)
	for _, part := range told.Parts[:min(len(told.Parts), len(nodelink.RoomKinds))] {
		if !slices.Contains(nodelink.RoomKinds, part.Kind) {
			part.Kind = nodelink.RoomOther
		}
		if part.Tokens > 0 {
			shown.Parts = append(shown.Parts, AgentRoomPart{Kind: part.Kind, Tokens: part.Tokens})
		}
	}
	return &core.Output[AgentRoomParts]{Body: shown}, nil
}
