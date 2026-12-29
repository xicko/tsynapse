package agent

import (
	"context"
	"encoding/json"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var claudeRoomParts = map[string]string{
	"system_prompt":      nodelink.RoomInstructions,
	"system_tools":       nodelink.RoomTools,
	"mcp_tools":          nodelink.RoomTools,
	"mcp_instructions":   nodelink.RoomTools,
	"custom_agents":      nodelink.RoomSkills,
	"skills":             nodelink.RoomSkills,
	"memory_files":       nodelink.RoomMemory,
	"messages":           nodelink.RoomMessages,
	"autocompact_buffer": nodelink.RoomReserve,
	"compact_buffer":     nodelink.RoomReserve,
	"free_space":         nodelink.RoomFree,
}

var claudeRoomKinds = map[string]string{
	"used":   nodelink.RoomOther,
	"buffer": nodelink.RoomReserve,
	"free":   nodelink.RoomFree,
}

type claudeRoomAnswer struct {
	Categories []struct {
		ID     string `json:"id"`
		Kind   string `json:"kind"`
		Tokens int64  `json:"tokens"`
	} `json:"categories"`
	Size      int64 `json:"rawMaxTokens"`
	Breakdown struct {
		Calls       int64 `json:"toolCallTokens"`
		Results     int64 `json:"toolResultTokens"`
		Attachments int64 `json:"attachmentTokens"`
	} `json:"messageBreakdown"`
}

func (a claudeRoomAnswer) parts() nodelink.AgentRoomParts {
	tokens := map[string]int64{}
	for _, row := range a.Categories {
		kind, isShown := claudeRoomKinds[row.Kind]
		if !isShown || row.Tokens <= 0 {
			continue
		}
		if known, isKnown := claudeRoomParts[row.ID]; isKnown {
			kind = known
		}
		tokens[kind] += row.Tokens
	}
	for kind, share := range map[string]int64{nodelink.RoomResults: a.Breakdown.Calls + a.Breakdown.Results, nodelink.RoomFiles: a.Breakdown.Attachments} {
		moved := min(max(share, 0), tokens[nodelink.RoomMessages])
		tokens[kind] += moved
		tokens[nodelink.RoomMessages] -= moved
	}
	told := nodelink.AgentRoomParts{Size: max(a.Size, 0), Parts: []nodelink.AgentRoomPart{}}
	for _, kind := range nodelink.RoomKinds {
		if tokens[kind] > 0 {
			told.Parts = append(told.Parts, nodelink.AgentRoomPart{Kind: kind, Tokens: tokens[kind]})
		}
	}
	return told
}

type divided interface {
	roomParts(ctx context.Context) (nodelink.AgentRoomParts, error)
}

func (c *claudeConversation) roomParts(ctx context.Context) (nodelink.AgentRoomParts, error) {
	answer, err := c.inquire(ctx, map[string]any{"subtype": "get_context_usage", "detail": "summary"})
	if err != nil {
		return nodelink.AgentRoomParts{}, err
	}
	var told claudeRoomAnswer
	if err := json.Unmarshal(answer, &told); err != nil {
		return nodelink.AgentRoomParts{}, errNoAnswer
	}
	return told.parts(), nil
}

func (e *Executor) roomParts(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentRoomWanted
	if json.Unmarshal(body, &request) != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the request for the space of a conversation is not valid")
	}
	unknown := nodelink.AgentRoomParts{Parts: []nodelink.AgentRoomPart{}}
	running := e.find(request.SessionID)
	if running == nil || running.run != request.Run {
		return unknown, nil
	}
	running.mutex.Lock()
	talk, isDivided := running.conversation.(divided)
	running.mutex.Unlock()
	if !isDivided {
		return unknown, nil
	}
	told, err := talk.roomParts(ctx)
	if err != nil {
		e.logger.Info("an agent does not say what fills its conversation", "session", request.SessionID, "error", err)
		return unknown, nil
	}
	return told, nil
}
