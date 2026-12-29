package agents

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (b *bench) roomParts(id string) AgentRoomParts {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + id + "/room")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentRoomParts](b.t, response.Body.Bytes())
}

func TestWhatFillsAConversationIsAskedForWhileTheAgentRuns(t *testing.T) {
	t.Parallel()
	b := newBench(t)
	b.linked(workshop)
	id := b.startOne().ID
	b.deliver(id, state(1, 1, stateWorking))
	told := nodelink.AgentRoomParts{Size: 100, Parts: []nodelink.AgentRoomPart{{Kind: "messages", Tokens: 40}, {Kind: "of a later version", Tokens: 5}, {Kind: "free", Tokens: 0}}}
	asked := b.answerWith(nodelink.MethodAgentRoom, told, nil)
	want := AgentRoomParts{Size: 100, Parts: []AgentRoomPart{{Kind: "messages", Tokens: 40}, {Kind: "other", Tokens: 5}}}
	if got := b.roomParts(id); !reflect.DeepEqual(got, want) {
		t.Errorf("the conversation is filled with %+v", got)
	}
	nothing := AgentRoomParts{Parts: []AgentRoomPart{}}
	b.answerWith(nodelink.MethodAgentRoom, nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "agent.room is not supported here"))
	if got := b.roomParts(id); !reflect.DeepEqual(got, nothing) {
		t.Errorf("an older computer says %+v", got)
	}
	b.deliver(id, state(2, 1, stateStopped))
	if got := b.roomParts(id); !reflect.DeepEqual(got, nothing) || len(*asked) != 1 {
		t.Errorf("an agent that ended says %+v after %d questions", got, len(*asked))
	}
}
