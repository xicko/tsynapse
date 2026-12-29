package nodelink

const MethodAgentRoom = "agent.room"

const (
	RoomMessages     = "messages"
	RoomResults      = "results"
	RoomFiles        = "files"
	RoomMemory       = "memory"
	RoomTools        = "tools"
	RoomSkills       = "skills"
	RoomInstructions = "instructions"
	RoomOther        = "other"
	RoomReserve      = "reserve"
	RoomFree         = "free"
)

var RoomKinds = []string{
	RoomMessages, RoomResults, RoomFiles, RoomMemory, RoomTools, RoomSkills, RoomInstructions, RoomOther, RoomReserve, RoomFree,
}

type AgentRoomWanted struct {
	SessionID string `json:"sessionId"`
	Run       int64  `json:"run"`
}

type AgentRoomParts struct {
	Size  int64           `json:"size"`
	Parts []AgentRoomPart `json:"parts"`
}

type AgentRoomPart struct {
	Kind   string `json:"kind"`
	Tokens int64  `json:"tokens"`
}
